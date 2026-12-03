package credentials

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/hkdb/aerion/internal/crypto"
	"github.com/hkdb/aerion/internal/database"
)

// legacyFixture builds a data dir holding a pre-0.3.7 key file and a migrated
// database seeded with ciphertext sealed under that legacy key (no AAD),
// exactly what an upgrading installation looks like.
func legacyFixture(t *testing.T) (dataDir string, db *database.DB, legacy *crypto.Encryptor) {
	t.Helper()
	dataDir = t.TempDir()
	legacyFile := make([]byte, 64)
	if _, err := rand.Read(legacyFile); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "device.key"), legacyFile, 0600); err != nil {
		t.Fatal(err)
	}
	// Load once purely to obtain the legacy encryptor for seeding.
	l, err := crypto.Load(dataDir, nil)
	if err != nil {
		t.Fatal(err)
	}
	legacy = l.Legacy
	if legacy == nil {
		t.Fatal("fixture: legacy encryptor missing")
	}

	db, err = database.Open(filepath.Join(dataDir, "aerion.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	return dataDir, db, legacy
}

func sealLegacy(t *testing.T, legacy *crypto.Encryptor, v string) string {
	t.Helper()
	ct, err := legacy.Encrypt(v, "")
	if err != nil {
		t.Fatal(err)
	}
	return ct
}

func TestMigrateFallbackKey(t *testing.T) {
	dataDir, db, legacy := legacyFixture(t)

	exec := func(q string, args ...any) {
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	exec(`INSERT INTO accounts (id, name, email, imap_host, smtp_host, username, encrypted_password, encrypted_smtp_password)
	      VALUES ('a1', 'A', 'a@x.test', 'imap', 'smtp', 'a', ?, ?)`,
		sealLegacy(t, legacy, "imap-pass"), sealLegacy(t, legacy, "smtp-pass"))
	exec(`INSERT INTO accounts (id, name, email, imap_host, smtp_host, username) VALUES ('a2', 'B', 'b@x.test', 'imap', 'smtp', 'b')`)
	exec(`INSERT INTO oauth_tokens (account_id, client_config_id, provider, encrypted_access_token, encrypted_refresh_token)
	      VALUES ('a2', 'google-mail', 'google', ?, ?)`,
		sealLegacy(t, legacy, "access"), sealLegacy(t, legacy, "refresh"))
	exec(`INSERT INTO extension_secrets (extension, key, encrypted_value, created_at) VALUES ('calendar', 'token', ?, 1)`,
		sealLegacy(t, legacy, "ext-secret"))

	store, err := NewStore(db.DB, dataDir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if !store.NeedsKeyMigration() {
		t.Fatal("legacy key file not detected")
	}
	// Before migration the store reads legacy rows transparently.
	if pw, err := store.GetPassword("a1"); err != nil || pw != "imap-pass" {
		t.Fatalf("pre-migration GetPassword = %q, %v", pw, err)
	}

	if err := store.MigrateFallbackKey(); err != nil {
		t.Fatalf("MigrateFallbackKey: %v", err)
	}
	if store.NeedsKeyMigration() {
		t.Fatal("still reports a pending migration")
	}

	// New key file installed, legacy backup gone.
	data, err := os.ReadFile(filepath.Join(dataDir, "device.key"))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 36 || string(data[:4]) != "AKR1" {
		t.Fatalf("key file after migration: %d bytes, prefix %q", len(data), data[:4])
	}
	if _, err := os.Stat(filepath.Join(dataDir, "device.key.legacy")); !os.IsNotExist(err) {
		t.Fatal("legacy backup left behind")
	}

	// Every value decrypts through the store with the new key and AAD.
	checks := map[string]func() (string, error){
		"imap-pass":  func() (string, error) { return store.GetPassword("a1") },
		"smtp-pass":  func() (string, error) { return store.GetSMTPPassword("a1") },
		"ext-secret": func() (string, error) { return store.GetExtensionSecret("calendar", "token") },
	}
	for want, get := range checks {
		got, err := get()
		if err != nil || got != want {
			t.Errorf("after migration %q: got %q, %v", want, got, err)
		}
	}
	tok, err := store.getEncryptedTokenColumnForClientConfig("a2", "google-mail", "encrypted_access_token")
	if err != nil || tok != "access" {
		t.Errorf("oauth access token after migration: %q, %v", tok, err)
	}

	// The row ciphertext is no longer the legacy one and cannot be moved.
	var ct string
	if err := db.QueryRow(`SELECT encrypted_password FROM accounts WHERE id = 'a1'`).Scan(&ct); err != nil {
		t.Fatal(err)
	}
	if _, err := legacy.Decrypt(ct, ""); err == nil {
		t.Error("row still decrypts with the legacy key")
	}
	if _, err := store.encryptor.Decrypt(ct, aadFor("accounts", "encrypted_password", "a2")); err == nil {
		t.Error("ciphertext accepted under another account's identity")
	}

	// A second start is a no-op.
	again, err := NewStore(db.DB, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if again.NeedsKeyMigration() {
		t.Fatal("second start reports a migration")
	}
	if pw, err := again.GetPassword("a1"); err != nil || pw != "imap-pass" {
		t.Fatalf("second start GetPassword = %q, %v", pw, err)
	}
}

// TestMigrateFallbackKey_RollsBack: one undecryptable row aborts the whole
// migration, the legacy key file stays live and every other secret is still
// readable the old way.
func TestMigrateFallbackKey_RollsBack(t *testing.T) {
	dataDir, db, legacy := legacyFixture(t)
	if _, err := db.Exec(`INSERT INTO accounts (id, name, email, imap_host, smtp_host, username, encrypted_password)
	      VALUES ('ok', 'A', 'a@x.test', 'imap', 'smtp', 'a', ?)`, sealLegacy(t, legacy, "good")); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO accounts (id, name, email, imap_host, smtp_host, username, encrypted_password)
	      VALUES ('bad', 'B', 'b@x.test', 'imap', 'smtp', 'b', 'bm90LXZhbGlkLWNpcGhlcnRleHQtYXQtYWxs')`); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(dataDir, "device.key"))

	store, err := NewStore(db.DB, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.MigrateFallbackKey(); err == nil {
		t.Fatal("migration succeeded despite an undecryptable row")
	}
	after, _ := os.ReadFile(filepath.Join(dataDir, "device.key"))
	if string(after) != string(before) {
		t.Fatal("legacy key file was not restored after the failed migration")
	}
	if _, err := os.Stat(filepath.Join(dataDir, "device.key.legacy")); !os.IsNotExist(err) {
		t.Fatal("legacy backup left behind after rollback")
	}
	if pw, err := store.GetPassword("ok"); err != nil || pw != "good" {
		t.Fatalf("good row unreadable after rollback: %q, %v", pw, err)
	}
	var ct string
	_ = db.QueryRow(`SELECT encrypted_password FROM accounts WHERE id = 'ok'`).Scan(&ct)
	if pt, err := legacy.Decrypt(ct, ""); err != nil || pt != "good" {
		t.Fatal("good row was re-encrypted despite the rollback")
	}
	var fp string
	if err := db.QueryRow(`SELECT value FROM settings WHERE key = ?`, keyFingerprintSetting).Scan(&fp); err == nil {
		t.Fatal("fingerprint recorded despite the rollback")
	}
}
