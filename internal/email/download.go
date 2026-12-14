// Package email provides email content processing utilities
package email

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"

	gomessage "github.com/emersion/go-message"
	msgcharset "github.com/emersion/go-message/charset"
	"github.com/hkdb/aerion/internal/logging"
	"github.com/hkdb/aerion/internal/message"
	"github.com/hkdb/aerion/internal/platform"
	"golang.org/x/text/encoding/htmlindex"
)

// AttachmentDownloader handles downloading and saving attachments
type AttachmentDownloader struct {
	attachmentsDir string
}

// NewAttachmentDownloader creates a new attachment downloader
func NewAttachmentDownloader(attachmentsDir string) *AttachmentDownloader {
	return &AttachmentDownloader{
		attachmentsDir: attachmentsDir,
	}
}

// ExtractAttachmentContent extracts the content of a specific attachment from raw email bytes
func (d *AttachmentDownloader) ExtractAttachmentContent(raw []byte, targetFilename string) ([]byte, error) {
	reader := bytes.NewReader(raw)

	entity, err := gomessage.Read(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to parse message: %w", err)
	}

	// We need to find the attachment by matching properties
	if mr := entity.MultipartReader(); mr != nil {
		return d.findAttachmentInMultipart(mr, targetFilename)
	}

	// Single-part message: the whole entity may itself be the attachment.
	if getFilename(entity) == targetFilename {
		// go-message has already undone the transfer encoding (#485)
		return io.ReadAll(entity.Body)
	}

	return nil, fmt.Errorf("attachment not found: %s", targetFilename)
}

// InlineAttachmentResult holds content-id to data URL mapping
type InlineAttachmentResult struct {
	ContentID   string
	ContentType string
	Content     []byte
}

// ExtractInlineAttachments extracts all inline attachments from raw email bytes
// Returns a map of content-id to base64 data URL
func (d *AttachmentDownloader) ExtractInlineAttachments(raw []byte) (map[string]string, error) {
	reader := bytes.NewReader(raw)

	entity, err := gomessage.Read(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to parse message: %w", err)
	}

	result := make(map[string]string)

	if mr := entity.MultipartReader(); mr != nil {
		d.findInlineAttachmentsInMultipart(mr, result)
	}

	return result, nil
}

// findInlineAttachmentsInMultipart searches for inline attachments and builds data URLs
func (d *AttachmentDownloader) findInlineAttachmentsInMultipart(mr gomessage.MultipartReader, result map[string]string) {
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}

		// Handle nested multipart
		if nestedMr := part.MultipartReader(); nestedMr != nil {
			d.findInlineAttachmentsInMultipart(nestedMr, result)
			continue
		}

		// Check for Content-ID header (indicates inline attachment)
		contentID := strings.Trim(part.Header.Get("Content-ID"), "<>")
		if contentID == "" {
			continue
		}

		// Get content type
		contentType, _, _ := mime.ParseMediaType(part.Header.Get("Content-Type"))
		if contentType == "" {
			contentType = "application/octet-stream"
		}

		// Read content (go-message has already undone the transfer encoding, #485)
		content, err := io.ReadAll(part.Body)
		if err != nil {
			continue
		}

		// Build data URL
		dataURL := buildDataURL(contentType, content)
		result[contentID] = dataURL
	}
}

// buildDataURL creates a data URL from content type and binary content
func buildDataURL(contentType string, content []byte) string {
	encoded := base64.StdEncoding.EncodeToString(content)
	return fmt.Sprintf("data:%s;base64,%s", contentType, encoded)
}

