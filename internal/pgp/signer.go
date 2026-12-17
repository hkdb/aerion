package pgp

import (
	"bytes"
	"crypto/rand"
	"fmt"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
	"github.com/hkdb/aerion/internal/credentials"
	"github.com/rs/zerolog"
)

// Signer handles PGP/MIME signing (RFC 3156)
type Signer struct {
	store     *Store
	credStore *credentials.Store
	log       zerolog.Logger
}

// NewSigner creates a new PGP signer
func NewSigner(store *Store, credStore *credentials.Store, log zerolog.Logger) *Signer {
	return &Signer{
		store:     store,
		credStore: credStore,
		log:       log,
	}
}

// SignMessage wraps a raw RFC 822 message in a PGP/MIME multipart/signed structure.
// fromEmail selects the sending identity's key (no default fallback).
// willEncrypt must be true when the caller encrypts the result afterwards:
// the signed part then sits inside an encrypted envelope and must not claim
// RFC 9788 hp="clear" (headers protected but not encrypted).
func (s *Signer) SignMessage(accountID, fromEmail string, rawMsg []byte, willEncrypt bool) ([]byte, error) {
	// The sending identity's own key, valid now — no default fallback
	key, _, err := s.store.IdentityKey(accountID, fromEmail)
	if err != nil {
		return nil, err
	}

	// Get the private key
	armoredPrivate, err := s.credStore.GetPGPPrivateKey(key.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PGP private key: %w", err)
	}

	// Parse the private key
	entities, err := ParseArmoredKey(string(armoredPrivate))
	if err != nil {
		return nil, fmt.Errorf("failed to parse PGP private key: %w", err)
	}

	entity := entities[0]

	// Split the raw message into headers and body
	headerEnd := bytes.Index(rawMsg, []byte("\r\n\r\n"))
	if headerEnd == -1 {
		headerEnd = bytes.Index(rawMsg, []byte("\n\n"))
		if headerEnd == -1 {
			return nil, fmt.Errorf("failed to find header/body boundary")
		}
	}

	originalHeaders := rawMsg[:headerEnd]
	var bodyStart int
	if bytes.HasPrefix(rawMsg[headerEnd:], []byte("\r\n\r\n")) {
		bodyStart = headerEnd + 4
	} else {
		bodyStart = headerEnd + 2
	}
	originalBody := rawMsg[bodyStart:]

	// Extract the original Content-Type from headers
	originalContentType := extractHeader(originalHeaders, "Content-Type")
	if originalContentType == "" {
		originalContentType = "text/plain; charset=utf-8"
	}

	// Extract Content-Transfer-Encoding if present
	originalCTE := extractHeader(originalHeaders, "Content-Transfer-Encoding")

	// Build the inner body part: the original content with its Content-Type,
	// preceded by copies of the user-facing headers so Subject, From, To…
	// are covered by the signature (protected-headers v1, #174)
	innerPartBytes := buildProtectedPart(originalHeaders, originalContentType, originalCTE, originalBody, !willEncrypt)

	// Create the detached PGP signature
	var sigBuf bytes.Buffer
	armorWriter, err := armor.Encode(&sigBuf, "PGP SIGNATURE", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create armor writer: %w", err)
	}

	if err := openpgp.DetachSignText(armorWriter, entity, bytes.NewReader(innerPartBytes), nil); err != nil {
		return nil, fmt.Errorf("failed to create detached signature: %w", err)
	}
	if err := armorWriter.Close(); err != nil {
		return nil, fmt.Errorf("failed to close armor writer: %w", err)
	}

	// Build the multipart/signed message
	boundary, err := generateBoundary()
	if err != nil {
		return nil, err
	}
	var result bytes.Buffer

	// Write non-content headers from the original message
	writeOuterHeaders(&result, originalHeaders, false)

	// Write the multipart/signed Content-Type header (RFC 3156)
	result.WriteString("Content-Type: multipart/signed;\r\n")
	result.WriteString("\tprotocol=\"application/pgp-signature\";\r\n")
	result.WriteString("\tmicalg=pgp-sha256;\r\n")
	result.WriteString(fmt.Sprintf("\tboundary=\"%s\"\r\n", boundary))
	result.WriteString("\r\n")

	// First part: the exact bytes that were signed
	result.WriteString("--" + boundary + "\r\n")
	result.Write(innerPartBytes)
	result.WriteString("\r\n")

	// Second part: the detached PGP signature
	result.WriteString("--" + boundary + "\r\n")
	result.WriteString("Content-Type: application/pgp-signature; name=\"signature.asc\"\r\n")
	result.WriteString("Content-Disposition: attachment; filename=\"signature.asc\"\r\n")
	result.WriteString("Content-Description: OpenPGP digital signature\r\n")
	result.WriteString("\r\n")
	result.Write(sigBuf.Bytes())
	result.WriteString("\r\n")

	// Closing boundary
	result.WriteString("--" + boundary + "--\r\n")

	return result.Bytes(), nil
}

// generateBoundary creates a random MIME boundary string
func generateBoundary() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("failed to generate boundary: %w", err)
	}
	return fmt.Sprintf("----=_pgp_%x", buf), nil
}
