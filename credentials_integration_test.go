//go:build integration

package mailgun_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mailgun/mailgun-go/v5"
	"github.com/mailgun/mailgun-go/v5/mtypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegrationCredentialsCRUD(t *testing.T) {
	mg, err := mailgun.NewMailgunFromEnv()
	require.NoError(t, err)

	domain := os.Getenv("MG_DOMAIN")
	require.NotEmpty(t, domain)

	listLogins := func(t *testing.T) []string {
		t.Helper()

		var page []mtypes.Credential
		var logins []string
		it := mg.ListCredentials(domain, nil)
		for it.Next(t.Context(), &page) {
			for _, credential := range page {
				logins = append(logins, credential.Login)
			}
		}
		require.NoError(t, it.Err())

		return logins
	}

	for name, suffix := range map[string]string{
		"plus":  "+tag",
		"slash": "/tag",
	} {
		t.Run(name, func(t *testing.T) {
			// Arrange

			ctx := t.Context()
			login := strings.ToLower(randomString(8, "it")) + suffix + "@" + domain

			err := mg.CreateCredential(ctx, domain, login, randomString(16, "pw"))
			require.NoError(t, err)

			deleted := false
			defer func() {
				// Cleanup
				if !deleted {
					err := mg.DeleteCredential(ctx, domain, login)
					assert.NoErrorf(t, err, "cleanup failed, delete credential %q manually", login)
				}
			}()
			time.Sleep(3 * time.Second)
			require.Contains(t, listLogins(t), login)

			// Act

			err = mg.ChangeCredentialPassword(ctx, domain, login, randomString(16, "pw"))
			require.NoError(t, err)

			err = mg.DeleteCredential(ctx, domain, login)
			require.NoError(t, err)
			deleted = true
			time.Sleep(3 * time.Second)

			// Assert

			assert.NotContains(t, listLogins(t), login)
		})
	}
}
