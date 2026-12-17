package app

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/hkdb/aerion/internal/logging"
	"github.com/hkdb/aerion/internal/pgp"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// PickPGPKeyFile opens a file picker for PGP key files (.asc, .gpg, .key, .pub)
func (a *App) PickPGPKeyFile() (string, error) {
	path, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Select PGP Key File",
		Filters: []wailsRuntime.FileFilter{
			{
				DisplayName: "PGP Key Files (*.asc, *.gpg, *.key, *.pub)",
				Pattern:     "*.asc;*.gpg;*.key;*.pub",
			},
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to open file dialog: %w", err)
	}
	return path, nil
}

// ImportPGPKeyFromPath imports a PGP keypair from a file path with optional passphrase
func (a *App) ImportPGPKeyFromPath(accountID, filePath, passphrase string) (*pgp.ImportResult, error) {
	if filePath == "" {
		return nil, fmt.Errorf("no file selected")
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read key file: %w", err)
	}

	armoredPrivate, armoredPublic, key, err := pgp.ImportKey(data, passphrase)
	if err != nil {
		return nil, fmt.Errorf("failed to import key: %w", err)
	}

	key.AccountID = accountID

	// The key must carry the account's address or one of its identities in
	// some user ID; that address becomes the row's primary email (#517).
	matched, err := a.matchKeyEmailForAccount(accountID, key)
	if err != nil {
		return nil, err
	}
	key.Email = matched

	// Make the new key the default when there is none yet, or when the
	// current default is gone or expired — a renewed key must take over
	// rather than leaving an unusable default in place.
	existing, err := a.pgpStore.ListKeys(accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing keys: %w", err)
	}
	current, _, _ := a.pgpStore.GetDefaultKey(accountID)
	if len(existing) == 0 || current == nil || pgpKeyExpired(current, time.Now()) {
		key.IsDefault = true
	}

	// Store the key metadata and public key
	if err := a.pgpStore.SaveKey(key, armoredPublic); err != nil {
		return nil, fmt.Errorf("failed to save key: %w", err)
	}

	// Store the private key securely
	hasPrivate := armoredPrivate != ""
	if hasPrivate {
		if err := a.credStore.SetPGPPrivateKey(key.ID, []byte(armoredPrivate)); err != nil {
			// Rollback: delete the key if private key storage fails
			if delErr := a.pgpStore.DeleteKey(key.ID); delErr != nil {
				log := logging.WithComponent("app")
				log.Warn().Err(delErr).Str("keyID", key.ID).Msg("Failed to roll back PGP key after private key storage failure")
			}
			return nil, fmt.Errorf("failed to store private key: %w", err)
		}
	}

	// If this is the first key, set it as default on the account
	if key.IsDefault {
		if err := a.pgpStore.SetDefaultKey(accountID, key.ID); err != nil {
			log := logging.WithComponent("app")
			log.Warn().Err(err).Str("keyID", key.ID).Msg("Failed to set default PGP key")
		}
	}

	return &pgp.ImportResult{
		Key:        key,
		HasPrivate: hasPrivate,
	}, nil
}

// ListPGPKeys returns all PGP keys for an account
func (a *App) ListPGPKeys(accountID string) ([]*pgp.Key, error) {
	keys, err := a.pgpStore.ListKeys(accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to list keys: %w", err)
	}
	if keys == nil {
		return []*pgp.Key{}, nil
	}
	return keys, nil
}

// DeletePGPKey removes a PGP key and its private key
func (a *App) DeletePGPKey(keyID string) error {
	removed, _, _ := a.pgpStore.GetKey(keyID)

	// Delete private key first
	if err := a.credStore.DeletePGPPrivateKey(keyID); err != nil {
		return fmt.Errorf("failed to delete private key: %w", err)
	}

	// Delete key
	if err := a.pgpStore.DeleteKey(keyID); err != nil {
		return fmt.Errorf("failed to delete key: %w", err)
	}

	if removed != nil && removed.IsDefault {
		a.promotePGPDefault(removed.AccountID)
	}
	return nil
}

// pgpKeyExpired reports whether a key has an expiry in the past.
func pgpKeyExpired(k *pgp.Key, now time.Time) bool {
	return k.ExpiresAtKey != nil && now.After(*k.ExpiresAtKey)
}

// promotePGPDefault makes the newest still-valid key the account default
// (newest of any if all are expired). No-op when none remain.
func (a *App) promotePGPDefault(accountID string) {
	keys, err := a.pgpStore.ListKeys(accountID)
	if err != nil || len(keys) == 0 {
		return
	}
	pick := keys[0]
	now := time.Now()
	for _, k := range keys {
		if !pgpKeyExpired(k, now) {
			pick = k
			break
		}
	}
	if err := a.pgpStore.SetDefaultKey(accountID, pick.ID); err != nil {
		log := logging.WithComponent("app")
		log.Warn().Err(err).Str("keyID", pick.ID).Msg("Failed to promote PGP default key")
	}
}

