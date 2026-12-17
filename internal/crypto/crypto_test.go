package crypto

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func mustLoad(t *testing.T, dir string, portal PortalSecretFunc) *Loaded {
	t.Helper()
	l, err := Load(dir, portal)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return l
}

func TestLoadCreatesRandomKeyFile(t *testing.T) {
	dir := t.TempDir()
	l := mustLoad(t, dir, nil)
	if l.Mode != ModeRandomKey || l.Legacy != nil {
		t.Fatalf("mode %q legacy %v, want random-key mode with no legacy", l.Mode, l.Legacy != nil)
	}
	data, err := os.ReadFile(filepath.Join(dir, keyFileName))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != keyFileSize || !bytes.HasPrefix(data, []byte(magicRandomKey)) {
		t.Fatalf("key file = %d bytes, prefix %q", len(data), data[:4])
	}
	if info, _ := os.Stat(filepath.Join(dir, keyFileName)); info.Mode().Perm() != 0600 {
		t.Fatalf("key file mode %v, want 0600", info.Mode().Perm())
	}

	// Reloading yields the same key.
	ct, err := l.Enc.Encrypt("secret", "t:c:1")
	if err != nil {
		t.Fatal(err)
	}
	again := mustLoad(t, dir, nil)
	pt, err := again.Enc.Decrypt(ct, "t:c:1")
	if err != nil || pt != "secret" {
		t.Fatalf("reload decrypt = %q, %v", pt, err)
	}
}

func TestRoundTripAndAAD(t *testing.T) {
	enc := mustLoad(t, t.TempDir(), nil).Enc

	ct, err := enc.Encrypt("hello world", "accounts:encrypted_password:a1")
	if err != nil {
		t.Fatal(err)
	}
	if ct == "" || ct == "hello world" {
		t.Fatal("ciphertext missing or equal to plaintext")
	}
	pt, err := enc.Decrypt(ct, "accounts:encrypted_password:a1")
	if err != nil || pt != "hello world" {
		t.Fatalf("decrypt = %q, %v", pt, err)
	}
	// Same ciphertext under another row's identity must fail.
	if _, err := enc.Decrypt(ct, "accounts:encrypted_password:a2"); err == nil {
		t.Fatal("ciphertext accepted under a different row identity")
	}
	if _, err := enc.Decrypt(ct, ""); err == nil {
		t.Fatal("ciphertext accepted with no associated data")
	}

	// Empty plaintext/ciphertext pass through.
	if ct, _ := enc.Encrypt("", "x"); ct != "" {
		t.Fatal("empty plaintext should encrypt to empty")
	}
	if pt, _ := enc.Decrypt("", "x"); pt != "" {
		t.Fatal("empty ciphertext should decrypt to empty")
	}

	// Tampering is detected.
	raw, _ := base64.StdEncoding.DecodeString(ct)
	raw[len(raw)-1] ^= 0xFF
	if _, err := enc.Decrypt(base64.StdEncoding.EncodeToString(raw), "accounts:encrypted_password:a1"); err == nil {
		t.Fatal("tampered ciphertext accepted")
	}
	if _, err := enc.Decrypt("not-base64!!!", "x"); err == nil {
		t.Fatal("invalid base64 accepted")
	}

	// Random nonces.
	a, _ := enc.Encrypt("same", "x")
	b, _ := enc.Encrypt("same", "x")
	if a == b {
		t.Fatal("identical ciphertexts for the same input")
	}
}

