package mailgun

import (
	"context"

	"github.com/mailgun/mailgun-go/v5/mtypes"
)

// GetDomainTracking returns tracking settings for a domain
func (mg *Client) GetDomainTracking(ctx context.Context, domain string) (mtypes.DomainTracking, error) {
	r := newHTTPRequest(generateApiUrl(mg, 3, domainsEndpoint) + "/" + domain + "/tracking")
	var resp mtypes.DomainTrackingResponse
	err := mg.c.getResponseFromJSON(ctx, r, &resp)
	return resp.Tracking, err
}

func (mg *Client) UpdateClickTracking(ctx context.Context, domain, active string) error {
	r := newHTTPRequest(generateApiUrl(mg, 3, domainsEndpoint) + "/" + domain + "/tracking/click")

	// TODO(vtopc): should be "multipart/form-data" (NewFormDataPayload) according to the docs:
	// https://documentation.mailgun.com/docs/inboxready/api-reference/optimize/mailgun/domain-tracking/put-v3-domains--name--tracking-click
	payload := newUrlEncodedPayload()
	payload.addValue("active", active)
	_, err := mg.c.makePutRequest(ctx, r, payload)
	return err
}

func (mg *Client) UpdateUnsubscribeTracking(ctx context.Context, domain, active, htmlFooter, textFooter string) error {
	r := newHTTPRequest(generateApiUrl(mg, 3, domainsEndpoint) + "/" + domain + "/tracking/unsubscribe")

	// TODO(vtopc): should be "multipart/form-data" (NewFormDataPayload) according to the docs:
	// https://documentation.mailgun.com/docs/inboxready/api-reference/optimize/mailgun/domain-tracking/put-v3-domains--name--tracking-unsubscribe
	payload := newUrlEncodedPayload()
	payload.addValue("active", active)
	payload.addValue("html_footer", htmlFooter)
	payload.addValue("text_footer", textFooter)
	_, err := mg.c.makePutRequest(ctx, r, payload)
	return err
}

func (mg *Client) UpdateOpenTracking(ctx context.Context, domain, active string) error {
	r := newHTTPRequest(generateApiUrl(mg, 3, domainsEndpoint) + "/" + domain + "/tracking/open")

	// TODO(vtopc): should be "multipart/form-data" (NewFormDataPayload) according to the docs:
	// https://documentation.mailgun.com/docs/inboxready/api-reference/optimize/mailgun/domain-tracking/put-v3-domains--name--tracking-open
	payload := newUrlEncodedPayload()
	payload.addValue("active", active)
	_, err := mg.c.makePutRequest(ctx, r, payload)
	return err
}
