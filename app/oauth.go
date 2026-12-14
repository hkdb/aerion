package app

import (
	"errors"
	"fmt"
	"time"

	"github.com/hkdb/aerion/internal/account"
	"github.com/hkdb/aerion/internal/credentials"
	"github.com/hkdb/aerion/internal/imap"
	"github.com/hkdb/aerion/internal/logging"
	"github.com/hkdb/aerion/internal/oauth2"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// OAuthStatus represents the OAuth status for an account
type OAuthStatus struct {
	IsOAuth     bool      `json:"isOAuth"`     // Whether the account uses OAuth
	Provider    string    `json:"provider"`    // OAuth provider name (google, microsoft)
	Email       string    `json:"email"`       // Authenticated email address
	ExpiresAt   time.Time `json:"expiresAt"`   // Token expiry time
	IsExpired   bool      `json:"isExpired"`   // Whether the token has expired
	NeedsReauth bool      `json:"needsReauth"` // Whether re-authorization is required
}

// customOAuthProviderName is the oauth_tokens.provider value used for generic IMAP
// accounts that authenticate via a user-supplied ("bring your own app") OAuth provider.
// oauth2.GetProvider rejects it on purpose — the refresh and reauth paths rebuild the
// provider config from credentials.Store.GetCustomOAuthProvider instead.
const customOAuthProviderName = "custom"

// ============================================================================
// OAuth2 API - Exposed to frontend via Wails bindings
// ============================================================================

// StartOAuthFlow initiates the OAuth2 authorization flow for a provider.
// Opens the system browser with the authorization URL and waits for callback.
// Emits events: oauth:started, oauth:success, oauth:error
func (a *App) StartOAuthFlow(provider string) error {
	log := logging.WithComponent("app.oauth")

	// Check if provider is configured
	if !oauth2.IsProviderConfigured(provider) {
		return fmt.Errorf("OAuth provider %s is not configured", provider)
	}

	log.Info().Str("provider", provider).Msg("Starting OAuth flow")

	// Start the OAuth flow
	authURL, err := a.oauth2Manager.StartAuthFlow(a.ctx, provider)
	if err != nil {
		wailsRuntime.EventsEmit(a.ctx, "oauth:error", map[string]interface{}{
			"provider": provider,
			"error":    err.Error(),
		})
		return fmt.Errorf("failed to start OAuth flow: %w", err)
	}

	// Emit started event with the auth URL so the frontend can show a
	// "Copy link" fallback affordance for users whose browser fails to open.
	wailsRuntime.EventsEmit(a.ctx, "oauth:started", map[string]interface{}{
		"provider": provider,
		"authURL":  authURL,
	})

	// Wait for callback in background — started BEFORE the browser launch so
	// a slow or blocking launch never delays reading the callback.
	go func() {
		defer recoverPanic("app.oauth", "OAuth callback")
		tokens, email, err := a.oauth2Manager.WaitForCallback(a.ctx)
		if err != nil {
			log.Error().Err(err).Str("provider", provider).Msg("OAuth callback failed")
			wailsRuntime.EventsEmit(a.ctx, "oauth:error", map[string]interface{}{
				"provider": provider,
				"error":    err.Error(),
			})
			return
		}

		// Store tokens temporarily for account creation
		a.pendingOAuthTokens = tokens
		a.pendingOAuthEmail = email
		a.pendingOAuthStableID = oauth2.ExtractStableSubjectFromIDToken(tokens.IDToken)

		log.Info().
			Str("provider", provider).
			Str("email", email).
			Msg("OAuth flow completed successfully")

		// Emit success event with tokens info (frontend will handle account creation)
		wailsRuntime.EventsEmit(a.ctx, "oauth:success", map[string]interface{}{
			"provider":  provider,
			"email":     email,
			"expiresIn": tokens.ExpiresIn,
		})
	}()

	a.openAuthURL(authURL)
	return nil
}

// openAuthURL hands the authorization URL to the system browser through the
// same hardened, non-blocking opener every external link uses (OpenURL:
// portal first, then xdg-open/open started without waiting). Wails'
// BrowserOpenURL runs xdg-open synchronously, which on some desktops blocks
// until a freshly started browser exits — leaving the flow parked on
// "Authorizing…" until the user closes the browser. Failure is logged; the
// frontend offers Copy Link for that case.
func (a *App) openAuthURL(authURL string) {
	if err := a.OpenURL(authURL); err != nil {
		log := logging.WithComponent("app.oauth")
		log.Warn().Err(err).Msg("Failed to open the browser for OAuth; user can copy the link")
	}
}

// CompleteOAuthAccountSetup completes account setup after successful OAuth flow.
// This should be called by the frontend after receiving oauth:success event.
// It creates the account and saves the OAuth tokens from the completed flow.
// persistOAuthStableID captures the stable account identity (Microsoft oid+tid)
// from a mail OAuth ID token and stores it on the account, so incremental consent
// (calendar/contacts) validates grants against an immutable identity instead of
// the mutable email claim (#337/#328). Best-effort — logs on failure, no-op for
// providers without oid+tid (e.g. Google).
func (a *App) persistOAuthStableID(accountID string, tokens *oauth2.TokenResponse) {
	if tokens == nil {
		return
	}
	stableID := oauth2.ExtractStableSubjectFromIDToken(tokens.IDToken)
	if stableID == "" {
		return
	}
	if err := a.accountStore.SetOAuthStableID(accountID, stableID); err != nil {
		log := logging.WithComponent("app.oauth")
		log.Warn().Err(err).Str("accountID", accountID).Msg("Failed to persist OAuth stable identity")
	}
}

func (a *App) CompleteOAuthAccountSetup(provider, email, accountName, displayName, color string) (*account.Account, error) {
	log := logging.WithComponent("app.oauth")

	log.Info().
		Str("provider", provider).
		Str("email", email).
		Str("name", accountName).
		Msg("Completing OAuth account setup")

	// Check that we have pending tokens from the OAuth flow
	if a.pendingOAuthTokens == nil {
		return nil, fmt.Errorf("no pending OAuth tokens - please complete the sign-in process first")
	}

	// Verify the email matches
	if a.pendingOAuthEmail != "" && a.pendingOAuthEmail != email {
		log.Warn().
			Str("expected", a.pendingOAuthEmail).
			Str("provided", email).
			Msg("OAuth email mismatch, using provided email")
	}

	// Get provider config for IMAP/SMTP settings
	providerConfig, err := oauth2.GetProvider(provider)
	if err != nil {
		return nil, fmt.Errorf("unknown provider: %w", err)
	}

	// Build account config based on provider
	var config account.AccountConfig
	switch provider {
	case "google":
		config = account.AccountConfig{
			Name:           accountName,
			DisplayName:    displayName,
			Color:          color,
			Email:          email,
			Username:       email,
			AuthType:       account.AuthOAuth2,
			IMAPHost:       "imap.gmail.com",
			IMAPPort:       993,
			IMAPSecurity:   account.SecurityTLS,
			SMTPHost:       "smtp.gmail.com",
			SMTPPort:       587,
			SMTPSecurity:   account.SecurityStartTLS,
			SyncPeriodDays: 180,
			SyncInterval:   30,
		}
	case "microsoft":
		config = account.AccountConfig{
			Name:           accountName,
			DisplayName:    displayName,
			Color:          color,
			Email:          email,
			Username:       email,
			AuthType:       account.AuthOAuth2,
			IMAPHost:       "outlook.office365.com",
			IMAPPort:       993,
			IMAPSecurity:   account.SecurityTLS,
			SMTPHost:       "smtp.office365.com",
			SMTPPort:       587,
			SMTPSecurity:   account.SecurityStartTLS,
			SyncPeriodDays: 180,
			SyncInterval:   30,
		}
	default:
		return nil, fmt.Errorf("unsupported OAuth provider: %s", provider)
	}

	// Create the account
	acc, err := a.accountStore.Create(&config)
	if err != nil {
		log.Error().Err(err).Str("email", email).Str("provider", provider).Msg("Failed to create account")
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	// Calculate token expiry
	expiresAt := time.Now().Add(time.Duration(a.pendingOAuthTokens.ExpiresIn) * time.Second)

	// Save OAuth tokens
	tokens := &credentials.OAuthTokens{
		Provider:     provider,
		AccessToken:  a.pendingOAuthTokens.AccessToken,
		RefreshToken: a.pendingOAuthTokens.RefreshToken,
		ExpiresAt:    expiresAt,
		Scopes:       providerConfig.Scopes,
	}

	log.Debug().
		Str("accountID", acc.ID).
		Str("provider", provider).
		Int("accessTokenLen", len(tokens.AccessToken)).
		Int("refreshTokenLen", len(tokens.RefreshToken)).
		Time("expiresAt", expiresAt).
		Strs("scopes", tokens.Scopes).
		Msg("Saving OAuth tokens")

	if err := a.credStore.SetOAuthTokens(acc.ID, tokens); err != nil {
		// Rollback: delete the account if we can't save tokens
		log.Error().Err(err).Str("accountID", acc.ID).Msg("Failed to save OAuth tokens, rolling back account creation")
		if delErr := a.accountStore.Delete(acc.ID); delErr != nil {
			log.Warn().Err(delErr).Str("accountID", acc.ID).Msg("Failed to roll back account after token save failure")
		}
		return nil, fmt.Errorf("failed to save OAuth tokens: %w", err)
	}

	log.Info().Str("accountID", acc.ID).Msg("OAuth tokens saved successfully")

	// Capture the stable account identity (oid+tid) for incremental-consent validation.
	a.persistOAuthStableID(acc.ID, a.pendingOAuthTokens)

	// Clear pending tokens
	a.pendingOAuthTokens = nil
	a.pendingOAuthEmail = ""
	a.pendingOAuthStableID = ""

	log.Info().
		Str("accountID", acc.ID).
		Str("email", email).
		Str("provider", provider).
		Time("tokenExpiry", expiresAt).
		Msg("OAuth account created and tokens saved successfully")

	// Scale database connection pool for new account
	a.updateDBConnectionPool()

	return acc, nil
}

// StartCustomOAuthFlow initiates an OAuth2 authorization flow for a user-supplied
// ("bring your own app") provider — used when adding a generic IMAP account with OAuth.
// Aerion ships no credentials for custom providers, so the caller passes the
// authorization + token endpoints, scopes, and client credentials. Emits the same
// oauth:started / oauth:success / oauth:error events as StartOAuthFlow, so the frontend
// reuses its existing OAuth UI. On success, CompleteCustomOAuthAccountSetup persists the
// provider config (stashed here) for later refresh/reauth.
func (a *App) StartCustomOAuthFlow(authURL, tokenURL, userinfoURL string, scopes []string, clientID, clientSecret string) error {
	if authURL == "" || tokenURL == "" || clientID == "" {
		return fmt.Errorf("custom OAuth requires authorization URL, token URL, and client ID")
	}

	provider := &oauth2.ProviderConfig{
		Name:             customOAuthProviderName,
		DisplayName:      "Custom",
		AuthURL:          authURL,
		TokenURL:         tokenURL,
		UserinfoEndpoint: userinfoURL,
		Scopes:           scopes,
		ClientID:         clientID,
		ClientSecret:     clientSecret,
	}
	// Recover issuer + revocation endpoint from the discovery document the
	// frontend fetched for these endpoints (item 16). Manually entered
	// endpoints have none: the issuer check is skipped and nothing is revoked.
	a.discoveredOIDCMu.Lock()
	if doc, ok := a.discoveredOIDC[tokenURL]; ok {
		provider.Issuer = doc.Issuer
		provider.RevocationEndpoint = doc.RevocationEndpoint
	}
	a.discoveredOIDCMu.Unlock()

	return a.startCustomOAuthFlow(provider)
}

// startCustomOAuthFlow runs the browser flow for a fully built custom
// provider; shared by the binding above and ReauthorizeAccount.
func (a *App) startCustomOAuthFlow(provider *oauth2.ProviderConfig) error {
	log := logging.WithComponent("app.oauth")
	a.pendingCustomProvider = provider

	log.Info().Str("provider", customOAuthProviderName).Msg("Starting custom OAuth flow")

	authRedirectURL, err := a.oauth2Manager.StartAuthFlowWithProvider(a.ctx, provider)
	if err != nil {
		a.pendingCustomProvider = nil
		wailsRuntime.EventsEmit(a.ctx, "oauth:error", map[string]interface{}{
			"provider": customOAuthProviderName,
			"error":    err.Error(),
		})
		return fmt.Errorf("failed to start custom OAuth flow: %w", err)
	}

	wailsRuntime.EventsEmit(a.ctx, "oauth:started", map[string]interface{}{
		"provider": customOAuthProviderName,
		"authURL":  authRedirectURL,
	})

	// Wait for callback in background (started before the browser launch; see
	// openAuthURL). For custom providers the userinfo lookup is unsupported, so
	// email comes back empty (non-fatal) — the frontend uses the email/username
	// the user entered for the IMAP account.
	go func() {
		defer recoverPanic("app.oauth", "Custom OAuth callback")
		tokens, email, err := a.oauth2Manager.WaitForCallback(a.ctx)
		if err != nil {
			log.Error().Err(err).Str("provider", customOAuthProviderName).Msg("Custom OAuth callback failed")
			wailsRuntime.EventsEmit(a.ctx, "oauth:error", map[string]interface{}{
				"provider": customOAuthProviderName,
				"error":    err.Error(),
			})
			return
		}

		a.pendingOAuthTokens = tokens
		a.pendingOAuthEmail = email
		a.pendingOAuthStableID = oauth2.ExtractStableSubjectFromIDToken(tokens.IDToken)

		log.Info().
			Str("provider", customOAuthProviderName).
			Str("email", email).
			Msg("Custom OAuth flow completed successfully")

		wailsRuntime.EventsEmit(a.ctx, "oauth:success", map[string]interface{}{
			"provider":  customOAuthProviderName,
			"email":     email,
			"expiresIn": tokens.ExpiresIn,
		})
	}()

	a.openAuthURL(authRedirectURL)
	return nil
}

// OIDCDiscoveryResult is the Wails-facing shape returned by DiscoverOAuthProvider.
// camelCase JSON mirrors the rest of the app surface (e.g. OAuthStatus).
type OIDCDiscoveryResult struct {
	AuthorizationEndpoint string `json:"authorizationEndpoint"`
	TokenEndpoint         string `json:"tokenEndpoint"`
	UserinfoEndpoint      string `json:"userinfoEndpoint"`
}

// DiscoverOAuthProvider runs OIDC/OAuth Authorization Server Metadata discovery against
// a user-supplied issuer URL and returns the resolved endpoints. The frontend uses this
// to auto-fill the authorization/token/userinfo endpoints when adding a generic IMAP
// account with OAuth, so the user only enters the issuer URL and client credentials.
func (a *App) DiscoverOAuthProvider(issuerURL string) (*OIDCDiscoveryResult, error) {
	doc, err := oauth2.DiscoverOIDC(a.ctx, issuerURL)
	if err != nil {
		return nil, err
	}
	a.discoveredOIDCMu.Lock()
	if a.discoveredOIDC == nil {
		a.discoveredOIDC = make(map[string]oauth2.OIDCDiscovery)
	}
	a.discoveredOIDC[doc.TokenEndpoint] = doc
	a.discoveredOIDCMu.Unlock()
	return &OIDCDiscoveryResult{
		AuthorizationEndpoint: doc.AuthorizationEndpoint,
		TokenEndpoint:         doc.TokenEndpoint,
		UserinfoEndpoint:      doc.UserinfoEndpoint,
	}, nil
}

// CompleteCustomOAuthAccountSetup creates a generic IMAP account that authenticates via a
// user-supplied OAuth provider, after a successful StartCustomOAuthFlow. The frontend
// passes the same AccountConfig as a manual IMAP add (real IMAP/SMTP host/port/security,
// username, email); this method forces AuthOAuth2, saves the pending tokens under the
// "custom" provider, and persists the provider config so token refresh and
// re-authorization keep working.
func (a *App) CompleteCustomOAuthAccountSetup(config account.AccountConfig) (*account.Account, error) {
	log := logging.WithComponent("app.oauth")

	if a.pendingOAuthTokens == nil {
		return nil, fmt.Errorf("no pending OAuth tokens - please complete the sign-in process first")
	}
	if a.pendingCustomProvider == nil {
		return nil, fmt.Errorf("no pending custom OAuth provider - please restart the sign-in process")
	}
	provider := a.pendingCustomProvider

	config.AuthType = account.AuthOAuth2

	acc, err := a.accountStore.Create(&config)
	if err != nil {
		log.Error().Err(err).Str("email", config.Email).Msg("Failed to create account")
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	expiresAt := time.Now().Add(time.Duration(a.pendingOAuthTokens.ExpiresIn) * time.Second)
	tokens := &credentials.OAuthTokens{
		Provider:     customOAuthProviderName,
		AccessToken:  a.pendingOAuthTokens.AccessToken,
		RefreshToken: a.pendingOAuthTokens.RefreshToken,
		ExpiresAt:    expiresAt,
		Scopes:       provider.Scopes,
	}
	if err := a.credStore.SetOAuthTokens(acc.ID, tokens); err != nil {
		log.Error().Err(err).Str("accountID", acc.ID).Msg("Failed to save OAuth tokens, rolling back account creation")
		if delErr := a.accountStore.Delete(acc.ID); delErr != nil {
			log.Warn().Err(delErr).Str("accountID", acc.ID).Msg("Failed to roll back account after token save failure")
		}
		return nil, fmt.Errorf("failed to save OAuth tokens: %w", err)
	}

	// Persist the provider definition — without it, GetProvider("custom") fails and the
	// account could never refresh its token.
	customCfg := credentials.CustomOAuthProvider{
		AuthURL:            provider.AuthURL,
		TokenURL:           provider.TokenURL,
		UserinfoEndpoint:   provider.UserinfoEndpoint,
		Scopes:             provider.Scopes,
		ClientID:           provider.ClientID,
		ClientSecret:       provider.ClientSecret,
		Issuer:             provider.Issuer,
		RevocationEndpoint: provider.RevocationEndpoint,
	}
	if err := a.credStore.SetCustomOAuthProvider(acc.ID, customCfg); err != nil {
		log.Error().Err(err).Str("accountID", acc.ID).Msg("Failed to save custom OAuth provider, rolling back account creation")
		_ = a.credStore.DeleteAllCredentials(acc.ID)
		if delErr := a.accountStore.Delete(acc.ID); delErr != nil {
			log.Warn().Err(delErr).Str("accountID", acc.ID).Msg("Failed to roll back account after provider save failure")
		}
		return nil, fmt.Errorf("failed to save custom OAuth provider: %w", err)
	}

	// Capture the stable account identity (oid+tid) for incremental-consent validation.
	a.persistOAuthStableID(acc.ID, a.pendingOAuthTokens)

	a.pendingOAuthTokens = nil
	a.pendingOAuthEmail = ""
	a.pendingOAuthStableID = ""
	a.pendingCustomProvider = nil

	a.updateDBConnectionPool()

	log.Info().
		Str("accountID", acc.ID).
		Str("email", config.Email).
		Msg("Custom OAuth account created and tokens saved successfully")

	return acc, nil
}

// SavePendingOAuthTokens saves the pending OAuth tokens from a completed flow to an existing account.
// This is used for re-authorization when tokens have expired.
func (a *App) SavePendingOAuthTokens(accountID string) error {
	log := logging.WithComponent("app.oauth")

	if a.pendingOAuthTokens == nil {
		return fmt.Errorf("no pending OAuth tokens to save")
	}

	// Get the provider from the account
	provider, err := a.credStore.GetOAuthProvider(accountID)
	if err != nil || provider == "" {
		return fmt.Errorf("could not determine OAuth provider for account")
	}

	// Resolve scopes for the token record. Shipped providers expose them via their
	// static config; custom ("bring your own app") providers store them per account,
	// since GetProvider("custom") fails by design.
	var scopes []string
	switch provider {
	case customOAuthProviderName:
		cfg, ok, cerr := a.credStore.GetCustomOAuthProvider(accountID)
		if cerr != nil || !ok {
			return fmt.Errorf("could not load custom OAuth provider for account")
		}
		scopes = cfg.Scopes
	default:
		providerConfig, perr := oauth2.GetProvider(provider)
		if perr != nil {
			return fmt.Errorf("unknown provider: %w", perr)
		}
		scopes = providerConfig.Scopes
	}

	// The new grant must belong to this account (security report item 16):
	// otherwise a sign-in with the wrong account would silently replace the
	// mailbox's tokens, its stored identity and every linked shared mailbox.
	storedStableID, _ := a.accountStore.GetOAuthStableID(accountID)
	accountEmail := ""
	if acc, aerr := a.accountStore.Get(accountID); aerr == nil && acc != nil {
		accountEmail = acc.Email
	}
	if err := reauthIdentityCheck(provider, storedStableID, a.pendingOAuthStableID, accountEmail, a.pendingOAuthEmail); err != nil {
		log.Warn().Err(err).Str("accountID", accountID).Str("provider", provider).Msg("Re-authorization refused")
		a.pendingOAuthTokens = nil
		a.pendingOAuthEmail = ""
		a.pendingOAuthStableID = ""
		return err
	}

	// Calculate expiry time
	expiresAt := time.Now().Add(time.Duration(a.pendingOAuthTokens.ExpiresIn) * time.Second)

	tokens := &credentials.OAuthTokens{
		Provider:     provider,
		AccessToken:  a.pendingOAuthTokens.AccessToken,
		RefreshToken: a.pendingOAuthTokens.RefreshToken,
		ExpiresAt:    expiresAt,
		Scopes:       scopes,
	}

	if err := a.credStore.SetOAuthTokens(accountID, tokens); err != nil {
		return fmt.Errorf("failed to store OAuth tokens: %w", err)
	}

	// Re-capture the stable account identity so accounts added before it
	// existed self-heal on re-authorize (#337/#328) and are checked strictly
	// from now on.
	a.persistOAuthStableID(accountID, a.pendingOAuthTokens)

	// Propagate new tokens to any shared mailboxes linked to this account
	sharedMailboxes, _ := a.accountStore.ListBySharedMailboxParent(accountID)
	for _, sm := range sharedMailboxes {
		if smErr := a.credStore.SetOAuthTokens(sm.ID, tokens); smErr != nil {
			log.Warn().Err(smErr).Str("sharedID", sm.ID).Msg("Failed to propagate tokens to shared mailbox")
		}
	}

	log.Info().
		Str("accountID", accountID).
		Str("provider", provider).
		Time("expiresAt", expiresAt).
		Msg("Pending OAuth tokens saved to account")

	// Clear pending tokens
	a.pendingOAuthTokens = nil
	a.pendingOAuthEmail = ""
	a.pendingOAuthStableID = ""

	return nil
}

// CancelOAuthFlow cancels any in-progress OAuth authorization flow.
func (a *App) CancelOAuthFlow() {
	log := logging.WithComponent("app.oauth")
	log.Info().Msg("Cancelling OAuth flow")

	a.oauth2Manager.CancelAuthFlow()

	// Clear any pending tokens
	a.pendingOAuthTokens = nil
	a.pendingOAuthEmail = ""
	a.pendingOAuthStableID = ""

	wailsRuntime.EventsEmit(a.ctx, "oauth:cancelled", nil)
}

// GetOAuthStatus returns the OAuth status for an account.
func (a *App) GetOAuthStatus(accountID string) (*OAuthStatus, error) {
	acc, err := a.accountStore.Get(accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}
	if acc == nil {
		return nil, fmt.Errorf("account not found: %s", accountID)
	}

	status := &OAuthStatus{
		IsOAuth: acc.AuthType == account.AuthOAuth2,
	}

	if !status.IsOAuth {
		return status, nil
	}

	// Get OAuth token info
	tokens, err := a.credStore.GetOAuthTokens(accountID)
	if err != nil {
		// Tokens not found - needs re-auth
		status.NeedsReauth = true
		return status, nil
	}

	status.Provider = tokens.Provider
	status.ExpiresAt = tokens.ExpiresAt
	status.IsExpired = tokens.IsExpired()
	status.NeedsReauth = tokens.IsExpired() && tokens.RefreshToken == ""

	return status, nil
}

// IsOAuthConfigured returns whether OAuth is configured for a provider.
// This checks if the client ID was provided at build time.
func (a *App) IsOAuthConfigured(provider string) bool {
	return oauth2.IsProviderConfigured(provider)
}

// GetConfiguredOAuthProviders returns a list of OAuth providers that are configured.
func (a *App) GetConfiguredOAuthProviders() []string {
	var configured []string
	for _, p := range oauth2.SupportedProviders() {
		if oauth2.IsProviderConfigured(p) {
			configured = append(configured, p)
		}
	}
	return configured
}

// OAuthBuildStatus tells the frontend which OAuth provider credentials were
// compiled into this build. The frontend uses this to surface a launch-time
// warning when one or more providers are missing — sign-in for those
// providers will silently fail otherwise. See OAuthMissingDialog.
//
// IsProviderConfigured() only checks the ClientID, but Google is a
// confidential client (needs Secret too) and so is Google's testing slot
// (used by extensions). Microsoft is a public client and only needs the
// ClientID. The fields below honor each provider's actual requirement.
type OAuthBuildStatus struct {
	Google        bool `json:"google"`
	Microsoft     bool `json:"microsoft"`
	GoogleTesting bool `json:"googleTesting"`
}

// GetOAuthBuildStatus reports per-provider OAuth credential availability so the
// launch-time warning dialog can list exactly what's missing. Called once on
// app start; the result is build-constant for the running process.
func (a *App) GetOAuthBuildStatus() OAuthBuildStatus {
	return OAuthBuildStatus{
		Google:        oauth2.GoogleClientID != "" && oauth2.GoogleClientSecret != "",
		Microsoft:     oauth2.MicrosoftClientID != "",
		GoogleTesting: oauth2.GoogleTestingClientID != "" && oauth2.GoogleTestingClientSecret != "",
	}
}

// ReauthorizeAccount initiates re-authorization for an existing OAuth account.
// This is used when tokens have expired and refresh has failed.
func (a *App) ReauthorizeAccount(accountID string) error {
	log := logging.WithComponent("app.oauth")

	acc, err := a.accountStore.Get(accountID)
	if err != nil {
		return fmt.Errorf("failed to get account: %w", err)
	}
	if acc == nil {
		return fmt.Errorf("account not found: %s", accountID)
	}

	if acc.AuthType != account.AuthOAuth2 {
		return fmt.Errorf("account is not an OAuth account")
	}

	// Get the provider from stored tokens
	provider, err := a.credStore.GetOAuthProvider(accountID)
	if err != nil || provider == "" {
		return fmt.Errorf("could not determine OAuth provider for account")
	}

	log.Info().
		Str("accountID", accountID).
		Str("provider", provider).
		Msg("Starting re-authorization for account")

	// Custom ("bring your own app") providers can't be started by name — rebuild the
	// flow from the per-account stored config. Frontend handles storing new tokens via
	// SavePendingOAuthTokens, same as shipped providers.
	if provider == customOAuthProviderName {
		cfg, ok, cerr := a.credStore.GetCustomOAuthProvider(accountID)
		if cerr != nil || !ok {
			return fmt.Errorf("could not load custom OAuth provider for account")
		}
		return a.startCustomOAuthFlow(customProviderConfig(cfg))
	}

	// Start OAuth flow - frontend will handle storing new tokens
	return a.StartOAuthFlow(provider)
}

// TestOAuthConnection tests the connection for an OAuth account.
// This verifies that the stored tokens work for IMAP access.
func (a *App) TestOAuthConnection(accountID string) error {
	log := logging.WithComponent("app.oauth")

	acc, err := a.accountStore.Get(accountID)
	if err != nil {
		return fmt.Errorf("failed to get account: %w", err)
	}
	if acc == nil {
		return fmt.Errorf("account not found: %s", accountID)
	}

	if acc.AuthType != account.AuthOAuth2 {
		return fmt.Errorf("account is not an OAuth account")
	}

	// Get valid OAuth token
	tokens, err := a.getValidOAuthToken(accountID)
	if err != nil {
		return fmt.Errorf("failed to get OAuth token: %w", err)
	}

	// Create IMAP client and test connection
	clientConfig := imap.DefaultConfig()
	clientConfig.Host = acc.IMAPHost
	clientConfig.Port = acc.IMAPPort
	clientConfig.Security = imap.SecurityType(acc.IMAPSecurity)
	clientConfig.Username = acc.Username
	clientConfig.AuthType = imap.AuthTypeOAuth2
	clientConfig.AccessToken = tokens.AccessToken

	client := imap.NewClient(clientConfig)

	if err := client.Connect(); err != nil {
		log.Error().Err(err).Msg("OAuth connection test failed")
		return fmt.Errorf("failed to connect: %w", err)
	}
	defer client.Close()

	if err := client.Login(); err != nil {
		log.Error().Err(err).Msg("OAuth login test failed")
		return fmt.Errorf("failed to authenticate: %w", err)
	}

	log.Info().Str("accountID", accountID).Msg("OAuth connection test successful")
	return nil
}

// customProviderConfig rebuilds a runtime ProviderConfig from the per-account
// stored definition of a "bring your own app" provider.
func customProviderConfig(cfg credentials.CustomOAuthProvider) *oauth2.ProviderConfig {
	return &oauth2.ProviderConfig{
		Name:               customOAuthProviderName,
		DisplayName:        "Custom",
		AuthURL:            cfg.AuthURL,
		TokenURL:           cfg.TokenURL,
		UserinfoEndpoint:   cfg.UserinfoEndpoint,
		Scopes:             cfg.Scopes,
		ClientID:           cfg.ClientID,
		ClientSecret:       cfg.ClientSecret,
		Issuer:             cfg.Issuer,
		RevocationEndpoint: cfg.RevocationEndpoint,
	}
}

// revokeOAuthGrant ends the account's mail grant at the provider before the
// local tokens are deleted (security report item 16). Best effort: failures
// are logged, removal proceeds. Microsoft offers no revocation endpoint; the
// user revokes the app from their Microsoft account settings.
func (a *App) revokeOAuthGrant(accountID string) {
	provider, err := a.credStore.GetOAuthProvider(accountID)
	if err != nil || provider == "" {
		return // not an OAuth account
	}
	tokens, err := a.credStore.GetOAuthTokens(accountID)
	if err != nil || tokens == nil {
		return
	}

	var cfg oauth2.ProviderConfig
	switch provider {
	case customOAuthProviderName:
		stored, ok, cerr := a.credStore.GetCustomOAuthProvider(accountID)
		if cerr != nil || !ok {
			return
		}
		cfg = *customProviderConfig(stored)
	default:
		pc, perr := oauth2.GetProvider(provider)
		if perr != nil {
			return
		}
		cfg = pc
	}
	a.revokeTokens(cfg, tokens, "account "+accountID)
}

// revokeContactSourceGrant is revokeOAuthGrant for a standalone (not
// account-linked) Google/Microsoft contact source.
func (a *App) revokeContactSourceGrant(sourceID, provider string) {
	tokens, err := a.credStore.GetContactSourceOAuthTokens(sourceID)
	if err != nil || tokens == nil {
		return
	}
	cfg, perr := oauth2.GetProvider(provider + "-contacts")
	if perr != nil {
		return
	}
	a.revokeTokens(cfg, tokens, "contact source "+sourceID)
}

func (a *App) revokeTokens(cfg oauth2.ProviderConfig, tokens *credentials.OAuthTokens, what string) {
	log := logging.WithComponent("app.oauth")
	token := tokens.RefreshToken
	if token == "" {
		token = tokens.AccessToken
	}
	err := oauth2.RevokeToken(a.ctx, cfg, token)
	switch {
	case err == nil:
		log.Info().Str("provider", cfg.Name).Msg("Revoked OAuth grant for " + what)
	case errors.Is(err, oauth2.ErrNoRevocationEndpoint):
		log.Debug().Str("provider", cfg.Name).Msg("Provider has no revocation endpoint; grant for " + what + " must be revoked in the provider's account settings")
	default:
		log.Warn().Err(err).Str("provider", cfg.Name).Msg("Failed to revoke OAuth grant for " + what)
	}
}
