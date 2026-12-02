package smime

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hkdb/aerion/internal/database"
	"github.com/rs/zerolog"
)

func newIdentityTestStore(t *testing.T) *Store {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("database.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO accounts (id, name, email, imap_host, smtp_host, username) VALUES ('acct', 'A', 'a@x.test', 'imap', 'smtp', 'a')`,
	); err != nil {
		t.Fatalf("seed account: %v", err)
	}
	return NewStore(db.DB, zerolog.Nop())
}

// TestIdentityCertificate: the send path must get the sending identity's own
// certificate or a clear error — never a silent fallback or an expired cert.
func TestIdentityCertificate(t *testing.T) {
	s := newIdentityTestStore(t)
	save := func(email, fp string, notAfter time.Time) {
		c := &Certificate{
			AccountID: "acct", Email: email, Subject: "CN=" + email, Issuer: "CN=CA",
			SerialNumber: fp, Fingerprint: fp,
			NotBefore: time.Now().Add(-48 * time.Hour), NotAfter: notAfter,
		}
		if err := s.SaveCertificate(c, "-----BEGIN CERTIFICATE-----\n-----END CERTIFICATE-----\n"); err != nil {
			t.Fatalf("SaveCertificate %s: %v", email, err)
		}
	}
	save("valid@x.test", "fp-valid", time.Now().Add(24*time.Hour))
	save("old@x.test", "fp-old", time.Now().Add(-time.Hour))

	if _, _, err := s.IdentityCertificate("acct", "nobody@x.test"); err == nil || !strings.Contains(err.Error(), "nobody@x.test") {
		t.Errorf("missing cert: err = %v, want error naming the address", err)
	}
	if _, _, err := s.IdentityCertificate("acct", "old@x.test"); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Errorf("expired cert: err = %v, want expiry error", err)
	}
	cert, _, err := s.IdentityCertificate("acct", "VALID@x.test")
	if err != nil {
		t.Fatalf("valid cert: %v", err)
	}
	if cert.Email != "valid@x.test" {
		t.Errorf("got %q, want the identity's own certificate", cert.Email)
	}
}
