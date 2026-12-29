//go:build !windows

package platform

// InstallFocusGuard is a no-op on non-Windows platforms. See
// focusguard_windows.go for the Wails/WebView2 focus crash it works around.
func InstallFocusGuard() {}
