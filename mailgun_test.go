package mailgun_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/mailgun/mailgun-go/v5"
	"github.com/mailgun/mailgun-go/v5/mocks"
	"github.com/mailgun/mailgun-go/v5/mtypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TODO(vtopc): merge constants:
const (
	domain     = "valid-mailgun-domain"
	testDomain = "mailgun.test"
)

// TODO(vtopc): merge constants:
const (
	apiKey  = "valid-mailgun-api-key" //nolint:gosec // This is a test
	testKey = "api-fake-key"
)

var server *mocks.Server

// Setup and shutdown the mailgun mock server for the entire test suite
func TestMain(m *testing.M) {
	server = mocks.NewServer()
	defer server.Stop()
	// TODO: os.Exit will exit, and `defer server.Stop()` will not run
	// switch to testify suite
	//nolint:gocritic // ignored till switched to testify suite
	os.Exit(m.Run())
}

func TestMailgun(t *testing.T) {
	m := mailgun.NewMailgun(apiKey)

	assert.Equal(t, apiKey, m.APIKey())
	assert.Equal(t, http.DefaultClient, m.HTTPClient())

	client := new(http.Client)
	m.SetHTTPClient(client)
	assert.Equal(t, m.HTTPClient(), client)
}

func TestInvalidBaseAPI(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase("https://localhost/v3")
	assert.EqualError(t, err, `APIBase must not contain a version; SetAPIBase("https://host")`)
}

func TestSetAPIBaseWithoutSchemeOrHost(t *testing.T) {
	apiBases := []string{
		"",
		"api.eu.mailgun.net",
		"localhost:8080",
		"127.0.0.1:8080",
		"//api.mailgun.net",
		"ftp://api.mailgun.net",
		"https://",
		"https:///proxy",
		"https://:443",
	}

	for _, apiBase := range apiBases {
		t.Run(apiBase, func(t *testing.T) {
			mg := mailgun.NewMailgun(testKey)
			err := mg.SetAPIBase(apiBase)
			assert.EqualError(t, err, `APIBase must be an http or https URL with a host; SetAPIBase("https://host")`)
			assert.Equal(t, mailgun.APIBase, mg.APIBase())
		})
	}
}

func TestSetAPIBaseWithQueryOrFragment(t *testing.T) {
	apiBases := []string{
		"https://localhost/proxy?tenant=1",
		"https://localhost/proxy#section",
		"https://localhost?",
		"https://localhost#",
	}

	for _, apiBase := range apiBases {
		t.Run(apiBase, func(t *testing.T) {
			mg := mailgun.NewMailgun(testKey)
			err := mg.SetAPIBase(apiBase)
			assert.EqualError(t, err, `APIBase must not contain a query or fragment; SetAPIBase("https://host")`)
			assert.Equal(t, mailgun.APIBase, mg.APIBase())
		})
	}
}

func TestSetAPIBaseTrimsTrailingSlash(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v4/domains/"+testDomain, r.URL.Path)
		_, err := w.Write([]byte("{}"))
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(testServer.URL+"/"))
	assert.Equal(t, testServer.URL, mg.APIBase())

	_, err := mg.GetDomain(t.Context(), testDomain, nil)
	require.NoError(t, err)
}

func TestValidBaseAPI(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		var resp mtypes.GetDomainResponse
		b, err := json.Marshal(resp)
		require.NoError(t, err)

		_, err = w.Write(b)
		require.NoError(t, err)
	}))

	apiBases := []string{
		mailgun.APIBase,
		mailgun.APIBaseEU,
		mailgun.APIBaseAU,
		testServer.URL,
	}

	for _, apiBase := range apiBases {
		t.Run(apiBase, func(t *testing.T) {
			mg := mailgun.NewMailgun(testKey)
			err := mg.SetAPIBase(apiBase)
			require.NoError(t, err)
		})
	}
}

// TODO(vtopc): switch to new():
func ptr[T any](v T) *T {
	return &v
}
