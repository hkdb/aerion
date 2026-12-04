//go:build windows

package platform

import "os"

// MarkDownloaded writes the Mark of the Web to the file's Zone.Identifier
// alternate data stream (ZoneId 3 = Internet) so SmartScreen, the Windows
// zone check and Office's Protected View treat an opened attachment as
// untrusted content. Fails harmlessly on filesystems without ADS (FAT).
func MarkDownloaded(path string) error {
	return os.WriteFile(path+":Zone.Identifier", []byte("[ZoneTransfer]\r\nZoneId=3\r\n"), 0600)
}
