package mailgun_test

import (
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mailgun/mailgun-go/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	exampleHtml    = "<html><head /><body><p>Testing some <a href=\"http://google.com?q=abc&r=def&s=ghi\">Mailgun HTML awesomeness!</a> at www.kc5tja@yahoo.com</p></body></html>"
	exampleAMPHtml = `<!doctype html><html ⚡4email><head><meta charset="utf-8"><script async src="https://cdn.ampproject.org/v0.js"></script><style amp4email-boilerplate>body{visibility:hidden}</style><style amp-custom>h1{margin: 1rem;}</style></head><body><h1>Hello, I am an AMP EMAIL!</h1></body></html>`
	exampleMime    = `Content-Type: text/plain; charset="ascii"
Subject: Joe's Example Subject
From: Joe Example <joe@example.com>
To: BARGLEGARF <sam.falvo@rackspace.com>
Content-Transfer-Encoding: 7bit
Date: Thu, 6 Mar 2014 00:37:52 +0000

Testing some Mailgun MIME awesomeness!
`
	templateText  = "Greetings %recipient.name%!  Your reserved seat is at table %recipient.table%."
	exampleAPIKey = "testAPIKey"
)

func init() {
	mailgun.Debug = true
}

func spendMoney(t *testing.T, tFunc func()) {
	ok := os.Getenv("MG_SPEND_MONEY")
	if ok != "" {
		tFunc()
	} else {
		t.Log("Money spending not allowed, not running function.")
	}
}

func TestSendMGPlain(t *testing.T) {
	if reason := mailgun.SkipNetworkTest(); reason != "" {
		t.Skip(reason)
	}

	spendMoney(t, func() {
		toUser := os.Getenv("MG_EMAIL_TO")
		mg, err := mailgun.NewMailgunFromEnv()
		require.NoError(t, err)

		ctx := t.Context()
		m := mailgun.NewMessage(fromUser, exampleSubject, exampleText, toUser)
		resp, err := mg.Send(ctx, m)
		require.NoError(t, err)
		t.Log("TestSendPlain:MSG(" + resp.Message + "),ID(" + resp.ID + ")")
	})
}

func TestSendMGPlainWithTracking(t *testing.T) {
	if reason := mailgun.SkipNetworkTest(); reason != "" {
		t.Skip(reason)
	}

	spendMoney(t, func() {
		toUser := os.Getenv("MG_EMAIL_TO")
		mg, err := mailgun.NewMailgunFromEnv()
		require.NoError(t, err)

		ctx := t.Context()
		m := mailgun.NewMessage(fromUser, exampleSubject, exampleText, toUser)
		m.SetTracking(true)
		resp, err := mg.Send(ctx, m)
		require.NoError(t, err)
		t.Log("TestSendPlainWithTracking:MSG(" + resp.Message + "),ID(" + resp.ID + ")")
	})
}

func TestSendMGPlainAt(t *testing.T) {
	if reason := mailgun.SkipNetworkTest(); reason != "" {
		t.Skip(reason)
	}

	spendMoney(t, func() {
		toUser := os.Getenv("MG_EMAIL_TO")
		mg, err := mailgun.NewMailgunFromEnv()
		require.NoError(t, err)

		ctx := t.Context()
		m := mailgun.NewMessage(fromUser, exampleSubject, exampleText, toUser)
		m.SetDeliveryTime(time.Now().Add(5 * time.Minute))
		resp, err := mg.Send(ctx, m)
		require.NoError(t, err)
		t.Log("TestSendPlainAt:MSG(" + resp.Message + "),ID(" + resp.ID + ")")
	})
}

func TestSendMGSTO(t *testing.T) {
	if reason := mailgun.SkipNetworkTest(); reason != "" {
		t.Skip(reason)
	}

	spendMoney(t, func() {
		toUser := os.Getenv("MG_EMAIL_TO")
		mg, err := mailgun.NewMailgunFromEnv()
		require.NoError(t, err)

		ctx := t.Context()
		m := mailgun.NewMessage(fromUser, exampleSubject, exampleText, toUser)
		err = m.SetSTOPeriod("24h")
		require.NoError(t, err)
		resp, err := mg.Send(ctx, m)
		require.NoError(t, err)
		t.Log("TestSendMGSTO:MSG(" + resp.Message + "),ID(" + resp.ID + ")")
	})
}

