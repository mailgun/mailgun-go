package mailgun

// TODO(vtopc): merge file with http.go (http_client.go).

import (
	"context"
	"net/http"
)

// The UserAgent identifies the client to the server, for logging purposes.
// In the event of problems requiring a human administrator's assistance,
// this user agent allows them to identify the client from human-generated activity.
const UserAgent = "mailgun-go/" + Version

// notGood searches a list of response codes (the haystack) for a matching entry (the needle).
// If found, the response code is considered good, and thus false is returned.
// Otherwise true is returned.
func notGood(needle int, haystack []int) bool {
	for _, i := range haystack {
		if needle == i {
			return false
		}
	}
	return true
}

// expected denotes the expected list of known-good HTTP response codes possible from the Mailgun API.
var expected = []int{200, 202, 204}

// doRequest performs a generic request, checking for a positive outcome.
func (c *httpClient) doRequest(ctx context.Context, r *httpRequest, method string, p payload) (*httpResponse, error) {
	response, err := c.do(ctx, r, method, p)
	if (err == nil) && notGood(response.Code, expected) {
		return response, newError(method, r.URL, expected, response)
	}
	return response, err
}

func (c *httpClient) doResponseFromJSON(ctx context.Context, r *httpRequest, method string, p payload, v any) error {
	response, err := c.doRequest(ctx, r, method, p)
	if err != nil {
		return err
	}
	return response.parseFromJSON(v)
}

// getResponseFromJSON shim performs a GET request, checking for a positive outcome.
func (c *httpClient) getResponseFromJSON(ctx context.Context, r *httpRequest, v any) error {
	return c.doResponseFromJSON(ctx, r, http.MethodGet, nil, v)
}

// postResponseFromJSON shim performs a POST request, checking for a positive outcome.
func (c *httpClient) postResponseFromJSON(ctx context.Context, r *httpRequest, p payload, v any) error {
	return c.doResponseFromJSON(ctx, r, http.MethodPost, p, v)
}

// putResponseFromJSON shim performs a PUT request, checking for a positive outcome.
func (c *httpClient) putResponseFromJSON(ctx context.Context, r *httpRequest, p payload, v any) error {
	return c.doResponseFromJSON(ctx, r, http.MethodPut, p, v)
}

// makeGetRequest shim performs a GET request, checking for a positive outcome.
func (c *httpClient) makeGetRequest(ctx context.Context, r *httpRequest) (*httpResponse, error) {
	return c.doRequest(ctx, r, http.MethodGet, nil)
}

// makePostRequest shim performs a POST request, checking for a positive outcome.
func (c *httpClient) makePostRequest(ctx context.Context, r *httpRequest, p payload) (*httpResponse, error) {
	return c.doRequest(ctx, r, http.MethodPost, p)
}

// makePutRequest shim performs a PUT request, checking for a positive outcome.
func (c *httpClient) makePutRequest(ctx context.Context, r *httpRequest, p payload) (*httpResponse, error) {
	return c.doRequest(ctx, r, http.MethodPut, p)
}

// makeDeleteRequest shim performs a DELETE request, checking for a positive outcome.
func (c *httpClient) makeDeleteRequest(ctx context.Context, r *httpRequest) (*httpResponse, error) {
	return c.doRequest(ctx, r, http.MethodDelete, nil)
}
