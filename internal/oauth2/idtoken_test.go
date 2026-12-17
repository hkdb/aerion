package oauth2

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// unsignedJWT builds header.payload.signature with the given claims; the
// signature is a placeholder, which is fine because the code flow relies on
// the TLS channel rather than the signature (OIDC Core §3.1.3.7).
func unsignedJWT(t *testing.T, claims map[string]any) string {
	t.Helper()
	hdr := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	body, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	return hdr + "." + base64.RawURLEncoding.EncodeToString(body) + ".sig"
}

var testNow = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

func googleClaims() map[string]any {
	return map[string]any{
		"iss": "https://accounts.google.com", "aud": "client-g", "sub": "10001",
		"exp": testNow.Add(time.Hour).Unix(), "iat": testNow.Unix(), "nonce": "n1",
		"email": "alice@gmail.test", "email_verified": true,
	}
}

func TestValidateIDToken_Google(t *testing.T) {
	p := ProviderConfig{Name: "google", ClientID: "client-g"}
	c, err := ValidateIDToken(unsignedJWT(t, googleClaims()), p, "n1", testNow)
	if err != nil {
		t.Fatalf("valid Google token rejected: %v", err)
	}
	if StableIdentity(c) != "10001" || c.Email != "alice@gmail.test" {
		t.Fatalf("claims = %+v", c)
	}
	id := identityFromClaims(c)
	if id.Email != "alice@gmail.test" || !id.EmailVerified || id.StableID != "10001" {
		t.Fatalf("identity = %+v", id)
	}

	bare := googleClaims()
	bare["iss"] = "accounts.google.com"
	if _, err := ValidateIDToken(unsignedJWT(t, bare), p, "n1", testNow); err != nil {
		t.Fatalf("bare Google issuer form rejected: %v", err)
	}
}

func TestValidateIDToken_Rejections(t *testing.T) {
	p := ProviderConfig{Name: "google", ClientID: "client-g"}
	cases := []struct {
		name   string
		mutate func(m map[string]any)
		nonce  string
		want   string
	}{
		{"wrong audience", func(m map[string]any) { m["aud"] = "someone-else" }, "n1", "audience"},
		{"expired", func(m map[string]any) { m["exp"] = testNow.Add(-2 * time.Minute).Unix() }, "n1", "expired"},
		{"no expiry", func(m map[string]any) { delete(m, "exp") }, "n1", "no expiry"},
		{"issued in future", func(m map[string]any) { m["iat"] = testNow.Add(time.Hour).Unix() }, "n1", "future"},
		{"nonce mismatch", func(m map[string]any) { m["nonce"] = "other" }, "n1", "nonce"},
		{"nonce missing", func(m map[string]any) { delete(m, "nonce") }, "n1", "nonce"},
		{"wrong issuer", func(m map[string]any) { m["iss"] = "https://evil.test" }, "n1", "issuer"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := googleClaims()
			tc.mutate(m)
			_, err := ValidateIDToken(unsignedJWT(t, m), p, tc.nonce, testNow)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want it to mention %q", err, tc.want)
			}
		})
	}

	// Expiry skew: a token that expired 30 s ago is still accepted
	m := googleClaims()
	m["exp"] = testNow.Add(-30 * time.Second).Unix()
	if _, err := ValidateIDToken(unsignedJWT(t, m), p, "n1", testNow); err != nil {
		t.Fatalf("token inside the clock-skew window rejected: %v", err)
	}
}

func TestValidateIDToken_AudienceArrayAndUnverifiedEmail(t *testing.T) {
	p := ProviderConfig{Name: "google", ClientID: "client-g"}
	m := googleClaims()
	m["aud"] = []string{"other", "client-g"}
	m["email_verified"] = "false"
	c, err := ValidateIDToken(unsignedJWT(t, m), p, "n1", testNow)
	if err != nil {
		t.Fatalf("array audience rejected: %v", err)
	}
	id := identityFromClaims(c)
	if id.Email != "" || id.EmailVerified {
		t.Fatalf("unverified email must not be used as identity: %+v", id)
	}
	if id.StableID != "10001" {
		t.Fatalf("stable id = %q", id.StableID)
	}
}