func TestLegacyFileLoadsAndMigrates(t *testing.T) {
	dir := t.TempDir()
	legacyFile := make([]byte, legacyFileSize)
	if _, err := rand.Read(legacyFile); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, keyFileName), legacyFile, 0600); err != nil {
		t.Fatal(err)
	}
	// Something encrypted the old way: legacy key, no AAD.
	legacyEnc := &Encryptor{key: deriveLegacyKey(legacyFile[:saltSize]), legacy: true}
	oldCT, err := legacyEnc.Encrypt("old secret", "ignored-when-legacy")
	if err != nil {
		t.Fatal(err)
	}

	l := mustLoad(t, dir, nil)
	if l.Legacy == nil || !l.Legacy.IsLegacy() {
		t.Fatal("legacy encryptor not returned for a 64-byte key file")
	}
	if pt, err := l.Legacy.Decrypt(oldCT, "anything"); err != nil || pt != "old secret" {
		t.Fatalf("legacy decrypt = %q, %v", pt, err)
	}
	// Nothing written yet: the file is still the legacy one.
	if data, _ := os.ReadFile(filepath.Join(dir, keyFileName)); !bytes.Equal(data, legacyFile) {
		t.Fatal("Load rewrote the legacy key file before migration")
	}

	fp1, _ := l.Fingerprint()
	if err := l.WriteNewKey(); err != nil {
		t.Fatal(err)
	}
	fp2, _ := l.Fingerprint()
	if fp1 == "" || fp1 != fp2 {
		t.Fatalf("fingerprint changed across WriteNewKey: %q vs %q", fp1, fp2)
	}
	if _, err := os.Stat(filepath.Join(dir, legacyBackupName)); err != nil {
		t.Fatal("legacy backup not kept after WriteNewKey")
	}

	// Interrupted here → a reload sees new key + legacy backup.
	again := mustLoad(t, dir, nil)
	if again.Legacy == nil || again.Mode != ModeRandomKey {
		t.Fatal("reload after interrupted migration lost the legacy encryptor or mode")
	}
	if pt, _ := again.Legacy.Decrypt(oldCT, ""); pt != "old secret" {
		t.Fatal("legacy backup does not decrypt old ciphertext")
	}

	// Roll back and the legacy file is live again.
	if err := again.RestoreLegacyKey(); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, keyFileName)); !bytes.Equal(data, legacyFile) {
		t.Fatal("RestoreLegacyKey did not restore the legacy file")
	}
	if err := again.WriteNewKey(); err != nil {
		t.Fatal(err)
	}
	if err := again.FinishMigration(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, legacyBackupName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("legacy backup still present after FinishMigration")
	}
	final := mustLoad(t, dir, nil)
	if final.Legacy != nil || final.Mode != ModeRandomKey {
		t.Fatal("finished migration still reports legacy state")
	}
}

func TestPortalMode(t *testing.T) {
	dir := t.TempDir()
	secret := []byte("per-app secret from the portal")
	portal := func() ([]byte, error) { return secret, nil }

	l := mustLoad(t, dir, portal)
	if l.Mode != ModePortal {
		t.Fatalf("mode %q, want portal", l.Mode)
	}
	data, _ := os.ReadFile(filepath.Join(dir, keyFileName))
	if !bytes.HasPrefix(data, []byte(magicPortalSalt)) {
		t.Fatalf("key file prefix %q, want %s", data[:4], magicPortalSalt)
	}
	if bytes.Contains(data, secret) {
		t.Fatal("portal secret written to disk")
	}
	ct, _ := l.Enc.Encrypt("s", "x")

	// Same secret → same key.
	if pt, err := mustLoad(t, dir, portal).Enc.Decrypt(ct, "x"); err != nil || pt != "s" {
		t.Fatalf("portal reload decrypt = %q, %v", pt, err)
	}
	// Portal gone → clear error, file untouched (no silent regeneration).
	if _, err := Load(dir, func() ([]byte, error) { return nil, errors.New("no portal") }); err == nil {
		t.Fatal("expected an error when the portal is unavailable for an AKP1 file")
	}
	if _, err := Load(dir, nil); err == nil {
		t.Fatal("expected an error when no portal function is given for an AKP1 file")
	}
	after, _ := os.ReadFile(filepath.Join(dir, keyFileName))
	if !bytes.Equal(after, data) {
		t.Fatal("key file changed by a failed load")
	}

	// A fresh install whose portal errors falls back to a random key.
	dir2 := t.TempDir()
	l2 := mustLoad(t, dir2, func() ([]byte, error) { return nil, errors.New("no portal") })
	if l2.Mode != ModeRandomKey {
		t.Fatalf("mode %q, want random-key fallback", l2.Mode)
	}
}

func TestDamagedKeyFileIsAnError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, keyFileName)
	for _, bad := range [][]byte{
		[]byte("AKR1short"),
		bytes.Repeat([]byte{1}, keyFileSize), // right length, unknown magic
		bytes.Repeat([]byte{1}, 10),
	} {
		if err := os.WriteFile(path, bad, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(dir, nil); err == nil {
			t.Fatalf("Load accepted a damaged key file of %d bytes", len(bad))
		}
		after, _ := os.ReadFile(path)
		if !bytes.Equal(after, bad) {
			t.Fatal("damaged key file was rewritten")
		}
	}

	if os.Getuid() != 0 {
		if err := os.Chmod(path, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(path, 0600) })
		if _, err := Load(dir, nil); err == nil {
			t.Fatal("Load accepted an unreadable key file")
		}
	}
}
