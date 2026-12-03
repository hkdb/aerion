package credentials

import (
	"database/sql"
	"fmt"
	"strings"
)

// sqlExecQuerier is the subset of *sql.Tx the re-encryption needs.
type sqlExecQuerier interface {
	Query(query string, args ...any) (*sql.Rows, error)
	Exec(query string, args ...any) (sql.Result, error)
}

// keyFingerprintSetting records, in the same transaction as the re-encryption,
// which key file the fallback ciphertext was last sealed under. On startup it
// tells an interrupted migration apart from a finished one.
const keyFingerprintSetting = "credential_key_fingerprint"

// ciphertextColumn names one column of fallback ciphertext and the primary
// key columns that identify its row (and form its associated data).
type ciphertextColumn struct {
	table  string
	column string
	keys   []string
}

// fallbackCiphertext is every column the credential store writes ciphertext
// to. contact_source_oauth is not listed: its encrypted_* columns are legacy
// and no longer written (tokens live in oauth_tokens).
var fallbackCiphertext = []ciphertextColumn{
	{"accounts", "encrypted_password", []string{"id"}},
	{"accounts", "encrypted_smtp_password", []string{"id"}},
	{"accounts", "encrypted_access_token", []string{"id"}},
	{"accounts", "encrypted_refresh_token", []string{"id"}},
	{"oauth_tokens", "encrypted_access_token", []string{"account_id", "client_config_id"}},
	{"oauth_tokens", "encrypted_refresh_token", []string{"account_id", "client_config_id"}},
	{"contact_sources", "encrypted_password", []string{"id"}},
	{"contact_sources", "encrypted_access_token", []string{"id"}},
	{"contact_sources", "encrypted_refresh_token", []string{"id"}},
	{"smime_certificates", "encrypted_private_key", []string{"id"}},
	{"pgp_keys", "encrypted_private_key", []string{"id"}},
	{"extension_secrets", "encrypted_value", []string{"extension", "key"}},
	{"oauth_custom_providers", "encrypted", []string{"account_id"}},
	{"user_oauth_clients", "encrypted", []string{"config_id"}},
}

