package mailgun_test

import (
	"encoding/json"
	"testing"

	"github.com/mailgun/mailgun-go/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecipientJSON(t *testing.T) {
	tests := map[string]struct {
		recipient mailgun.Recipient
		want      string
	}{
		"empty":          {recipient: mailgun.Recipient{}, want: `""`},
		"email":          {recipient: mailgun.Recipient{Email: "bob@example.com"}, want: `"bob@example.com"`},
		"name_and_email": {recipient: mailgun.Recipient{Name: "Bob", Email: "bob@example.com"}, want: `"Bob \u003cbob@example.com\u003e"`},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			b, err := json.Marshal(tt.recipient)
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(b))

			var got mailgun.Recipient
			require.NoError(t, json.Unmarshal(b, &got))
			assert.Equal(t, tt.recipient, got)
		})
	}
}

func TestRecipientUnmarshalTextMalformed(t *testing.T) {
	for _, text := range []string{">", "bob@example.com>", "<bob@example.com>"} {
		var got mailgun.Recipient
		require.Error(t, got.UnmarshalText([]byte(text)), text)
	}
}
