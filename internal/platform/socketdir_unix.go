//go:build linux || darwin

package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// SocketDir returns the per-user directory for Aerion's Unix sockets
// (single-instance lock, composer IPC) and verifies it is safe to use:
// $XDG_RUNTIME_DIR/aerion when set, else $TMPDIR/aerion-<uid>. The directory
// is created 0700 and then checked with Lstat to be a real directory (not a
// symlink) owned by the current uid with no group/other permission bits, so
// another local user cannot pre-create it and capture the sockets
// (security report item 24).
func SocketDir() (string, error) {
	uid := os.Getuid()
	dir := filepath.Join(os.TempDir(), fmt.Sprintf("aerion-%d", uid))
	if runtimeDir := os.Getenv("XDG_RUNTIME_DIR"); runtimeDir != "" {
		dir = filepath.Join(runtimeDir, "aerion")
	}

	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("failed to create socket directory: %w", err)
	}
	if err := verifyOwnedDir(dir, uid); err != nil {
		return "", err
	}
	return dir, nil
}

// verifyOwnedDir refuses anything but a real directory owned by uid with no
// group/other bits; loose permissions on our own directory are tightened.
func verifyOwnedDir(dir string, uid int) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return fmt.Errorf("failed to stat socket directory: %w", err)
	}
	refuse := fmt.Errorf("socket directory %s is not a directory owned by uid %d with mode 0700", dir, uid)
	if !info.IsDir() {
		return refuse
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != uint32(uid) {
		return refuse
	}
	if info.Mode().Perm()&0o077 == 0 {
		return nil
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return refuse
	}
	info, err = os.Lstat(dir)
	if err != nil || info.Mode().Perm()&0o077 != 0 {
		return refuse
	}
	return nil
}