func TestSendMGHtml(t *testing.T) {
	if reason := mailgun.SkipNetworkTest(); reason != "" {
		t.Skip(reason)
	}

	spendMoney(t, func() {
		toUser := os.Getenv("MG_EMAIL_TO")
		mg, err := mailgun.NewMailgunFromEnv()
		require.NoError(t, err)

		ctx := t.Context()
		m := mailgun.NewMessage(fromUser, exampleSubject, exampleText, toUser)
		m.SetHTML(exampleHtml)
		resp, err := mg.Send(ctx, m)
		require.NoError(t, err)
		t.Log("TestSendHtml:MSG(" + resp.Message + "),ID(" + resp.Message + ")")
	})
}

func TestSendMGAMPHtml(t *testing.T) {
	if reason := mailgun.SkipNetworkTest(); reason != "" {
		t.Skip(reason)
	}

	spendMoney(t, func() {
		toUser := os.Getenv("MG_EMAIL_TO")
		mg, err := mailgun.NewMailgunFromEnv()
		require.NoError(t, err)

		ctx := t.Context()
		m := mailgun.NewMessage(fromUser, exampleSubject, exampleText, toUser)
		m.SetHTML(exampleHtml)
		m.SetAmpHTML(exampleAMPHtml)
		resp, err := mg.Send(ctx, m)
		require.NoError(t, err)
		t.Log("TestSendHtml:MSG(" + resp.Message + "),ID(" + resp.ID + ")")
	})
}

func TestSendMGTracking(t *testing.T) {
	if reason := mailgun.SkipNetworkTest(); reason != "" {
		t.Skip(reason)
	}

	spendMoney(t, func() {
		toUser := os.Getenv("MG_EMAIL_TO")
		mg, err := mailgun.NewMailgunFromEnv()
		require.NoError(t, err)

		ctx := t.Context()
		m := mailgun.NewMessage(fromUser, exampleSubject, exampleText+"Tracking!\n", toUser)
		m.SetTracking(false)
		resp, err := mg.Send(ctx, m)
		require.NoError(t, err)
		t.Log("TestSendTracking:MSG(" + resp.Message + "),ID(" + resp.ID + ")")
	})
}

func TestSendMGTrackingClicksHtmlOnly(t *testing.T) {
	if reason := mailgun.SkipNetworkTest(); reason != "" {
		t.Skip(reason)
	}

	spendMoney(t, func() {
		toUser := os.Getenv("MG_EMAIL_TO")
		mg, err := mailgun.NewMailgunFromEnv()
		require.NoError(t, err)

		ctx := t.Context()
		m := mailgun.NewMessage(fromUser, exampleSubject, exampleText, toUser)
		m.SetHTML(exampleHtml)
		options := mailgun.TrackingOptions{
			Tracking:       true,
			TrackingClicks: "htmlonly",
			TrackingOpens:  true,
		}
		m.SetTrackingOptions(&options)
		resp, err := mg.Send(ctx, m)
		require.NoError(t, err)
		t.Log("TestSendHtml:MSG(" + resp.Message + "),ID(" + resp.ID + ")")
	})
}

func TestSendMGTag(t *testing.T) {
	if reason := mailgun.SkipNetworkTest(); reason != "" {
		t.Skip(reason)
	}

	spendMoney(t, func() {
		toUser := os.Getenv("MG_EMAIL_TO")
		mg, err := mailgun.NewMailgunFromEnv()
		require.NoError(t, err)

		ctx := t.Context()
		m := mailgun.NewMessage(fromUser, exampleSubject, exampleText+"Tags Galore!\n", toUser)
		err = m.AddTag("FooTag")
		require.NoError(t, err)
		err = m.AddTag("BarTag")
		require.NoError(t, err)
		err = m.AddTag("BlortTag")
		require.NoError(t, err)
		resp, err := mg.Send(ctx, m)
		require.NoError(t, err)
		t.Log("TestSendTag:MSG(" + resp.Message + "),ID(" + resp.ID + ")")
	})
}

