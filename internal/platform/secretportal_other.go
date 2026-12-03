//go:build !linux

package platform

// PortalSecret is Linux/Flatpak only; elsewhere the OS keyring is the
// primary store and the fallback key file is random.
func PortalSecret() ([]byte, error) {
	return nil, ErrPortalUnavailable
}
