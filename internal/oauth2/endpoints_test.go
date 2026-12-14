package oauth2

import (
	"strings"
	"testing"
)

// TestValidateEndpointURL (security report item 17): https anywhere, http only
// to the local machine, everything else refused with the field named.
func TestValidateEndpointURL(t *testing.T) {
	ok := []string{
		"https://idp.example/token",
		"http://localhost:8080/token",
		"http://127.0.0.1/token",
		"http://[::1]:5556/dex/token",
		"HTTPS://IDP.EXAMPLE/x",
	}
	for _, u := range ok {
		if err := ValidateEndpointURL(u, "token endpoint"); err != nil {
			t.Errorf("%q should be accepted: %v", u, err)
		}
	}
	bad := map[string]string{
		"http://idp.example/token":   "https",
		"ftp://idp.example/token":    "https",
		"idp.example/token":          "absolute",
		"":                           "absolute",
		"/relative/token":            "absolute",
		"http://localhost.evil/x":    "https",
		"http://127.0.0.1.evil.io/x": "https",
	}
	for u, want := range bad {
		err := ValidateEndpointURL(u, "token endpoint")
		if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "token endpoint") {
			t.Errorf("%q: err = %v, want an error naming the field and mentioning %q", u, err, want)
		}
	}
}

// TestValidateEndpoints: required vs optional fields, and shipped providers pass.
func TestValidateEndpoints(t *testing.T) {
	for _, p := range []ProviderConfig{GoogleProvider(), MicrosoftProvider(), GoogleContactsOnlyProvider(), GoogleCalendarProvider(), MicrosoftContactsOnlyProvider(), MicrosoftCalendarProvider()} {
		if err := p.ValidateEndpoints(); err != nil {
			t.Errorf("shipped provider %s rejected: %v", p.Name, err)
		}
	}
	good := CustomProviderConfig("https://a/auth", "https://a/token", "", nil, "c", "", "", "")
	if err := good.ValidateEndpoints(); err != nil {
		t.Fatalf("minimal custom config rejected: %v", err)
	}
	cases := map[string]ProviderConfig{
		"http token":      CustomProviderConfig("https://a/auth", "http://a/token", "", nil, "c", "", "", ""),
		"http auth":       CustomProviderConfig("http://a/auth", "https://a/token", "", nil, "c", "", "", ""),
		"http userinfo":   CustomProviderConfig("https://a/auth", "https://a/token", "http://a/me", nil, "c", "", "", ""),
		"http revocation": CustomProviderConfig("https://a/auth", "https://a/token", "", nil, "c", "", "", "http://a/revoke"),
		"missing token":   CustomProviderConfig("https://a/auth", "", "", nil, "c", "", "", ""),
	}
	for name, p := range cases {
		if err := p.ValidateEndpoints(); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	local := CustomProviderConfig("http://localhost:5556/auth", "http://localhost:5556/token", "http://localhost:5556/userinfo", nil, "c", "", "", "")
	if err := local.ValidateEndpoints(); err != nil {
		t.Fatalf("loopback http config rejected: %v", err)
	}
}

// TestRefreshTokenWithProvider_RefusesPlainHTTP: the refresh path fails closed
// before any request leaves for a plaintext token endpoint.
func TestRefreshTokenWithProvider_RefusesPlainHTTP(t *testing.T) {
	m := NewManager()
	p := CustomProviderConfig("https://a/auth", "http://idp.example/token", "", nil, "c", "", "", "")
	if _, err := m.RefreshTokenWithProvider(p, "rt"); err == nil || !strings.Contains(err.Error(), "token endpoint") {
		t.Fatalf("refresh against http token endpoint: err = %v", err)
	}
}