func TestSendMGMIME(t *testing.T) {
	if reason := mailgun.SkipNetworkTest(); reason != "" {
		t.Skip(reason)
	}

	spendMoney(t, func() {
		toUser := os.Getenv("MG_EMAIL_TO")
		mg, err := mailgun.NewMailgunFromEnv()
		require.NoError(t, err)

		ctx := t.Context()
		m := mailgun.NewMIMEMessage(os.Getenv("MG_DOMAIN"), io.NopCloser(strings.NewReader(exampleMime)), toUser)
		resp, err := mg.Send(ctx, m)
		require.NoError(t, err)
		t.Log("TestSendMIME:MSG(" + resp.Message + "),ID(" + resp.ID + ")")
	})
}

func TestSendMGBatchFailRecipients(t *testing.T) {
	if reason := mailgun.SkipNetworkTest(); reason != "" {
		t.Skip(reason)
	}

	spendMoney(t, func() {
		toUser := os.Getenv("MG_EMAIL_TO")

		m := mailgun.NewMessage(os.Getenv("MG_DOMAIN"), fromUser, exampleSubject, exampleText+"Batch\n")
		for i := 0; i < mailgun.MaxNumberOfRecipients; i++ {
			err := m.AddRecipient("") // We expect this to indicate a failure at the API
			require.NoError(t, err)
		}
		err := m.AddRecipientAndVariables(toUser, nil)
		// In case of error the SDK didn't send the message,
		// OR the API didn't check for empty To: headers.
		require.NotNil(t, err)
	})
}

func TestSendMGBatchRecipientVariables(t *testing.T) {
	if reason := mailgun.SkipNetworkTest(); reason != "" {
		t.Skip(reason)
	}

	spendMoney(t, func() {
		toUser := os.Getenv("MG_EMAIL_TO")
		mg, err := mailgun.NewMailgunFromEnv()
		require.NoError(t, err)

		ctx := t.Context()
		m := mailgun.NewMessage(os.Getenv("MG_DOMAIN"), fromUser, exampleSubject, templateText)
		err = m.AddRecipientAndVariables(toUser, map[string]any{
			"name":  "Joe Cool Example",
			"table": 42,
		})
		require.NoError(t, err)
		_, err = mg.Send(ctx, m)
		require.NoError(t, err)
	})
}

func TestSendMGOffline(t *testing.T) {
	const (
		exampleDomain  = "testDomain"
		exampleAPIKey  = "testAPIKey"
		toUser         = "test@test.com"
		exampleMessage = "Queue. Thank you"
		exampleID      = "<20111114174239.25659.5817@samples.mailgun.org>"
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, http.MethodPost, req.Method)
		assert.Equal(t, fmt.Sprintf("/v3/%s/messages", exampleDomain), req.URL.Path)
		assert.Equal(t, fromUser, req.FormValue("from"))
		assert.Equal(t, exampleSubject, req.FormValue("subject"))
		assert.Equal(t, exampleText, req.FormValue("text"))
		assert.Equal(t, toUser, req.FormValue("to"))
		rsp := fmt.Sprintf(`{"message":"%s", "id":"%s"}`, exampleMessage, exampleID)
		_, err := fmt.Fprint(w, rsp)
		require.NoError(t, err)
	}))
	defer srv.Close()

	mg := mailgun.NewMailgun(exampleAPIKey)
	err := mg.SetAPIBase(srv.URL)
	require.NoError(t, err)

	ctx := t.Context()

	m := mailgun.NewMessage(exampleDomain, fromUser, exampleSubject, exampleText, toUser)
	resp, err := mg.Send(ctx, m)
	require.NoError(t, err)
	assert.Equal(t, exampleMessage, resp.Message)
	assert.Equal(t, exampleID, resp.ID)
}