// SetDefaultPGPKey sets the default signing key for an account
func (a *App) SetDefaultPGPKey(accountID, keyID string) error {
	return a.pgpStore.SetDefaultKey(accountID, keyID)
}

// GetPGPSignPolicy returns the PGP signing policy for an account
func (a *App) GetPGPSignPolicy(accountID string) (string, error) {
	return a.pgpStore.GetSignPolicy(accountID)
}

// SetPGPSignPolicy sets the PGP signing policy ('never', 'always')
func (a *App) SetPGPSignPolicy(accountID, policy string) error {
	switch policy {
	case "never", "always":
		return a.pgpStore.SetSignPolicy(accountID, policy)
	default:
		return fmt.Errorf("invalid sign policy: %s", policy)
	}
}

// GetPGPHideSubject reports whether the account hides the Subject of
// encrypted PGP mail (protected headers, #174)
func (a *App) GetPGPHideSubject(accountID string) (bool, error) {
	return a.pgpStore.GetHideSubject(accountID)
}

// SetPGPHideSubject sets whether the account hides the Subject of encrypted
// PGP mail
func (a *App) SetPGPHideSubject(accountID string, hide bool) error {
	return a.pgpStore.SetHideSubject(accountID, hide)
}

// GetPGPEncryptPolicy returns the PGP encryption policy for an account
func (a *App) GetPGPEncryptPolicy(accountID string) (string, error) {
	return a.pgpStore.GetEncryptPolicy(accountID)
}

// SetPGPEncryptPolicy sets the PGP encryption policy ('never', 'always')
func (a *App) SetPGPEncryptPolicy(accountID, policy string) error {
	switch policy {
	case "never", "always":
		return a.pgpStore.SetEncryptPolicy(accountID, policy)
	default:
		return fmt.Errorf("invalid encrypt policy: %s", policy)
	}
}

// ListPGPSenderKeys returns all cached PGP sender public keys
func (a *App) ListPGPSenderKeys() ([]*pgp.SenderKey, error) {
	keys, err := a.pgpStore.ListAllSenderKeys()
	if err != nil {
		return nil, fmt.Errorf("failed to list sender keys: %w", err)
	}
	if keys == nil {
		return []*pgp.SenderKey{}, nil
	}
	return keys, nil
}

// DeletePGPSenderKey removes a cached sender public key
func (a *App) DeletePGPSenderKey(keyID string) error {
	return a.pgpStore.DeleteSenderKey(keyID)
}

// HasPGPKey returns whether an account has a default PGP key configured
func (a *App) HasPGPKey(accountID string) bool {
	return a.composeOps.hasPGPKey(accountID)
}

// GetPGPKeyForEmail returns the PGP key matching the given email.
// Returns nil if no matching key is found.
func (a *App) GetPGPKeyForEmail(accountID, email string) (*pgp.Key, error) {
	key, _, err := a.pgpStore.GetKeyByEmail(accountID, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get key for email: %w", err)
	}
	return key, nil
}

// CheckRecipientPGPKeys checks which recipients have PGP public keys available
func (a *App) CheckRecipientPGPKeys(emails []string) (map[string]bool, error) {
	armoredKeys, err := a.pgpStore.GetSenderKeyArmoreds(emails)
	if err != nil {
		return nil, fmt.Errorf("failed to check recipient keys: %w", err)
	}

	result := make(map[string]bool)
	for _, email := range emails {
		_, hasKey := armoredKeys[email]
		result[email] = hasKey
	}
	return result, nil
}

// GetUnverifiedRecipientPGPKeys returns, for each recipient whose usable key
// was found by a lookup but does not carry that address, the key's user ID.
func (a *App) GetUnverifiedRecipientPGPKeys(emails []string) (map[string]string, error) {
	return a.pgpStore.GetUnverifiedSenderKeys(emails)
}

// TrustRecipientPGPKey marks the recipient's current key as belonging to
// that address after the user confirmed it.
func (a *App) TrustRecipientPGPKey(email string) error {
	return a.pgpStore.TrustSenderKey(email)
}

// PickRecipientPGPKeyFile opens a file picker for PGP public key files
func (a *App) PickRecipientPGPKeyFile() (string, error) {
	path, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Select Recipient PGP Public Key",
		Filters: []wailsRuntime.FileFilter{
			{
				DisplayName: "PGP Key Files (*.asc, *.gpg, *.key, *.pub)",
				Pattern:     "*.asc;*.gpg;*.key;*.pub",
			},
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to open file dialog: %w", err)
	}
	return path, nil
}

// ImportRecipientPGPKey imports a recipient's PGP public key from a file
func (a *App) ImportRecipientPGPKey(email, filePath string) error {
	if filePath == "" {
		return fmt.Errorf("no file selected")
	}
	if email == "" {
		return fmt.Errorf("email address required")
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read key file: %w", err)
	}

	return a.pgpStore.ImportSenderKeyFromFile(email, data)
}