func TestValidateIDToken_Microsoft(t *testing.T) {
	p := ProviderConfig{Name: "microsoft", ClientID: "client-m"}
	m := map[string]any{
		"iss": "https://login.microsoftonline.com/tenant-1/v2.0", "aud": "client-m",
		"sub": "pairwise", "oid": "obj-1", "tid": "tenant-1",
		"exp": testNow.Add(time.Hour).Unix(), "nonce": "n1", "email": "bob@contoso.test",
	}
	c, err := ValidateIDToken(unsignedJWT(t, m), p, "n1", testNow)
	if err != nil {
		t.Fatalf("valid Microsoft token rejected: %v", err)
	}
	if StableIdentity(c) != "tenant-1:obj-1" {
		t.Fatalf("stable id = %q, want tid:oid over sub", StableIdentity(c))
	}

	m["iss"] = "https://login.microsoftonline.com/other-tenant/v2.0"
	if _, err := ValidateIDToken(unsignedJWT(t, m), p, "n1", testNow); err == nil {
		t.Fatal("issuer from another tenant accepted")
	}
	delete(m, "tid")
	if _, err := ValidateIDToken(unsignedJWT(t, m), p, "n1", testNow); err == nil {
		t.Fatal("Microsoft token without tenant accepted")
	}
}

func TestValidateIDToken_Custom(t *testing.T) {
	m := map[string]any{
		"iss": "https://id.example.test/", "aud": "client-c", "sub": "u-7",
		"exp": testNow.Add(time.Hour).Unix(), "nonce": "n1",
	}
	// Issuer known from discovery: must match (trailing slash tolerated)
	p := ProviderConfig{Name: "custom", ClientID: "client-c", Issuer: "https://id.example.test"}
	if _, err := ValidateIDToken(unsignedJWT(t, m), p, "n1", testNow); err != nil {
		t.Fatalf("custom token with matching issuer rejected: %v", err)
	}
	p.Issuer = "https://other.example.test"
	if _, err := ValidateIDToken(unsignedJWT(t, m), p, "n1", testNow); err == nil {
		t.Fatal("custom token with wrong issuer accepted")
	}
	// Issuer unknown (manual endpoints): issuer check skipped, rest enforced
	p.Issuer = ""
	c, err := ValidateIDToken(unsignedJWT(t, m), p, "n1", testNow)
	if err != nil || StableIdentity(c) != "u-7" {
		t.Fatalf("custom token without configured issuer: %v, %+v", err, c)
	}
	// Garbage
	if _, err := ValidateIDToken("not.a.jwt.at.all", p, "n1", testNow); err == nil {
		t.Fatal("malformed token accepted")
	}
}

func TestExtractStableSubjectFromIDToken_Fallbacks(t *testing.T) {
	if got := ExtractStableSubjectFromIDToken(unsignedJWT(t, googleClaims())); got != "10001" {
		t.Fatalf("Google stable id = %q, want sub", got)
	}
	if got := ExtractStableSubjectFromIDToken(""); got != "" {
		t.Fatalf("empty token → %q", got)
	}
}

func TestBuildAuthURL_Nonce(t *testing.T) {
	withOpenID := ProviderConfig{Name: "google", ClientID: "c", AuthURL: "https://a.test/auth", Scopes: []string{"openid", "email"}}
	u := buildAuthURL(withOpenID, "st", "ch", "nonce-1", 1234)
	if !strings.Contains(u, "nonce=nonce-1") {
		t.Fatalf("nonce missing from auth URL: %s", u)
	}
	plain := ProviderConfig{Name: "custom", ClientID: "c", AuthURL: "https://a.test/auth", Scopes: []string{"mail"}}
	if u := buildAuthURL(plain, "st", "ch", "nonce-1", 1234); strings.Contains(u, "nonce=") {
		t.Fatalf("nonce sent without openid scope: %s", u)
	}
}
