package app

// GetCredentialStorageMode reports how account secrets are protected:
// "keyring" (OS keyring), "portal" (encrypted database keyed by the Flatpak
// Secret portal) or "file" (encrypted database with a key file in the data
// directory). The Settings UI shows a notice for the two fallback modes.
func (a *App) GetCredentialStorageMode() string {
	return a.credStore.StorageMode()
}
