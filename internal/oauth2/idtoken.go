package oauth2

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ID-token validation (security report item 16).
//
// The ID token arrives straight from the provider's token endpoint over TLS
// in the authorization-code flow, so OIDC Core §3.1.3.7 allows skipping the
// signature check; the remaining claims are still required to be checked:
// issuer, audience, expiry and the nonce bound to this flow. Before this,
// Aerion decoded the payload and used whatever it said.

// Identity is what a validated ID token tells us about the signed-in account.
type Identity struct {
	// Email is the token's email claim, or "" when absent or explicitly
	// marked unverified.
	Email string
	// EmailVerified is false only when the provider explicitly said so.
	EmailVerified bool
	// StableID is an immutable account identity: Microsoft "<tid>:<oid>",
	// otherwise the OIDC subject. "" when the token carries neither.
	StableID string
}

// IDTokenClaims is the subset of ID-token claims Aerion looks at.
type IDTokenClaims struct {
	Issuer        string        `json:"iss"`
	Subject       string        `json:"sub"`
	Audience      audienceClaim `json:"aud"`
	Exp           int64         `json:"exp"`
	Iat           int64         `json:"iat"`
	Nonce         string        `json:"nonce"`
	Email         string        `json:"email"`
	EmailVerified *flexBool     `json:"email_verified,omitempty"`
	OID           string        `json:"oid"`
	TID           string        `json:"tid"`
}

// audienceClaim accepts the RFC 7519 "aud" claim as a string or an array.
type audienceClaim []string

func (a *audienceClaim) UnmarshalJSON(b []byte) error {
	var one string
	if err := json.Unmarshal(b, &one); err == nil {
		*a = audienceClaim{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(b, &many); err != nil {
		return fmt.Errorf("aud must be a string or array of strings")
	}
	*a = audienceClaim(many)
	return nil
}

func (a audienceClaim) contains(want string) bool {
	for _, v := range a {
		if v == want {
			return true
		}
	}
	return false
}

// flexBool accepts true/false and the string forms some providers emit.
type flexBool bool

func (f *flexBool) UnmarshalJSON(b []byte) error {
	var v bool
	if err := json.Unmarshal(b, &v); err == nil {
		*f = flexBool(v)
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("email_verified must be a boolean")
	}
	*f = flexBool(strings.EqualFold(s, "true"))
	return nil
}

const (
	googleIssuer         = "https://accounts.google.com"
	googleIssuerBare     = "accounts.google.com"
	microsoftIssuerShape = "https://login.microsoftonline.com/%s/v2.0"
	expSkew              = 60 * time.Second
	iatSkew              = 5 * time.Minute
)

// ValidateIDToken decodes raw and checks aud, exp, iat, nonce and iss for the
// provider. expectedNonce is the nonce sent in the authorization request;
// pass "" when none was sent. Returns the claims on success.
func ValidateIDToken(raw string, p ProviderConfig, expectedNonce string, now time.Time) (*IDTokenClaims, error) {
	var c IDTokenClaims
	if err := decodeIDTokenClaims(raw, &c); err != nil {
		return nil, err
	}

	if !c.Audience.contains(p.ClientID) {
		return nil, fmt.Errorf("ID token audience %v does not include this client", []string(c.Audience))
	}
	if c.Exp == 0 {
		return nil, fmt.Errorf("ID token has no expiry")
	}
	if time.Unix(c.Exp, 0).Before(now.Add(-expSkew)) {
		return nil, fmt.Errorf("ID token expired at %s", time.Unix(c.Exp, 0).UTC().Format(time.RFC3339))
	}
	if c.Iat != 0 && time.Unix(c.Iat, 0).After(now.Add(iatSkew)) {
		return nil, fmt.Errorf("ID token issued in the future")
	}
	if expectedNonce != "" && c.Nonce != expectedNonce {
		return nil, fmt.Errorf("ID token nonce does not match this sign-in")
	}
	if err := checkIssuer(&c, p); err != nil {
		return nil, err
	}
	return &c, nil
}

// checkIssuer enforces the issuer per provider family. Custom providers are
// checked only when discovery told us their issuer.
func checkIssuer(c *IDTokenClaims, p ProviderConfig) error {
	switch {
	case strings.HasPrefix(p.Name, "google"):
		if c.Issuer != googleIssuer && c.Issuer != googleIssuerBare {
			return fmt.Errorf("ID token issuer %q is not Google", c.Issuer)
		}
	case strings.HasPrefix(p.Name, "microsoft"):
		if c.TID == "" {
			return fmt.Errorf("Microsoft ID token has no tenant")
		}
		if c.Issuer != fmt.Sprintf(microsoftIssuerShape, c.TID) {
			return fmt.Errorf("ID token issuer %q does not match tenant %s", c.Issuer, c.TID)
		}
	default:
		if p.Issuer != "" && strings.TrimRight(c.Issuer, "/") != strings.TrimRight(p.Issuer, "/") {
			return fmt.Errorf("ID token issuer %q does not match the configured provider %q", c.Issuer, p.Issuer)
		}
	}
	return nil
}

// StableIdentity returns the immutable identity carried by the claims:
// Microsoft "<tid>:<oid>" when both are present, otherwise the subject.
func StableIdentity(c *IDTokenClaims) string {
	if c == nil {
		return ""
	}
	if c.OID != "" && c.TID != "" {
		return c.TID + ":" + c.OID
	}
	return c.Subject
}

// identityFromClaims maps validated claims to the Identity the app stores.
func identityFromClaims(c *IDTokenClaims) *Identity {
	id := &Identity{StableID: StableIdentity(c), EmailVerified: true}
	if c.EmailVerified != nil && !bool(*c.EmailVerified) {
		id.EmailVerified = false
		return id
	}
	id.Email = c.Email
	return id
}
