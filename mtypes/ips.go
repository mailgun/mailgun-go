package mtypes

import "time"

type IPAddressListResponse struct {
	TotalCount        int                           `json:"total_count"`
	Items             []string                      `json:"items"`
	Details           []IPAddressListResponseDetail `json:"details"`
	AssignableToPools []string                      `json:"assignable_to_pools,omitempty"`
}

type IPAddressListResponseDetail struct {
	IP         string `json:"ip"`
	Dedicated  bool   `json:"dedicated"`
	Enabled    bool   `json:"enabled"`
	IsOnWarmup bool   `json:"is_on_warmup,omitempty"`
}

// IPAddress - is a response for both GetIP and ListIPs.
// TODO(v6): split into two separate types for GetIP and ListIPs.
type IPAddress struct {
	IP                string `json:"ip"`                            // Always present
	RDNS              string `json:"rdns,omitempty"`                // Filled by GetIP
	Dedicated         bool   `json:"dedicated,omitempty"`           // Filled by both GetIP and ListIPs
	Enabled           *bool  `json:"enabled,omitempty"`             // Filled by ListIPs, nil if unknown
	AssignableToPools bool   `json:"assignable_to_pools,omitempty"` // Filled by ListIPs
	IsOnWarmup        bool   `json:"is_on_warmup,omitempty"`        // Filled by ListIPs
}

type ListIPDomainsResponse struct {
	// is -1 if Next() or First() have not been called
	TotalCount int         `json:"total_count"`
	Items      []DomainIPs `json:"items"`
}

type DomainIPs struct {
	Domain string   `json:"domain"`
	IPs    []string `json:"ips"`
	// LinkedAt is when the IP was linked to the domain, nil if the API did not return it.
	LinkedAt *time.Time `json:"linked_at,omitempty"`
}
