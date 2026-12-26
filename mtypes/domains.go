package mtypes

type SpamAction string

// Use these to specify a spam action when creating a new domain.
const (
	// SpamActionTag tags the received message with headers providing a measure of its spamness.
	SpamActionTag = SpamAction("tag")
	// SpamActionDisabled prevents Mailgun from taking any action on what it perceives to be spam.
	SpamActionDisabled = SpamAction("disabled")
	// SpamActionBlock instructs Mailgun not to deliver inbound spam messages.
	SpamActionBlock = SpamAction("block")
	// SpamActionDelete is not a value documented in the API reference. To block spam, use SpamActionBlock.
	//
	// TODO(v6): remove
	SpamActionDelete = SpamAction("delete")
)

type DomainState string

const (
	DomainStateActive     = DomainState("active")
	DomainStateUnverified = DomainState("unverified")
	// DomainStateDisabled is the documented state filter value for disabled domains.
	DomainStateDisabled = DomainState("disabled")
	DomainStateInactive = DomainState("inactive")
)

type ListDomainsResponse struct {
	TotalCount int      `json:"total_count"`
	Items      []Domain `json:"items"`
}

// DomainDisabled holds details about a disabled domain.
type DomainDisabled struct {
	Code        string       `json:"code"`
	Note        string       `json:"note"`
	Permanently bool         `json:"permanently"`
	Reason      string       `json:"reason"`
	Until       *RFC2822Time `json:"until,omitempty"`
}

// A Domain structure holds information about a domain used when sending mail.
type Domain struct {
	ArchiveTo                  string          `json:"archive_to"`
	CreatedAt                  RFC2822Time     `json:"created_at"`
	Disabled                   *DomainDisabled `json:"disabled,omitempty"`
	DKIMHost                   string          `json:"dkim_host"`
	EncryptIncomingMessage     bool            `json:"encrypt_incoming_message"`
	ID                         string          `json:"id"`
	IsDisabled                 bool            `json:"is_disabled"`
	MailFromHost               string          `json:"mailfrom_host"`
	MessageTTL                 int             `json:"message_ttl"`
	Name                       string          `json:"name"`
	RequireTLS                 bool            `json:"require_tls"`
	SkipVerification           bool            `json:"skip_verification"`
	SMTPLogin                  string          `json:"smtp_login"`
	SMTPPassword               string          `json:"smtp_password,omitempty"`
	SpamAction                 SpamAction      `json:"spam_action"`
	State                      string          `json:"state"`
	SubaccountID               string          `json:"subaccount_id"`
	Type                       string          `json:"type"`
	TrackingHost               string          `json:"tracking_host"`
	UseAutomaticSenderSecurity bool            `json:"use_automatic_sender_security"`
	WebPrefix                  string          `json:"web_prefix"`
	WebScheme                  string          `json:"web_scheme"`
	WebhooksRedactPII          bool            `json:"webhooks_redact_pii"`
	Wildcard                   bool            `json:"wildcard"`
}

// DNSRecord structures describe intended records to properly configure your domain for use with Mailgun.
// Note that Mailgun does not host DNS records.
type DNSRecord struct {
	Active     bool     `json:"is_active"`
	Cached     []string `json:"cached"`
	Name       string   `json:"name,omitempty"`
	Priority   string   `json:"priority,omitempty"`
	RecordType string   `json:"record_type"`
	Valid      string   `json:"valid"`
	Value      string   `json:"value"`
}

type GetDomainResponse struct {
	Domain              Domain      `json:"domain"`
	ReceivingDNSRecords []DNSRecord `json:"receiving_dns_records"`
	SendingDNSRecords   []DNSRecord `json:"sending_dns_records"`
	// Deprecated: use Domain.UseAutomaticSenderSecurity instead.
	//
	// TODO(v6): remove this field in a future release.
	UseAutomaticSenderSecurity bool `json:"use_automatic_sender_security"`
}

// Backfill temporarily backfills the deprecated UseAutomaticSenderSecurity field.
// TODO(v6): remove this in a future release.
func (d *GetDomainResponse) Backfill() {
	d.UseAutomaticSenderSecurity = d.Domain.UseAutomaticSenderSecurity
}