// LookupWKD performs a Web Key Directory lookup for the given email address
// and caches the result if a key is found
func (a *App) LookupWKD(email string) (string, error) {
	armored, match, err := pgp.LookupWKD(email)
	if err != nil {
		return "", fmt.Errorf("WKD lookup failed: %w", err)
	}
	if armored == "" {
		return "", nil
	}

	// Cache the discovered key
	if err := a.pgpStore.CacheSenderKeyVerified(email, armored, "wkd", match); err != nil {
		// Don't fail — we still return the key
		return armored, nil
	}

	return armored, nil
}

// LookupHKP performs an HKP key server lookup for the given email address
// and caches the result if a key is found
func (a *App) LookupHKP(email string) (string, error) {
	armored, match, err := pgp.LookupHKP(email, a.getHKPServers())
	if err != nil {
		return "", fmt.Errorf("HKP lookup failed: %w", err)
	}
	if armored == "" {
		return "", nil
	}

	// Cache the discovered key
	if err := a.pgpStore.CacheSenderKeyVerified(email, armored, "hkp", match); err != nil {
		return armored, nil
	}

	return armored, nil
}

// LookupPGPKey performs a unified WKD+HKP lookup for the given email address
// and caches the result if a key is found. WKD is tried first, then HKP.
func (a *App) LookupPGPKey(email string) (string, error) {
	result, err := pgp.LookupKey(email, a.getHKPServers())
	if err != nil {
		return "", fmt.Errorf("PGP key lookup failed: %w", err)
	}
	if result == nil {
		return "", nil
	}

	// Cache the discovered key with the source that found it
	// A key that does not carry the address is kept but flagged so the
	// composer can warn before encrypting to it (security report item 12).
	if err := a.pgpStore.CacheSenderKeyVerified(email, result.Armored, result.Source, result.AddressMatch); err != nil {
		return result.Armored, nil
	}

	return result.Armored, nil
}

// getHKPServers reads configured key servers from the database table.
// Falls back to DefaultHKPServers if the table is empty.
func (a *App) getHKPServers() []string {
	servers, err := a.pgpStore.ListKeyServers()
	if err != nil || len(servers) == 0 {
		return pgp.DefaultHKPServers
	}

	urls := make([]string, len(servers))
	for i, s := range servers {
		urls[i] = s.URL
	}
	return urls
}

// GetPGPKeyServers returns all configured PGP key servers
func (a *App) GetPGPKeyServers() ([]pgp.KeyServer, error) {
	servers, err := a.pgpStore.ListKeyServers()
	if err != nil {
		return nil, fmt.Errorf("failed to list key servers: %w", err)
	}
	if servers == nil {
		return []pgp.KeyServer{}, nil
	}
	return servers, nil
}

// AddPGPKeyServer adds a new key server URL
func (a *App) AddPGPKeyServer(url string) error {
	return a.pgpStore.AddKeyServer(url)
}

// RemovePGPKeyServer removes a key server by ID
func (a *App) RemovePGPKeyServer(id int) error {
	return a.pgpStore.RemoveKeyServer(id)
}

// matchKeyEmailForAccount returns the key address to file the key under for
// this account: the account's own address when the key carries it, else the
// first identity address it carries. A key with no addresses is accepted
// as-is. Returns an error when the key carries none of the account's
// addresses.
func (a *App) matchKeyEmailForAccount(accountID string, key *pgp.Key) (string, error) {
	acc, err := a.accountStore.Get(accountID)
	if err != nil {
		return "", fmt.Errorf("failed to get account: %w", err)
	}
	identities, err := a.accountStore.GetIdentities(accountID)
	if err != nil {
		return "", fmt.Errorf("failed to get identities: %w", err)
	}
	var accountEmail string
	if acc != nil {
		accountEmail = acc.Email
	}
	identityEmails := make([]string, 0, len(identities))
	for _, id := range identities {
		identityEmails = append(identityEmails, id.Email)
	}

	matched, ok := pickKeyEmail(key, accountEmail, identityEmails)
	if !ok {
		return "", fmt.Errorf("key email %q does not match this account or any of its aliases", key.Email)
	}
	return matched, nil
}

// pickKeyEmail chooses the address a key is filed under for an account.
// Preference: the account's address, then identity addresses in order. A key
// carrying no address at all is accepted with its (empty) Email.
func pickKeyEmail(key *pgp.Key, accountEmail string, identityEmails []string) (string, bool) {
	keyEmails := key.Emails
	if len(keyEmails) == 0 && key.Email != "" {
		keyEmails = []string{key.Email}
	}
	if len(keyEmails) == 0 {
		return key.Email, true
	}
	carries := func(addr string) bool {
		want := strings.ToLower(strings.TrimSpace(addr))
		if want == "" {
			return false
		}
		for _, e := range keyEmails {
			if strings.ToLower(strings.TrimSpace(e)) == want {
				return true
			}
		}
		return false
	}
	if carries(accountEmail) {
		return strings.ToLower(strings.TrimSpace(accountEmail)), true
	}
	for _, e := range identityEmails {
		if carries(e) {
			return strings.ToLower(strings.TrimSpace(e)), true
		}
	}
	return "", false
}
