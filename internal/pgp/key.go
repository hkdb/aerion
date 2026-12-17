package pgp

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
	"github.com/ProtonMail/go-crypto/openpgp/packet"
)

// ParseArmoredKey parses an ASCII-armored PGP key (public or private)
func ParseArmoredKey(armored string) (openpgp.EntityList, error) {
	entities, err := openpgp.ReadArmoredKeyRing(strings.NewReader(armored))
	if err != nil {
		return nil, fmt.Errorf("failed to parse armored key: %w", err)
	}
	if len(entities) == 0 {
		return nil, fmt.Errorf("no keys found in armored data")
	}
	return entities, nil
}

// ParseBinaryKey parses a binary (non-armored) PGP key
func ParseBinaryKey(data []byte) (openpgp.EntityList, error) {
	entities, err := openpgp.ReadKeyRing(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to parse binary key: %w", err)
	}
	if len(entities) == 0 {
		return nil, fmt.Errorf("no keys found in binary data")
	}
	return entities, nil
}

// ParseKeyAuto auto-detects format and parses a PGP key from raw bytes.
// The format is decided by content, not by which parser fails, so an
// armored key that does not parse reports the armored error instead of a
// misleading "binary data" one (security report item 26).
func ParseKeyAuto(data []byte) (openpgp.EntityList, error) {
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("-----BEGIN PGP")) {
		return ParseArmoredKey(string(data))
	}
	return ParseBinaryKey(data)
}

// ExtractKeyMetadata extracts metadata from a PGP entity into a Key struct
func ExtractKeyMetadata(entity *openpgp.Entity) *Key {
	pk := entity.PrimaryKey

	key := &Key{
		KeyID:       fmt.Sprintf("%016X", pk.KeyId),
		Fingerprint: fmt.Sprintf("%X", pk.Fingerprint),
		Algorithm:   algorithmName(pk.PubKeyAlgo),
		KeySize:     keyBitLength(pk),
	}

	createdAt := pk.CreationTime
	key.CreatedAtKey = &createdAt

	// Addresses: entity.Identities is a map, so pick deterministically. The
	// user ID shown is the identity carrying the chosen address.
	key.Emails = KeyEmails(entity)
	key.Email = SignerEmail(entity, "")
	for _, ident := range entity.Identities {
		if key.UserID == "" {
			key.UserID = ident.Name
		}
		if ident.UserId != nil && strings.EqualFold(ident.UserId.Email, key.Email) {
			key.UserID = ident.Name
		}
		// Check expiration from self-signature
		if ident.SelfSignature != nil && ident.SelfSignature.KeyLifetimeSecs != nil {
			expiry := pk.CreationTime.Add(time.Duration(*ident.SelfSignature.KeyLifetimeSecs) * time.Second)
			key.ExpiresAtKey = &expiry
		}
	}

	// Check if key is expired
	key.IsExpired = IsKeyExpired(entity)

	// Check if entity has a private key
	key.HasPrivate = entity.PrivateKey != nil

	return key
}

// KeyFingerprint returns the hex fingerprint of a PGP entity
func KeyFingerprint(entity *openpgp.Entity) string {
	return fmt.Sprintf("%X", entity.PrimaryKey.Fingerprint)
}

// KeyEmails returns every email address carried by the entity's user IDs,
// lower-cased and sorted, so callers get a deterministic view of a key with
// several identities (entity.Identities is a map).
func KeyEmails(entity *openpgp.Entity) []string {
	seen := make(map[string]struct{})
	var emails []string
	for _, ident := range entity.Identities {
		if ident.UserId == nil || ident.UserId.Email == "" {
			continue
		}
		e := strings.ToLower(ident.UserId.Email)
		if _, dup := seen[e]; dup {
			continue
		}
		seen[e] = struct{}{}
		emails = append(emails, e)
	}
	sort.Strings(emails)
	return emails
}

// joinEmails / splitEmails map Key.Emails to the comma-joined column form.
func joinEmails(emails []string) string {
	return strings.Join(emails, ",")
}