// findAttachmentInMultipart searches for an attachment by filename in a multipart message
func (d *AttachmentDownloader) findAttachmentInMultipart(mr gomessage.MultipartReader, targetFilename string) ([]byte, error) {
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}

		// Handle nested multipart
		if nestedMr := part.MultipartReader(); nestedMr != nil {
			if content, err := d.findAttachmentInMultipart(nestedMr, targetFilename); err == nil {
				return content, nil
			}
			continue
		}

		// TNEF (winmail.dat): the requested file may live INSIDE the container.
		// The sync extractor stored the inner TNEF Title as the filename, so match
		// the target against the decoded inner attachments. part.Body is already
		// transfer-decoded by go-message, so it feeds tnef.Decode directly.
		contentType, _, _ := mime.ParseMediaType(part.Header.Get("Content-Type"))
		disposition, dispParams, _ := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
		if contentType == "application/ms-tnef" ||
			(disposition == "attachment" && strings.EqualFold(dispParams["filename"], "winmail.dat")) {
			raw, err := io.ReadAll(part.Body)
			if err != nil {
				continue
			}
			for _, inner := range DecodeTNEFAttachments(raw) {
				if inner.Filename == targetFilename {
					return inner.Content, nil
				}
			}
			// Decode failed or no inner match: only the container itself can satisfy
			// a request for "winmail.dat"; otherwise move on.
			if strings.EqualFold(targetFilename, "winmail.dat") {
				return raw, nil
			}
			continue
		}

		// Check filename
		filename := getFilename(part)
		if filename == targetFilename {
			// go-message has already undone the transfer encoding (#485)
			return io.ReadAll(part.Body)
		}
	}

	return nil, fmt.Errorf("attachment not found: %s", targetFilename)
}

// decodeMIMEFilename decodes a MIME-encoded filename with full charset support.
// Mirrors the sync code's decodeMIMEWord() to ensure filenames match between
// sync (when stored to DB) and download (when extracting from raw message).
func decodeMIMEFilename(s string) string {
	if s == "" {
		return s
	}
	dec := &mime.WordDecoder{
		CharsetReader: func(charsetName string, r io.Reader) (io.Reader, error) {
			if reader, err := msgcharset.Reader(charsetName, r); err == nil {
				return reader, nil
			}
			enc, err := htmlindex.Get(charsetName)
			if err != nil {
				return nil, fmt.Errorf("unknown charset: %s", charsetName)
			}
			return enc.NewDecoder().Reader(r), nil
		},
	}
	decoded, err := dec.DecodeHeader(s)
	if err != nil {
		return s
	}
	return decoded
}

// getFilename extracts the filename from a message part
func getFilename(part *gomessage.Entity) string {
	// Try Content-Disposition first
	if disp := part.Header.Get("Content-Disposition"); disp != "" {
		_, params, _ := mime.ParseMediaType(disp)
		if filename := params["filename"]; filename != "" {
			return decodeMIMEFilename(filename)
		}
	}

	// Try Content-Type name parameter
	if ct := part.Header.Get("Content-Type"); ct != "" {
		_, params, _ := mime.ParseMediaType(ct)
		if name := params["name"]; name != "" {
			return decodeMIMEFilename(name)
		}
	}

	// Synthetic fallback: match sync/parse.go extractAttachmentMetadata logic
	contentType := "application/octet-stream"
	if ct := part.Header.Get("Content-Type"); ct != "" {
		mt, _, _ := mime.ParseMediaType(ct)
		if mt != "" {
			contentType = mt
		}
	}

	return FallbackFilename(contentType)
}

// messageSubDir names the per-message attachment folder: the first 8
// characters of the message ID, or "misc" for a record without one — a
// synthetic Attachment used to panic here (security report item 25).
func messageSubDir(messageID string) string {
	if len(messageID) >= 8 {
		return messageID[:8]
	}
	if messageID == "" {
		return "misc"
	}
	return messageID
}

// SaveAttachment saves attachment content to disk
func (d *AttachmentDownloader) SaveAttachment(att *message.Attachment, content []byte, customPath string) (string, error) {
	var savePath string

	if customPath != "" {
		// Use custom path provided by user
		savePath = customPath
	} else {
		// Save to default attachments directory
		// Create subdirectory based on message ID for organization
		subDir := filepath.Join(d.attachmentsDir, messageSubDir(att.MessageID))
		if err := os.MkdirAll(subDir, 0700); err != nil {
			return "", fmt.Errorf("failed to create attachment directory: %w", err)
		}

		savePath = UniquePath(subDir, SafeFilename(att.Filename))
	}

	// Write content to file
	if err := os.WriteFile(savePath, content, 0600); err != nil {
		return "", fmt.Errorf("failed to write attachment: %w", err)
	}

	// Tell the OS this file came from the network (Windows Mark of the Web,
	// macOS quarantine) so SmartScreen / Protected View / Gatekeeper apply
	// when it is opened. Best effort: some filesystems cannot carry the mark.
	if err := platform.MarkDownloaded(savePath); err != nil {
		log := logging.WithComponent("email")
		log.Warn().Err(err).Str("path", savePath).Msg("Could not mark attachment as downloaded")
	}

	return savePath, nil
}

