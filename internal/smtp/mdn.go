// Package smtp provides SMTP client functionality
package smtp

import (
	"bytes"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/hkdb/aerion/internal/message"
)

// MDNDisposition represents the disposition type for an MDN
type MDNDisposition string

const (
	// MDNDisplayed indicates the message was displayed to the user
	MDNDisplayed MDNDisposition = "displayed"
	// MDNDeleted indicates the message was deleted without being displayed
	MDNDeleted MDNDisposition = "deleted"
)

// BuildMDN creates an RFC 3798 compliant Message Disposition Notification
// Parameters:
//   - originalMsg: The original message that requested the receipt
//   - fromName: The name of the sender (current user)
//   - fromEmail: The email of the sender (current user)
//   - disposition: The disposition type (displayed, deleted, etc.)
//
// Returns the complete MDN message as bytes ready to be sent via SMTP
func BuildMDN(originalMsg *message.Message, fromName, fromEmail string, disposition MDNDisposition) ([]byte, error) {
	if originalMsg == nil {
		return nil, fmt.Errorf("original message is required")
	}
	if originalMsg.ReadReceiptTo == "" {
		return nil, fmt.Errorf("original message has no read receipt request")
	}
	if fromEmail == "" {
		return nil, fmt.Errorf("from email is required")
	}

	// The requester's address comes from the untrusted
	// Disposition-Notification-To header: parse it and re-serialize so a
	// crafted value can neither inject headers nor smuggle extra recipients.
	recipient, err := mail.ParseAddress(originalMsg.ReadReceiptTo)
	if err != nil {
		return nil, fmt.Errorf("invalid Disposition-Notification-To address: %w", err)
	}

	// The subject is attacker-controlled and already RFC 2047-decoded, so it
	// can carry raw CR/LF; strip them and encode as a header word.
	subject := stripCRLF(originalMsg.Subject)

	// Generate a unique message ID
	msgID := fmt.Sprintf("<%d.%s@%s>", time.Now().UnixNano(), "mdn", domainFromEmail(fromEmail))

	// Generate boundary for multipart message
	boundary := fmt.Sprintf("=_mdn_%d", time.Now().UnixNano())

	var buf bytes.Buffer

	// Write headers — every value through writeHeader (CR/LF stripped)
	writeHeader(&buf, "From", formatAddress(fromName, fromEmail))
	writeHeader(&buf, "To", formatAddress(recipient.Name, recipient.Address))
	writeHeader(&buf, "Subject", encodeSubject("Read: "+subject))
	writeHeader(&buf, "Date", time.Now().Format(time.RFC1123Z))
	writeHeader(&buf, "Message-ID", msgID)
	writeHeader(&buf, "MIME-Version", "1.0")
	writeHeader(&buf, "Content-Type", fmt.Sprintf("multipart/report; report-type=disposition-notification; boundary=\"%s\"", boundary))
	buf.WriteString("\r\n")

	// Write human-readable part
	buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	buf.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	buf.WriteString("\r\n")
	buf.WriteString("Your message\r\n\r\n")
	buf.WriteString(fmt.Sprintf("  To: %s\r\n", fromEmail))
	buf.WriteString(fmt.Sprintf("  Subject: %s\r\n", subject))
	buf.WriteString(fmt.Sprintf("  Sent: %s\r\n", originalMsg.Date.Format(time.RFC1123Z)))
	buf.WriteString("\r\n")
	buf.WriteString(fmt.Sprintf("was %s on %s.\r\n", disposition, time.Now().Format(time.RFC1123Z)))
	buf.WriteString("\r\n")

	// Write machine-readable disposition notification part
	buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	buf.WriteString("Content-Type: message/disposition-notification\r\n")
	buf.WriteString("\r\n")
	writeHeader(&buf, "Reporting-UA", "Aerion/1.0")
	// Only echo a Message-ID that still looks like one after cleaning
	if id := stripCRLF(originalMsg.MessageID); isMessageID(id) {
		writeHeader(&buf, "Original-Message-ID", id)
	}
	writeHeader(&buf, "Final-Recipient", "rfc822; "+fromEmail)
	writeHeader(&buf, "Original-Recipient", "rfc822; "+recipient.Address)
	writeHeader(&buf, "Disposition", "manual-action/MDN-sent-manually; "+string(disposition))
	buf.WriteString("\r\n")

	// Close multipart
	buf.WriteString(fmt.Sprintf("--%s--\r\n", boundary))

	return buf.Bytes(), nil
}

// ParseReceiptRecipient returns the bare address from a
// Disposition-Notification-To header, or an error when it is not a single
// well-formed address. The SMTP RCPT and the MDN's To header must come from
// this same parse so they can never disagree.
func ParseReceiptRecipient(header string) (string, error) {
	addr, err := mail.ParseAddress(header)
	if err != nil {
		return "", fmt.Errorf("invalid Disposition-Notification-To address: %w", err)
	}
	return addr.Address, nil
}

func stripCRLF(s string) string {
	return strings.NewReplacer("\r\n", "", "\r", "", "\n", "").Replace(s)
}

// isMessageID reports whether s has the shape of an RFC 5322 msg-id:
// angle-bracketed, with no whitespace inside.
func isMessageID(s string) bool {
	if len(s) < 3 || s[0] != '<' || s[len(s)-1] != '>' {
		return false
	}
	inner := s[1 : len(s)-1]
	return !strings.ContainsAny(inner, " \t<>")
}

// domainFromEmail extracts the domain part from an email address
func domainFromEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) == 2 {
		return parts[1]
	}
	return "localhost"
}

// formatAddress formats a name and email into a proper address string.
// Delegates to Address.String() so MDN headers get the same RFC 5322
// quoting + RFC 2047 encoding as the send path (#398).
func formatAddress(name, email string) string {
	return Address{Name: name, Address: email}.String()
}
