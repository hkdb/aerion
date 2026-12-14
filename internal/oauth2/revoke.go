package oauth2

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrNoRevocationEndpoint is returned for providers that offer no token
// revocation (Microsoft's v2.0 endpoint has none for this flow; the user
// revokes the app from their account settings).
var ErrNoRevocationEndpoint = errors.New("provider has no token revocation endpoint")

// RevokeToken revokes an OAuth token at the provider (RFC 7009), so removing
// an account or source also ends the grant on the provider side instead of
// leaving it live (security report item 16). Google and OIDC-discovered
// custom providers expose an endpoint; a token the provider no longer knows
// counts as revoked.
func RevokeToken(ctx context.Context, p ProviderConfig, token string) error {
	if p.RevocationEndpoint == "" {
		return ErrNoRevocationEndpoint
	}
	if token == "" {
		return fmt.Errorf("no token to revoke")
	}
	if err := ValidateEndpointURL(p.RevocationEndpoint, "revocation endpoint"); err != nil {
		return err
	}

	form := url.Values{"token": {token}, "token_type_hint": {"refresh_token"}}
	if p.ClientSecret == "" && p.ClientID != "" {
		// Public client: identify itself in the body (RFC 6749 §2.3.1)
		form.Set("client_id", p.ClientID)
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.RevocationEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("build revocation request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if p.ClientSecret != "" {
		req.SetBasicAuth(p.ClientID, p.ClientSecret)
	}

	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return fmt.Errorf("revocation request failed: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))

	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return nil
	case resp.StatusCode == http.StatusBadRequest && strings.Contains(string(body), "invalid_token"):
		// Already revoked or expired at the provider — the goal is met
		return nil
	default:
		return fmt.Errorf("revocation endpoint returned %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
}