func TestSendMGSeparateDomain(t *testing.T) {
	const (
		exampleDomain = "testDomain"
		signingDomain = "signingDomain"

		exampleAPIKey  = "testAPIKey"
		toUser         = "test@test.com"
		exampleMessage = "Queue. Thank you"
		exampleID      = "<20111114174239.25659.5817@samples.mailgun.org>"
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, http.MethodPost, req.Method)
		assert.Equal(t, fmt.Sprintf("/v3/%s/messages", signingDomain), req.URL.Path)
		assert.Equal(t, fromUser, req.FormValue("from"))
		assert.Equal(t, exampleSubject, req.FormValue("subject"))
		assert.Equal(t, exampleText, req.FormValue("text"))
		assert.Equal(t, toUser, req.FormValue("to"))
		rsp := fmt.Sprintf(`{"message":"%s", "id":"%s"}`, exampleMessage, exampleID)
		fmt.Fprint(w, rsp)
	}))
	defer srv.Close()

	mg := mailgun.NewMailgun(exampleAPIKey)
	err := mg.SetAPIBase(srv.URL)
	require.NoError(t, err)

	ctx := t.Context()
	m := mailgun.NewMessage(exampleDomain, fromUser, exampleSubject, exampleText, toUser)
	m.AddDomain(signingDomain)

	resp, err := mg.Send(ctx, m)
	require.NoError(t, err)
	assert.Equal(t, exampleMessage, resp.Message)
	assert.Equal(t, exampleID, resp.ID)
}

func TestSendMGMessageVariables(t *testing.T) {
	const (
		exampleDomain         = "testDomain"
		exampleAPIKey         = "testAPIKey"
		toUser                = "test@test.com"
		exampleMessage        = "Queue. Thank you"
		exampleID             = "<20111114174239.25659.5820@samples.mailgun.org>"
		exampleStrVarKey      = "test-str-key"
		exampleStrVarVal      = "test-str-val"
		exampleBoolVarKey     = "test-bool-key"
		exampleBoolVarVal     = "false"
		exampleMapVarKey      = "test-map-key"
		exampleMapVarStrVal   = `{"test":"123"}`
		exampleTemplateStrVal = `{"templateVariable":{"key":{"nested":"yes","status":"test"}}}`
	)
	var (
		exampleMapVarVal        = map[string]string{"test": "123"}
		exampleTemplateVariable = map[string]any{
			"key": map[string]string{
				"nested": "yes",
				"status": "test",
			},
		}
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, http.MethodPost, req.Method)
		assert.Equal(t, fmt.Sprintf("/v3/%s/messages", exampleDomain), req.URL.Path)

		assert.Equal(t, fromUser, req.FormValue("from"))
		assert.Equal(t, exampleSubject, req.FormValue("subject"))
		assert.Equal(t, exampleText, req.FormValue("text"))
		assert.Equal(t, toUser, req.FormValue("to"))
		assert.Equal(t, exampleMapVarStrVal, req.FormValue("v:"+exampleMapVarKey))
		assert.Equal(t, exampleBoolVarVal, req.FormValue("v:"+exampleBoolVarKey))
		assert.Equal(t, exampleStrVarVal, req.FormValue("v:"+exampleStrVarKey))
		assert.Equal(t, exampleTemplateStrVal, req.FormValue("h:X-Mailgun-Variables"))
		rsp := fmt.Sprintf(`{"message":"%s", "id":"%s"}`, exampleMessage, exampleID)
		fmt.Fprint(w, rsp)
	}))
	defer srv.Close()

	mg := mailgun.NewMailgun(exampleAPIKey)
	err := mg.SetAPIBase(srv.URL)
	require.NoError(t, err)

	m := mailgun.NewMessage(exampleDomain, fromUser, exampleSubject, exampleText, toUser)
	err = m.AddVariable(exampleStrVarKey, exampleStrVarVal)
	require.NoError(t, err)
	err = m.AddVariable(exampleBoolVarKey, false)
	require.NoError(t, err)
	err = m.AddVariable(exampleMapVarKey, exampleMapVarVal)
	require.NoError(t, err)
	err = m.AddTemplateVariable("templateVariable", exampleTemplateVariable)
	require.NoError(t, err)

	resp, err := mg.Send(t.Context(), m)
	require.NoError(t, err)
	assert.Equal(t, exampleMessage, resp.Message)
	assert.Equal(t, exampleID, resp.ID)
}

