package mailgun_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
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

func TestCreateCredentialWithOptions(t *testing.T) {
	// Use a separate mock server, because this test checks the full list of credentials.
	ms := mocks.NewServer()
	defer ms.Stop()

	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(ms.URL()))
	ctx := t.Context()

	// Mailgun generates the password.
	carol := "carol@" + testDomain
	resp, err := mg.CreateCredentialWithOptions(ctx, testDomain, carol, nil)
	require.NoError(t, err)
	require.NotEmpty(t, resp.Message)
	require.NotEmpty(t, resp.Note)
	require.Len(t, resp.Credentials, 1)
	require.NotEmpty(t, resp.Credentials[carol])

	// The given password is used.
	dave := "dave@" + testDomain
	resp, err = mg.CreateCredentialWithOptions(ctx, testDomain, dave, &mailgun.CreateCredentialOptions{Password: "password"})
	require.NoError(t, err)
	require.NotEmpty(t, resp.Message)
	require.Empty(t, resp.Note)
	require.Empty(t, resp.Credentials)

	_, err = mg.CreateCredentialWithOptions(ctx, testDomain, "", nil)
	require.ErrorIs(t, err, mailgun.ErrEmptyParam)
	require.ErrorIs(t, mg.CreateCredential(ctx, testDomain, "erin@"+testDomain, ""), mailgun.ErrEmptyParam)

	require.Equal(t, []string{"alice", "bob", carol, dave}, credentialLogins(t, mg))
}

func TestCreateCredentialRequest(t *testing.T) {
	for name, tt := range map[string]struct {
		opts *mailgun.CreateCredentialOptions
		want url.Values
	}{
		"no options":     {nil, url.Values{"login": {"alice"}}},
		"empty password": {&mailgun.CreateCredentialOptions{}, url.Values{"login": {"alice"}}},
		"password": {
			&mailgun.CreateCredentialOptions{Password: "secret"},
			url.Values{"login": {"alice"}, "password": {"secret"}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			var got url.Values
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				got = r.PostForm
				_, _ = w.Write([]byte(`{"message": "created", "note": "store it", "credentials": {"alice": "generated"}}`))
			}))
			defer srv.Close()

			mg := mailgun.NewMailgun(testKey)
			require.NoError(t, mg.SetAPIBase(srv.URL))

			resp, err := mg.CreateCredentialWithOptions(t.Context(), testDomain, "alice", tt.opts)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
			require.Equal(t, mtypes.CreateCredentialResponse{
				Message:     "created",
				Note:        "store it",
				Credentials: map[string]string{"alice": "generated"},
			}, resp)
		})
	}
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

func TestListCredentialsFields(t *testing.T) {
	ms := mocks.NewServer()
	defer ms.Stop()

	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(ms.URL()))

	var creds []mtypes.Credential
	it := mg.ListCredentials(testDomain, nil)
	require.True(t, it.Next(t.Context(), &creds))
	require.NoError(t, it.Err())
	require.Len(t, creds, 2)

	require.Equal(t, "alice@example.com", creds[0].Mailbox)
	require.Equal(t, "alice", creds[0].Login)
	require.Nil(t, creds[0].SizeBytes)
	require.True(t, creds[0].IsDisabled)
	require.Equal(t, "abuse", creds[0].DisabledReason)

	require.Equal(t, "bob@example.com", creds[1].Mailbox)
	require.Equal(t, "bob", creds[1].Login)
	require.NotNil(t, creds[1].SizeBytes)
	require.Equal(t, "4096", *creds[1].SizeBytes)
	require.False(t, creds[1].IsDisabled)
	require.Empty(t, creds[1].DisabledReason)
}

func TestCredentialLoginEscaping(t *testing.T) {
	for name, login := range map[string]string{
		"all special characters": "first last+tag/name?a=1#100%@" + testDomain,
		"percent":                "name%tag@" + testDomain,
		"percent-encoded slash":  "name%2Ftag@" + testDomain,
	} {
		t.Run(name, func(t *testing.T) {
			// Use a separate mock server, because this test checks the full list of credentials.
			ms := mocks.NewServer()
			defer ms.Stop()

			mg := mailgun.NewMailgun(testKey)
			require.NoError(t, mg.SetAPIBase(ms.URL()))
			ctx := t.Context()

			require.NoError(t, mg.CreateCredential(ctx, testDomain, login, "password"))
			require.Equal(t, []string{"alice", "bob", login}, credentialLogins(t, mg))

			require.NoError(t, mg.ChangeCredentialPassword(ctx, testDomain, login, "newpassword"))

			require.NoError(t, mg.DeleteCredential(ctx, testDomain, login))
			require.Equal(t, []string{"alice", "bob"}, credentialLogins(t, mg))
		})
	}
}
