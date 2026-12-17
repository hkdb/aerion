package app

import (
	"github.com/hkdb/aerion/internal/certificate"
	"github.com/hkdb/aerion/internal/logging"
)

// ============================================================================
// Certificate Trust API - Exposed to frontend via Wails bindings
// ============================================================================

// AcceptCertificate accepts a certificate for the given hosts — the
// accepting account's IMAP and SMTP servers — and nothing else. Empty and
// duplicate hosts are skipped. If permanent is true, the trust is stored in
// the database; otherwise it lasts for the current session only.
func (a *App) AcceptCertificate(hosts []string, info certificate.CertificateInfo, permanent bool) error {
	log := logging.WithComponent("app.certificate")

	seen := make(map[string]struct{}, len(hosts))
	var accepted []string
	for _, host := range hosts {
		if host == "" {
			continue
		}
		if _, dup := seen[host]; dup {
			continue
		}
		seen[host] = struct{}{}
		if permanent {
			if err := a.certStore.AcceptPermanently(host, &info); err != nil {
				return err
			}
		}
		if !permanent {
			a.certStore.AcceptSession(host, info.Fingerprint)
		}
		accepted = append(accepted, host)
	}

	log.Info().
		Strs("hosts", accepted).
		Str("fingerprint", info.Fingerprint).
		Bool("permanent", permanent).
		Msg("Accepted certificate")
	return nil
}

// GetTrustedCertificates returns permanently trusted certificates for the given hosts
func (a *App) GetTrustedCertificates(hosts []string) ([]*certificate.CertificateInfo, error) {
	return a.certStore.GetByHosts(hosts)
}

// RemoveTrustedCertificate removes a certificate from the trust store by fingerprint
func (a *App) RemoveTrustedCertificate(fingerprint string) error {
	log := logging.WithComponent("app.certificate")
	log.Info().Str("fingerprint", fingerprint).Msg("Removing trusted certificate")
	return a.certStore.Remove(fingerprint)
}