func TestSendMGTemplateVariablesMarshalError(t *testing.T) {
	const (
		exampleDomain = "testDomain"
		toUser        = "test@test.com"
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		assert.Fail(t, "request must not be sent")
		fmt.Fprint(w, `{"message":"Queued. Thank you.", "id":"<id@example.com>"}`)
	}))
	defer srv.Close()

	mg := mailgun.NewMailgun(exampleAPIKey)
	err := mg.SetAPIBase(srv.URL)
	require.NoError(t, err)

	m := mailgun.NewMessage(exampleDomain, fromUser, exampleSubject, exampleText, toUser)
	err = m.AddTemplateVariable("link", "https://example.com/reset")
	require.NoError(t, err)
	err = m.AddTemplateVariable("amount", math.NaN())
	require.NoError(t, err)

	_, err = mg.Send(t.Context(), m)
	require.ErrorContains(t, err, "unsupported value")
}

func TestAddRecipientsError(t *testing.T) {
	m := mailgun.NewMessage(domain, fromUser, exampleSubject, exampleText)

	for i := 0; i < 1000; i++ {
		recipient := fmt.Sprintf("recipient_%d@example.com", i)
		require.NoError(t, m.AddRecipient(recipient))
	}

	err := m.AddRecipient("recipient_1001@example.com")
	require.NotNil(t, err)
	require.EqualError(t, err, "recipient limit exceeded (max 1000)")
}

func TestAddRecipientAndVariablesError(t *testing.T) {
	var err error

	m := mailgun.NewMessage(domain, fromUser, exampleSubject, exampleText)

	for i := 0; i < 1000; i++ {
		recipient := fmt.Sprintf("recipient_%d@example.com", i)
		err = m.AddRecipientAndVariables(recipient, map[string]any{"id": i})
		require.NoError(t, err)
	}

	err = m.AddRecipientAndVariables("recipient_1001@example.com", map[string]any{"id": 1001})
	require.EqualError(t, err, "recipient limit exceeded (max 1000)")
}

func TestAddTagLimit(t *testing.T) {
	tags := func(n int) []string {
		s := make([]string, n)
		for i := range s {
			s[i] = fmt.Sprintf("tag-%d", i)
		}
		return s
	}

	tests := map[string]struct {
		existing int
		add      int
		wantErr  bool
		wantLen  int
	}{
		"up to the limit in one call": {existing: 0, add: 10, wantLen: 10},
		"over the limit in one call":  {existing: 0, add: 11, wantErr: true, wantLen: 0},
		"up to the limit in total":    {existing: 7, add: 3, wantLen: 10},
		"over the limit in total":     {existing: 9, add: 2, wantErr: true, wantLen: 9},
		"one more at the limit":       {existing: 10, add: 1, wantErr: true, wantLen: 10},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m := mailgun.NewMessage(domain, fromUser, exampleSubject, exampleText)
			if tc.existing > 0 {
				require.NoError(t, m.AddTag(tags(tc.existing)...))
			}

			err := m.AddTag(tags(tc.add)...)
			if tc.wantErr {
				require.EqualError(t, err, "cannot add any new tags. Message tag limit (10) reached")
			} else {
				require.NoError(t, err)
			}
			assert.Len(t, m.Tags(), tc.wantLen)
		})
	}
}

