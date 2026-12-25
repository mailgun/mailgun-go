package mailgun_test

import (
	"net/http"
	"testing"

	"github.com/mailgun/mailgun-go/v5"
	"github.com/mailgun/mailgun-go/v5/mocks"
	"github.com/mailgun/mailgun-go/v5/mtypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testSubaccountName       = "mailgun.test"
	testEnabledSubaccountId  = "enabled.subaccount"
	testDisabledSubaccountId = "disabled.subaccount"
)

func TestListSubaccounts(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	iterator := mg.ListSubaccounts(nil)
	require.NotNil(t, iterator)

	ctx := t.Context()

	var page []mtypes.Subaccount
	for iterator.Next(ctx, &page) {
		for _, d := range page {
			t.Logf("TestListSubaccounts: %#v\n", d)
		}
	}
	t.Logf("TestListSubaccounts: %d subaccounts retrieved\n", iterator.Total)
	require.NoError(t, iterator.Err())
	require.True(t, iterator.Total != 0)
}

func TestGetSubaccount(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	iterator := mg.ListSubaccounts(nil)
	require.NotNil(t, iterator)

	page := make([]mtypes.Subaccount, 0, 1)
	require.True(t, iterator.Next(t.Context(), &page))
	require.NoError(t, iterator.Err())

	resp, err := mg.GetSubaccount(ctx, page[0].ID)
	require.NoError(t, err)
	require.NotNil(t, resp)
}

func TestGetSubaccountStatusNotFound(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	_, err = mg.GetSubaccount(ctx, "unexisting.id")
	if err == nil {
		t.Fatal("Did not expect a subaccount to exist")
	}
	var ure *mailgun.UnexpectedResponseError
	require.ErrorAs(t, err, &ure)
	require.Equal(t, http.StatusNotFound, ure.Actual)
}

func TestCreateSubaccount(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	resp, err := mg.CreateSubaccount(ctx, testSubaccountName)
	require.NoError(t, err)
	assert.Equal(t, testSubaccountName, resp.Item.Name)
	assert.Equal(t, mtypes.SubaccountStatusOpen, resp.Item.Status)
	assert.NotEmpty(t, resp.Item.ID)
}

func TestEnableSubaccountAlreadyEnabled(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	_, err = mg.EnableSubaccount(ctx, testEnabledSubaccountId)
	require.NoError(t, err)
}

func TestEnableSubaccount(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	resp, err := mg.EnableSubaccount(ctx, testDisabledSubaccountId)
	require.NoError(t, err)
	assert.Equal(t, mtypes.SubaccountStatusOpen, resp.Item.Status)
}

func TestDisableSubaccount(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	resp, err := mg.DisableSubaccount(ctx, testEnabledSubaccountId)
	require.NoError(t, err)
	assert.Equal(t, mtypes.SubaccountStatusDisabled, resp.Item.Status)
}

func TestDisableSubaccountAlreadyDisabled(t *testing.T) {
	// Use a separate mock server, because other tests change subaccount state.
	ms := mocks.NewServer()
	defer ms.Stop()

	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(ms.URL()))

	_, err := mg.DisableSubaccount(t.Context(), testDisabledSubaccountId)
	var ure *mailgun.UnexpectedResponseError
	require.ErrorAs(t, err, &ure)
	require.Equal(t, http.StatusBadRequest, ure.Actual)
	require.Contains(t, string(ure.Data), "subaccount is already disabled")
}

func TestSubaccountStatusChangesPersist(t *testing.T) {
	// Use a separate mock server, because this test changes subaccount state.
	ms := mocks.NewServer()
	defer ms.Stop()

	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(ms.URL()))
	ctx := t.Context()

	resp, err := mg.EnableSubaccount(ctx, testDisabledSubaccountId)
	require.NoError(t, err)
	require.Equal(t, mtypes.SubaccountStatusOpen, resp.Item.Status)

	resp, err = mg.GetSubaccount(ctx, testDisabledSubaccountId)
	require.NoError(t, err)
	require.Equal(t, mtypes.SubaccountStatusOpen, resp.Item.Status)

	resp, err = mg.DisableSubaccount(ctx, testDisabledSubaccountId)
	require.NoError(t, err)
	require.Equal(t, mtypes.SubaccountStatusDisabled, resp.Item.Status)

	resp, err = mg.GetSubaccount(ctx, testDisabledSubaccountId)
	require.NoError(t, err)
	require.Equal(t, mtypes.SubaccountStatusDisabled, resp.Item.Status)
}

