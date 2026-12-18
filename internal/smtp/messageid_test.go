package smtp

import (
	"regexp"
	"strings"
	"testing"
)

func TestDomainFromEmail(t *testing.T) {
	cases := []struct{ in, want string }{
		{"user@example.com", "example.com"},
		{"User Name <user@Example.COM>", "example.com"},
		{"  user@sub.example.org  ", "sub.example.org"},
		{"\"Last, First\" <first@example.net>", "example.net"},
		{"user@", messageIDFallbackDomain},
		{"", messageIDFallbackDomain},
		{"no-at-sign", messageIDFallbackDomain},
		{"user@exa mple.com", messageIDFallbackDomain},
		{"user@.example.com", messageIDFallbackDomain},
		{"user@bücher.example", messageIDFallbackDomain},
	}
	for _, c := range cases {
		if got := domainFromEmail(c.in); got != c.want {
			t.Errorf("domainFromEmail(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// Regression for #487: outgoing mail must not carry the old "@aerion"
// pseudo-domain; the id-right is the sender's domain.
func TestToRFC822_MessageIDUsesSenderDomain(t *testing.T) {
	m := &ComposeMessage{
		From:     Address{Name: "Sender", Address: "sender@Example.COM"},
		To:       []Address{{Address: "rcpt@example.net"}},
		Subject:  "hi",
		TextBody: "body",
	}
	raw, err := m.ToRFC822()
	if err != nil {
		t.Fatalf("ToRFC822: %v", err)
	}
	re := regexp.MustCompile(`(?m)^Message-ID: <[0-9a-f-]{36}@example\.com>\r?$`)
	if !re.Match(raw) {
		t.Fatalf("Message-ID header missing or wrong domain:\n%s", firstLines(string(raw), 12))
	}
	if strings.Contains(string(raw), "@aerion>") {
		t.Fatal("legacy @aerion Message-ID still emitted")
	}
}

func firstLines(s string, n int) string {
	lines := strings.SplitN(s, "\n", n+1)
	if len(lines) > n {
		lines = lines[:n]
	}
	return strings.Join(lines, "\n")
}
