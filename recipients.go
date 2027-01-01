package mailgun

import (
	"fmt"
	"net/mail"
)

// Recipient represents a recipient of an email message.
//
// Deprecated: Use https://pkg.go.dev/net/mail#Address instead.
//
// TODO(v6): Remove and use https://pkg.go.dev/net/mail#Address instead.
type Recipient struct {
	Name  string `json:"-"`
	Email string `json:"-"`
}

func newRecipient(a mail.Address) Recipient {
	return Recipient{
		Name:  a.Name,
		Email: a.Address,
	}
}

func newMailAddress(r Recipient) *mail.Address {
	return &mail.Address{
		Name:    r.Name,
		Address: r.Email,
	}
}

func (r Recipient) String() string {
	return newMailAddress(r).String()
}

// MarshalText satisfies TextMarshaler
func (r Recipient) MarshalText() ([]byte, error) {
	return []byte(r.String()), nil
}

// UnmarshalText satisfies TextUnmarshaler
func (r *Recipient) UnmarshalText(text []byte) error {
	s := string(text)

	address, err := mail.ParseAddress(s)
	if err != nil {
		return fmt.Errorf("parse Recipient: %w", err)
	}

	*r = newRecipient(*address)

	return nil
}
