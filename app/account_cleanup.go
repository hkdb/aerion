package app

import (
	"strings"

	"github.com/hkdb/aerion/internal/credentials"
	"github.com/hkdb/aerion/internal/logging"
	"github.com/hkdb/aerion/internal/oauth2"
)

// oauthGrant is one provider grant to revoke: the provider config to call
// and the tokens that identify the grant.
type oauthGrant struct {
	cfg    oauth2.ProviderConfig
	tokens *credentials.OAuthTokens
	what   string // log label
}

// accountSecrets is what an account owns outside its cascading DB rows:
// provider grants to end, and keyring entries keyed by rows that vanish with
// the account. Snapshotted before accountStore.Delete and purged after, so
// the DB stays the source of truth while nothing is left behind in the
// keyring (security report item 20).
type accountSecrets struct {
	grants       []oauthGrant // mail grant + extension-slot grants
	slotIDs      []string     // every client_config_id with tokens
	pgpKeyIDs    []string
	smimeCertIDs []string
}

// snapshotAccountSecrets collects the account's grants and secret IDs while
// their rows still exist. Partial failures are logged and skipped — the
// account removal itself never depends on this.
func (a *App) snapshotAccountSecrets(accountID string) accountSecrets {
	log := logging.WithComponent("app")
	var s accountSecrets

	if g, ok := a.mailGrant(accountID); ok {
		s.grants = append(s.grants, g)
	}

	slotIDs, err := a.credStore.ListOAuthClientConfigIDs(accountID)
	if err != nil {
		log.Warn().Err(err).Str("account_id", accountID).Msg("Failed to list OAuth slots for removal")
	}
	s.slotIDs = slotIDs
	for _, id := range slotIDs {
		// Mail slots share the account grant collected above
		if strings.HasSuffix(id, "-mail") {
			continue
		}
		tokens, terr := a.credStore.GetOAuthTokensForClientConfig(accountID, id)
		if terr != nil || tokens == nil {
			continue
		}
		cfg, cerr := oauth2.GetProviderForClientConfig(id)
		if cerr != nil {
			log.Debug().Err(cerr).Str("client_config_id", id).Msg("Cannot resolve provider for slot; tokens will be deleted without revocation")
			continue
		}
		s.grants = append(s.grants, oauthGrant{cfg: cfg, tokens: tokens, what: "account " + accountID + " slot " + id})
	}

	keys, err := a.pgpStore.ListKeys(accountID)
	if err != nil {
		log.Warn().Err(err).Str("account_id", accountID).Msg("Failed to list PGP keys for removal")
	}
	for _, k := range keys {
		s.pgpKeyIDs = append(s.pgpKeyIDs, k.ID)
	}

	certs, err := a.smimeStore.ListCertificates(accountID)
	if err != nil {
		log.Warn().Err(err).Str("account_id", accountID).Msg("Failed to list S/MIME certificates for removal")
	}
	for _, c := range certs {
		s.smimeCertIDs = append(s.smimeCertIDs, c.ID)
	}

	return s
}

// mailGrant resolves the provider config and tokens of the account's mail
// grant, so it can be revoked after the account row is gone.
func (a *App) mailGrant(accountID string) (oauthGrant, bool) {
	provider, err := a.credStore.GetOAuthProvider(accountID)
	if err != nil || provider == "" {
		return oauthGrant{}, false // not an OAuth account
	}
	tokens, err := a.credStore.GetOAuthTokens(accountID)
	if err != nil || tokens == nil {
		return oauthGrant{}, false
	}

	var cfg oauth2.ProviderConfig
	switch provider {
	case customOAuthProviderName:
		stored, ok, cerr := a.credStore.GetCustomOAuthProvider(accountID)
		if cerr != nil || !ok {
			return oauthGrant{}, false
		}
		cfg = oauth2.CustomProviderConfig(stored.AuthURL, stored.TokenURL, stored.UserinfoEndpoint, stored.Scopes, stored.ClientID, stored.ClientSecret, stored.Issuer, stored.RevocationEndpoint)
	default:
		pc, perr := oauth2.GetProvider(provider)
		if perr != nil {
			return oauthGrant{}, false
		}
		cfg = pc
	}
	return oauthGrant{cfg: cfg, tokens: tokens, what: "account " + accountID}, true
}

// purgeAccountSecrets ends every grant at its provider and removes the
// account's credentials and keyring entries, using the snapshot taken
// before the account row was deleted.
func (a *App) purgeAccountSecrets(accountID string, s accountSecrets) {
	log := logging.WithComponent("app")

	for _, g := range s.grants {
		a.revokeTokens(g.cfg, g.tokens, g.what)
	}

	if err := a.credStore.DeleteAllCredentials(accountID); err != nil {
		log.Warn().Err(err).Str("account_id", accountID).Msg("Failed to delete credentials")
	}
	for _, id := range s.slotIDs {
		if err := a.credStore.DeleteOAuthTokensForClientConfig(accountID, id); err != nil {
			log.Warn().Err(err).Str("client_config_id", id).Msg("Failed to delete slot tokens")
		}
	}
	for _, id := range s.pgpKeyIDs {
		_ = a.credStore.DeletePGPPrivateKey(id)
	}
	for _, id := range s.smimeCertIDs {
		_ = a.credStore.DeleteSMIMEPrivateKey(id)
	}
}
