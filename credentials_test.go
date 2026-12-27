package mailgun_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mailgun/mailgun-go/v5"
	"github.com/mailgun/mailgun-go/v5/mocks"
	"github.com/mailgun/mailgun-go/v5/mtypes"
	"github.com/stretchr/testify/require"
)

func TestGetCredentials(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()
	it := mg.ListCredentials(testDomain, nil)

	var page []mtypes.Credential
	for it.Next(ctx, &page) {
		t.Logf("Login\tCreated At\t\n")
		for _, c := range page {
			t.Logf("%s\t%s\t\n", c.Login, c.CreatedAt)
		}
	}
	require.NoError(t, it.Err())
}

func TestCreateDeleteCredentials(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	randomPassword := randomString(16, "pw")
	randomID := strings.ToLower(randomString(16, "usr"))
	randomLogin := fmt.Sprintf("%s@%s", randomID, testDomain)

	ctx := t.Context()
	require.NoError(t, mg.CreateCredential(ctx, testDomain, randomLogin, randomPassword))
	require.NoError(t, mg.ChangeCredentialPassword(ctx, testDomain, randomID, randomString(16, "pw2")))
	require.NoError(t, mg.DeleteCredential(ctx, testDomain, randomID))
}

func credentialLogins(t *testing.T, mg *mailgun.Client) []string {
	t.Helper()

	it := mg.ListCredentials(testDomain, nil)
	var page []mtypes.Credential
	var logins []string
	for it.Next(t.Context(), &page) {
		for _, credential := range page {
			logins = append(logins, credential.Login)
		}
	}
	require.NoError(t, it.Err())

	return logins
}

func TestDeleteCredential(t *testing.T) {
	// Use a separate mock server, because this test checks the full list of credentials.
	ms := mocks.NewServer()
	defer ms.Stop()

	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(ms.URL()))
	ctx := t.Context()

	require.NoError(t, mg.DeleteCredential(ctx, testDomain, "alice"))
	require.Equal(t, []string{"bob"}, credentialLogins(t, mg))

	// A credential stored as login@domain can be deleted by its login.
	require.NoError(t, mg.CreateCredential(ctx, testDomain, "carol@"+testDomain, "password"))
	require.NoError(t, mg.DeleteCredential(ctx, testDomain, "carol"))
	require.Equal(t, []string{"bob"}, credentialLogins(t, mg))

	err := mg.DeleteCredential(ctx, testDomain, "nobody")
	var ure *mailgun.UnexpectedResponseError
	require.ErrorAs(t, err, &ure)
	require.Equal(t, http.StatusNotFound, ure.Actual)
	require.Equal(t, []string{"bob"}, credentialLogins(t, mg))
}

func TestCredentialLoginEscaping(t *testing.T) {
	var gotMethod, gotEscapedPath, gotRawQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotEscapedPath = r.URL.EscapedPath()
		gotRawQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":"ok"}`))
	}))
	defer ts.Close()

	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(ts.URL))
	ctx := t.Context()

	login := "user+tag/name?a=1#frag@" + testDomain
	wantPath := "/v3/domains/" + testDomain + "/credentials/user%2Btag%2Fname%3Fa%3D1%23frag%40" + testDomain

	require.NoError(t, mg.ChangeCredentialPassword(ctx, testDomain, login, "newpassword"))
	require.Equal(t, http.MethodPut, gotMethod)
	require.Equal(t, wantPath, gotEscapedPath)
	require.Empty(t, gotRawQuery)

	require.NoError(t, mg.DeleteCredential(ctx, testDomain, login))
	require.Equal(t, http.MethodDelete, gotMethod)
	require.Equal(t, wantPath, gotEscapedPath)
	require.Empty(t, gotRawQuery)
}