func TestSendDomainError(t *testing.T) {
	cases := []struct {
		domain  string
		isValid bool
	}{
		{"http://example.com", false},
		{"example.com", true},
		{"mail.example.com", true},
		{"mail.service.example.com", true},
		{"http://example.com?email=yes", false},
		{"https://example.com", false},
		{"smtp://example.com", false},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		rsp := `{
				"message":"Queued. Thank you",
				"id":"<20111114174239.25659.5817@samples.mailgun.org>"
				}`
		fmt.Fprint(w, rsp)
	}))
	defer srv.Close()

	for _, c := range cases {
		ctx := t.Context()
		mg := mailgun.NewMailgun(exampleAPIKey)
		err := mg.SetAPIBase(srv.URL)
		require.NoError(t, err)

		m := mailgun.NewMessage(c.domain, fromUser, exampleSubject, exampleText, "test@test.com")

		_, err = mg.Send(ctx, m)
		if c.isValid {
			require.NoError(t, err)
		} else {
			require.EqualError(t, err, "you called Send() with a domain that contains invalid characters")
		}
	}
}

func TestSendEOFError(t *testing.T) {
	const (
		exampleDomain = "testDomain"
		exampleAPIKey = "testAPIKey"
		toUser        = "test@test.com"
	)

	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		panic("")
	}))
	defer srv.Close()

	mg := mailgun.NewMailgun(exampleAPIKey)
	err := mg.SetAPIBase(srv.URL)
	require.NoError(t, err)

	m := mailgun.NewMessage(exampleDomain, fromUser, exampleSubject, exampleText, toUser)
	_, err = mg.Send(t.Context(), m)
	require.NotNil(t, err)
	// TODO(vtopc): do not compare strings, use errors.Is or errors.As:
	require.Contains(t, err.Error(), "remote server prematurely closed connection: Post ")
	require.ErrorIs(t, err, io.EOF)
}

func TestHasRecipient(t *testing.T) {
	const (
		exampleDomain = "testDomain"
		exampleAPIKey = "testAPIKey"
		recipient     = "test@test.com"
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, http.MethodPost, req.Method)
		assert.Equal(t, fmt.Sprintf("/v3/%s/messages", exampleDomain), req.URL.Path)
		fmt.Fprint(w, `{"message":"Queued, Thank you", "id":"<20111114174239.25659.5820@samples.mailgun.org>"}`)
	}))
	defer srv.Close()

	mg := mailgun.NewMailgun(exampleAPIKey)
	err := mg.SetAPIBase(srv.URL)
	require.NoError(t, err)

	// No recipient
	m := mailgun.NewMessage(exampleDomain, fromUser, exampleSubject, exampleText)
	_, err = mg.Send(t.Context(), m)
	require.EqualError(t, err, "message not valid")

	// Provided Bcc
	m = mailgun.NewMessage(exampleDomain, fromUser, exampleSubject, exampleText)
	m.AddBCC(recipient)
	_, err = mg.Send(t.Context(), m)
	require.NoError(t, err)

	// Provided cc
	m = mailgun.NewMessage(exampleDomain, fromUser, exampleSubject, exampleText)
	m.AddCC(recipient)
	_, err = mg.Send(t.Context(), m)
	require.NoError(t, err)
}

func TestResendStored(t *testing.T) {
	const (
		exampleDomain  = "testDomain"
		exampleAPIKey  = "testAPIKey"
		toUser         = "test@test.com"
		exampleMessage = "Queue. Thank you"
		exampleID      = "<20111114174239.25659.5820@samples.mailgun.org>"
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, http.MethodPost, req.Method)
		assert.Equal(t, "/v3/some-url", req.URL.Path)
		assert.Equal(t, toUser, req.FormValue("to"))

		rsp := fmt.Sprintf(`{"message":"%s", "id":"%s"}`, exampleMessage, exampleID)
		fmt.Fprint(w, rsp)
	}))
	defer srv.Close()

	mg := mailgun.NewMailgun(exampleAPIKey)
	err := mg.SetAPIBase(srv.URL)
	require.NoError(t, err)

	_, err = mg.ReSend(t.Context(), srv.URL+"/v3/some-url")
	require.NotNil(t, err)
	require.EqualError(t, err, "must provide at least one recipient")

	resp, err := mg.ReSend(t.Context(), srv.URL+"/v3/some-url", toUser)
	require.NoError(t, err)
	assert.Equal(t, exampleMessage, resp.Message)
	assert.Equal(t, exampleID, resp.ID)
}

