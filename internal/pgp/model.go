// Package pgp provides PGP/MIME signing, verification, encryption, and decryption for email messages
package pgp

import "time"

// SignatureStatus represents the PGP verification result
type SignatureStatus string

const (
	StatusNone       SignatureStatus = ""            // Not PGP
	StatusSigned     SignatureStatus = "signed"      // Valid signature, known key
	StatusInvalid    SignatureStatus = "invalid"     // Signature does not verify
	StatusUnknownKey SignatureStatus = "unknown_key" // Valid sig, no matching public key
	StatusExpiredKey SignatureStatus = "expired_key" // Valid sig, expired key
	StatusRevokedKey SignatureStatus = "revoked_key" // Valid sig, revoked key
	// StatusSignerMismatch is set by the viewer path when the signature is
	// valid but none of the signing key's addresses is the From address.
	StatusSignerMismatch SignatureStatus = "signer_mismatch"
)

// Key represents a user's imported PGP keypair
type Key struct {
	ID           string    `json:"id"`
	AccountID    string    `json:"accountId"`
	Email        string    `json:"email"`
	// Emails lists every address in the key's user IDs (lower-cased, sorted);
	// Email is the one shown for the account this row belongs to.
	Emails       []string  `json:"emails"`
	KeyID        string    `json:"keyId"`        // 16-hex short key ID
	Fingerprint  string    `json:"fingerprint"`  // 40-hex full fingerprint
	UserID       string    `json:"userId"`        // "Name <email>" from key
	Algorithm    string    `json:"algorithm"`
	KeySize      int       `json:"keySize"`
	CreatedAtKey *time.Time `json:"createdAtKey,omitempty"`
	ExpiresAtKey *time.Time `json:"expiresAtKey,omitempty"`
	IsDefault    bool      `json:"isDefault"`
	IsExpired    bool      `json:"isExpired"` // Computed, not stored
	HasPrivate   bool      `json:"hasPrivate"` // Computed, not stored
	CreatedAt    time.Time `json:"createdAt"`
}

// SenderKey represents a cached public key from a signed message sender or WKD lookup
type SenderKey struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	KeyID        string    `json:"keyId"`
	Fingerprint  string    `json:"fingerprint"`
	UserID       string    `json:"userId"`
	Algorithm    string    `json:"algorithm"`
	KeySize      int       `json:"keySize"`
	CreatedAtKey *time.Time `json:"createdAtKey,omitempty"`
	ExpiresAtKey *time.Time `json:"expiresAtKey,omitempty"`
	Source       string    `json:"source"` // "message", "wkd", "manual"
	CollectedAt  time.Time `json:"collectedAt"`
	LastSeenAt   time.Time `json:"lastSeenAt"`
	// AddressVerified is false when the key was found by a lookup for Email
	// but none of its user IDs carries that address; the user can trust it.
	AddressVerified bool `json:"addressVerified"`
}

// SignatureResult holds the verification result for a message
type SignatureResult struct {
	Status       SignatureStatus `json:"status"`
	SignerEmail  string          `json:"signerEmail"`
	SignerKeyID  string          `json:"signerKeyId"`
	ErrorMessage string          `json:"errorMessage,omitempty"`
	// SignerEmails lists every address on the signing key (sorted) so the
	// viewer can match the From address against all of them.
	SignerEmails []string `json:"signerEmails,omitempty"`
}

// KeyServer represents an HKP key server entry
type KeyServer struct {
	ID         int    `json:"id"`
	URL        string `json:"url"`
	OrderIndex int    `json:"orderIndex"`
}

// ImportResult holds the result of a PGP key import
type ImportResult struct {
	Key         *Key `json:"key"`
	HasPrivate  bool `json:"hasPrivate"`
	SubkeyCount int  `json:"subkeyCount"`
}
