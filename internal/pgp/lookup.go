package pgp

import (
	"github.com/hkdb/aerion/internal/logging"
)

// LookupKeyResult contains the result of a unified key lookup.
type LookupKeyResult struct {
	Armored string
	Source  string // "wkd" or "hkp"
	// AddressMatch is false when the key does not carry the looked-up
	// address in any user ID (possible with substring-matching key servers).
	AddressMatch bool
}

// LookupKey performs a cascading key lookup: WKD first, then HKP key servers.
// Returns nil if neither method found a key.
func LookupKey(email string, hkpServers []string) (*LookupKeyResult, error) {
	log := logging.WithComponent("pgp.lookup")

	// Try WKD first (more authoritative — hosted by recipient's domain)
	armored, match, err := LookupWKD(email)
	if err != nil {
		log.Debug().Err(err).Str("email", email).Msg("WKD lookup failed, trying HKP")
	}
	if armored != "" {
		return &LookupKeyResult{Armored: armored, Source: "wkd", AddressMatch: match}, nil
	}

	// Fall back to HKP key servers
	armored, match, err = LookupHKP(email, hkpServers)
	if err != nil {
		log.Debug().Err(err).Str("email", email).Msg("HKP lookup failed")
		return nil, err
	}
	if armored != "" {
		if !match {
			log.Info().Str("email", email).Msg("HKP returned a key that does not carry the requested address")
		}
		return &LookupKeyResult{Armored: armored, Source: "hkp", AddressMatch: match}, nil
	}

	return nil, nil
}
