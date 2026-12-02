package mtypes

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnmarshalRFC2822Time(t *testing.T) {
	type Req struct {
		CreatedAt RFC2822Time `json:"created_at"`
	}

	tests := []struct {
		name    string
		s       string
		want    Req
		wantErr bool
	}{
		{
			name:    "RFC1123",
			s:       `{"created_at":"Thu, 13 Oct 2011 18:02:00 GMT"}`,
			wantErr: false,
			want:    Req{CreatedAt: RFC2822Time(time.Date(2011, 10, 13, 18, 2, 0, 0, time.UTC))},
		},
		{
			name:    "RFC1123Z",
			s:       `{"created_at":"Thu, 13 Oct 2011 18:02:00 +0000"}`,
			wantErr: false,
			want:    Req{CreatedAt: RFC2822Time(time.Date(2011, 10, 13, 18, 2, 0, 0, time.UTC))},
		},
		{
			name:    "RFC3339",
			s:       `{"created_at":"2011-10-13T18:02:00.123Z"}`,
			wantErr: false,
			want:    Req{CreatedAt: RFC2822Time(time.Date(2011, 10, 13, 18, 2, 0, 123000000, time.UTC))},
		},
		{
			name:    "error",
			s:       `{"created_at":"foobar"}`,
			wantErr: true,
		},
		{
			name:    "null",
			s:       `{"created_at":null}`,
			wantErr: false,
			want:    Req{CreatedAt: RFC2822Time{}},
		},
		{
			name:    "empty",
			s:       `{"created_at":""}`,
			wantErr: false,
			want:    Req{CreatedAt: RFC2822Time{}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req Req
			err := json.Unmarshal([]byte(tt.s), &req)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.True(t,
					time.Time(tt.want.CreatedAt).Equal(time.Time(req.CreatedAt)),
					fmt.Sprintf("want: %v; got: %v", tt.want.CreatedAt, req.CreatedAt),
				)
			}
		})
	}
}
