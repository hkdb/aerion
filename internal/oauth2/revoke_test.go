package oauth2

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestRevokeToken: the refresh token is posted to the provider's revocation
// endpoint with the right client authentication; providers without an
// endpoint report that clearly; an already-revoked token counts as success.
func TestRevokeToken(t *testing.T) {
	var gotForm map[string][]string
	var gotUser, gotPass string
	var gotBasic bool
	status := http.StatusOK
	body := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		gotForm = r.PostForm
		gotUser, gotPass, gotBasic = r.BasicAuth()
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	// Confidential client (Google-shaped): Basic auth, token in the body
	conf := ProviderConfig{Name: "google", ClientID: "cid", ClientSecret: "sec", RevocationEndpoint: srv.URL}
	if err := RevokeToken(context.Background(), conf, "rt-1"); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if gotForm["token"][0] != "rt-1" || gotForm["token_type_hint"][0] != "refresh_token" {
		t.Fatalf("form = %v", gotForm)
	}
	if !gotBasic || gotUser != "cid" || gotPass != "sec" {
		t.Fatalf("expected Basic client auth, got basic=%v user=%q", gotBasic, gotUser)
	}

	// Public client (custom OIDC without secret): client_id in the body
	pub := ProviderConfig{Name: "custom", ClientID: "pub", RevocationEndpoint: srv.URL}
	if err := RevokeToken(context.Background(), pub, "rt-2"); err != nil {
		t.Fatalf("revoke public: %v", err)
	}
	if gotBasic || gotForm["client_id"][0] != "pub" {
		t.Fatalf("public client must send client_id in body: basic=%v form=%v", gotBasic, gotForm)
	}

	// Already revoked at the provider
	status, body = http.StatusBadRequest, `{"error":"invalid_token"}`
	if err := RevokeToken(context.Background(), conf, "rt-old"); err != nil {
		t.Fatalf("invalid_token must count as revoked: %v", err)
	}
	// Real failure
	status, body = http.StatusInternalServerError, "boom"
	if err := RevokeToken(context.Background(), conf, "rt-3"); err == nil {
		t.Fatal("server error must be reported")
	}

	// No endpoint (Microsoft)
	if err := RevokeToken(context.Background(), MicrosoftProvider(), "rt"); !errors.Is(err, ErrNoRevocationEndpoint) {
		t.Fatalf("Microsoft: err = %v, want ErrNoRevocationEndpoint", err)
	}
	if GoogleProvider().RevocationEndpoint == "" || GoogleContactsOnlyProvider().RevocationEndpoint == "" || GoogleCalendarProvider().RevocationEndpoint == "" {
		t.Fatal("Google provider configs must carry the revocation endpoint")
	}
}

// TestDiscoveryParsesIssuerAndRevocation: the two new metadata fields are read.
func TestDiscoveryParsesIssuerAndRevocation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/.well-known/openid-configuration" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"issuer":"https://id.test","authorization_endpoint":"https://id.test/auth","token_endpoint":"https://id.test/token","revocation_endpoint":"https://id.test/revoke"}`))
	}))
	defer srv.Close()
	doc, err := fetchDiscovery(context.Background(), srv.Client(), srv.URL+"/.well-known/openid-configuration")
	if err != nil {
		t.Fatal(err)
	}
	if doc.Issuer != "https://id.test" || doc.RevocationEndpoint != "https://id.test/revoke" {
		t.Fatalf("doc = %+v", doc)
	}
}
