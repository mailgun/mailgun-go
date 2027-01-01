package mtypes

// A Credential structure describes a principle allowed to send or receive mail at the domain.
type Credential struct {
	CreatedAt      RFC2822Time `json:"created_at"`
	Login          string      `json:"login"`
	Password       string      `json:"password"`
	Mailbox        string      `json:"mailbox"`
	SizeBytes      *string     `json:"size_bytes"`
	IsDisabled     bool        `json:"is_disabled"`
	DisabledReason string      `json:"disabled_reason,omitempty"`
}

type CreateCredentialResponse struct {
	Message string `json:"message"`
	// Note is set when Mailgun generated the password.
	Note string `json:"note,omitempty"`
	// Credentials maps the login to the password. It is set when Mailgun generated the password.
	Credentials map[string]string `json:"credentials,omitempty"`
}

type CredentialsListResponse struct {
	// is -1 if Next() or First() have not been called
	TotalCount int          `json:"total_count"`
	Items      []Credential `json:"items"`
}
