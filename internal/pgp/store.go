package pgp

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// Store manages PGP keys in the database
type Store struct {
	db  *sql.DB
	log zerolog.Logger
}

// NewStore creates a new PGP key store
func NewStore(db *sql.DB, log zerolog.Logger) *Store {
	return &Store{
		db:  db,
		log: log,
	}
}

// SaveKey stores a user's PGP key for one account. The same key may be
// attached to several accounts (one row per account, fingerprint); a
// re-import into the same account updates that row in place and hands the
// existing row id back in key.ID so callers store the private key and the
// account's default pointer against a row that exists (#517).
func (s *Store) SaveKey(key *Key, publicKeyArmored string) error {
	if key.ID == "" {
		key.ID = uuid.New().String()
	}

	return s.db.QueryRow(`
		INSERT INTO pgp_keys (id, account_id, email, emails, key_id, fingerprint, user_id,
			algorithm, key_size, created_at_key, expires_at_key, public_key_armored,
			is_default, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(account_id, fingerprint) DO UPDATE SET
			email = excluded.email,
			emails = excluded.emails,
			user_id = excluded.user_id,
			expires_at_key = excluded.expires_at_key,
			public_key_armored = excluded.public_key_armored,
			is_default = MAX(pgp_keys.is_default, excluded.is_default)
		RETURNING id`,
		key.ID, key.AccountID, key.Email, joinEmails(key.Emails), key.KeyID, key.Fingerprint, key.UserID,
		key.Algorithm, key.KeySize, key.CreatedAtKey, key.ExpiresAtKey,
		publicKeyArmored, key.IsDefault, time.Now(),
	).Scan(&key.ID)
}

// GetKey retrieves a key by ID
func (s *Store) GetKey(id string) (*Key, string, error) {
	key := &Key{}
	var publicKeyArmored, emails string
	var createdAtKey, expiresAtKey sql.NullTime

	err := s.db.QueryRow(`
		SELECT id, account_id, email, emails, key_id, fingerprint, user_id,
			algorithm, key_size, created_at_key, expires_at_key, public_key_armored,
			is_default, created_at
		FROM pgp_keys WHERE id = ?`, id,
	).Scan(
		&key.ID, &key.AccountID, &key.Email, &emails, &key.KeyID, &key.Fingerprint, &key.UserID,
		&key.Algorithm, &key.KeySize, &createdAtKey, &expiresAtKey,
		&publicKeyArmored, &key.IsDefault, &key.CreatedAt,
	)
	if err != nil {
		return nil, "", err
	}
	key.Emails = splitEmails(emails)

	if createdAtKey.Valid {
		key.CreatedAtKey = &createdAtKey.Time
	}
	if expiresAtKey.Valid {
		key.ExpiresAtKey = &expiresAtKey.Time
		key.IsExpired = time.Now().After(expiresAtKey.Time)
	}

	return key, publicKeyArmored, nil
}

