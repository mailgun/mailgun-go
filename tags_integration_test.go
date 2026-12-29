//go:build integration

package mailgun_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mailgun/mailgun-go/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegrationTagsSpecialCharacters(t *testing.T) {
	// Arrange

	mg, err := mailgun.NewMailgunFromEnv()
	require.NoError(t, err)

	domain := os.Getenv("MG_DOMAIN")
	require.NotEmpty(t, domain)

	ctx := t.Context()
	suffix := strings.ToLower(randomString(8, ""))
	names := []string{"weekly+digest-" + suffix, "weekly digest-" + suffix}

	msg := mailgun.NewMessage(domain, "test@"+domain, exampleSubject, exampleText, "test@"+domain)
	msg.EnableTestMode()
	require.NoError(t, msg.AddTag(names...))

	_, err = mg.Send(ctx, msg)
	require.NoError(t, err)

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			deleted := false
			defer func() {
				// Cleanup
				if !deleted {
					_ = mg.DeleteTag(ctx, domain, name)
				}
			}()

			require.NoError(t, waitForDomainTag(ctx, mg, domain, name))

			// Act & Assert

			tag, err := mg.GetTag(ctx, domain, name)
			require.NoError(t, err)
			assert.Equal(t, name, tag.Value)

			err = mg.DeleteTag(ctx, domain, name)
			require.NoError(t, err)
			deleted = true

			require.Eventually(t, func() bool {
				_, getErr := mg.GetTag(ctx, domain, name)
				return getErr != nil && mailgun.GetStatusFromErr(getErr) == http.StatusNotFound
			}, 10*time.Second, time.Second)
		})
	}
}

func waitForDomainTag(ctx context.Context, mg mailgun.Mailgun, domain, tag string) error {
	for range 6 {
		_, err := mg.GetTag(ctx, domain, tag)
		if err == nil {
			return nil
		}
		if mailgun.GetStatusFromErr(err) != http.StatusNotFound {
			return err
		}
		time.Sleep(2 * time.Second)
	}

	return fmt.Errorf("waited too long for tag %q to show up", tag)
}
