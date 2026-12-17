package pgp

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
	"github.com/ProtonMail/go-crypto/openpgp/packet"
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

// TestParseKeyAuto_ArmoredErrorNotHidden (security report item 26): armored
// input that fails to parse reports the armored error, not a binary one.
func TestParseKeyAuto_ArmoredErrorNotHidden(t *testing.T) {
	bad := "-----BEGIN PGP PUBLIC KEY BLOCK-----\n\nnot base64 at all!!\n-----END PGP PUBLIC KEY BLOCK-----\n"
	_, err := ParseKeyAuto([]byte(bad))
	if err == nil {
		t.Fatal("garbage armored block parsed")
	}
	if !strings.Contains(err.Error(), "armored") || strings.Contains(err.Error(), "binary") {
		t.Fatalf("error should name the armored parse failure, got: %v", err)
	}
	if _, err := ParseKeyAuto([]byte{0x01, 0x02, 0x03}); err == nil || !strings.Contains(err.Error(), "binary") {
		t.Fatalf("binary garbage should report the binary parser's error, got: %v", err)
	}
}

// pqcRoundTrip exercises the library calls Aerion's verifier, encryptor and
// decryptor make, against a post-quantum entity.
func pqcRoundTrip(t *testing.T, entity *openpgp.Entity, wantPrimary string) {
	t.Helper()
	armored, err := ArmorPublicKey(entity)
	if err != nil {
		t.Fatalf("armor: %v", err)
	}
	parsed, err := ParseKeyAuto([]byte(armored))
	if err != nil {
		t.Fatalf("parse post-quantum public key: %v", err)
	}
	meta := ExtractKeyMetadata(parsed[0])
	if meta.Algorithm != wantPrimary {
		t.Fatalf("primary algorithm = %q, want %q", meta.Algorithm, wantPrimary)
	}
	var encAlgo string
	for _, sk := range parsed[0].Subkeys {
		if sk.Sig != nil && sk.Sig.FlagEncryptCommunications {
			encAlgo = algorithmName(sk.PublicKey.PubKeyAlgo)
		}
	}
	if encAlgo != "ML-KEM-768+X25519" {
		t.Fatalf("encryption subkey algorithm = %q, want ML-KEM-768+X25519", encAlgo)
	}

	// Sign with the private entity, verify with the parsed public one
	// (openpgp.CheckArmoredDetachedSignature is what verifier.go calls)
	msg := []byte("post-quantum signed text")
	var sig bytes.Buffer
	if err := openpgp.DetachSign(&sig, entity, bytes.NewReader(msg), nil); err != nil {
		t.Fatalf("detach sign: %v", err)
	}
	var armoredSig bytes.Buffer
	aw, err := armor.Encode(&armoredSig, "PGP SIGNATURE", nil)
	if err != nil {
		t.Fatalf("armor sig: %v", err)
	}
	if _, err := aw.Write(sig.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := aw.Close(); err != nil {
		t.Fatal(err)
	}
	signer, err := openpgp.CheckArmoredDetachedSignature(parsed, bytes.NewReader(msg), &armoredSig, nil)
	if err != nil {
		t.Fatalf("verify post-quantum signature: %v", err)
	}
	if KeyFingerprint(signer) != KeyFingerprint(entity) {
		t.Fatal("signature attributed to the wrong key")
	}

	// Encrypt to the parsed public key, decrypt with the private entity
	var ct bytes.Buffer
	w, err := openpgp.Encrypt(&ct, parsed, nil, nil, nil)
	if err != nil {
		t.Fatalf("encrypt to post-quantum key: %v", err)
	}
	if _, err := w.Write([]byte("secret")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	md, err := openpgp.ReadMessage(&ct, openpgp.EntityList{entity}, nil, nil)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	plain, err := io.ReadAll(md.UnverifiedBody)
	if err != nil || string(plain) != "secret" {
		t.Fatalf("plaintext = %q, %v", plain, err)
	}
}

// TestPostQuantumKeys (security report item 26): with go-crypto v1.5.2 the
// RFC 9980 hybrids import, are named, verify and encrypt through the same
// calls Aerion uses — both the v6 form Proton issues and the v4 form with an
// ML-KEM encryption subkey that Thunderbird plans.
func TestPostQuantumKeys(t *testing.T) {
	v6, err := openpgp.NewEntity("PQ User", "", "pq@example.com", &packet.Config{
		V6Keys:    true,
		Algorithm: packet.PubKeyAlgoMldsa65Ed25519,
	})
	if err != nil {
		t.Fatalf("generate v6 ML-DSA key: %v", err)
	}
	pqcRoundTrip(t, v6, "ML-DSA-65+Ed25519")

	v4, err := openpgp.NewEntity("PQ User", "", "pq4@example.com", &packet.Config{
		Algorithm: packet.PubKeyAlgoEd25519,
	})
	if err != nil {
		t.Fatalf("generate v4 Ed25519 key: %v", err)
	}
	// Drop the classical X25519 subkey so the ML-KEM one is the encryption key
	v4.Subkeys = nil
	if err := v4.AddEncryptionSubkey(&packet.Config{Algorithm: packet.PubKeyAlgoMlkem768X25519}); err != nil {
		t.Fatalf("add ML-KEM subkey to v4 key: %v", err)
	}
	pqcRoundTrip(t, v4, "Ed25519")
}
