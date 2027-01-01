package mailgun

import (
	"fmt"
	"strconv"
	"strings"
)

type Recipient struct {
	Name  string `json:"-"`
	Email string `json:"-"`
}

func (r Recipient) String() string {
	if r.Name != "" {
		name := r.Name
		// Display names containing specials (e.g. a comma) must be quoted:
		// unquoted, Doe, John <john@example.com> parses as two recipients,
		// while "Doe, John" <john@example.com> is one.
		if strings.ContainsAny(name, `()<>[]:;@\",.`) {
			name = strconv.Quote(name)
		}
		return fmt.Sprintf("%s <%s>", name, r.Email)
	}
	return r.Email
}

// MarshalText satisfies TextMarshaler
func (r Recipient) MarshalText() ([]byte, error) {
	return []byte(r.String()), nil
}

// UnmarshalText satisfies TextUnmarshaler
func (r *Recipient) UnmarshalText(text []byte) error {
	s := string(text)
	if !strings.HasSuffix(s, ">") {
		*r = Recipient{Email: s}
		return nil
	}

	i := strings.LastIndex(s, "<")
	// at least 1 char followed by a space
	if i < 2 {
		return fmt.Errorf("malformed recipient string '%s'", s)
	}
	name := strings.TrimSpace(s[:i])
	if unquoted, err := strconv.Unquote(name); err == nil {
		name = unquoted
	}
	*r = Recipient{
		Name:  name,
		Email: s[i+1 : len(s)-1],
	}

	return nil
}
