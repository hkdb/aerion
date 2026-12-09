package smime

import (
	"crypto/sha256"
	"database/sql"
	"encoding/pem"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// Store manages S/MIME certificates in the database
type Store struct {
	db  *sql.DB
	log zerolog.Logger
}

// NewStore creates a new S/MIME certificate store
func NewStore(db *sql.DB, log zerolog.Logger) *Store {
	return &Store{
		db:  db,
		log: log,
	}
}

// SaveCertificate stores a user's S/MIME certificate
func (s *Store) SaveCertificate(cert *Certificate, certChainPEM string) error {
	if cert.ID == "" {
		cert.ID = uuid.New().String()
	}

	_, err := s.db.Exec(`
		INSERT INTO smime_certificates (id, account_id, email, subject, issuer, serial_number,
			fingerprint, not_before, not_after, cert_chain_pem, is_default, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(fingerprint) DO UPDATE SET
			account_id = excluded.account_id,
			is_default = excluded.is_default`,
		cert.ID, cert.AccountID, cert.Email, cert.Subject, cert.Issuer,
		cert.SerialNumber, cert.Fingerprint, cert.NotBefore, cert.NotAfter,
		certChainPEM, cert.IsDefault, time.Now(),
	)
	return err
}

// GetCertificate retrieves a certificate by ID, returning the cert and its PEM chain
func (s *Store) GetCertificate(id string) (*Certificate, string, error) {
	cert := &Certificate{}
	var certChainPEM string

	err := s.db.QueryRow(`
		SELECT id, account_id, email, subject, issuer, serial_number,
			fingerprint, not_before, not_after, cert_chain_pem, is_default, created_at
		FROM smime_certificates WHERE id = ?`, id,
	).Scan(
		&cert.ID, &cert.AccountID, &cert.Email, &cert.Subject, &cert.Issuer,
		&cert.SerialNumber, &cert.Fingerprint, &cert.NotBefore, &cert.NotAfter,
		&certChainPEM, &cert.IsDefault, &cert.CreatedAt,
	)
	if err != nil {
		return nil, "", err
	}

	cert.IsExpired = time.Now().After(cert.NotAfter)
	cert.IsSelfSigned = cert.Subject == cert.Issuer
	return cert, certChainPEM, nil
}

// ListCertificates returns all S/MIME certificates for an account
func (s *Store) ListCertificates(accountID string) ([]*Certificate, error) {
	rows, err := s.db.Query(`
		SELECT id, account_id, email, subject, issuer, serial_number,
			fingerprint, not_before, not_after, is_default, created_at
		FROM smime_certificates WHERE account_id = ?
		ORDER BY is_default DESC, created_at DESC`, accountID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var certs []*Certificate
	for rows.Next() {
		cert := &Certificate{}
		if err := rows.Scan(
			&cert.ID, &cert.AccountID, &cert.Email, &cert.Subject, &cert.Issuer,
			&cert.SerialNumber, &cert.Fingerprint, &cert.NotBefore, &cert.NotAfter,
			&cert.IsDefault, &cert.CreatedAt,
		); err != nil {
			return nil, err
		}
		cert.IsExpired = time.Now().After(cert.NotAfter)
		cert.IsSelfSigned = cert.Subject == cert.Issuer
		certs = append(certs, cert)
	}
	return certs, rows.Err()
}

// DeleteCertificate removes an S/MIME certificate by ID
func (s *Store) DeleteCertificate(id string) error {
	_, err := s.db.Exec("DELETE FROM smime_certificates WHERE id = ?", id)
	return err
}

// SetDefaultCertificate sets a certificate as the default for its account
func (s *Store) SetDefaultCertificate(accountID, certID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Clear existing defaults for this account
	if _, err := tx.Exec(
		"UPDATE smime_certificates SET is_default = 0 WHERE account_id = ?", accountID,
	); err != nil {
		return err
	}

	// Set the new default
	if _, err := tx.Exec(
		"UPDATE smime_certificates SET is_default = 1 WHERE id = ? AND account_id = ?", certID, accountID,
	); err != nil {
		return err
	}

	// Update account's default cert ID
	if _, err := tx.Exec(
		"UPDATE accounts SET smime_default_cert_id = ? WHERE id = ?", certID, accountID,
	); err != nil {
		return err
	}

	return tx.Commit()
}

// GetCertificateByEmail returns the certificate matching a specific email for an account.
// Returns nil (not an error) if no matching certificate exists.
func (s *Store) GetCertificateByEmail(accountID, email string) (*Certificate, string, error) {
	cert := &Certificate{}
	var certChainPEM string

	err := s.db.QueryRow(`
		SELECT id, account_id, email, subject, issuer, serial_number,
			fingerprint, not_before, not_after, cert_chain_pem, is_default, created_at
		FROM smime_certificates
		WHERE account_id = ? AND LOWER(email) = LOWER(?)`, accountID, email,
	).Scan(
		&cert.ID, &cert.AccountID, &cert.Email, &cert.Subject, &cert.Issuer,
		&cert.SerialNumber, &cert.Fingerprint, &cert.NotBefore, &cert.NotAfter,
		&certChainPEM, &cert.IsDefault, &cert.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}

	cert.IsExpired = time.Now().After(cert.NotAfter)
	cert.IsSelfSigned = cert.Subject == cert.Issuer
	return cert, certChainPEM, nil
}

// IdentityCertificate returns the certificate the given sending identity
// must use for signing and encryption. There is deliberately no fallback to
// the account default: a message is signed by the address it is sent from
// or not at all. Missing or expired certificates are errors so a requested
// signature or encryption fails the send instead of being skipped.
func (s *Store) IdentityCertificate(accountID, email string) (*Certificate, string, error) {
	cert, chainPEM, err := s.GetCertificateByEmail(accountID, email)
	if err != nil {
		return nil, "", fmt.Errorf("failed to look up certificate for %s: %w", email, err)
	}
	if cert == nil {
		return nil, "", fmt.Errorf("no S/MIME certificate for %s", email)
	}
	if cert.IsExpired {
		return nil, "", fmt.Errorf("S/MIME certificate for %s expired on %s", email, cert.NotAfter.Format("2006-01-02"))
	}
	return cert, chainPEM, nil
}

// GetDefaultCertificate returns the default signing certificate for an account
func (s *Store) GetDefaultCertificate(accountID string) (*Certificate, string, error) {
	cert := &Certificate{}
	var certChainPEM string

	err := s.db.QueryRow(`
		SELECT id, account_id, email, subject, issuer, serial_number,
			fingerprint, not_before, not_after, cert_chain_pem, is_default, created_at
		FROM smime_certificates
		WHERE account_id = ? AND is_default = 1`, accountID,
	).Scan(
		&cert.ID, &cert.AccountID, &cert.Email, &cert.Subject, &cert.Issuer,
		&cert.SerialNumber, &cert.Fingerprint, &cert.NotBefore, &cert.NotAfter,
		&certChainPEM, &cert.IsDefault, &cert.CreatedAt,
	)
	if err != nil {
		return nil, "", err
	}

	cert.IsExpired = time.Now().After(cert.NotAfter)
	cert.IsSelfSigned = cert.Subject == cert.Issuer
	return cert, certChainPEM, nil
}

// CacheSenderCert stores or updates a sender's public certificate from a signed message
func (s *Store) CacheSenderCert(email, certPEM string) error {
	// Parse the PEM to extract metadata
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		return fmt.Errorf("failed to decode PEM certificate")
	}

	fingerprint := fmt.Sprintf("%x", sha256.Sum256(block.Bytes))

	// Parse the certificate for metadata
	cert, err := parseCertificateFromPEM(certPEM)
	if err != nil {
		return fmt.Errorf("failed to parse certificate: %w", err)
	}

	id := uuid.New().String()
	now := time.Now()

	_, err = s.db.Exec(`
		INSERT INTO smime_sender_certs (id, email, subject, issuer, serial_number,
			fingerprint, not_before, not_after, cert_pem, collected_at, last_seen_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(fingerprint) DO UPDATE SET
			last_seen_at = excluded.last_seen_at`,
		id, email, cert.Subject.String(), cert.Issuer.String(),
		cert.SerialNumber.String(), fingerprint,
		cert.NotBefore, cert.NotAfter, certPEM, now, now,
	)
	return err
}

// GetSenderCerts returns cached public certificates for an email address
func (s *Store) GetSenderCerts(email string) ([]*SenderCert, error) {
	rows, err := s.db.Query(`
		SELECT id, email, subject, issuer, serial_number, fingerprint,
			not_before, not_after, collected_at, last_seen_at
		FROM smime_sender_certs WHERE email = ?
		ORDER BY last_seen_at DESC`, email,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var certs []*SenderCert
	for rows.Next() {
		cert := &SenderCert{}
		if err := rows.Scan(
			&cert.ID, &cert.Email, &cert.Subject, &cert.Issuer,
			&cert.SerialNumber, &cert.Fingerprint,
			&cert.NotBefore, &cert.NotAfter,
			&cert.CollectedAt, &cert.LastSeenAt,
		); err != nil {
			return nil, err
		}
		certs = append(certs, cert)
	}
	return certs, rows.Err()
}

// ListAllSenderCerts returns all cached sender certificates
func (s *Store) ListAllSenderCerts() ([]*SenderCert, error) {
	rows, err := s.db.Query(`
		SELECT id, email, subject, issuer, serial_number, fingerprint,
			not_before, not_after, collected_at, last_seen_at
		FROM smime_sender_certs
		ORDER BY last_seen_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var certs []*SenderCert
	for rows.Next() {
		cert := &SenderCert{}
		if err := rows.Scan(
			&cert.ID, &cert.Email, &cert.Subject, &cert.Issuer,
			&cert.SerialNumber, &cert.Fingerprint,
			&cert.NotBefore, &cert.NotAfter,
			&cert.CollectedAt, &cert.LastSeenAt,
		); err != nil {
			return nil, err
		}
		certs = append(certs, cert)
	}
	return certs, rows.Err()
}

// DeleteSenderCert removes a cached sender certificate
func (s *Store) DeleteSenderCert(id string) error {
	_, err := s.db.Exec("DELETE FROM smime_sender_certs WHERE id = ?", id)
	return err
}

// GetSenderCertPEM returns the PEM-encoded certificate for a sender cert
func (s *Store) GetSenderCertPEM(id string) (string, error) {
	var certPEM string
	err := s.db.QueryRow("SELECT cert_pem FROM smime_sender_certs WHERE id = ?", id).Scan(&certPEM)
	return certPEM, err
}

// UpdateMessageSMIMEStatus stores the S/MIME verification result for a message
func (s *Store) UpdateMessageSMIMEStatus(messageID string, result *SignatureResult) error {
	_, err := s.db.Exec(`
		UPDATE messages SET smime_status = ?, smime_signer_email = ?, smime_signer_subject = ?
		WHERE id = ?`,
		string(result.Status), result.SignerEmail, result.SignerName, messageID,
	)
	return err
}

// GetSignPolicy returns the S/MIME signing policy for an account
func (s *Store) GetSignPolicy(accountID string) (string, error) {
	var policy string
	err := s.db.QueryRow(
		"SELECT smime_sign_policy FROM accounts WHERE id = ?", accountID,
	).Scan(&policy)
	return policy, err
}

// SetSignPolicy updates the S/MIME signing policy for an account
func (s *Store) SetSignPolicy(accountID, policy string) error {
	_, err := s.db.Exec(
		"UPDATE accounts SET smime_sign_policy = ? WHERE id = ?", policy, accountID,
	)
	return err
}

// GetEncryptPolicy returns the S/MIME encryption policy for an account
func (s *Store) GetEncryptPolicy(accountID string) (string, error) {
	var policy string
	err := s.db.QueryRow(
		"SELECT smime_encrypt_policy FROM accounts WHERE id = ?", accountID,
	).Scan(&policy)
	return policy, err
}

// SetEncryptPolicy updates the S/MIME encryption policy for an account
func (s *Store) SetEncryptPolicy(accountID, policy string) error {
	_, err := s.db.Exec(
		"UPDATE accounts SET smime_encrypt_policy = ? WHERE id = ?", policy, accountID,
	)
	return err
}

// GetSenderCertPEMs returns PEM-encoded certificates for multiple email
// addresses (batch lookup for encryption). Returns a map of requested email
// -> certPEM for addresses that have a valid (non-expired) certificate:
// first a cached recipient certificate, matched case-insensitively, then one
// of the user's own certificates carrying the address (any account), so a Cc
// or Bcc to yourself encrypts to your own certificate instead of failing.
func (s *Store) GetSenderCertPEMs(emails []string) (map[string]string, error) {
	result := make(map[string]string)
	if len(emails) == 0 {
		return result, nil
	}

	now := time.Now()
	for _, email := range emails {
		want := strings.ToLower(strings.TrimSpace(email))
		var certPEM string
		var notAfter time.Time
		err := s.db.QueryRow(`
			SELECT cert_pem, not_after FROM smime_sender_certs
			WHERE LOWER(email) = ? ORDER BY last_seen_at DESC LIMIT 1`, want,
		).Scan(&certPEM, &notAfter)
		if err == nil && !now.After(notAfter) {
			result[email] = certPEM
			continue
		}
		// No valid cached certificate: fall back to an own certificate
		if own := s.ownCertPEM(want, now); own != "" {
			result[email] = own
		}
	}

	return result, nil
}

// ownCertPEM returns the certificate chain of the user's own, non-expired
// certificate for the lower-cased address; "" when none exists.
func (s *Store) ownCertPEM(want string, now time.Time) string {
	rows, err := s.db.Query(`
		SELECT cert_chain_pem, not_after FROM smime_certificates
		WHERE LOWER(email) = ? ORDER BY is_default DESC, not_after DESC`, want)
	if err != nil {
		return ""
	}
	defer rows.Close()
	for rows.Next() {
		var chainPEM string
		var notAfter time.Time
		if err := rows.Scan(&chainPEM, &notAfter); err != nil {
			return ""
		}
		if now.After(notAfter) {
			continue // An expired own certificate is not usable for encryption
		}
		return chainPEM
	}
	return ""
}

// ImportSenderCertFromFile imports a recipient certificate from PEM/DER file content
func (s *Store) ImportSenderCertFromFile(email string, certData []byte) error {
	// Try PEM first
	block, _ := pem.Decode(certData)
	var derBytes []byte
	if block != nil {
		derBytes = block.Bytes
	} else {
		// Assume DER
		derBytes = certData
	}

	cert, err := parseCertificateFromDER(derBytes)
	if err != nil {
		return fmt.Errorf("failed to parse certificate: %w", err)
	}

	// Encode to PEM for storage
	certPEM := string(pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: cert.Raw,
	}))

	return s.CacheSenderCert(email, certPEM)
}