func TestAddOverrideHeader(t *testing.T) {
	const (
		exampleDomain  = "testDomain"
		exampleAPIKey  = "testAPIKey"
		toUser         = "test@test.com"
		exampleMessage = "Queue. Thank you"
		exampleID      = "<20111114174239.25659.5817@samples.mailgun.org>"
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, http.MethodPost, req.Method)
		assert.Equal(t, fmt.Sprintf("/v3/%s/messages", exampleDomain), req.URL.Path)
		assert.Equal(t, "custom-value", req.Header.Get("CustomHeader"))
		assert.Equal(t, "example.com", req.Host)

		rsp := fmt.Sprintf(`{"message":"%s", "id":"%s"}`, exampleMessage, exampleID)
		fmt.Fprint(w, rsp)
	}))
	defer srv.Close()

	mg := mailgun.NewMailgun(exampleAPIKey)
	err := mg.SetAPIBase(srv.URL)
	require.NoError(t, err)
	mg.AddOverrideHeader("Host", "example.com")
	mg.AddOverrideHeader("CustomHeader", "custom-value")
	ctx := t.Context()

	m := mailgun.NewMessage(exampleDomain, fromUser, exampleSubject, exampleText, toUser)
	m.SetRequireTLS(true)
	m.SetSkipVerification(true)

	resp, err := mg.Send(ctx, m)
	require.NoError(t, err)
	assert.Equal(t, exampleMessage, resp.Message)
	assert.Equal(t, exampleID, resp.ID)
}

func TestOnBehalfOfSubaccount(t *testing.T) {
	const (
		exampleDomain  = "testDomain"
		exampleAPIKey  = "testAPIKey"
		toUser         = "test@test.com"
		exampleMessage = "Queue. Thank you"
		exampleID      = "<20111114174239.25659.5817@samples.mailgun.org>"
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, http.MethodPost, req.Method)
		assert.Equal(t, fmt.Sprintf("/v3/%s/messages", exampleDomain), req.URL.Path)
		assert.Equal(t, "custom-value", req.Header.Get("CustomHeader"))
		assert.Equal(t, "example.com", req.Host)
		assert.Equal(t, "mailgun.subaccount", req.Header.Get(mailgun.OnBehalfOfHeader))

		rsp := fmt.Sprintf(`{"message":"%s", "id":"%s"}`, exampleMessage, exampleID)
		fmt.Fprint(w, rsp)
	}))
	defer srv.Close()

	mg := mailgun.NewMailgun(exampleAPIKey)
	err := mg.SetAPIBase(srv.URL)
	require.NoError(t, err)
	mg.AddOverrideHeader("Host", "example.com")
	mg.AddOverrideHeader("CustomHeader", "custom-value")
	mg.SetOnBehalfOfSubaccount("mailgun.subaccount")
	ctx := t.Context()

	m := mailgun.NewMessage(exampleDomain, fromUser, exampleSubject, exampleText, toUser)
	m.SetRequireTLS(true)
	m.SetSkipVerification(true)

	resp, err := mg.Send(ctx, m)
	require.NoError(t, err)
	assert.Equal(t, exampleMessage, resp.Message)
	assert.Equal(t, exampleID, resp.ID)
}

