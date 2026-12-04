//go:build !windows && !darwin

package platform

// MarkDownloaded is a no-op on Linux and other Unix systems: attachments are
// written 0600 without the executable bit, and desktops have no equivalent of
// the Mark of the Web or quarantine attribute.
func MarkDownloaded(string) error { return nil }
