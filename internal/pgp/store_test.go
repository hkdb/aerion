package pgp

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

// TestIdentityKey: the send path must get the sending identity's own key or a
// clear error — never a silent fallback or an expired key.
func TestIdentityKey(t *testing.T) {
	s := newIdentityTestStore(t)
	save := func(email, fp string, expires *time.Time) {
		k := &Key{
			AccountID: "acct", Email: email, KeyID: fp[:16], Fingerprint: fp,
			UserID: email, Algorithm: "EdDSA", KeySize: 256, ExpiresAtKey: expires,
		}
		if err := s.SaveKey(k, "-----BEGIN PGP PUBLIC KEY BLOCK-----\n-----END PGP PUBLIC KEY BLOCK-----\n"); err != nil {
			t.Fatalf("SaveKey %s: %v", email, err)
		}
	}
	past := time.Now().Add(-time.Hour)
	save("valid@x.test", "1111111111111111111111111111111111111111", nil)
	save("old@x.test", "2222222222222222222222222222222222222222", &past)

	if _, _, err := s.IdentityKey("acct", "nobody@x.test"); err == nil || !strings.Contains(err.Error(), "nobody@x.test") {
		t.Errorf("missing key: err = %v, want error naming the address", err)
	}
	if _, _, err := s.IdentityKey("acct", "old@x.test"); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Errorf("expired key: err = %v, want expiry error", err)
	}
	key, _, err := s.IdentityKey("acct", "VALID@x.test")
	if err != nil {
		t.Fatalf("valid key: %v", err)
	}
	if key.Email != "valid@x.test" {
		t.Errorf("got %q, want the identity's own key", key.Email)
	}
}

// TestSenderKeyAddressVerified (security report item 12): a looked-up key
// that does not carry the address is usable but flagged until the user
// trusts it, and trust is never lost to a later unverified re-cache.
func TestSenderKeyAddressVerified(t *testing.T) {
	s := newIdentityTestStore(t)
	other, err := ArmorPublicKey(generateTestKeyFor(t, "other@x.test"))
	if err != nil {
		t.Fatal(err)
	}

	if err := s.CacheSenderKeyVerified("alice@x.test", other, "hkp", false); err != nil {
		t.Fatalf("CacheSenderKeyVerified: %v", err)
	}

	unverified, err := s.GetUnverifiedSenderKeys([]string{"alice@x.test", "nobody@x.test"})
	if err != nil {
		t.Fatal(err)
	}
	if uid, ok := unverified["alice@x.test"]; !ok || !strings.Contains(uid, "other@x.test") {
		t.Fatalf("unverified = %v, want alice → other's user ID", unverified)
	}
	if _, ok := unverified["nobody@x.test"]; ok {
		t.Fatal("address with no key must not be listed as unverified")
	}

	// Still usable for encryption (accept-with-warning, not reject)
	armoreds, err := s.GetSenderKeyArmoreds([]string{"alice@x.test"})
	if err != nil || armoreds["alice@x.test"] == "" {
		t.Fatalf("unverified key must still be returned for encryption: %v", err)
	}

	keys, err := s.GetSenderKeys("alice@x.test")
	if err != nil || len(keys) != 1 || keys[0].AddressVerified {
		t.Fatalf("GetSenderKeys = %+v, %v; want one unverified key", keys, err)
	}

	// Trust clears the flag
	if err := s.TrustSenderKey("alice@x.test"); err != nil {
		t.Fatal(err)
	}
	unverified, _ = s.GetUnverifiedSenderKeys([]string{"alice@x.test"})
	if len(unverified) != 0 {
		t.Fatalf("after TrustSenderKey still unverified: %v", unverified)
	}

	// A later unverified re-cache of the same fingerprint keeps the trust
	if err := s.CacheSenderKeyVerified("alice@x.test", other, "hkp", false); err != nil {
		t.Fatal(err)
	}
	keys, _ = s.GetSenderKeys("alice@x.test")
	if len(keys) != 1 || !keys[0].AddressVerified {
		t.Fatalf("trust downgraded by re-cache: %+v", keys)
	}

	// Signed-message / manual path stays verified
	if err := s.CacheSenderKey("other@x.test", other, "message"); err != nil {
		t.Fatal(err)
	}
	unverified, _ = s.GetUnverifiedSenderKeys([]string{"other@x.test"})
	if len(unverified) != 0 {
		t.Fatalf("CacheSenderKey must store verified: %v", unverified)
	}
}
