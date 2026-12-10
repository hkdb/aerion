package certificate

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"errors"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func generateTestCert(t *testing.T) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test.example.com", Organization: []string{"Test Org"}},
		NotBefore:    time.Now().Add(-1 * time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		DNSNames:     []string{"test.example.com"},
	}
	derBytes, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("failed to create certificate: %v", err)
	}
	return derBytes
}

func openTestStore(t *testing.T) *Store {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory DB: %v", err)
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS trusted_certificates (
		id TEXT PRIMARY KEY,
		fingerprint TEXT NOT NULL,
		host TEXT NOT NULL,
		subject TEXT,
		issuer TEXT,
		not_before TEXT,
		not_after TEXT,
		accepted_at DATETIME,
		UNIQUE(host, fingerprint)
	)`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return NewStore(db)
}

func TestFingerprint(t *testing.T) {
	der := generateTestCert(t)
	fp := Fingerprint(der)

	if len(fp) != 64 {
		t.Fatalf("Fingerprint length = %d, want 64", len(fp))
	}

	// Verify it's hex
	for _, c := range fp {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Fatalf("Fingerprint contains non-hex char: %c", c)
		}
	}
}

func TestFormatFingerprint(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"abcd1234", "AB:CD:12:34"},
		{"aa", "AA"},
		{"aabb", "AA:BB"},
		{"a", "A"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := FormatFingerprint(tt.input)
			if got != tt.want {
				t.Fatalf("FormatFingerprint(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestExtractCertInfo(t *testing.T) {
	der := generateTestCert(t)
	info := ExtractCertInfo(der, errors.New("test error"))

	if info.Subject == "" {
		t.Fatal("Subject should not be empty")
	}
	if info.Issuer == "" {
		t.Fatal("Issuer should not be empty")
	}
	if len(info.DNSNames) == 0 {
		t.Fatal("DNSNames should not be empty")
	}
	if info.DNSNames[0] != "test.example.com" {
		t.Fatalf("DNSNames[0] = %q, want %q", info.DNSNames[0], "test.example.com")
	}
	if info.NotBefore == "" {
		t.Fatal("NotBefore should not be empty")
	}
	if info.NotAfter == "" {
		t.Fatal("NotAfter should not be empty")
	}
	if info.Fingerprint == "" {
		t.Fatal("Fingerprint should not be empty")
	}
	if info.IsExpired {
		t.Fatal("IsExpired = true, want false (cert valid for 24h)")
	}
}

func TestFormatDN(t *testing.T) {
	tests := []struct {
		name string
		cn   string
		org  []string
		want string
	}{
		{"cn and org", "example.com", []string{"Org"}, "example.com (Org)"},
		{"cn only", "example.com", nil, "example.com"},
		{"org only", "", []string{"Org"}, "Org"},
		{"neither", "", nil, "(unknown)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatDN(tt.cn, tt.org)
			if got != tt.want {
				t.Fatalf("formatDN(%q, %v) = %q, want %q", tt.cn, tt.org, got, tt.want)
			}
		})
	}
}

func TestClassifyError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"nil error", nil, "unknown error"},
		{"unknown authority", errors.New("x509: certificate signed by unknown authority"), "self-signed or unknown certificate authority"},
		{"expired", errors.New("x509: certificate has expired or is not yet valid"), "certificate has expired"},
		{"random error", errors.New("something went wrong"), "something went wrong"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyError(tt.err)
			if got != tt.want {
				t.Fatalf("classifyError(%v) = %q, want %q", tt.err, got, tt.want)
			}
		})
	}
}

func TestAcceptSession(t *testing.T) {
	store := openTestStore(t)

	fp := "aabbccdd11223344aabbccdd11223344aabbccdd11223344aabbccdd11223344"
	store.AcceptSession("imap.example.com", fp)

	if !store.IsTrusted("imap.example.com", fp) {
		t.Fatal("IsTrusted = false after AcceptSession, want true")
	}
	if store.IsTrusted("smtp.example.com", fp) {
		t.Fatal("session trust leaked to another host")
	}
}

// TestIsTrustedHostBound: an acceptance (session or permanent) is valid for
// the host it was made for and no other; an empty host is never trusted.
func TestIsTrustedHostBound(t *testing.T) {
	store := openTestStore(t)
	fp := "1111111111111111111111111111111111111111111111111111111111111111"
	info := &CertificateInfo{Fingerprint: fp, Subject: "mail", Issuer: "mail"}

	if err := store.AcceptPermanently("imap.a.test", info); err != nil {
		t.Fatalf("AcceptPermanently: %v", err)
	}
	if err := store.AcceptPermanently("smtp.a.test", info); err != nil {
		t.Fatalf("AcceptPermanently second host (same fingerprint): %v", err)
	}
	if !store.IsTrusted("imap.a.test", fp) || !store.IsTrusted("smtp.a.test", fp) {
		t.Fatal("permanent trust missing for an accepted host")
	}
	if store.IsTrusted("imap.b.test", fp) {
		t.Fatal("permanent trust leaked to a host that never presented the cert")
	}
	if store.IsTrusted("", fp) {
		t.Fatal("empty host must never be trusted")
	}

	if err := store.Remove(fp); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if store.IsTrusted("imap.a.test", fp) || store.IsTrusted("smtp.a.test", fp) {
		t.Fatal("Remove left a host row behind")
	}
}

func TestIsTrustedDefault(t *testing.T) {
	store := openTestStore(t)

	fp := "0000000000000000000000000000000000000000000000000000000000000000"
	if store.IsTrusted("imap.example.com", fp) {
		t.Fatal("IsTrusted = true for unknown fingerprint, want false")
	}
}

// tlsTestServer starts a self-signed HTTPS server (cert carries IP SANs for
// 127.0.0.1/::1 and the name example.com, never a system-trusted chain) and
// returns it with its leaf fingerprint.
func tlsTestServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	return srv, Fingerprint(srv.Certificate().Raw)
}

func dialVia(t *testing.T, store *Store, addr string) (net.Conn, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return DialTLSContext(store)(ctx, "tcp", addr)
}

// TestDialTLSContext_IPLiteral (security report item 14): a server reached by
// IP is verified against that IP — not accepted blindly because SNI is
// empty — and can be trusted via the store under that IP.
func TestDialTLSContext_IPLiteral(t *testing.T) {
	store := openTestStore(t)
	srv, fp := tlsTestServer(t)
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	addr := net.JoinHostPort("127.0.0.1", port)

	// Self-signed, nothing trusted → structured *Error
	conn, err := dialVia(t, store, addr)
	if err == nil {
		conn.Close()
		t.Fatal("untrusted self-signed cert on an IP host was accepted")
	}
	var ce *Error
	if !errors.As(err, &ce) {
		t.Fatalf("expected *Error, got %T: %v", err, err)
	}

	// Trust for another host must not satisfy this connection
	store.AcceptSession("other.example.com", fp)
	if conn, err := dialVia(t, store, addr); err == nil {
		conn.Close()
		t.Fatal("trust for a different host satisfied an IP-literal connection")
	}

	// Trust under the dialed IP → handshake completes, ALPN negotiated
	store.AcceptSession("127.0.0.1", fp)
	conn, err = dialVia(t, store, addr)
	if err != nil {
		t.Fatalf("expected store-trusted cert to pass, got %v", err)
	}
	defer conn.Close()
	tlsConn, ok := conn.(*tls.Conn)
	if !ok {
		t.Fatalf("conn is %T, want *tls.Conn", conn)
	}
	if proto := tlsConn.ConnectionState().NegotiatedProtocol; proto != "h2" && proto != "http/1.1" {
		t.Errorf("negotiated protocol = %q, want h2 or http/1.1", proto)
	}
}

// TestDialTLSContext_NameMismatch: the dialed name is what verification and
// trust bind to. "localhost" is not in the test cert's SANs, so it fails
// until trusted under exactly that name.
func TestDialTLSContext_NameMismatch(t *testing.T) {
	store := openTestStore(t)
	srv, fp := tlsTestServer(t)
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	addr := net.JoinHostPort("localhost", port)

	if conn, err := dialVia(t, store, addr); err == nil {
		conn.Close()
		t.Fatal("name mismatch accepted")
	}
	store.AcceptSession("127.0.0.1", fp)
	if conn, err := dialVia(t, store, addr); err == nil {
		conn.Close()
		t.Fatal("trust under the IP must not cover the hostname")
	}
	store.AcceptSession("localhost", fp)
	conn, err := dialVia(t, store, addr)
	if err != nil {
		t.Fatalf("expected trust under the dialed name to pass, got %v", err)
	}
	conn.Close()
}

// TestDialTLSContext_BadAddr: a dial address without a port is rejected
// before any connection is attempted.
func TestDialTLSContext_BadAddr(t *testing.T) {
	if _, err := dialVia(t, openTestStore(t), "no-port"); err == nil {
		t.Fatal("expected error for address without port")
	}
}

func TestErrorInterface(t *testing.T) {
	info := &CertificateInfo{
		Fingerprint: "abcd1234",
	}
	certErr := &Error{
		Info:   info,
		Reason: "test reason",
	}

	// Verify it implements the error interface
	var err error = certErr
	if err.Error() == "" {
		t.Fatal("Error() should return non-empty string")
	}

	expected := "untrusted certificate: test reason (fingerprint: abcd1234)"
	if err.Error() != expected {
		t.Fatalf("Error() = %q, want %q", err.Error(), expected)
	}
}