// MigrateFallbackKey re-encrypts every fallback ciphertext from the legacy
// hostname-derived key to the new key, binding each row with associated
// data, and installs the new key file. No-op when no legacy key is in play.
//
// Order of operations keeps every interruption recoverable:
//  1. the new key file is written and the legacy one kept as device.key.legacy;
//  2. all rows are re-encrypted and the new key's fingerprint recorded, in one
//     transaction;
//  3. the legacy backup is removed.
//
// A crash after 1 leaves a new key file plus a legacy backup and no recorded
// fingerprint: the next start sees both, finds no fingerprint, and redoes 2.
// A crash after 2 leaves the backup with a matching fingerprint: the next
// start just removes it. If re-encryption fails the transaction rolls back
// and the legacy key file is restored, so the store keeps working as before.
func (s *Store) MigrateFallbackKey() error {
	if !s.NeedsKeyMigration() {
		return nil
	}
	legacy := s.keyMaterial.Legacy
	next := s.keyMaterial.Enc

	fingerprint, err := s.keyMaterial.Fingerprint()
	if err != nil {
		return fmt.Errorf("key fingerprint: %w", err)
	}

	// Interrupted after the database commit: only the backup is left over.
	if recorded, _ := s.readKeyFingerprint(); recorded == fingerprint {
		if err := s.keyMaterial.FinishMigration(); err != nil {
			return err
		}
		s.encryptor = next
		s.log.Info().Msg("Credential key migration already committed; removed legacy key backup")
		return nil
	}

	if err := s.keyMaterial.WriteNewKey(); err != nil {
		return fmt.Errorf("install new credential key: %w", err)
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin re-encryption: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	total := 0
	for _, col := range fallbackCiphertext {
		if !s.tableExists(col.table) {
			continue
		}
		n, err := reencryptColumn(tx, col, legacy, next)
		if err != nil {
			s.restoreLegacyKey()
			return fmt.Errorf("re-encrypt %s.%s: %w", col.table, col.column, err)
		}
		total += n
	}

	if _, err := tx.Exec(
		`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		keyFingerprintSetting, fingerprint,
	); err != nil {
		s.restoreLegacyKey()
		return fmt.Errorf("record credential key fingerprint: %w", err)
	}
	if err := tx.Commit(); err != nil {
		s.restoreLegacyKey()
		return fmt.Errorf("commit re-encryption: %w", err)
	}

	s.encryptor = next
	if err := s.keyMaterial.FinishMigration(); err != nil {
		// Harmless: the fingerprint matches, so the next start removes it.
		s.log.Warn().Err(err).Msg("Re-encryption committed but the legacy key backup could not be removed")
	}
	s.log.Info().Int("rows", total).Str("mode", string(s.keyMaterial.Mode)).Msg("Migrated fallback credential encryption to the new key")
	return nil
}

// restoreLegacyKey undoes WriteNewKey after a failed re-encryption so the
// legacy key file is live again and the store keeps using the legacy key.
func (s *Store) restoreLegacyKey() {
	if err := s.keyMaterial.RestoreLegacyKey(); err != nil {
		s.log.Error().Err(err).Msg("Failed to restore the legacy credential key file after a failed migration")
	}
}

func (s *Store) readKeyFingerprint() (string, error) {
	var v string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, keyFingerprintSetting).Scan(&v)
	return v, err
}

func (s *Store) tableExists(name string) bool {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&n)
	return err == nil && n > 0
}

// reencryptColumn rewrites every non-empty ciphertext in one column. Rows are
// read fully before any UPDATE so the transaction never holds an open cursor
// while writing.
func reencryptColumn(tx sqlExecQuerier, col ciphertextColumn, from, to interface {
	Decrypt(ciphertext, aad string) (string, error)
	Encrypt(plaintext, aad string) (string, error)
}) (int, error) {
	// Each column is an identifier from the fixed table above, never user input.
	keyList := strings.Join(col.keys, ", ")
	query := fmt.Sprintf(`SELECT %s, %s FROM %s WHERE %s IS NOT NULL AND %s != ''`,
		keyList, col.column, col.table, col.column, col.column)
	rows, err := tx.Query(query)
	if err != nil {
		return 0, err
	}

	type record struct {
		keys []string
		ct   string
	}
	var records []record
	for rows.Next() {
		keys := make([]string, len(col.keys))
		dest := make([]any, 0, len(keys)+1)
		for i := range keys {
			dest = append(dest, &keys[i])
		}
		var ct string
		dest = append(dest, &ct)
		if err := rows.Scan(dest...); err != nil {
			rows.Close()
			return 0, err
		}
		records = append(records, record{keys: keys, ct: ct})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	where := make([]string, len(col.keys))
	for i, k := range col.keys {
		where[i] = k + " = ?"
	}
	update := fmt.Sprintf(`UPDATE %s SET %s = ? WHERE %s`, col.table, col.column, strings.Join(where, " AND "))

	for _, r := range records {
		plaintext, err := from.Decrypt(r.ct, "")
		if err != nil {
			return 0, fmt.Errorf("row %v: %w", r.keys, err)
		}
		ct, err := to.Encrypt(plaintext, aadFor(col.table, col.column, r.keys...))
		if err != nil {
			return 0, fmt.Errorf("row %v: %w", r.keys, err)
		}
		args := make([]any, 0, len(r.keys)+1)
		args = append(args, ct)
		for _, k := range r.keys {
			args = append(args, k)
		}
		if _, err := tx.Exec(update, args...); err != nil {
			return 0, fmt.Errorf("row %v: %w", r.keys, err)
		}
	}
	return len(records), nil
}
