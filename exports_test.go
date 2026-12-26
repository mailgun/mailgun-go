package mailgun_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mailgun/mailgun-go/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExports(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()
	list, err := mg.ListExports(ctx, "")
	require.NoError(t, err)
	require.Len(t, list, 0)

	err = mg.CreateExport(ctx, "/domains")
	require.NoError(t, err)

	list, err = mg.ListExports(ctx, "")
	require.NoError(t, err)
	require.Len(t, list, 1)

	assert.Equal(t, "0", list[0].ID)
	assert.Equal(t, "/domains", list[0].URL)
	assert.Equal(t, "complete", list[0].Status)

	export, err := mg.GetExport(ctx, "0")
	require.NoError(t, err)
	assert.Equal(t, "0", export.ID)
	assert.Equal(t, "/domains", export.URL)
	assert.Equal(t, "complete", export.Status)
}

func TestExportsLink(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()
	url, err := mg.GetExportLink(ctx, "12")
	require.NoError(t, err)
	require.Contains(t, url, "/some/s3/url")
}

func TestExportsLinkKeepsClientRedirects(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v3/exports/12/download_url":
			http.Redirect(w, r, "/some/s3/url", http.StatusFound)
		case "/attachment":
			http.Redirect(w, r, "/stored", http.StatusFound)
		case "/stored":
			_, _ = w.Write([]byte("content"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := &http.Client{}
	mg := mailgun.NewMailgun(testKey)
	mg.SetHTTPClient(client)
	require.NoError(t, mg.SetAPIBase(srv.URL))

	ctx := t.Context()
	url, err := mg.GetExportLink(ctx, "12")
	require.NoError(t, err)
	assert.Equal(t, srv.URL+"/some/s3/url", url)
	assert.Nil(t, client.CheckRedirect)

	// other calls of the same client still follow redirects
	data, err := mg.GetStoredAttachment(ctx, srv.URL+"/attachment")
	require.NoError(t, err)
	assert.Equal(t, "content", string(data))
}

func TestExportsLinkUnexpectedStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(srv.URL))

	_, err := mg.GetExportLink(t.Context(), "12")
	require.EqualError(t, err, "expected a 302 response, API returned a '200' instead")
}
