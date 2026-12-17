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
	for _, q := range []string{
		`INSERT INTO accounts (id, name, email, imap_host, smtp_host, username) VALUES ('acct', 'A', 'a@x.test', 'imap', 'smtp', 'a')`,
		`INSERT INTO accounts (id, name, email, imap_host, smtp_host, username) VALUES ('acct2', 'B', 'b@x.test', 'imap', 'smtp', 'b')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("seed account: %v", err)
		}
	}
	return NewStore(db.DB, zerolog.Nop())
}

const testPubBlock = "-----BEGIN PGP PUBLIC KEY BLOCK-----\n-----END PGP PUBLIC KEY BLOCK-----\n"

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

// TestSaveKeySharedAcrossAccounts (#517): the same key attached to two
// accounts gives two rows; a re-import into one account updates that row and
// returns its existing id instead of moving the key or minting a new id.
func TestSaveKeySharedAcrossAccounts(t *testing.T) {
	s := newIdentityTestStore(t)
	const fp = "3333333333333333333333333333333333333333"
	mk := func(acct, email string, def bool) *Key {
		return &Key{AccountID: acct, Email: email, Emails: []string{"a@x.test", "b@x.test"},
			KeyID: fp[:16], Fingerprint: fp, UserID: "K <" + email + ">", Algorithm: "EdDSA", IsDefault: def}
	}
	k1 := mk("acct", "a@x.test", true)
	if err := s.SaveKey(k1, testPubBlock); err != nil {
		t.Fatalf("SaveKey acct: %v", err)
	}
	k2 := mk("acct2", "b@x.test", false)
	if err := s.SaveKey(k2, testPubBlock); err != nil {
		t.Fatalf("SaveKey acct2: %v", err)
	}
	if k1.ID == k2.ID {
		t.Fatal("two accounts share one row id")
	}
	for _, acct := range []string{"acct", "acct2"} {
		keys, err := s.ListKeys(acct)
		if err != nil || len(keys) != 1 {
			t.Fatalf("ListKeys(%s) = %d keys, %v; want 1", acct, len(keys), err)
		}
		if len(keys[0].Emails) != 2 {
			t.Errorf("ListKeys(%s) emails = %v, want both addresses", acct, keys[0].Emails)
		}
	}

	// Re-import into acct without the default flag: same row, default kept.
	again := mk("acct", "a@x.test", false)
	again.UserID = "Renamed <a@x.test>"
	if err := s.SaveKey(again, testPubBlock); err != nil {
		t.Fatalf("re-import: %v", err)
	}
	if again.ID != k1.ID {
		t.Fatalf("re-import minted id %s, want existing %s", again.ID, k1.ID)
	}
	got, _, err := s.GetKey(k1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.IsDefault || got.UserID != "Renamed <a@x.test>" {
		t.Errorf("re-import: default=%v user=%q; want default kept and user ID refreshed", got.IsDefault, got.UserID)
	}
	keys, _ := s.ListKeys("acct")
	if len(keys) != 1 {
		t.Errorf("re-import created %d rows, want 1", len(keys))
	}
}

// TestGetKeyByEmailMatchesAnyUID (#517): an alias identity covered by a
// multi-UID key resolves to that key; a valid key beats an expired one that
// also carries the address.
func TestGetKeyByEmailMatchesAnyUID(t *testing.T) {
	s := newIdentityTestStore(t)
	past := time.Now().Add(-time.Hour)
	later := time.Now().Add(-time.Minute)
	old := &Key{AccountID: "acct", Email: "a@x.test", Emails: []string{"a@x.test", "alias@x.test"},
		KeyID: "4444444444444444", Fingerprint: "4444444444444444444444444444444444444444",
		UserID: "Old", Algorithm: "EdDSA", ExpiresAtKey: &past, CreatedAtKey: &past, IsDefault: true}
	fresh := &Key{AccountID: "acct", Email: "a@x.test", Emails: []string{"a@x.test", "alias@x.test"},
		KeyID: "5555555555555555", Fingerprint: "5555555555555555555555555555555555555555",
		UserID: "Fresh", Algorithm: "EdDSA", CreatedAtKey: &later}
	for _, k := range []*Key{old, fresh} {
		if err := s.SaveKey(k, testPubBlock); err != nil {
			t.Fatal(err)
		}
	}

	key, _, err := s.GetKeyByEmail("acct", "ALIAS@x.test")
	if err != nil || key == nil {
		t.Fatalf("alias lookup = %v, %v; want the key carrying the alias", key, err)
	}
	if key.UserID != "Fresh" {
		t.Errorf("alias lookup picked %q, want the valid key over the expired default", key.UserID)
	}
	if k, _, _ := s.IdentityKey("acct", "alias@x.test"); k == nil || k.UserID != "Fresh" {
		t.Errorf("IdentityKey(alias) = %v, want Fresh", k)
	}
	if k, _, err := s.GetKeyByEmail("acct", "nobody@x.test"); err != nil || k != nil {
		t.Errorf("unknown address = %v, %v; want nil, nil", k, err)
	}
	if k, _, _ := s.GetKeyByEmail("acct2", "alias@x.test"); k != nil {
		t.Error("another account's key resolved for acct2")
	}
}

// TestHideSubjectSetting (#174): subject hiding on encrypted mail is on by
// default and switchable per account.
func TestHideSubjectSetting(t *testing.T) {
	s := newIdentityTestStore(t)
	hide, err := s.GetHideSubject("acct")
	if err != nil || !hide {
		t.Fatalf("default = %v, %v; want true", hide, err)
	}
	if err := s.SetHideSubject("acct", false); err != nil {
		t.Fatal(err)
	}
	if hide, _ = s.GetHideSubject("acct"); hide {
		t.Fatal("SetHideSubject(false) not persisted")
	}
	if hide, _ = s.GetHideSubject("acct2"); !hide {
		t.Fatal("other account affected")
	}
	if _, err := s.GetHideSubject("missing"); err == nil {
		t.Fatal("unknown account must error")
	}
}

// TestSenderKeyArmoredsOwnKeyFallback: an address covered by one of the
// user's own imported keys counts as a recipient key (Cc/Bcc to yourself),
// cached recipient keys match case-insensitively, and expired keys never
// satisfy a recipient.
func TestSenderKeyArmoredsOwnKeyFallback(t *testing.T) {
	s := newIdentityTestStore(t)
	own := &Key{AccountID: "acct", Email: "a@x.test", Emails: []string{"a@x.test", "alias@x.test"},
		KeyID: "6666666666666666", Fingerprint: "6666666666666666666666666666666666666666",
		UserID: "Me", Algorithm: "EdDSA"}
	if err := s.SaveKey(own, "OWN-PUBLIC"); err != nil {
		t.Fatal(err)
	}
	peer, err := ArmorPublicKey(generateTestKeyFor(t, "peer@y.test"))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CacheSenderKey("Peer@y.test", peer, "manual"); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetSenderKeyArmoreds([]string{"A@x.test", "alias@x.test", "peer@Y.test", "stranger@x.test"})
	if err != nil {
		t.Fatal(err)
	}
	if got["A@x.test"] != "OWN-PUBLIC" || got["alias@x.test"] != "OWN-PUBLIC" {
		t.Errorf("own key not used for own addresses: %v", got)
	}
	if got["peer@Y.test"] != peer {
		t.Errorf("cached recipient key must match case-insensitively: %v", got)
	}
	if _, ok := got["stranger@x.test"]; ok {
		t.Error("unknown address got a key")
	}

	// An expired own key does not satisfy a recipient
	past := time.Now().Add(-time.Hour)
	expired := &Key{AccountID: "acct2", Email: "old@x.test", Emails: []string{"old@x.test"},
		KeyID: "7777777777777777", Fingerprint: "7777777777777777777777777777777777777777",
		UserID: "Old", Algorithm: "EdDSA", ExpiresAtKey: &past}
	if err := s.SaveKey(expired, "OLD-PUBLIC"); err != nil {
		t.Fatal(err)
	}
	got, _ = s.GetSenderKeyArmoreds([]string{"old@x.test"})
	if _, ok := got["old@x.test"]; ok {
		t.Error("expired own key must not be used for encryption")
	}
}
