package notification

import "strings"

// escapeMarkup neutralises the three characters that start markup in a
// Desktop Notifications body (& < >) so a sender's subject cannot inject
// formatting or links (security report item 23). Quotes are left alone:
// they are harmless in text nodes and some servers show numeric entities
// literally.
func escapeMarkup(s string) string {
	return markupEscaper.Replace(s)
}

var markupEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// supportsBodyMarkup reports whether a notification server's capability
// list (org.freedesktop.Notifications.GetCapabilities) includes
// "body-markup", i.e. the server renders markup in the body.
func supportsBodyMarkup(caps []string) bool {
	for _, c := range caps {
		if c == "body-markup" {
			return true
		}
	}
	return false
}
