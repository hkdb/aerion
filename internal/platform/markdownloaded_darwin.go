//go:build darwin

package platform

import (
	"fmt"
	"time"

	"golang.org/x/sys/unix"
)

// MarkDownloaded sets the com.apple.quarantine attribute so Gatekeeper and
// the "downloaded from the internet" prompts apply when the attachment is
// opened. Flags 0083 = quarantined download that has not yet been approved;
// the agent name identifies Aerion in the quarantine database.
func MarkDownloaded(path string) error {
	value := fmt.Sprintf("0083;%08x;Aerion;", time.Now().Unix())
	return unix.Setxattr(path, "com.apple.quarantine", []byte(value), 0)
}