// SafeFilename reduces a sender-controlled attachment name to a single path
// element that cannot leave the folder it is joined to: directory parts are
// dropped (both separator styles, so Windows-style traversal is reduced on
// every platform), Unicode direction-override characters are removed so the
// displayed and saved name cannot disguise the real extension, leading dots
// are removed so mail can never produce a hidden file such as a shell
// startup file, and anything left that is empty or non-local becomes
// "attachment". Used for every on-disk name derived from a message; the name
// used to locate the MIME part is not changed.
func SafeFilename(name string) string {
	name = StripBidiControls(name)
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.TrimLeft(name, ".")
	if name == "" || name == "/" || !filepath.IsLocal(name) {
		return "attachment"
	}
	return name
}

// StripBidiControls removes the Unicode bidirectional control characters
// (embeddings, overrides, isolates and marks) that can make a filename read
// differently from what it is, e.g. "invoice‮fdp.exe".
func StripBidiControls(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 0x202A && r <= 0x202E, // LRE, RLE, PDF, LRO, RLO
			r >= 0x2066 && r <= 0x2069, // LRI, RLI, FSI, PDI
			r == 0x200E, r == 0x200F,   // LRM, RLM
			r == 0x061C: // ALM
			return -1
		}
		return r
	}, s)
}

// dangerousExtensions lists file types the host OS will run or interpret
// when opened rather than display: Windows executables and scripts, macOS
// bundles and installers, and Unix shell scripts. Archives are not listed —
// deciding what to do with their contents belongs to the archive tool.
var dangerousExtensions = map[string]struct{}{
	// Windows
	"exe": {}, "com": {}, "bat": {}, "cmd": {}, "scr": {}, "pif": {}, "msi": {}, "msp": {},
	"msc": {}, "cpl": {}, "hta": {}, "js": {}, "jse": {}, "vbs": {}, "vbe": {}, "wsf": {},
	"wsh": {}, "ps1": {}, "psm1": {}, "reg": {}, "lnk": {}, "inf": {}, "scf": {}, "url": {},
	"jar": {}, "appref-ms": {},
	// macOS
	"app": {}, "command": {}, "dmg": {}, "pkg": {}, "terminal": {}, "workflow": {},
	// Unix
	"sh": {}, "bash": {}, "zsh": {}, "run": {}, "desktop": {},
}

// IsDangerousFilename reports whether opening a file with this name hands it
// to the OS as a program or script rather than a document. The check uses
// the final extension of the bidi-stripped name, so "report.pdf.exe" and a
// direction-override disguise are both caught.
func IsDangerousFilename(name string) bool {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(StripBidiControls(name)), "."))
	if ext == "" {
		return false
	}
	_, dangerous := dangerousExtensions[ext]
	return dangerous
}

// UniquePath joins dir and name, appending _1, _2, … before the extension
// while a file with that name already exists, so a save never overwrites.
func UniquePath(dir, name string) string {
	savePath := filepath.Join(dir, name)
	if _, err := os.Stat(savePath); err != nil {
		return savePath
	}
	ext := filepath.Ext(name)
	if ext == name {
		// A dotless name like "bashrc" has no extension to keep
		ext = ""
	}
	base := name[:len(name)-len(ext)]
	for i := 1; ; i++ {
		savePath = filepath.Join(dir, fmt.Sprintf("%s_%d%s", base, i, ext))
		if _, err := os.Stat(savePath); os.IsNotExist(err) {
			return savePath
		}
	}
}
