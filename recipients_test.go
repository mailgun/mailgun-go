package mailgun_test

import (
	"testing"

	"github.com/mailgun/mailgun-go/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecipientQuotedNameRoundTrip(t *testing.T) {
	tests := map[string]struct {
		r    mailgun.Recipient
		want string
	}{
		"simple": {
			r:    mailgun.Recipient{Name: "Foo", Email: "bar@example.com"},
			want: `"Foo" <bar@example.com>`,
		},
		"specials": {
			r:    mailgun.Recipient{Name: "Doe, John", Email: "john@example.com"},
			want: `"Doe, John" <john@example.com>`,
		},
		"quotes": {
			r:    mailgun.Recipient{Name: `Say "hi"`, Email: "hi@example.com"},
			want: `"Say \"hi\"" <hi@example.com>`,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			text, err := tt.r.MarshalText()
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(text))

			var got mailgun.Recipient
			require.NoError(t, got.UnmarshalText(text))
			assert.Equal(t, tt.r, got)
		})
	}
}
