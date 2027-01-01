package mailgun

// https://documentation.mailgun.com/docs/inboxready/api-reference/optimize/mailgun/credentials

import (
	"context"
	"errors"
	"strconv"

	"github.com/mailgun/mailgun-go/v5/mtypes"
)

// ErrEmptyParam is returned when a required parameter is missing.
var ErrEmptyParam = errors.New("empty or illegal parameter")

// ListCredentials returns the (possibly zero-length) list of credentials associated with your domain.
func (mg *Client) ListCredentials(domain string, opts *ListOptions) *CredentialsIterator {
	var limit int
	if opts != nil {
		limit = opts.Limit
	}

	if limit == 0 {
		limit = 100
	}
	return &CredentialsIterator{
		mg:                      mg,
		url:                     generateCredentialsUrl(mg, domain, ""),
		CredentialsListResponse: mtypes.CredentialsListResponse{TotalCount: -1},
		limit:                   limit,
	}
}

type CredentialsIterator struct {
	mtypes.CredentialsListResponse

	limit  int
	mg     *Client
	offset int
	url    string
	err    error
}

// If an error occurred during iteration `Err()` will return non nil
func (ri *CredentialsIterator) Err() error {
	return ri.err
}

// Offset returns the current offset of the iterator
func (ri *CredentialsIterator) Offset() int {
	return ri.offset
}

// Next retrieves the next page of items from the api. Returns false when there
// no more pages to retrieve or if there was an error. Use `.Err()` to retrieve
// the error
func (ri *CredentialsIterator) Next(ctx context.Context, items *[]mtypes.Credential) bool {
	if ri.err != nil {
		return false
	}

	ri.err = ri.fetch(ctx, ri.offset, ri.limit)
	if ri.err != nil {
		return false
	}

	cpy := make([]mtypes.Credential, len(ri.Items))
	copy(cpy, ri.Items)
	*items = cpy
	if len(ri.Items) == 0 {
		return false
	}
	ri.offset += len(ri.Items)
	return true
}

// First retrieves the first page of items from the api. Returns false if there
// was an error. It also sets the iterator object to the first page.
// Use `.Err()` to retrieve the error.
func (ri *CredentialsIterator) First(ctx context.Context, items *[]mtypes.Credential) bool {
	if ri.err != nil {
		return false
	}
	ri.err = ri.fetch(ctx, 0, ri.limit)
	if ri.err != nil {
		return false
	}
	cpy := make([]mtypes.Credential, len(ri.Items))
	copy(cpy, ri.Items)
	*items = cpy
	ri.offset = len(ri.Items)
	return true
}

// Last retrieves the last page of items from the api.
// Calling Last() is invalid unless you first call First() or Next()
// Returns false if there was an error. It also sets the iterator object
// to the last page. Use `.Err()` to retrieve the error.
func (ri *CredentialsIterator) Last(ctx context.Context, items *[]mtypes.Credential) bool {
	if ri.err != nil {
		return false
	}

	if ri.TotalCount == -1 {
		return false
	}

	ri.offset = ri.TotalCount - ri.limit
	if ri.offset < 0 {
		ri.offset = 0
	}

	ri.err = ri.fetch(ctx, ri.offset, ri.limit)
	if ri.err != nil {
		return false
	}
	cpy := make([]mtypes.Credential, len(ri.Items))
	copy(cpy, ri.Items)
	*items = cpy
	return true
}

// Previous retrieves the previous page of items from the api. Returns false when there
// no more pages to retrieve or if there was an error. Use `.Err()` to retrieve
// the error if any
func (ri *CredentialsIterator) Previous(ctx context.Context, items *[]mtypes.Credential) bool {
	if ri.err != nil {
		return false
	}

	if ri.TotalCount == -1 {
		return false
	}

	ri.offset -= ri.limit * 2
	if ri.offset < 0 {
		ri.offset = 0
	}

	ri.err = ri.fetch(ctx, ri.offset, ri.limit)
	if ri.err != nil {
		return false
	}
	cpy := make([]mtypes.Credential, len(ri.Items))
	copy(cpy, ri.Items)
	*items = cpy

	return len(ri.Items) != 0
}

func (ri *CredentialsIterator) fetch(ctx context.Context, skip, limit int) error {
	ri.Items = nil
	r := newHTTPRequest(ri.url)

	if skip != 0 {
		r.addParameter("skip", strconv.Itoa(skip))
	}
	if limit != 0 {
		r.addParameter("limit", strconv.Itoa(limit))
	}

	return ri.mg.c.getResponseFromJSON(ctx, r, &ri.CredentialsListResponse)
}

// CreateCredential attempts to create associate a new principle with your domain.
//
// Deprecated: use CreateCredentialWithOptions instead.
func (mg *Client) CreateCredential(ctx context.Context, domain, login, password string) error {
	if login == "" || password == "" {
		return ErrEmptyParam
	}

	_, err := mg.CreateCredentialWithOptions(ctx, domain, mtypes.CreateCredentialOptions{Login: login, Password: &password})
	return err
}

// CreateCredentialWithOptions creates a credential for the domain. Login or Mailbox is required.
// If no password is given, Mailgun generates one and returns it in the Credentials field of the response.
func (mg *Client) CreateCredentialWithOptions(ctx context.Context, domain string, opts mtypes.CreateCredentialOptions,
) (mtypes.CreateCredentialResponse, error) {
	hasMailbox := opts.Mailbox != nil && *opts.Mailbox != ""
	if opts.Login == "" && !hasMailbox {
		return mtypes.CreateCredentialResponse{}, ErrEmptyParam
	}
	r := newHTTPRequest(generateCredentialsUrl(mg, domain, ""))

	// TODO(vtopc): should be "multipart/form-data" (NewFormDataPayload) according to the docs:
	// https://documentation.mailgun.com/docs/inboxready/api-reference/optimize/mailgun/credentials/post-v3-domains--domain-name--credentials
	p := newUrlEncodedPayload()
	if opts.Login != "" {
		p.addValue("login", opts.Login)
	}
	if hasMailbox {
		p.addValue("mailbox", *opts.Mailbox)
	}
	if opts.Password != nil && *opts.Password != "" {
		p.addValue("password", *opts.Password)
	}
	if opts.System != nil {
		p.addValue("system", strconv.FormatBool(*opts.System))
	}

	var resp mtypes.CreateCredentialResponse
	err := mg.c.postResponseFromJSON(ctx, r, p, &resp)
	return resp, err
}

// ChangeCredentialPassword attempts to alter the indicated credential's password.
func (mg *Client) ChangeCredentialPassword(ctx context.Context, domain, login, password string) error {
	if (login == "") || (password == "") {
		return ErrEmptyParam
	}
	r := newHTTPRequest(generateCredentialsUrl(mg, domain, login))

	// TODO(vtopc): should be "multipart/form-data" (NewFormDataPayload) according to the docs:
	// https://documentation.mailgun.com/docs/inboxready/api-reference/optimize/mailgun/credentials/put-v3-domains--domain-name--credentials--spec-
	p := newUrlEncodedPayload()
	p.addValue("password", password)
	_, err := mg.c.makePutRequest(ctx, r, p)
	return err
}

// DeleteCredential attempts to remove the indicated principle from the domain.
func (mg *Client) DeleteCredential(ctx context.Context, domain, login string) error {
	if login == "" {
		return ErrEmptyParam
	}
	r := newHTTPRequest(generateCredentialsUrl(mg, domain, login))
	_, err := mg.c.makeDeleteRequest(ctx, r)
	return err
}
