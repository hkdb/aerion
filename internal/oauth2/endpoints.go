package oauth2

import (
	"fmt"
	"net/url"
	"strings"
)

// Endpoint scheme policy (security report item 17). Every URL a ProviderConfig
// carries is used with secrets — the token endpoint sees the code, PKCE
// verifier, client secret and both tokens; userinfo and revocation see a
// token; the authorization endpoint hosts the login page — so each must be
// https, or http only to the local machine (self-hosted IdPs under test).
// Validation runs at the four network chokepoints in this package, which
// covers setup, discovery, re-authorization, the extension broker's refresh
// transport and configurations saved before the check existed.

// isLoopbackHost reports whether host names the local machine.
func isLoopbackHost(host string) bool {
	switch strings.ToLower(host) {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}

// ValidateEndpointURL checks that raw is an absolute https URL, or an http URL
// to a loopback host. field names the endpoint in the error.
func ValidateEndpointURL(raw, field string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return fmt.Errorf("%s is not a valid absolute URL", field)
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		if isLoopbackHost(u.Hostname()) {
			return nil
		}
		return fmt.Errorf("%s must use https (http is allowed only for localhost)", field)
	default:
		return fmt.Errorf("%s must use https, got %q", field, u.Scheme)
	}
}

// ValidateEndpoints checks every endpoint the provider will be contacted on.
// Authorization and token endpoints are required; userinfo and revocation are
// checked when present.
func (p ProviderConfig) ValidateEndpoints() error {
	if err := ValidateEndpointURL(p.AuthURL, "authorization endpoint"); err != nil {
		return err
	}
	if err := ValidateEndpointURL(p.TokenURL, "token endpoint"); err != nil {
		return err
	}
	if p.UserinfoEndpoint != "" {
		if err := ValidateEndpointURL(p.UserinfoEndpoint, "userinfo endpoint"); err != nil {
			return err
		}
	}
	if p.RevocationEndpoint != "" {
		if err := ValidateEndpointURL(p.RevocationEndpoint, "revocation endpoint"); err != nil {
			return err
		}
	}
	return nil
}
