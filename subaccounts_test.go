package mailgun_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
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
	require.NotNil(t, resp)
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
	assert.Equal(t, "enabled", resp.Item.Status)
}

func TestDisableSubaccount(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	resp, err := mg.DisableSubaccount(ctx, testEnabledSubaccountId)
	require.NoError(t, err)
	assert.Equal(t, "disabled", resp.Item.Status)
}

func TestDisableSubaccountAlreadyDisabled(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	_, err = mg.DisableSubaccount(ctx, testDisabledSubaccountId)
	require.NoError(t, err)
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
	require.Equal(t, "enabled", resp.Item.Status)

	resp, err = mg.GetSubaccount(ctx, testDisabledSubaccountId)
	require.NoError(t, err)
	require.Equal(t, "enabled", resp.Item.Status)

	resp, err = mg.DisableSubaccount(ctx, testDisabledSubaccountId)
	require.NoError(t, err)
	require.Equal(t, "disabled", resp.Item.Status)

	resp, err = mg.GetSubaccount(ctx, testDisabledSubaccountId)
	require.NoError(t, err)
	require.Equal(t, "disabled", resp.Item.Status)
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

func TestListSubaccountsSendsOptions(t *testing.T) {
	var queries []url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.Query())
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":20,"subaccounts":[{"id":"one"},{"id":"two"}]}`))
	}))
	defer srv.Close()

	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(srv.URL))

	enabled := true
	iterator := mg.ListSubaccounts(&mailgun.ListSubaccountsOptions{Skip: 5, SortArray: "asc", Enabled: &enabled})

	ctx := t.Context()
	var page []mtypes.Subaccount
	require.True(t, iterator.Next(ctx, &page))
	require.True(t, iterator.Next(ctx, &page))
	require.True(t, iterator.First(ctx, &page))
	require.True(t, iterator.Previous(ctx, &page))

	require.Len(t, queries, 4)
	for i, skip := range []string{"5", "7", "5", "5"} {
		assert.Equal(t, skip, queries[i].Get("skip"), "request %d", i)
		assert.Equal(t, "asc", queries[i].Get("sort"), "request %d", i)
		assert.Equal(t, "true", queries[i].Get("enabled"), "request %d", i)
		assert.Equal(t, "10", queries[i].Get("limit"), "request %d", i)
	}
}

func TestListSubaccountsLastDoesNotGoBelowSkip(t *testing.T) {
	var queries []url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.Query())
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":8,"subaccounts":[{"id":"one"}]}`))
	}))
	defer srv.Close()

	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(srv.URL))

	iterator := mg.ListSubaccounts(&mailgun.ListSubaccountsOptions{Skip: 5})

	ctx := t.Context()
	var page []mtypes.Subaccount
	require.True(t, iterator.First(ctx, &page))
	require.True(t, iterator.Last(ctx, &page))

	require.Len(t, queries, 2)
	assert.Equal(t, "5", queries[1].Get("skip"))
}

func TestListSubaccountsEnabledFilter(t *testing.T) {
	mockServer := mocks.NewServer()
	defer mockServer.Stop()

	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(mockServer.URL()))

	yes, no := true, false
	tests := []struct {
		name    string
		enabled *bool
		want    []string
	}{
		{name: "unset", enabled: nil, want: []string{testEnabledSubaccountId, testDisabledSubaccountId}},
		{name: "true", enabled: &yes, want: []string{testEnabledSubaccountId}},
		{name: "false", enabled: &no, want: []string{testDisabledSubaccountId}},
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