func TestSendTLSOptions(t *testing.T) {
	const (
		exampleDomain  = "testDomain"
		exampleAPIKey  = "testAPIKey"
		toUser         = "test@test.com"
		exampleMessage = "Queue. Thank you"
		exampleID      = "<20111114174239.25659.5817@samples.mailgun.org>"
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, http.MethodPost, req.Method)
		assert.Equal(t, fmt.Sprintf("/v3/%s/messages", exampleDomain), req.URL.Path)
		assert.Equal(t, fromUser, req.FormValue("from"))
		assert.Equal(t, exampleSubject, req.FormValue("subject"))
		assert.Equal(t, exampleText, req.FormValue("text"))
		assert.Equal(t, toUser, req.FormValue("to"))
		assert.Equal(t, "true", req.FormValue("o:require-tls"))
		assert.Equal(t, "true", req.FormValue("o:skip-verification"))
		rsp := fmt.Sprintf(`{"message":"%s", "id":"%s"}`, exampleMessage, exampleID)
		fmt.Fprint(w, rsp)
	}))
	defer srv.Close()

	mg := mailgun.NewMailgun(exampleAPIKey)
	err := mg.SetAPIBase(srv.URL)
	require.NoError(t, err)

	ctx := t.Context()

	m := mailgun.NewMessage(exampleDomain, fromUser, exampleSubject, exampleText, toUser)
	m.SetRequireTLS(true)
	m.SetSkipVerification(true)

	resp, err := mg.Send(ctx, m)
	require.NoError(t, err)
	assert.Equal(t, exampleMessage, resp.Message)
	assert.Equal(t, exampleID, resp.ID)
}

func TestSendTemplate(t *testing.T) {
	const (
		exampleDomain  = "testDomain"
		exampleAPIKey  = "testAPIKey"
		toUser         = "test@test.com"
		exampleMessage = "Queue. Thank you"
		exampleID      = "<20111114174239.25659.5817@samples.mailgun.org>"
		templateName   = "my-template"
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, templateName, req.FormValue("template"))
		rsp := fmt.Sprintf(`{"message":"%s", "id":"%s"}`, exampleMessage, exampleID)
		fmt.Fprint(w, rsp)
	}))
	defer srv.Close()

	mg := mailgun.NewMailgun(exampleAPIKey)
	err := mg.SetAPIBase(srv.URL)
	require.NoError(t, err)

	ctx := t.Context()

	m := mailgun.NewMessage(exampleDomain, fromUser, exampleSubject, "", toUser)
	m.SetTemplate(templateName)

	resp, err := mg.Send(ctx, m)
	require.NoError(t, err)
	assert.Equal(t, exampleMessage, resp.Message)
	assert.Equal(t, exampleID, resp.ID)
}

func TestSendTemplateOptions(t *testing.T) {
	const (
		exampleDomain      = "testDomain"
		exampleAPIKey      = "testAPIKey"
		toUser             = "test@test.com"
		exampleMessage     = "Queue. Thank you"
		exampleID          = "<20111114174239.25659.5817@samples.mailgun.org>"
		templateName       = "my-template"
		templateVersionTag = "initial"
		templateRenderText = "yes"
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, templateName, req.FormValue("template"))
		assert.Equal(t, templateVersionTag, req.FormValue("t:version"))
		assert.Equal(t, templateRenderText, req.FormValue("t:text"))
		rsp := fmt.Sprintf(`{"message":"%s", "id":"%s"}`, exampleMessage, exampleID)
		fmt.Fprint(w, rsp)
	}))
	defer srv.Close()

	mg := mailgun.NewMailgun(exampleAPIKey)
	err := mg.SetAPIBase(srv.URL)
	require.NoError(t, err)

	ctx := t.Context()

	m := mailgun.NewMessage(exampleDomain, fromUser, exampleSubject, "", toUser)
	m.SetTemplate(templateName)
	m.SetTemplateRenderText(true)
	m.SetTemplateVersion(templateVersionTag)

	resp, err := mg.Send(ctx, m)
	require.NoError(t, err)
	assert.Equal(t, exampleMessage, resp.Message)
	assert.Equal(t, exampleID, resp.ID)
}

func TestSendableMessageIface(t *testing.T) {
	m := mailgun.NewMessage(domain, fromUser, exampleSubject, exampleText)

	assert.Implements(t, (*mailgun.Message)(nil), m)
}

func TestMessageOptions(t *testing.T) {
	const (
		exampleDomain = "example.com"
		toUser        = "test@example.com"
		key           = "new-option"
		value         = "option-value"
	)

	m := mailgun.NewMessage(exampleDomain, fromUser, exampleSubject, "", toUser)

	m.AddOption(key, value)
	options := m.Options()

	require.Contains(t, options, key)
	got := options[key]
	assert.Equal(t, got, value)
}
