// Package crypto provides AES-256-GCM encryption for the credential store's
// fallback path (used when no OS keyring is available) and manages the key
// material behind it.
//
// Key file (device.key, mode 0600) formats:
//
//	"AKR1" + 32 random bytes   key is the random bytes (random-key mode)
//	"AKP1" + 32 random salt    key = HKDF-SHA256(portal secret, salt) (portal mode;
//	                           the secret comes from the XDG Secret portal and is
//	                           never written to disk)
//	64 bytes, no magic         legacy (pre-0.3.7): key re-derived with PBKDF2 from
//	                           hostname/user/uid and the first 32 bytes; read-only,
//	                           migrated by the credential store
//
// A key file is created only when none exists. Any other failure to read or
// recognise it is an error: silently generating a new key would make every
// stored secret undecryptable.
package crypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/crypto/hkdf"
	"golang.org/x/crypto/pbkdf2"
)

const (
	keyFileName         = "device.key"
	legacyBackupName    = "device.key.legacy"
	saltSize            = 32
	keySize             = 32
	legacyFileSize      = saltSize + keySize
	pbkdf2Iterations    = 100000 // legacy derivation only
	magicRandomKey      = "AKR1"
	magicPortalSalt     = "AKP1"
	keyFileSize         = len(magicRandomKey) + keySize
	hkdfInfo            = "aerion credential key v1"
	unrecognisedKeyFile = "unrecognised key file"
)

// Mode says where the fallback key comes from.
type Mode string

const (
	// ModeRandomKey: key stored in device.key, generated randomly.
	ModeRandomKey Mode = "file"
	// ModePortal: key derived from the XDG Secret portal's per-app secret.
	ModePortal Mode = "portal"
	// ModeLegacy: pre-0.3.7 hostname-derived key still in use; migration pending.
	ModeLegacy Mode = "legacy"
)

// PortalSecretFunc fetches the per-application secret from the Secret portal.
// It returns an error wherever the portal is unavailable.
type PortalSecretFunc func() ([]byte, error)

// Encryptor provides AES-256-GCM encryption/decryption with associated data.
type Encryptor struct {
	key []byte
	// legacy ciphertexts were sealed with no associated data; a legacy
	// encryptor ignores the aad argument so old rows stay readable and new
	// rows written while migration is pending stay consistent with them.
	legacy bool
}

// Loaded is the result of Load: the encryptor to use plus, when the key file
// is still the legacy format (or a migration was interrupted), the legacy
// encryptor and the material needed to finish migrating.
type Loaded struct {
	// Enc encrypts with the current (or prepared) key.
	Enc *Encryptor
	// Legacy is non-nil while legacy ciphertext may still be in the database.
	Legacy *Encryptor
	// Mode of Enc.
	Mode Mode

	dir      string
	prepared []byte // new key file bytes not yet written (fresh legacy case)
}

// Load reads or creates the key file in dataDir. portal may be nil.
func Load(dataDir string, portal PortalSecretFunc) (*Loaded, error) {
	path := filepath.Join(dataDir, keyFileName)
	legacyPath := filepath.Join(dataDir, legacyBackupName)

	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		enc, fileBytes, mode, merr := newKeyMaterial(portal)
		if merr != nil {
			return nil, merr
		}
		if werr := writeAtomic(path, fileBytes); werr != nil {
			return nil, werr
		}
		return &Loaded{Enc: enc, Mode: mode, dir: dataDir}, nil
	case err != nil:
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	// Legacy file: prepare a replacement but do not write it yet — the
	// credential store re-encrypts first and then commits the new file.
	if len(data) == legacyFileSize && !hasMagic(data) {
		legacy := &Encryptor{key: deriveLegacyKey(data[:saltSize]), legacy: true}
		enc, fileBytes, mode, merr := newKeyMaterial(portal)
		if merr != nil {
			return nil, merr
		}
		return &Loaded{Enc: enc, Legacy: legacy, Mode: mode, dir: dataDir, prepared: fileBytes}, nil
	}

	enc, mode, err := openKeyFile(data, portal, path)
	if err != nil {
		return nil, err
	}
	loaded := &Loaded{Enc: enc, Mode: mode, dir: dataDir}

	// A legacy backup beside a new-format file means a migration was
	// interrupted; hand the legacy encryptor back so the store can finish it.
	if legacyData, lerr := os.ReadFile(legacyPath); lerr == nil {
		if len(legacyData) != legacyFileSize {
			return nil, fmt.Errorf("%s: %s", legacyPath, unrecognisedKeyFile)
		}
		loaded.Legacy = &Encryptor{key: deriveLegacyKey(legacyData[:saltSize]), legacy: true}
	}
	return loaded, nil
}

