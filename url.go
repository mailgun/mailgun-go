package mailgun

import (
	"net/url"
	"regexp"
)

var invalidURL = regexp.MustCompile(`/v\d+.*`)

// isHttpURL reports whether address is an http or https URL with a host.
func isHttpURL(address string) bool {
	u, err := url.Parse(address)
	if err != nil {
		return false
	}

	return (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
}
