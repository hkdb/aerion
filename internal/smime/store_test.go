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

// TestSenderCertPEMsOwnCertFallback: an address covered by one of the user's
// own certificates counts as a recipient certificate (Cc/Bcc to yourself),
// cached recipient certificates match case-insensitively, and expired
// certificates never satisfy a recipient.
func TestSenderCertPEMsOwnCertFallback(t *testing.T) {
	s := newIdentityTestStore(t)
	save := func(email, fp string, notAfter time.Time, pem string) {
		c := &Certificate{
			AccountID: "acct", Email: email, Subject: "CN=" + email, Issuer: "CN=" + email,
			SerialNumber: fp, Fingerprint: fp,
			NotBefore: time.Now().Add(-48 * time.Hour), NotAfter: notAfter,
		}
		if err := s.SaveCertificate(c, pem); err != nil {
			t.Fatalf("SaveCertificate %s: %v", email, err)
		}
	}
	save("a@x.test", "fp-own", time.Now().Add(24*time.Hour), "OWN-CHAIN")
	save("old@x.test", "fp-old", time.Now().Add(-time.Hour), "OLD-CHAIN")

	// Cached recipient certificate with a future expiry needs a parseable
	// certificate for CacheSenderCert; use the store directly instead.
	if _, err := s.db.Exec(`INSERT INTO smime_sender_certs (id, email, subject, issuer, serial_number, fingerprint, not_before, not_after, cert_pem, collected_at, last_seen_at)
		VALUES ('sc1', 'Peer@y.test', 'CN=peer', 'CN=ca', '1', 'fp-peer', ?, ?, 'PEER-PEM', ?, ?)`,
		time.Now().Add(-time.Hour), time.Now().Add(time.Hour), time.Now(), time.Now()); err != nil {
		t.Fatalf("seed sender cert: %v", err)
	}

	got, err := s.GetSenderCertPEMs([]string{"A@x.test", "peer@Y.test", "old@x.test", "stranger@x.test"})
	if err != nil {
		t.Fatal(err)
	}
	if got["A@x.test"] != "OWN-CHAIN" {
		t.Errorf("own certificate not used for own address: %v", got)
	}
	if got["peer@Y.test"] != "PEER-PEM" {
		t.Errorf("cached recipient certificate must match case-insensitively: %v", got)
	}
	if _, ok := got["old@x.test"]; ok {
		t.Error("expired own certificate must not be used for encryption")
	}
	if _, ok := got["stranger@x.test"]; ok {
		t.Error("unknown address got a certificate")
	}
}