// Fingerprint identifies the key file contents Enc was built from (hex
// SHA-256 of the file bytes), used by the credential store to record which
// key the database was last re-encrypted under.
func (l *Loaded) Fingerprint() (string, error) {
	data := l.prepared
	if data == nil {
		var err error
		data, err = os.ReadFile(filepath.Join(l.dir, keyFileName))
		if err != nil {
			return "", err
		}
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// WriteNewKey makes the prepared key the live one: the legacy file is kept as
// device.key.legacy and the new file written atomically in its place. Safe
// to call when nothing is prepared (interrupted-migration case).
func (l *Loaded) WriteNewKey() error {
	if l.prepared == nil {
		return nil
	}
	path := filepath.Join(l.dir, keyFileName)
	legacyPath := filepath.Join(l.dir, legacyBackupName)
	if err := os.Rename(path, legacyPath); err != nil {
		return fmt.Errorf("back up legacy key file: %w", err)
	}
	if err := writeAtomic(path, l.prepared); err != nil {
		// Put the legacy file back so the store is never left without a key.
		_ = os.Rename(legacyPath, path)
		return err
	}
	l.prepared = nil
	return nil
}

// RestoreLegacyKey undoes WriteNewKey: the legacy backup becomes device.key
// again and the new material is kept prepared for a later retry.
func (l *Loaded) RestoreLegacyKey() error {
	path := filepath.Join(l.dir, keyFileName)
	legacyPath := filepath.Join(l.dir, legacyBackupName)
	if _, err := os.Stat(legacyPath); err != nil {
		return fmt.Errorf("legacy key backup missing: %w", err)
	}
	// Keep the new material for a retry; the new file may be absent if the
	// write itself failed.
	if newBytes, err := os.ReadFile(path); err == nil {
		l.prepared = newBytes
	}
	if err := os.Rename(legacyPath, path); err != nil {
		return fmt.Errorf("restore legacy key file: %w", err)
	}
	return nil
}

// FinishMigration removes the legacy backup once every ciphertext has been
// re-encrypted and that fact has been committed to the database.
func (l *Loaded) FinishMigration() error {
	if err := os.Remove(filepath.Join(l.dir, legacyBackupName)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove legacy key backup: %w", err)
	}
	l.Legacy = nil
	return nil
}

func hasMagic(data []byte) bool {
	return bytes.HasPrefix(data, []byte(magicRandomKey)) || bytes.HasPrefix(data, []byte(magicPortalSalt))
}

func openKeyFile(data []byte, portal PortalSecretFunc, path string) (*Encryptor, Mode, error) {
	if len(data) != keyFileSize {
		return nil, "", fmt.Errorf("%s: %s (%d bytes)", path, unrecognisedKeyFile, len(data))
	}
	switch string(data[:len(magicRandomKey)]) {
	case magicRandomKey:
		return &Encryptor{key: append([]byte(nil), data[4:]...)}, ModeRandomKey, nil
	case magicPortalSalt:
		if portal == nil {
			return nil, "", fmt.Errorf("%s was created with the Secret portal, which is not available here", path)
		}
		secret, err := portal()
		if err != nil {
			return nil, "", fmt.Errorf("%s needs the Secret portal: %w", path, err)
		}
		return &Encryptor{key: portalKey(secret, data[4:])}, ModePortal, nil
	}
	return nil, "", fmt.Errorf("%s: %s", path, unrecognisedKeyFile)
}

// newKeyMaterial prefers a portal-derived key when the portal answers, else
// a random key stored in the file.
func newKeyMaterial(portal PortalSecretFunc) (*Encryptor, []byte, Mode, error) {
	if portal != nil {
		if secret, err := portal(); err == nil && len(secret) > 0 {
			salt := make([]byte, saltSize)
			if _, err := io.ReadFull(rand.Reader, salt); err != nil {
				return nil, nil, "", fmt.Errorf("generate salt: %w", err)
			}
			return &Encryptor{key: portalKey(secret, salt)}, append([]byte(magicPortalSalt), salt...), ModePortal, nil
		}
	}
	key := make([]byte, keySize)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, nil, "", fmt.Errorf("generate key: %w", err)
	}
	return &Encryptor{key: key}, append([]byte(magicRandomKey), key...), ModeRandomKey, nil
}

func portalKey(secret, salt []byte) []byte {
	key := make([]byte, keySize)
	_, _ = io.ReadFull(hkdf.New(sha256.New, secret, salt, []byte(hkdfInfo)), key)
	return key
}

// deriveLegacyKey reproduces the pre-0.3.7 derivation so existing fallback
// ciphertext can be read once more for migration.
func deriveLegacyKey(salt []byte) []byte {
	hostname, _ := os.Hostname()
	username := os.Getenv("USER")
	if username == "" {
		username = os.Getenv("USERNAME")
	}
	machineData := fmt.Sprintf("aerion:%s:%s:%d", hostname, username, os.Getuid())
	return pbkdf2.Key([]byte(machineData), salt, pbkdf2Iterations, keySize, sha256.New)
}

// writeAtomic writes data to path via a temp file + fsync + rename, 0600.
func writeAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("create key directory: %w", err)
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("create key file: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(tmp)
		return fmt.Errorf("write key file: %w", err)
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return fmt.Errorf("sync key file: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("close key file: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("install key file: %w", err)
	}
	return nil
}

// IsLegacy reports whether this encryptor uses the pre-0.3.7 key (no AAD).
func (e *Encryptor) IsLegacy() bool { return e.legacy }

func (e *Encryptor) aadBytes(aad string) []byte {
	if e.legacy || aad == "" {
		return nil
	}
	return []byte(aad)
}

// Encrypt seals plaintext with AES-256-GCM, binding it to aad (the row
// identity: table, column and key) so a ciphertext cannot be moved to another
// row. Returns base64 with the nonce prepended; empty input yields "".
func (e *Encryptor) Encrypt(plaintext, aad string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	gcm, err := e.gcm()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), e.aadBytes(aad))
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt reverses Encrypt; aad must match what was used to seal.
func (e *Encryptor) Decrypt(ciphertext, aad string) (string, error) {
	if ciphertext == "" {
		return "", nil
	}
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("failed to decode ciphertext: %w", err)
	}
	gcm, err := e.gcm()
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}
	plaintext, err := gcm.Open(nil, data[:nonceSize], data[nonceSize:], e.aadBytes(aad))
	if err != nil {
		return "", fmt.Errorf("failed to decrypt: %w", err)
	}
	return string(plaintext), nil
}

func (e *Encryptor) gcm() (cipher.AEAD, error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}
	return gcm, nil
}
