package mailgun_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/mailgun/mailgun-go/v5"
	"github.com/mailgun/mailgun-go/v5/mtypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListDomains(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	it := mg.ListDomains(nil)
	var page []mtypes.Domain
	for it.Next(ctx, &page) {
		for _, d := range page {
			t.Logf("TestListDomains: %#v\n", d)
		}
	}
	t.Logf("TestListDomains: %d domains retrieved\n", it.TotalCount)
	require.NoError(t, it.Err())
	assert.True(t, it.TotalCount != 0)
}

func TestListDomainsStateFilter(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	var page []mtypes.Domain
	it := mg.ListDomains(&mailgun.ListDomainsOptions{State: new(mtypes.DomainStateActive)})
	require.True(t, it.Next(ctx, &page))
	assert.NotEmpty(t, page)
	for _, d := range page {
		assert.Equal(t, string(mtypes.DomainStateActive), d.State)
	}

	it = mg.ListDomains(&mailgun.ListDomainsOptions{State: new(mtypes.DomainStateDisabled)})
	require.True(t, it.Next(ctx, &page))
	require.Len(t, page, 1)
	assert.Equal(t, "disabled.mailgun.test", page[0].Name)
	require.NotNil(t, page[0].Disabled)
	assert.Equal(t, "blacklisted", page[0].Disabled.Code)
	assert.True(t, page[0].WebhooksRedactPII)
}

func TestGetSingleDomain(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	var page []mtypes.Domain
	for p, err := range mg.ListDomainsIter(ctx, nil) {
		require.NoError(t, err)
		page = p
		break
	}
	require.NotEmpty(t, page)

	got, err := mg.GetDomain(ctx, page[0].Name, nil)
	require.NoError(t, err)
	require.True(t, len(got.ReceivingDNSRecords) != 0)
	require.True(t, len(got.SendingDNSRecords) != 0)

	t.Logf("TestGetSingleDomain: %#v\n", got)
	for _, rxd := range got.ReceivingDNSRecords {
		t.Logf("TestGetSingleDomains:   %#v\n", rxd)
	}
	for _, txd := range got.SendingDNSRecords {
		t.Logf("TestGetSingleDomains:   %#v\n", txd)
	}
	assert.True(t, got.Domain.UseAutomaticSenderSecurity)
	//nolint:staticcheck // SA1019: deprecated for users, not for tests
	assert.True(t, got.UseAutomaticSenderSecurity) // TODO(v6): remove this in v6
}

func TestGetSingleDomainNotExist(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()
	_, err = mg.GetDomain(ctx, "unknown.domain", nil)
	if err == nil {
		t.Fatal("Did not expect a domain to exist")
	}
	var ure *mailgun.UnexpectedResponseError
	require.ErrorAs(t, err, &ure)
	require.Equal(t, http.StatusNotFound, ure.Actual)
}

func TestAddUpdateDeleteDomain(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	// First, we need to add the domain.
	_, err = mg.CreateDomain(ctx, "mx.mailgun.test",
		&mailgun.CreateDomainOptions{SpamAction: mtypes.SpamActionTag, Password: "supersecret", WebScheme: "http"})
	require.NoError(t, err)

	// Then, we update it.
	err = mg.UpdateDomain(ctx, "mx.mailgun.test",
		&mailgun.UpdateDomainOptions{WebScheme: "https"})
	require.NoError(t, err)

	// Next, we delete it.
	require.NoError(t, mg.DeleteDomain(ctx, "mx.mailgun.test"))
}

func TestCreateDomainSpamActionBlock(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	_, err = mg.CreateDomain(ctx, "block.mailgun.test",
		&mailgun.CreateDomainOptions{SpamAction: mtypes.SpamActionBlock, Password: "supersecret"})
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, mg.DeleteDomain(context.Background(), "block.mailgun.test"))
	})

	got, err := mg.GetDomain(ctx, "block.mailgun.test", nil)
	require.NoError(t, err)
	assert.Equal(t, mtypes.SpamActionBlock, got.Domain.SpamAction)
}

func TestDomainVerify(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	got, err := mg.VerifyDomain(ctx, testDomain)
	require.NoError(t, err)
	assert.True(t, got.Domain.UseAutomaticSenderSecurity)
	//nolint:staticcheck // SA1019: deprecated for users, not for tests
	assert.True(t, got.UseAutomaticSenderSecurity) // TODO(v6): remove this in v6
}

func TestCreateDomainWithExtendedOptions(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	// Test creating domain with all extended options
	messageTTL := 86400
	_, err = mg.CreateDomain(ctx, "extended.mailgun.test",
		&mailgun.CreateDomainOptions{
			SpamAction:             mtypes.SpamActionTag,
			Password:               "supersecret",
			WebScheme:              "https",
			Wildcard:               true,
			ForceDKIMAuthority:     true,
			DKIMKeySize:            2048,
			ArchiveTo:              "https://archive.example.com/messages",
			DKIMHostName:           "dkim.extended.mailgun.test",
			DKIMSelector:           "mailgun",
			ForceRootDKIMHost:      false,
			EncryptIncomingMessage: true,
			PoolID:                 "pool123",
			RequireTLS:             true,
			SkipVerification:       false,
			WebPrefix:              "tracking",
			MessageTTL:             messageTTL,
			WebhooksRedactPII:      true,
		})
	require.NoError(t, err)

	// Verify the domain was created correctly in the mock by checking the stored values
	domains := server.DomainList()
	var found bool
	for _, dc := range domains {
		if dc.Domain.Name != "extended.mailgun.test" {
			continue
		}
		found = true
		assert.Equal(t, mtypes.SpamActionTag, dc.Domain.SpamAction)
		assert.Equal(t, "https", dc.Domain.WebScheme)
		assert.Equal(t, true, dc.Domain.Wildcard)
		assert.Equal(t, "https://archive.example.com/messages", dc.Domain.ArchiveTo)
		assert.Equal(t, "dkim.extended.mailgun.test", dc.Domain.DKIMHost)
		assert.Equal(t, true, dc.Domain.EncryptIncomingMessage)
		assert.Equal(t, true, dc.Domain.RequireTLS)
		assert.Equal(t, false, dc.Domain.SkipVerification)
		assert.Equal(t, "tracking", dc.Domain.WebPrefix)
		assert.Equal(t, 86400, dc.Domain.MessageTTL)
		assert.Equal(t, true, dc.Domain.WebhooksRedactPII)
		break
	}
	assert.True(t, found, "Domain should exist in mock server")

	// Clean up
	require.NoError(t, mg.DeleteDomain(ctx, "extended.mailgun.test"))
}

