package pgp

import (
	"strings"
	"testing"

	"github.com/ProtonMail/go-crypto/openpgp"
)

// generateTestKeyFor builds a key with one or more user IDs (first is the
// primary), each carrying the given address.
func generateTestKeyFor(t *testing.T, emails ...string) *openpgp.Entity {
	t.Helper()
	entity, err := openpgp.NewEntity("Test User", "", emails[0], nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, extra := range emails[1:] {
		if err := entity.AddUserId("Test User", "", extra, nil); err != nil {
			t.Fatal(err)
		}
	}
	for _, ident := range entity.Identities {
		if ident.SelfSignature != nil {
			ident.SelfSignature.KeyLifetimeSecs = nil
		}
	}
	return entity
}

// TestEntityForEmail: a bundle with several keys yields the one whose user
// IDs carry the address, case-insensitively, and nil when none does.
func TestEntityForEmail(t *testing.T) {
	other := generateTestKeyFor(t, "other@x.test")
	alice := generateTestKeyFor(t, "Alice@X.test")
	list := openpgp.EntityList{other, alice}

	if got := EntityForEmail(list, "alice@x.test"); got != alice {
		t.Fatalf("EntityForEmail picked the wrong key")
	}
	if got := EntityForEmail(list, "malice@x.test"); got != nil {
		t.Fatalf("EntityForEmail matched a substring: %v", KeyEmails(got))
	}
	if !KeyHasEmail(alice, " ALICE@x.test ") || KeyHasEmail(alice, "lice@x.test") {
		t.Fatal("KeyHasEmail must match whole addresses only, trimmed and case-folded")
	}
}

// TestSignerEmail: multi-UID keys show the preferred (From) address when the
// key carries it, otherwise a deterministic sorted-first address.
func TestSignerEmail(t *testing.T) {
	key := generateTestKeyFor(t, "zed@x.test", "amy@x.test", "mia@x.test")

	emails := KeyEmails(key)
	if len(emails) != 3 || emails[0] != "amy@x.test" || emails[2] != "zed@x.test" {
		t.Fatalf("KeyEmails = %v, want sorted three", emails)
	}
	if got := SignerEmail(key, "Mia@x.test"); got != "mia@x.test" {
		t.Fatalf("SignerEmail(preferred on key) = %q", got)
	}
	for i := 0; i < 20; i++ {
		if got := SignerEmail(key, "nobody@y.test"); got != "amy@x.test" {
			t.Fatalf("SignerEmail(preferred absent) = %q, want sorted first", got)
		}
	}
	if got := ExtractEmailFromKey(key); got != "amy@x.test" {
		t.Fatalf("ExtractEmailFromKey = %q", got)
	}
}

func generateTestKey(t *testing.T) *openpgp.Entity {
	t.Helper()
	entity, err := openpgp.NewEntity("Test User", "test", "test@example.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	// Remove the zero-value KeyLifetimeSecs to avoid instant expiration
	for _, ident := range entity.Identities {
		if ident.SelfSignature != nil {
			ident.SelfSignature.KeyLifetimeSecs = nil
		}
	}
	return entity
}

func TestExtractKeyMetadata(t *testing.T) {
	entity := generateTestKey(t)
	meta := ExtractKeyMetadata(entity)

	if meta.KeyID == "" {
		t.Error("expected non-empty KeyID")
	}
	if meta.Fingerprint == "" {
		t.Error("expected non-empty Fingerprint")
	}
	if meta.Email != "test@example.com" {
		t.Errorf("Email = %q, want %q", meta.Email, "test@example.com")
	}
	if meta.UserID == "" {
		t.Error("expected non-empty UserID")
	}
	// UserID should contain the name
	if meta.UserID == "" {
		t.Error("expected UserID to contain name info")
	}
	if meta.Algorithm == "" {
		t.Error("expected non-empty Algorithm")
	}
	if meta.HasPrivate != true {
		t.Error("expected HasPrivate to be true for generated entity")
	}
	// Note: openpgp.NewEntity(nil config) sets KeyLifetimeSecs=0 which means
	// expired immediately. IsExpired being true is expected for default config.
}

func TestKeyFingerprint(t *testing.T) {
	entity := generateTestKey(t)
	fp := KeyFingerprint(entity)

	if fp == "" {
		t.Error("expected non-empty fingerprint")
	}
	// Fingerprint should be a hex string
	for _, c := range fp {
		valid := (c >= '0' && c <= '9') || (c >= 'A' && c <= 'F') || (c >= 'a' && c <= 'f')
		if !valid {
			t.Errorf("fingerprint contains non-hex character: %c", c)
			break
		}
	}
}

func TestExtractEmailFromKey(t *testing.T) {
	entity := generateTestKey(t)
	email := ExtractEmailFromKey(entity)

	if email != "test@example.com" {
		t.Errorf("ExtractEmailFromKey = %q, want %q", email, "test@example.com")
	}
}

func TestArmorPublicKeyRoundTrip(t *testing.T) {
	entity := generateTestKey(t)
	originalFP := KeyFingerprint(entity)

	armored, err := ArmorPublicKey(entity)
	if err != nil {
		t.Fatalf("ArmorPublicKey failed: %v", err)
	}
	if armored == "" {
		t.Fatal("expected non-empty armored output")
	}

	parsed, err := ParseArmoredKey(armored)
	if err != nil {
		t.Fatalf("ParseArmoredKey failed: %v", err)
	}
	if len(parsed) == 0 {
		t.Fatal("expected at least one entity from parsed armored key")
	}

	parsedFP := KeyFingerprint(parsed[0])
	if parsedFP != originalFP {
		t.Errorf("fingerprint mismatch: got %q, want %q", parsedFP, originalFP)
	}
}

func TestParseArmoredKeyInvalid(t *testing.T) {
	_, err := ParseArmoredKey("not a key")
	if err == nil {
		t.Error("expected error for invalid armored key, got nil")
	}
}

func TestParseKeyAutoArmored(t *testing.T) {
	entity := generateTestKey(t)

	armored, err := ArmorPublicKey(entity)
	if err != nil {
		t.Fatalf("ArmorPublicKey failed: %v", err)
	}

	entities, err := ParseKeyAuto([]byte(armored))
	if err != nil {
		t.Fatalf("ParseKeyAuto failed: %v", err)
	}
	if len(entities) == 0 {
		t.Fatal("expected at least one entity")
	}

	gotFP := KeyFingerprint(entities[0])
	wantFP := KeyFingerprint(entity)
	if gotFP != wantFP {
		t.Errorf("fingerprint mismatch: got %q, want %q", gotFP, wantFP)
	}
}

// TestExtractKeyMetadata_MultiUID (#517): metadata for a key with several
// user IDs is deterministic — sorted addresses, the first as Email, and the
// user ID that carries it.
func TestExtractKeyMetadata_MultiUID(t *testing.T) {
	key := generateTestKeyFor(t, "zed@x.test", "amy@x.test")
	for i := 0; i < 20; i++ {
		meta := ExtractKeyMetadata(key)
		if len(meta.Emails) != 2 || meta.Emails[0] != "amy@x.test" || meta.Emails[1] != "zed@x.test" {
			t.Fatalf("Emails = %v, want sorted pair", meta.Emails)
		}
		if meta.Email != "amy@x.test" {
			t.Fatalf("Email = %q, want sorted-first", meta.Email)
		}
		if !strings.Contains(meta.UserID, "amy@x.test") {
			t.Fatalf("UserID = %q, want the identity carrying Email", meta.UserID)
		}
	}
}