func splitEmails(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.ToLower(strings.TrimSpace(p)); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// KeyHasEmail reports whether one of the entity's user IDs carries email.
func KeyHasEmail(entity *openpgp.Entity, email string) bool {
	want := strings.ToLower(strings.TrimSpace(email))
	for _, e := range KeyEmails(entity) {
		if e == want {
			return true
		}
	}
	return false
}

// EntityForEmail returns the first entity whose user IDs carry email, or
// nil when none does.
func EntityForEmail(entities openpgp.EntityList, email string) *openpgp.Entity {
	for _, entity := range entities {
		if KeyHasEmail(entity, email) {
			return entity
		}
	}
	return nil
}

// SignerEmail picks the address to show for a signing key: preferred when
// the key carries it, otherwise the first of the key's addresses in sorted
// order. Never depends on map iteration order.
func SignerEmail(entity *openpgp.Entity, preferred string) string {
	emails := KeyEmails(entity)
	if len(emails) == 0 {
		return ""
	}
	if preferred != "" && KeyHasEmail(entity, preferred) {
		return strings.ToLower(preferred)
	}
	return emails[0]
}

// ExtractEmailFromKey returns the entity's first email address in sorted
// order (deterministic), or "" when the key has none.
func ExtractEmailFromKey(entity *openpgp.Entity) string {
	return SignerEmail(entity, "")
}

// IsKeyExpired checks if a PGP entity's primary key is expired
func IsKeyExpired(entity *openpgp.Entity) bool {
	now := time.Now()
	for _, ident := range entity.Identities {
		if ident.SelfSignature != nil && ident.SelfSignature.KeyLifetimeSecs != nil {
			expiry := entity.PrimaryKey.CreationTime.Add(
				time.Duration(*ident.SelfSignature.KeyLifetimeSecs) * time.Second,
			)
			if now.After(expiry) {
				return true
			}
		}
		break
	}
	return false
}

// algorithmName returns a human-readable name for a public key algorithm
func algorithmName(algo packet.PublicKeyAlgorithm) string {
	switch algo {
	case packet.PubKeyAlgoRSA, packet.PubKeyAlgoRSASignOnly, packet.PubKeyAlgoRSAEncryptOnly:
		return "RSA"
	case packet.PubKeyAlgoDSA:
		return "DSA"
	case packet.PubKeyAlgoElGamal:
		return "ElGamal"
	case packet.PubKeyAlgoECDSA:
		return "ECDSA"
	case packet.PubKeyAlgoEdDSA:
		return "EdDSA"
	case packet.PubKeyAlgoECDH:
		return "ECDH"
	case packet.PubKeyAlgoX25519:
		return "X25519"
	case packet.PubKeyAlgoX448:
		return "X448"
	case packet.PubKeyAlgoEd25519:
		return "Ed25519"
	case packet.PubKeyAlgoEd448:
		return "Ed448"
	// Post-quantum hybrids (RFC 9980), named so a v6 key is at least
	// recognisable in the key list even where it cannot yet be used.
	case packet.PubKeyAlgoMldsa65Ed25519:
		return "ML-DSA-65+Ed25519"
	case packet.PubKeyAlgoMldsa87Ed448:
		return "ML-DSA-87+Ed448"
	case packet.PubKeyAlgoSlhdsaShake128s:
		return "SLH-DSA-SHAKE-128s"
	case packet.PubKeyAlgoSlhdsaShake128f:
		return "SLH-DSA-SHAKE-128f"
	case packet.PubKeyAlgoSlhdsaShake256s:
		return "SLH-DSA-SHAKE-256s"
	case packet.PubKeyAlgoMlkem768X25519:
		return "ML-KEM-768+X25519"
	case packet.PubKeyAlgoMlkem1024X448:
		return "ML-KEM-1024+X448"
	default:
		return fmt.Sprintf("Unknown(%d)", algo)
	}
}

// keyBitLength returns the bit length of a public key
func keyBitLength(pk *packet.PublicKey) int {
	bitLen, err := pk.BitLength()
	if err != nil {
		return 0
	}
	return int(bitLen)
}

// ArmorPublicKey exports a PGP entity's public key as ASCII-armored text
func ArmorPublicKey(entity *openpgp.Entity) (string, error) {
	var buf bytes.Buffer
	w, err := armor.Encode(&buf, "PGP PUBLIC KEY BLOCK", nil)
	if err != nil {
		return "", fmt.Errorf("failed to create armor writer: %w", err)
	}
	if err := entity.Serialize(w); err != nil {
		return "", fmt.Errorf("failed to serialize public key: %w", err)
	}
	if err := w.Close(); err != nil {
		return "", fmt.Errorf("failed to close armor writer: %w", err)
	}
	return buf.String(), nil
}

// ArmorPrivateKey exports a PGP entity's private key as ASCII-armored text
func ArmorPrivateKey(entity *openpgp.Entity) (string, error) {
	var buf bytes.Buffer
	w, err := armor.Encode(&buf, "PGP PRIVATE KEY BLOCK", nil)
	if err != nil {
		return "", fmt.Errorf("failed to create armor writer: %w", err)
	}
	if err := entity.SerializePrivate(w, nil); err != nil {
		return "", fmt.Errorf("failed to serialize private key: %w", err)
	}
	if err := w.Close(); err != nil {
		return "", fmt.Errorf("failed to close armor writer: %w", err)
	}
	return buf.String(), nil
}
