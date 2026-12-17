//go:build !windows && !darwin

package platform

import "testing"

func TestMarkDownloadedNoop(t *testing.T) {
	if err := MarkDownloaded("/nonexistent/path/never-touched"); err != nil {
		t.Fatalf("MarkDownloaded on Linux must be a no-op, got %v", err)
	}
}
