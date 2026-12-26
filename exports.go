package mailgun

import (
	"context"
	"fmt"
	"net/http"

	"github.com/mailgun/mailgun-go/v5/mtypes"
)

// CreateExport creates an export based on the URL given
//
// Deprecated: no longer supported by the Mailgun API (https://documentation.mailgun.com/docs/mailgun).
//
// TODO(v6): Remove.
func (mg *Client) CreateExport(ctx context.Context, url string) error {
	r := newHTTPRequest(generateApiUrl(mg, 3, exportsEndpoint))

	payload := newUrlEncodedPayload()
	payload.addValue("url", url)
	_, err := mg.c.makePostRequest(ctx, r, payload)
	return err
}

// ListExports lists all exports created within the past 24 hours
//
// Deprecated: no longer supported by the Mailgun API (https://documentation.mailgun.com/docs/mailgun).
//
// TODO(v6): Remove.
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

// GetExport gets an export by id.
//
// Deprecated: no longer supported by the Mailgun API (https://documentation.mailgun.com/docs/mailgun).
//
// TODO(v6): Remove.
func (mg *Client) GetExport(ctx context.Context, id string) (mtypes.Export, error) {
	r := newHTTPRequest(generateApiUrl(mg, 3, exportsEndpoint) + "/" + id)
	var resp mtypes.Export
	err := mg.c.getResponseFromJSON(ctx, r, &resp)
	return resp, err
}

// GetExportLink download an export by ID. This will respond with a '302 Moved'
// with the Location header of temporary S3 URL if it is available.
//
// Deprecated: no longer supported by the Mailgun API (https://documentation.mailgun.com/docs/mailgun).
//
// TODO(v6): Remove.
func (mg *Client) GetExportLink(ctx context.Context, id string) (string, error) {
	r := newHTTPRequest(generateApiUrl(mg, 3, exportsEndpoint) + "/" + id + "/download_url")

	// Get the redirect itself instead of following it. This is set on a copy, because the client
	// is shared with the other calls, and by default it is http.DefaultClient.
	c := *mg.HTTPClient()
	c.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}

	req, err := r.NewStdRequest(ctx, http.MethodGet, nil)
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(basicAuthUser, mg.APIKey())

	for header, value := range mg.c.overrideHeaders {
		if header == "Host" {
			req.Host = value
			continue
		}
		req.Header.Set(header, value)
	}
	req.Header.Set("User-Agent", UserAgent)

	if Debug {
		fmt.Println(curlString(req, nil))
	}

	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusFound {
		return "", fmt.Errorf("expected a 302 response, API returned a '%d' instead", resp.StatusCode)
	}

	url, err := resp.Location()
	if err != nil {
		return "", fmt.Errorf("while parsing 302 redirect url: %w", err)
	}

	return url.String(), nil
}
