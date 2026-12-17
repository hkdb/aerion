//go:build linux || darwin

package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSocketDir_RuntimeDir: $XDG_RUNTIME_DIR wins, the directory is created
// 0700, and repeated calls are idempotent (security report item 24).
func TestSocketDir_RuntimeDir(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", tmp)

	dir, err := SocketDir()
	if err != nil {
		t.Fatal(err)
	}
	if dir != filepath.Join(tmp, "aerion") {
		t.Fatalf("dir = %s", dir)
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode().Perm() != 0700 {
		t.Fatalf("dir not created 0700: %v %v", info, err)
	}
	if again, err := SocketDir(); err != nil || again != dir {
		t.Fatalf("second call: %s, %v", again, err)
	}
}

// TestSocketDir_TempFallback: without a runtime dir the per-uid temp
// directory is used.
func TestSocketDir_TempFallback(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", "")
	t.Setenv("TMPDIR", tmp)

	dir, err := SocketDir()
	if err != nil {
		t.Fatal(err)
	}
	if dir != filepath.Join(tmp, fmt.Sprintf("aerion-%d", os.Getuid())) {
		t.Fatalf("dir = %s", dir)
	}
}

// TestSocketDir_RefusesSymlink: a symlink planted at the path (the way a
// hostile local user would redirect the sockets) is refused. A directory
// owned by another uid cannot be simulated without root; it takes the same
// branch as the ownership check.
func TestSocketDir_RefusesSymlink(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", tmp)
	target := t.TempDir()
	link := filepath.Join(tmp, "aerion")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	_, err := SocketDir()
	if err == nil || !strings.Contains(err.Error(), link) {
		t.Fatalf("symlinked socket dir accepted: %v", err)
	}
}

// TestSocketDir_TightensPermissions: our own directory with loose bits is
// chmodded back to 0700 rather than refused.
func TestSocketDir_TightensPermissions(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", tmp)
	dir := filepath.Join(tmp, "aerion")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0755); err != nil { // defeat umask
		t.Fatal(err)
	}

	if _, err := SocketDir(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(dir)
	if err != nil || info.Mode().Perm() != 0700 {
		t.Fatalf("permissions not tightened: %v", info.Mode())
	}
}