func TestEnableDisableUnknownSubaccount(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(server.URL()))
	ctx := t.Context()

	_, err := mg.EnableSubaccount(ctx, "unknown.subaccount")
	var ure *mailgun.UnexpectedResponseError
	require.ErrorAs(t, err, &ure)
	require.Equal(t, http.StatusNotFound, ure.Actual)

	_, err = mg.DisableSubaccount(ctx, "unknown.subaccount")
	ure = nil
	require.ErrorAs(t, err, &ure)
	require.Equal(t, http.StatusNotFound, ure.Actual)
}

func TestListSubaccountsSkip(t *testing.T) {
	// Use a separate mock server, because this test creates subaccounts.
	ms := mocks.NewServer()
	defer ms.Stop()

	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(ms.URL()))
	ctx := t.Context()

	for _, name := range []string{"a", "b", "c"} {
		_, err := mg.CreateSubaccount(ctx, name)
		require.NoError(t, err)
	}

	// The mock server starts with two subaccounts; skip them.
	iterator := mg.ListSubaccounts(&mailgun.ListSubaccountsOptions{Skip: 2, Limit: 2})

	var page []mtypes.Subaccount
	require.True(t, iterator.Next(ctx, &page))
	assert.Equal(t, []string{"a", "b"}, subaccountNames(page))
	require.True(t, iterator.Next(ctx, &page))
	assert.Equal(t, []string{"c"}, subaccountNames(page))
	require.True(t, iterator.First(ctx, &page))
	assert.Equal(t, []string{"a", "b"}, subaccountNames(page))
	require.True(t, iterator.Previous(ctx, &page))
	assert.Equal(t, []string{"a", "b"}, subaccountNames(page))

	// Last must not go back past Skip when Limit exceeds the remaining items.
	iterator = mg.ListSubaccounts(&mailgun.ListSubaccountsOptions{Skip: 2, Limit: 10})
	require.True(t, iterator.First(ctx, &page))
	require.True(t, iterator.Last(ctx, &page))
	assert.Equal(t, []string{"a", "b", "c"}, subaccountNames(page))
}

func TestListSubaccountsSort(t *testing.T) {
	// Use a separate mock server, because this test creates subaccounts.
	ms := mocks.NewServer()
	defer ms.Stop()

	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(ms.URL()))
	ctx := t.Context()

	for _, name := range []string{"z", "a"} {
		_, err := mg.CreateSubaccount(ctx, name)
		require.NoError(t, err)
	}

	tests := []struct {
		sort string
		want []string
	}{
		{sort: "", want: []string{testSubaccountName, testSubaccountName, "z", "a"}},
		{sort: "asc", want: []string{"a", testSubaccountName, testSubaccountName, "z"}},
		{sort: "desc", want: []string{"z", testSubaccountName, testSubaccountName, "a"}},
	}

	for _, tt := range tests {
		t.Run("sort="+tt.sort, func(t *testing.T) {
			iterator := mg.ListSubaccounts(&mailgun.ListSubaccountsOptions{SortArray: tt.sort})

			var page []mtypes.Subaccount
			require.True(t, iterator.First(t.Context(), &page))
			assert.Equal(t, tt.want, subaccountNames(page))
		})
	}
}

func TestListSubaccountsEnabledFilter(t *testing.T) {
	mockServer := mocks.NewServer()
	defer mockServer.Stop()

	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(mockServer.URL()))

	tests := []struct {
		name    string
		enabled *bool
		want    []string
	}{
		{name: "unset", enabled: nil, want: []string{testEnabledSubaccountId, testDisabledSubaccountId}},
		{name: "true", enabled: new(true), want: []string{testEnabledSubaccountId}},
		{name: "false", enabled: new(false), want: []string{testDisabledSubaccountId}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			iterator := mg.ListSubaccounts(&mailgun.ListSubaccountsOptions{Enabled: tt.enabled})

			var page []mtypes.Subaccount
			require.True(t, iterator.First(t.Context(), &page))

			ids := make([]string, 0, len(page))
			for _, s := range page {
				ids = append(ids, s.ID)
			}
			assert.Equal(t, tt.want, ids)
			assert.Equal(t, len(tt.want), iterator.Total)
		})
	}
}

func subaccountNames(subaccounts []mtypes.Subaccount) []string {
	names := make([]string, 0, len(subaccounts))
	for _, s := range subaccounts {
		names = append(names, s.Name)
	}

	return names
}
