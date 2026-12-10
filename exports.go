package mailgun

import (
	"context"
	"fmt"
	"net/http"

	"github.com/mailgun/mailgun-go/v5/mtypes"
)

// CreateExport creates an export based on the URL given
func (mg *Client) CreateExport(ctx context.Context, url string) error {
	r := newHTTPRequest(generateApiUrl(mg, 3, exportsEndpoint))

	payload := newUrlEncodedPayload()
	payload.addValue("url", url)
	_, err := mg.c.makePostRequest(ctx, r, payload)
	return err
}

// ListExports lists all exports created within the past 24 hours
func (mg *Client) ListExports(ctx context.Context, url string) ([]mtypes.Export, error) {
	r := newHTTPRequest(generateApiUrl(mg, 3, exportsEndpoint))
	if url != "" {
		r.addParameter("url", url)
	}

	var resp mtypes.ExportList
	if err := mg.c.getResponseFromJSON(ctx, r, &resp); err != nil {
		return nil, err
	}

	var result []mtypes.Export
	for _, item := range resp.Items {
		result = append(result, mtypes.Export(item))
	}
	return result, nil
}

// GetExport gets an export by id
func (mg *Client) GetExport(ctx context.Context, id string) (mtypes.Export, error) {
	r := newHTTPRequest(generateApiUrl(mg, 3, exportsEndpoint) + "/" + id)
	var resp mtypes.Export
	err := mg.c.getResponseFromJSON(ctx, r, &resp)
	return resp, err
}

// Download an export by ID. This will respond with a '302 Moved'
// with the Location header of temporary S3 URL if it is available.
func (mg *Client) GetExportLink(ctx context.Context, id string) (string, error) {
	r := newHTTPRequest(generateApiUrl(mg, 3, exportsEndpoint) + "/" + id + "/download_url")
	c := mg.HTTPClient()

	// Ensure the client doesn't follow the redirect
	c.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}

	resp, err := mg.c.do(ctx, r, http.MethodGet, nil)
	if err != nil {
		return "", err
	}

	if resp.Code != http.StatusFound {
		return "", fmt.Errorf("expected a 302 response, API returned a '%d' instead", resp.Code)
	}

	location, err := resolveLocation(r.URL, resp.Header.Get("Location"))
	if err != nil {
		return "", fmt.Errorf("while parsing 302 redirect url: %w", err)
	}

	return location, nil
}
