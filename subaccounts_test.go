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