// ListKeys returns all PGP keys for an account
func (s *Store) ListKeys(accountID string) ([]*Key, error) {
	rows, err := s.db.Query(`
		SELECT id, account_id, email, emails, key_id, fingerprint, user_id,
			algorithm, key_size, created_at_key, expires_at_key,
			is_default, created_at
		FROM pgp_keys WHERE account_id = ?
		ORDER BY is_default DESC, created_at DESC`, accountID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []*Key
	for rows.Next() {
		key := &Key{}
		var emails string
		var createdAtKey, expiresAtKey sql.NullTime

		if err := rows.Scan(
			&key.ID, &key.AccountID, &key.Email, &emails, &key.KeyID, &key.Fingerprint, &key.UserID,
			&key.Algorithm, &key.KeySize, &createdAtKey, &expiresAtKey,
			&key.IsDefault, &key.CreatedAt,
		); err != nil {
			return nil, err
		}
		key.Emails = splitEmails(emails)

		if createdAtKey.Valid {
			key.CreatedAtKey = &createdAtKey.Time
		}
		if expiresAtKey.Valid {
			key.ExpiresAtKey = &expiresAtKey.Time
			key.IsExpired = time.Now().After(expiresAtKey.Time)
		}

		keys = append(keys, key)
	}
	return keys, rows.Err()
}

// DeleteKey removes a PGP key by ID
func (s *Store) DeleteKey(id string) error {
	_, err := s.db.Exec("DELETE FROM pgp_keys WHERE id = ?", id)
	return err
}

// SetDefaultKey sets a key as the default for its account
func (s *Store) SetDefaultKey(accountID, keyID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Clear existing defaults for this account
	if _, err := tx.Exec(
		"UPDATE pgp_keys SET is_default = 0 WHERE account_id = ?", accountID,
	); err != nil {
		return err
	}

	// Set the new default
	if _, err := tx.Exec(
		"UPDATE pgp_keys SET is_default = 1 WHERE id = ? AND account_id = ?", keyID, accountID,
	); err != nil {
		return err
	}

	// Update account's default key ID
	if _, err := tx.Exec(
		"UPDATE accounts SET pgp_default_key_id = ? WHERE id = ?", keyID, accountID,
	); err != nil {
		return err
	}

	return tx.Commit()
}

// GetKeyByEmail returns the account's key that carries the given address in
// any of its user IDs (not just the address the row is filed under), so one
// key covers an account's alias identities. When several keys carry it, a
// valid key beats an expired one, then the default, then the newest.
// Returns nil (not an error) if no matching key exists.
func (s *Store) GetKeyByEmail(accountID, email string) (*Key, string, error) {
	want := strings.ToLower(strings.TrimSpace(email))
	rows, err := s.db.Query(`
		SELECT id, account_id, email, emails, key_id, fingerprint, user_id,
			algorithm, key_size, created_at_key, expires_at_key, public_key_armored,
			is_default, created_at
		FROM pgp_keys
		WHERE account_id = ?
		ORDER BY is_default DESC, created_at_key DESC, created_at DESC`, accountID,
	)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	var best *Key
	var bestArmored string
	now := time.Now()
	for rows.Next() {
		key := &Key{}
		var publicKeyArmored, emails string
		var createdAtKey, expiresAtKey sql.NullTime
		if err := rows.Scan(
			&key.ID, &key.AccountID, &key.Email, &emails, &key.KeyID, &key.Fingerprint, &key.UserID,
			&key.Algorithm, &key.KeySize, &createdAtKey, &expiresAtKey,
			&publicKeyArmored, &key.IsDefault, &key.CreatedAt,
		); err != nil {
			return nil, "", err
		}
		key.Emails = splitEmails(emails)
		if createdAtKey.Valid {
			key.CreatedAtKey = &createdAtKey.Time
		}
		if expiresAtKey.Valid {
			key.ExpiresAtKey = &expiresAtKey.Time
			key.IsExpired = now.After(expiresAtKey.Time)
		}
		if !keyCarries(key, want) {
			continue
		}
		// Rows arrive default-first, newest-first; only a valid key may
		// displace an expired candidate.
		if best == nil || (best.IsExpired && !key.IsExpired) {
			best, bestArmored = key, publicKeyArmored
		}
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	if best == nil {
		return nil, "", nil
	}
	return best, bestArmored, nil
}

// keyCarries reports whether the row is filed under, or its user IDs
// include, the lower-cased address.
func keyCarries(key *Key, want string) bool {
	if strings.ToLower(key.Email) == want {
		return true
	}
	for _, e := range key.Emails {
		if e == want {
			return true
		}
	}
	return false
}

// IdentityKey returns the key the given sending identity must use for
// signing and encryption. No fallback to the account default: a message is
// signed by the address it is sent from or not at all. Missing or expired
// keys are errors so a requested signature or encryption fails the send
// instead of being skipped.
func (s *Store) IdentityKey(accountID, email string) (*Key, string, error) {
	key, armored, err := s.GetKeyByEmail(accountID, email)
	if err != nil {
		return nil, "", fmt.Errorf("failed to look up PGP key for %s: %w", email, err)
	}
	if key == nil {
		return nil, "", fmt.Errorf("no PGP key for %s", email)
	}
	if key.IsExpired {
		return nil, "", fmt.Errorf("PGP key for %s expired on %s", email, key.ExpiresAtKey.Format("2006-01-02"))
	}
	return key, armored, nil
}

// GetDefaultKey returns the default signing key for an account
func (s *Store) GetDefaultKey(accountID string) (*Key, string, error) {
	key := &Key{}
	var publicKeyArmored, emails string
	var createdAtKey, expiresAtKey sql.NullTime

	err := s.db.QueryRow(`
		SELECT id, account_id, email, emails, key_id, fingerprint, user_id,
			algorithm, key_size, created_at_key, expires_at_key, public_key_armored,
			is_default, created_at
		FROM pgp_keys
		WHERE account_id = ? AND is_default = 1`, accountID,
	).Scan(
		&key.ID, &key.AccountID, &key.Email, &emails, &key.KeyID, &key.Fingerprint, &key.UserID,
		&key.Algorithm, &key.KeySize, &createdAtKey, &expiresAtKey,
		&publicKeyArmored, &key.IsDefault, &key.CreatedAt,
	)
	if err != nil {
		return nil, "", err
	}
	key.Emails = splitEmails(emails)

	if createdAtKey.Valid {
		key.CreatedAtKey = &createdAtKey.Time
	}
	if expiresAtKey.Valid {
		key.ExpiresAtKey = &expiresAtKey.Time
		key.IsExpired = time.Now().After(expiresAtKey.Time)
	}

	return key, publicKeyArmored, nil
}

// CacheSenderKey stores or updates a sender's public key whose address is
// known to be right (signed message, manual import, key chosen by the user).
func (s *Store) CacheSenderKey(email, armoredPublicKey, source string) error {
	return s.CacheSenderKeyVerified(email, armoredPublicKey, source, true)
}

// CacheSenderKeyVerified stores or updates a sender's public key.
// addressVerified is false when a lookup for email returned a key that does
// not carry that address in any user ID; the key is kept but flagged. A key
// already trusted is never downgraded by a later unverified re-cache.
func (s *Store) CacheSenderKeyVerified(email, armoredPublicKey, source string, addressVerified bool) error {
	entities, err := ParseArmoredKey(armoredPublicKey)
	if err != nil {
		return fmt.Errorf("failed to parse public key: %w", err)
	}

	entity := entities[0]
	meta := ExtractKeyMetadata(entity)

	id := uuid.New().String()
	now := time.Now()

	_, err = s.db.Exec(`
		INSERT INTO pgp_sender_keys (id, email, key_id, fingerprint, user_id,
			algorithm, key_size, created_at_key, expires_at_key, public_key_armored,
			source, collected_at, last_seen_at, address_verified)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(fingerprint) DO UPDATE SET
			last_seen_at = excluded.last_seen_at,
			address_verified = MAX(address_verified, excluded.address_verified)`,
		id, email, meta.KeyID, meta.Fingerprint, meta.UserID,
		meta.Algorithm, meta.KeySize, meta.CreatedAtKey, meta.ExpiresAtKey,
		armoredPublicKey, source, now, now, addressVerified,
	)
	return err
}

// GetUnverifiedSenderKeys returns, for each email whose newest cached key
// (the one encryption would use) is not address-verified, that key's user ID
// so the composer can show who the key actually names.
func (s *Store) GetUnverifiedSenderKeys(emails []string) (map[string]string, error) {
	result := make(map[string]string)
	for _, email := range emails {
		var userID string
		var verified bool
		err := s.db.QueryRow(`
			SELECT user_id, address_verified FROM pgp_sender_keys
			WHERE email = ? ORDER BY last_seen_at DESC LIMIT 1`, email,
		).Scan(&userID, &verified)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return nil, err
		}
		if verified {
			continue
		}
		result[email] = userID
	}
	return result, nil
}

// TrustSenderKey marks the newest cached key for email as address-verified:
// the user has confirmed the key belongs to that address.
func (s *Store) TrustSenderKey(email string) error {
	_, err := s.db.Exec(`
		UPDATE pgp_sender_keys SET address_verified = 1
		WHERE id = (SELECT id FROM pgp_sender_keys WHERE email = ? ORDER BY last_seen_at DESC LIMIT 1)`,
		email,
	)
	return err
}

// GetSenderKeys returns cached public keys for an email address
func (s *Store) GetSenderKeys(email string) ([]*SenderKey, error) {
	rows, err := s.db.Query(`
		SELECT id, email, key_id, fingerprint, user_id, algorithm, key_size,
			created_at_key, expires_at_key, source, collected_at, last_seen_at,
			address_verified
		FROM pgp_sender_keys WHERE email = ?
		ORDER BY last_seen_at DESC`, email,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.scanSenderKeys(rows)
}

// ListAllSenderKeys returns all cached sender keys
func (s *Store) ListAllSenderKeys() ([]*SenderKey, error) {
	rows, err := s.db.Query(`
		SELECT id, email, key_id, fingerprint, user_id, algorithm, key_size,
			created_at_key, expires_at_key, source, collected_at, last_seen_at,
			address_verified
		FROM pgp_sender_keys
		ORDER BY last_seen_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.scanSenderKeys(rows)
}

func (s *Store) scanSenderKeys(rows *sql.Rows) ([]*SenderKey, error) {
	var keys []*SenderKey
	for rows.Next() {
		sk := &SenderKey{}
		var createdAtKey, expiresAtKey sql.NullTime

		if err := rows.Scan(
			&sk.ID, &sk.Email, &sk.KeyID, &sk.Fingerprint, &sk.UserID,
			&sk.Algorithm, &sk.KeySize, &createdAtKey, &expiresAtKey,
			&sk.Source, &sk.CollectedAt, &sk.LastSeenAt, &sk.AddressVerified,
		); err != nil {
			return nil, err
		}

		if createdAtKey.Valid {
			sk.CreatedAtKey = &createdAtKey.Time
		}
		if expiresAtKey.Valid {
			sk.ExpiresAtKey = &expiresAtKey.Time
		}

		keys = append(keys, sk)
	}
	return keys, rows.Err()
}

// DeleteSenderKey removes a cached sender key
func (s *Store) DeleteSenderKey(id string) error {
	_, err := s.db.Exec("DELETE FROM pgp_sender_keys WHERE id = ?", id)
	return err
}

// GetSenderKeyArmored returns the armored public key for a sender key
func (s *Store) GetSenderKeyArmored(id string) (string, error) {
	var armored string
	err := s.db.QueryRow("SELECT public_key_armored FROM pgp_sender_keys WHERE id = ?", id).Scan(&armored)
	return armored, err
}

// ListOwnPublicKeys returns the armored public half of every key the user
// imported, across accounts, for signature verification of their own mail.
func (s *Store) ListOwnPublicKeys() ([]string, error) {
	rows, err := s.db.Query("SELECT public_key_armored FROM pgp_keys")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var armored string
		if err := rows.Scan(&armored); err != nil {
			return nil, err
		}
		out = append(out, armored)
	}
	return out, rows.Err()
}

// GetSenderKeyArmoreds returns armored public keys for multiple email
// addresses (batch lookup for encryption). Returns a map of requested email
// -> armoredPublicKey for addresses that have a valid (non-expired) key:
// first a cached recipient key, matched case-insensitively, then one of the
// user's own imported keys carrying the address (any account), so a Cc or
// Bcc to yourself encrypts to your own key instead of failing.
func (s *Store) GetSenderKeyArmoreds(emails []string) (map[string]string, error) {
	result := make(map[string]string)
	if len(emails) == 0 {
		return result, nil
	}

	now := time.Now()
	for _, email := range emails {
		want := strings.ToLower(strings.TrimSpace(email))
		var armored string
		var expiresAtKey sql.NullTime
		err := s.db.QueryRow(`
			SELECT public_key_armored, expires_at_key FROM pgp_sender_keys
			WHERE LOWER(email) = ? ORDER BY last_seen_at DESC LIMIT 1`, want,
		).Scan(&armored, &expiresAtKey)
		switch {
		case err == nil && expiresAtKey.Valid && now.After(expiresAtKey.Time):
			// Expired cached key: fall through to an own key, if any
		case err == nil:
			result[email] = armored
			continue
		}
		if own := s.ownKeyArmored(want, now); own != "" {
			result[email] = own
		}
	}

	return result, nil
}

// ownKeyArmored returns the public half of the user's own, non-expired
// imported key that carries the lower-cased address; "" when none does.
func (s *Store) ownKeyArmored(want string, now time.Time) string {
	rows, err := s.db.Query(`
		SELECT email, emails, public_key_armored, expires_at_key FROM pgp_keys
		ORDER BY is_default DESC, created_at_key DESC`)
	if err != nil {
		return ""
	}
	defer rows.Close()

	for rows.Next() {
		var k Key
		var emails, armored string
		var expiresAtKey sql.NullTime
		if err := rows.Scan(&k.Email, &emails, &armored, &expiresAtKey); err != nil {
			return ""
		}
		k.Emails = splitEmails(emails)
		if !keyCarries(&k, want) {
			continue
		}
		if expiresAtKey.Valid && now.After(expiresAtKey.Time) {
			continue // An expired own key is not usable for encryption
		}
		return armored
	}
	return ""
}

// ImportSenderKeyFromFile imports a recipient's public key from file content
func (s *Store) ImportSenderKeyFromFile(email string, keyData []byte) error {
	armoredPublicKey, _, err := ImportPublicKey(keyData)
	if err != nil {
		return fmt.Errorf("failed to import key: %w", err)
	}

	return s.CacheSenderKey(email, armoredPublicKey, "manual")
}

// ListKeyServers returns all configured key servers ordered by order_index
func (s *Store) ListKeyServers() ([]KeyServer, error) {
	rows, err := s.db.Query(`
		SELECT id, url, order_index FROM pgp_keyservers
		ORDER BY order_index, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var servers []KeyServer
	for rows.Next() {
		var ks KeyServer
		if err := rows.Scan(&ks.ID, &ks.URL, &ks.OrderIndex); err != nil {
			return nil, err
		}
		servers = append(servers, ks)
	}
	return servers, rows.Err()
}

// AddKeyServer inserts a new key server with the next order_index
func (s *Store) AddKeyServer(url string) error {
	if !strings.HasPrefix(url, "https://") {
		return fmt.Errorf("key server URL must start with https://")
	}

	// Get the next order_index
	var maxIdx int
	err := s.db.QueryRow("SELECT COALESCE(MAX(order_index), -1) FROM pgp_keyservers").Scan(&maxIdx)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(
		"INSERT INTO pgp_keyservers (url, order_index) VALUES (?, ?)",
		url, maxIdx+1,
	)
	return err
}

// RemoveKeyServer deletes a key server by ID
func (s *Store) RemoveKeyServer(id int) error {
	_, err := s.db.Exec("DELETE FROM pgp_keyservers WHERE id = ?", id)
	return err
}

// GetSignPolicy returns the PGP signing policy for an account
func (s *Store) GetSignPolicy(accountID string) (string, error) {
	var policy string
	err := s.db.QueryRow(
		"SELECT pgp_sign_policy FROM accounts WHERE id = ?", accountID,
	).Scan(&policy)
	return policy, err
}

// SetSignPolicy updates the PGP signing policy for an account
func (s *Store) SetSignPolicy(accountID, policy string) error {
	_, err := s.db.Exec(
		"UPDATE accounts SET pgp_sign_policy = ? WHERE id = ?", policy, accountID,
	)
	return err
}

// GetEncryptPolicy returns the PGP encryption policy for an account
func (s *Store) GetEncryptPolicy(accountID string) (string, error) {
	var policy string
	err := s.db.QueryRow(
		"SELECT pgp_encrypt_policy FROM accounts WHERE id = ?", accountID,
	).Scan(&policy)
	return policy, err
}

// SetEncryptPolicy updates the PGP encryption policy for an account
func (s *Store) SetEncryptPolicy(accountID, policy string) error {
	_, err := s.db.Exec(
		"UPDATE accounts SET pgp_encrypt_policy = ? WHERE id = ?", policy, accountID,
	)
	return err
}

// GetHideSubject reports whether encrypted mail from the account replaces
// its outer Subject with "..." (protected headers, #174). Default true.
func (s *Store) GetHideSubject(accountID string) (bool, error) {
	var hide bool
	err := s.db.QueryRow(
		"SELECT pgp_hide_subject FROM accounts WHERE id = ?", accountID,
	).Scan(&hide)
	return hide, err
}

// SetHideSubject updates whether encrypted mail hides its outer Subject.
func (s *Store) SetHideSubject(accountID string, hide bool) error {
	_, err := s.db.Exec(
		"UPDATE accounts SET pgp_hide_subject = ? WHERE id = ?", hide, accountID,
	)
	return err
}
