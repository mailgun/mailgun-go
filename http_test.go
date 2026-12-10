package mailgun

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHTTPClient_do(t *testing.T) {
	const (
		apiKey   = "test-api-key"
		testResp = `{"ok":true}`
	)

	tests := map[string]struct {
		overrideHeaders map[string]string
		requestHeaders  map[string]string
		method          string
		payload         payload
		wantHost        string
		wantHeaders     map[string]string
	}{
		"basic_auth_only": {
			method: http.MethodGet,
		},
		"override_headers_are_sent": {
			overrideHeaders: map[string]string{"X-Custom": "custom-value", OnBehalfOfHeader: "subaccount-id"},
			method:          http.MethodGet,
			wantHeaders:     map[string]string{"X-Custom": "custom-value", OnBehalfOfHeader: "subaccount-id"},
		},
		"host_override": {
			overrideHeaders: map[string]string{"Host": "example.com"},
			method:          http.MethodGet,
			wantHost:        "example.com",
		},
		"override_wins_over_request_header": {
			overrideHeaders: map[string]string{"Accept": "application/json"},
			requestHeaders:  map[string]string{"Accept": "message/rfc2822"},
			method:          http.MethodGet,
			wantHeaders:     map[string]string{"Accept": "application/json"},
		},
		"request_headers_are_sent": {
			requestHeaders: map[string]string{"Accept": "message/rfc2822"},
			method:         http.MethodGet,
			wantHeaders:    map[string]string{"Accept": "message/rfc2822"},
		},
		"payload_content_type": {
			method:      http.MethodPost,
			payload:     newJSONEncodedPayload(map[string]string{"k": "v"}),
			wantHeaders: map[string]string{"Content-Type": "application/json"},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var got *http.Request
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				got = req
				_, _ = w.Write([]byte(testResp))
			}))
			defer srv.Close()

			transport := &countingTransport{}
			c := &httpClient{
				apiKey:          apiKey,
				overrideHeaders: tt.overrideHeaders,
				client:          &http.Client{Transport: transport},
			}

			r := newHTTPRequest(srv.URL + "/v1/test")
			for k, v := range tt.requestHeaders {
				r.addHeader(k, v)
			}

			resp, err := c.do(context.Background(), r, tt.method, tt.payload)
			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, http.StatusOK, resp.Code)

			assert.JSONEq(t, testResp, string(resp.Data))
			assert.Equal(t, 1, transport.calls)
			assert.Equal(t, tt.method, got.Method)
			assert.Equal(t, UserAgent, got.Header.Get("User-Agent"))

			t.Run("basic_auth", func(t *testing.T) {
				user, password, ok := got.BasicAuth()
				require.True(t, ok)
				assert.Equal(t, basicAuthUser, user)
				assert.Equal(t, apiKey, password)
			})

			if tt.wantHost != "" {
				assert.Equal(t, tt.wantHost, got.Host)
			}
			for k, v := range tt.wantHeaders {
				assert.Equal(t, []string{v}, got.Header.Values(k))
			}
		})
	}
}

func TestHTTPClient_getResponseFromJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/fail" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		assert.Equal(t, UserAgent, req.Header.Get("User-Agent"))
		_, _ = w.Write([]byte(`{"message":"hello"}`))
	}))
	defer srv.Close()

	c := &httpClient{apiKey: "key", client: srv.Client()}

	var got struct {
		Message string `json:"message"`
	}
	err := c.getResponseFromJSON(context.Background(), newHTTPRequest(srv.URL+"/ok"), &got)
	require.NoError(t, err)
	assert.Equal(t, "hello", got.Message)

	err = c.getResponseFromJSON(context.Background(), newHTTPRequest(srv.URL+"/fail"), &got)
	assert.Equal(t, http.StatusBadRequest, GetStatusFromErr(err))
}

func TestResolveLocation(t *testing.T) {
	tests := map[string]struct {
		requestURL string
		location   string
		want       string
		wantErr    bool
	}{
		"absolute_location": {
			requestURL: "https://api.mailgun.net/v3/exports/1/download_url",
			location:   "https://s3.example.com/file.csv?sig=abc",
			want:       "https://s3.example.com/file.csv?sig=abc",
		},
		"relative_location": {
			requestURL: "https://api.mailgun.net/v3/exports/1/download_url",
			location:   "/some/s3/url",
			want:       "https://api.mailgun.net/some/s3/url",
		},
		"empty_location": {
			requestURL: "https://api.mailgun.net/v3/exports/1/download_url",
			wantErr:    true,
		},
		"invalid_location": {
			requestURL: "https://api.mailgun.net/v3/exports/1/download_url",
			location:   "://bad",
			wantErr:    true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := resolveLocation(tt.requestURL, tt.location)
			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

type countingTransport struct {
	calls int
}

func (t *countingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.calls++
	return http.DefaultTransport.RoundTrip(req)
}
