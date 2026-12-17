package certificate

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"fmt"
	"net"
	"strings"
	"time"
)

// BuildTLSConfig returns a tls.Config that verifies certificates against
// the system CA pool first, then the (host, fingerprint) trust store for
// this host, and returns a CertificateError if the certificate is still
// untrusted.
func BuildTLSConfig(host string, store *Store) *tls.Config {
	return &tls.Config{
		ServerName:         host,
		InsecureSkipVerify: true,
		VerifyPeerCertificate: func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			if len(rawCerts) == 0 {
				return fmt.Errorf("no certificates presented")
			}

			// Parse the leaf certificate
			cert, err := x509.ParseCertificate(rawCerts[0])
			if err != nil {
				return fmt.Errorf("failed to parse certificate: %w", err)
			}

			// Try system CA verification first
			systemErr := verifyWithSystemCAs(cert, host, rawCerts)
			if systemErr == nil {
				return nil // System CAs trust this cert
			}

			// Check our trust store for this host
			fingerprint := Fingerprint(rawCerts[0])
			if store != nil && store.IsTrusted(host, fingerprint) {
				return nil // We trust this cert
			}

			// Not trusted - return structured error
			info := ExtractCertInfo(rawCerts[0], systemErr)
			return &Error{
				Info:   info,
				Reason: info.ErrorReason,
			}
		},
	}
}

// DialTLSContext returns an http.Transport.DialTLSContext for a transport
// shared across many hosts (the CardDAV/CalDAV clients and the extension
// auth broker). Each connection is verified with BuildTLSConfig for the host
// taken from the dial address, so the system-CA check gets the real name
// (or IP, matched against IP SANs) and the trust store is keyed by the same
// host the user accepts. A shared tls.Config verifying in VerifyConnection
// cannot do this: ConnectionState.ServerName is the SNI value, which Go
// leaves empty for IP literals, and an empty name disables x509's hostname
// check altogether (security report item 14).
//
// NextProtos advertises h2 so the cloned DefaultTransport keeps negotiating
// HTTP/2 the way it did with a shared config.
func DialTLSContext(store *Store) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, _, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, fmt.Errorf("invalid TLS dial address %q: %w", addr, err)
		}
		cfg := BuildTLSConfig(host, store)
		cfg.NextProtos = []string{"h2", "http/1.1"}
		d := &tls.Dialer{
			NetDialer: &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second},
			Config:    cfg,
		}
		return d.DialContext(ctx, network, addr)
	}
}

// verifyWithSystemCAs attempts to verify the certificate chain using system CAs
func verifyWithSystemCAs(cert *x509.Certificate, host string, rawCerts [][]byte) error {
	roots, err := x509.SystemCertPool()
	if err != nil {
		return fmt.Errorf("failed to load system cert pool: %w", err)
	}

	// Build intermediates pool from the rest of the chain
	intermediates := x509.NewCertPool()
	for _, rawCert := range rawCerts[1:] {
		intermediateCert, err := x509.ParseCertificate(rawCert)
		if err != nil {
			continue
		}
		intermediates.AddCert(intermediateCert)
	}

	_, err = cert.Verify(x509.VerifyOptions{
		Roots:         roots,
		Intermediates: intermediates,
		DNSName:       host,
	})
	return err
}

// Fingerprint returns the SHA-256 fingerprint of a DER-encoded certificate
func Fingerprint(derCert []byte) string {
	hash := sha256.Sum256(derCert)
	return hex.EncodeToString(hash[:])
}

// FormatFingerprint formats a hex fingerprint with colon separators for display
func FormatFingerprint(fp string) string {
	var parts []string
	for i := 0; i < len(fp); i += 2 {
		end := i + 2
		if end > len(fp) {
			end = len(fp)
		}
		parts = append(parts, strings.ToUpper(fp[i:end]))
	}
	return strings.Join(parts, ":")
}

// ExtractCertInfo parses a DER-encoded certificate into display-friendly info
func ExtractCertInfo(rawCert []byte, verifyErr error) *CertificateInfo {
	cert, err := x509.ParseCertificate(rawCert)
	if err != nil {
		return &CertificateInfo{
			Fingerprint: Fingerprint(rawCert),
			ErrorReason: "failed to parse certificate",
		}
	}

	info := &CertificateInfo{
		Subject:     formatDN(cert.Subject.CommonName, cert.Subject.Organization),
		Issuer:      formatDN(cert.Issuer.CommonName, cert.Issuer.Organization),
		Fingerprint: Fingerprint(rawCert),
		NotBefore:   cert.NotBefore.Format(time.RFC3339),
		NotAfter:    cert.NotAfter.Format(time.RFC3339),
		DNSNames:    cert.DNSNames,
		IsExpired:   time.Now().After(cert.NotAfter),
		ErrorReason: classifyError(verifyErr),
	}

	return info
}

// formatDN formats a distinguished name for display
func formatDN(cn string, org []string) string {
	if cn == "" && len(org) == 0 {
		return "(unknown)"
	}
	if cn != "" && len(org) > 0 {
		return fmt.Sprintf("%s (%s)", cn, org[0])
	}
	if cn != "" {
		return cn
	}
	return org[0]
}

// classifyError returns a human-readable reason for the verification failure
func classifyError(err error) string {
	if err == nil {
		return "unknown error"
	}

	errStr := err.Error()
	switch {
	case strings.Contains(errStr, "signed by unknown authority"):
		return "self-signed or unknown certificate authority"
	case strings.Contains(errStr, "certificate has expired"):
		return "certificate has expired"
	case strings.Contains(errStr, "not valid"):
		return "certificate is not yet valid"
	case strings.Contains(errStr, "doesn't contain any IP SANs") ||
		strings.Contains(errStr, "cannot validate certificate"):
		return "certificate name mismatch"
	default:
		return errStr
	}
}