func TestUpdateDomainWithExtendedOptions(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	// First create a domain
	_, err = mg.CreateDomain(ctx, "update-extended.mailgun.test",
		&mailgun.CreateDomainOptions{SpamAction: mtypes.SpamActionTag, Password: "supersecret"})
	require.NoError(t, err)

	// Update with extended options
	requireTLS := true
	skipVerification := false
	useAutoSecurity := true
	messageTTL := 172800
	webhooksRedactPII := true

	err = mg.UpdateDomain(ctx, "update-extended.mailgun.test",
		&mailgun.UpdateDomainOptions{
			WebScheme:                  "https",
			WebPrefix:                  "email",
			RequireTLS:                 &requireTLS,
			SkipVerification:           &skipVerification,
			UseAutomaticSenderSecurity: &useAutoSecurity,
			ArchiveTo:                  "https://archive.example.com/messages",
			MailFromHost:               "mail.update-extended.mailgun.test",
			MessageTTL:                 &messageTTL,
			WebhooksRedactPII:          &webhooksRedactPII,
		})
	require.NoError(t, err)

	// Verify the domain was updated correctly in the mock by checking the stored values
	domains := server.DomainList()
	var found bool
	for _, dc := range domains {
		if dc.Domain.Name != "update-extended.mailgun.test" {
			continue
		}
		found = true
		assert.Equal(t, "https", dc.Domain.WebScheme)
		assert.Equal(t, "email", dc.Domain.WebPrefix)
		assert.Equal(t, true, dc.Domain.RequireTLS)
		assert.Equal(t, false, dc.Domain.SkipVerification)
		assert.Equal(t, true, dc.Domain.UseAutomaticSenderSecurity)
		assert.Equal(t, "https://archive.example.com/messages", dc.Domain.ArchiveTo)
		assert.Equal(t, "mail.update-extended.mailgun.test", dc.Domain.MailFromHost)
		assert.Equal(t, 172800, dc.Domain.MessageTTL)
		assert.Equal(t, true, dc.Domain.WebhooksRedactPII)
		break
	}
	assert.True(t, found, "Domain should exist in mock server")

	// Clean up
	require.NoError(t, mg.DeleteDomain(ctx, "update-extended.mailgun.test"))
}

func TestGetDomainDisabled(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	got, err := mg.GetDomain(ctx, "disabled.mailgun.test", nil)
	require.NoError(t, err)
	assert.True(t, got.Domain.IsDisabled)
	assert.True(t, got.Domain.WebhooksRedactPII)
	require.NotNil(t, got.Domain.Disabled)
	assert.Equal(t, "blacklisted", got.Domain.Disabled.Code)
	assert.Equal(t, "Disabled by support", got.Domain.Disabled.Note)
	assert.False(t, got.Domain.Disabled.Permanently)
	assert.Equal(t, "Too many complaints", got.Domain.Disabled.Reason)
	require.NotNil(t, got.Domain.Disabled.Until)
	assert.Equal(t, time.Date(2030, time.January, 2, 3, 4, 5, 0, time.UTC).Unix(), got.Domain.Disabled.Until.Unix())

	got, err = mg.GetDomain(ctx, testDomain, nil)
	require.NoError(t, err)
	assert.False(t, got.Domain.IsDisabled)
	assert.Nil(t, got.Domain.Disabled)
}

func TestUpdateDomainWebhooksRedactPII(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	const domain = "redact-pii.mailgun.test"
	_, err = mg.CreateDomain(ctx, domain, &mailgun.CreateDomainOptions{WebhooksRedactPII: true})
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, mg.DeleteDomain(context.Background(), domain))
	})

	got, err := mg.GetDomain(ctx, domain, nil)
	require.NoError(t, err)
	assert.True(t, got.Domain.WebhooksRedactPII)

	// The value must not change when the option is not set.
	err = mg.UpdateDomain(ctx, domain, &mailgun.UpdateDomainOptions{WebScheme: "https"})
	require.NoError(t, err)
	got, err = mg.GetDomain(ctx, domain, nil)
	require.NoError(t, err)
	assert.True(t, got.Domain.WebhooksRedactPII)

	err = mg.UpdateDomain(ctx, domain, &mailgun.UpdateDomainOptions{WebhooksRedactPII: new(false)})
	require.NoError(t, err)
	got, err = mg.GetDomain(ctx, domain, nil)
	require.NoError(t, err)
	assert.False(t, got.Domain.WebhooksRedactPII)
}
