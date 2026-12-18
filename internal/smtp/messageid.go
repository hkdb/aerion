package smtp

import (
	"fmt"
	"net/mail"
	"strings"

	"github.com/google/uuid"
)

// messageIDFallbackDomain is the id-right used when the sender address has no
// usable ASCII domain. ".invalid" is reserved (RFC 2606 / RFC 6761) and can
// never collide with a real host, which is the one property a Message-ID
// right-hand side must have.
const messageIDFallbackDomain = "aerion.invalid"

// newMessageID returns an RFC 5322 Message-ID whose id-right is the domain of
// the sender's address, e.g. <uuid@example.com> (#487). The previous fixed
// "@aerion" suffix was not a fully qualified domain, which some spam filters
// score against; using the sender's own domain also matches what webmail and
// other clients emit.
func newMessageID(fromEmail string) string {
	return fmt.Sprintf("<%s@%s>", uuid.New().String(), domainFromEmail(fromEmail))
}

// domainFromEmail extracts the lowercased domain of an address for use as a
// Message-ID id-right. It accepts bare addresses ("user@example.com") and
// formatted ones ("Name <user@example.com>"). Anything without a plain ASCII
// domain (empty, malformed, internationalised) yields messageIDFallbackDomain
// so the header stays well-formed; id-right must be dot-atom-text, so a
// non-ASCII domain is not written verbatim.
func domainFromEmail(email string) string {
	addr := strings.TrimSpace(email)
	if parsed, err := mail.ParseAddress(addr); err == nil {
		addr = parsed.Address
	}
	at := strings.LastIndex(addr, "@")
	if at < 0 {
		return messageIDFallbackDomain
	}
	domain := strings.Trim(strings.TrimSpace(addr[at+1:]), "<>")
	if !validMessageIDDomain(domain) {
		return messageIDFallbackDomain
	}
	return strings.ToLower(domain)
}

// validMessageIDDomain reports whether s is usable as dot-atom-text id-right:
// non-empty ASCII letters, digits, '-' and '.', with no empty labels.
func validMessageIDDomain(s string) bool {
	if s == "" || strings.HasPrefix(s, ".") || strings.HasSuffix(s, ".") || strings.Contains(s, "..") {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '.':
		default:
			return false
		}
	}
	return true
}
