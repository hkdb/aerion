// Package email provides email content processing utilities
package email

import (
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

// Sanitizer provides HTML email sanitization
type Sanitizer struct {
	policy    *bluemonday.Policy // viewer iframe: full policy
	appPolicy *bluemonday.Policy // application window: no class/id (see SanitizeForAppWindow)
}

// remoteBackgroundAttrRe is the only shape the background= attribute may take.
var remoteBackgroundAttrRe = regexp.MustCompile(`^https?://[^\s"'<>]+$`)

// NewSanitizer creates a new HTML sanitizer configured for email content
func NewSanitizer() *Sanitizer {
	return &Sanitizer{policy: buildPolicy(false), appPolicy: buildPolicy(true)}
}

// buildPolicy constructs the bluemonday policy. appWindow selects the
// variant for HTML rendered directly into the application window, which
// differs only in dropping class and id attributes (everything else is
// shared so the two variants cannot drift).
func buildPolicy(appWindow bool) *bluemonday.Policy {
	// Create a custom policy for email HTML
	p := bluemonday.NewPolicy()

	// ==========================================================================
	// Document structure
	// ==========================================================================
	p.AllowElements("html", "head", "body", "title", "meta", "link")

	// ==========================================================================
	// Semantic/structural elements
	// ==========================================================================
	p.AllowElements("div", "span", "p", "br", "hr", "wbr")
	p.AllowElements("h1", "h2", "h3", "h4", "h5", "h6")
	p.AllowElements("article", "section", "header", "footer", "main", "aside", "nav")
	p.AllowElements("figure", "figcaption")
	p.AllowElements("details", "summary")
	p.AllowElements("address")

	// ==========================================================================
	// Deprecated but commonly used in HTML emails
	// ==========================================================================
	p.AllowElements("center") // Used for centering content (common in email templates)
	p.AllowElements("font")   // Legacy font styling
	p.AllowElements("basefont")
	p.AllowElements("big")
	p.AllowElements("tt") // Teletype/monospace

	// ==========================================================================
	// Text formatting
	// ==========================================================================
	p.AllowElements("b", "i", "u", "s", "strong", "em", "mark", "small", "sub", "sup")
	p.AllowElements("del", "ins", "strike")
	p.AllowElements("abbr", "acronym")
	p.AllowElements("cite", "dfn", "q")
	p.AllowElements("kbd", "samp", "var")
	p.AllowElements("bdi", "bdo")
	p.AllowElements("ruby", "rt", "rp") // Ruby annotations (for East Asian text)
	p.AllowElements("time")
	p.AllowElements("data")

	// ==========================================================================
	// Lists
	// ==========================================================================
	p.AllowElements("ul", "ol", "li", "dl", "dt", "dd")
	p.AllowElements("menu")

	// ==========================================================================
	// Tables (heavily used in HTML emails for layout)
	// ==========================================================================
	p.AllowElements("table", "thead", "tbody", "tfoot", "tr", "th", "td")
	p.AllowElements("caption", "colgroup", "col")

	// ==========================================================================
	// Links
	// ==========================================================================
	p.AllowAttrs("href", "title", "name").OnElements("a")
	p.AllowElements("a")
	p.AllowRelativeURLs(false)
	p.RequireNoFollowOnLinks(true)
	p.RequireNoReferrerOnLinks(true)
	p.AddTargetBlankToFullyQualifiedLinks(true)

	// ==========================================================================
	// Images and media
	// ==========================================================================
	p.AllowAttrs("src", "alt", "title", "width", "height", "loading").OnElements("img")
	p.AllowElements("img")
	p.AllowElements("picture", "source")
	p.AllowElements("map", "area")

	// Allow cid: scheme for inline attachments, data: for base64, http/https for remote
	p.AllowURLSchemes("cid", "data", "http", "https", "mailto")

	// ==========================================================================
	// Blockquotes and code (common in email replies)
	// ==========================================================================
	p.AllowElements("blockquote", "pre", "code")

	// ==========================================================================
	// <style> elements: listed for clarity, but bluemonday strips <style> and
	// its contents regardless (it needs AllowUnsafe, which is never set), so
	// the only CSS that reaches the output is inline style="" — governed by
	// the property allowlist below.
	// ==========================================================================
	p.AllowElements("style")

	// ==========================================================================
	// Inline styles: explicit property allowlist (security report item 15).
	// Each property is validated by bluemonday's handler for it; anything not
	// listed is dropped. Properties that can reference a resource
	// (background, background-image, border-image*, list-style(-image),
	// cursor, filter, content, mask*, clip-path) are deliberately absent:
	// bluemonday validates the *decoded* value but emits the *original*, so a
	// CSS-escaped url(\68ttps://…) would pass a URL handler and still slip
	// past the remote-image regex. Positioning/overlay properties (position,
	// top/right/bottom/left, z-index, transform*, animation*, transition*)
	// are absent so message content cannot overlay app UI where no CSP
	// applies (composer quote, calendar description). Vendor prefixes
	// (mso-, -webkit-, …) are stripped by bluemonday before matching.
	// ==========================================================================
	p.AllowStyles(
		// text and fonts
		"color", "background-color",
		"font", "font-family", "font-size", "font-style", "font-weight", "font-variant", "font-stretch",
		"line-height", "letter-spacing", "word-spacing",
		"text-align", "text-align-last", "text-decoration", "text-decoration-color",
		"text-decoration-line", "text-decoration-style", "text-indent", "text-transform",
		"text-overflow", "text-shadow", "white-space", "word-break", "word-wrap", "overflow-wrap",
		"hyphens", "direction", "unicode-bidi", "writing-mode", "vertical-align",
		// box model
		"margin", "margin-top", "margin-right", "margin-bottom", "margin-left",
		"padding", "padding-top", "padding-right", "padding-bottom", "padding-left",
		"width", "height", "max-width", "max-height", "min-width", "min-height",
		"box-sizing", "display", "float", "clear", "overflow", "overflow-x", "overflow-y",
		"visibility", "opacity", "box-shadow",
		// borders (no border-image variants)
		"border", "border-top", "border-right", "border-bottom", "border-left",
		"border-color", "border-style", "border-width",
		"border-top-color", "border-top-style", "border-top-width",
		"border-right-color", "border-right-style", "border-right-width",
		"border-bottom-color", "border-bottom-style", "border-bottom-width",
		"border-left-color", "border-left-style", "border-left-width",
		"border-radius", "border-top-left-radius", "border-top-right-radius",
		"border-bottom-left-radius", "border-bottom-right-radius",
		"border-collapse", "border-spacing",
		"outline", "outline-color", "outline-style", "outline-width", "outline-offset",
		// tables, lists, print
		"table-layout", "caption-side", "empty-cells",
		"list-style-type", "list-style-position",
		"page-break-before", "page-break-after", "page-break-inside",
		"break-before", "break-after", "break-inside",
	).Globally()

	// ==========================================================================
	// Global attributes
	// ==========================================================================
	// class/id only where no app stylesheet can give them meaning
	if !appWindow {
		p.AllowAttrs("class", "id").Globally()
	}
	p.AllowAttrs("title").Globally()
	p.AllowAttrs("lang", "dir").Globally()
	p.AllowAttrs("role", "aria-label", "aria-hidden", "aria-describedby").Globally()

	// ==========================================================================
	// Table-specific attributes (crucial for email layouts)
	// ==========================================================================
	p.AllowAttrs("align", "valign", "width", "height", "border", "cellpadding", "cellspacing").OnElements("table", "td", "th", "tr", "tbody", "thead", "tfoot")
	p.AllowAttrs("colspan", "rowspan", "scope", "headers").OnElements("td", "th")
	p.AllowAttrs("bgcolor").OnElements("table", "td", "th", "tr", "tbody", "thead", "tfoot", "body", "center")
	// background= is not URL-checked by bluemonday (not a linkable element
	// attribute); only a canonical http(s) value may survive, which
	// BlockRemoteImages then neutralises. Scheme-relative "//host" is dropped.
	p.AllowAttrs("background").Matching(remoteBackgroundAttrRe).OnElements("table", "td", "th", "tr", "tbody", "thead", "tfoot", "body", "center")

	// ==========================================================================
	// Legacy formatting attributes
	// ==========================================================================
	p.AllowAttrs("color", "size", "face").OnElements("font", "basefont")
	p.AllowAttrs("align").OnElements("div", "p", "h1", "h2", "h3", "h4", "h5", "h6", "center", "img", "table", "td", "th", "tr")
	p.AllowAttrs("noshade", "size", "width").OnElements("hr")

	// ==========================================================================
	// Data attributes (used by email templates for lazy-loading, CSS selectors, etc.)
	// ==========================================================================
	p.AllowDataAttributes()

	return p
}

// Sanitize cleans HTML content for safe display
func (s *Sanitizer) Sanitize(html string) string {
	// Remove script tags for security
	html = removeScriptTags(html)
	// <style> blocks are stripped by bluemonday; only inline style="" survives,
	// restricted to the property allowlist in NewSanitizer.
	html = normalizeURLWhitespace(html)

	// Apply bluemonday sanitization
	return s.policy.Sanitize(html)
}

// urlAttrWhitespaceRe finds src= / href= values on <img> and <a> that start
// with http(s) and contain whitespace. Only the attribute value is captured.
var urlAttrWhitespaceRe = regexp.MustCompile(`(?i)(<(?:img|a)\b[^>]*?\b(?:src|href)\s*=\s*)(["'])(\s*https?://[^"']*[ \t\r\n][^"']*)(["'])`)

// normalizeURLWhitespace encodes whitespace inside http(s) src/href values
// the way the WHATWG URL parser does (trim, drop tabs/newlines, space →
// %20). bluemonday rejects any non-data: URL containing whitespace, which
// drops the whole attribute; personalised image services (Movable Ink and
// the like) routinely emit query strings with literal spaces that every
// browser accepts. Only http(s) values are touched, and the scheme allowlist,
// URL parse and relative-URL checks all still run afterwards.
func normalizeURLWhitespace(html string) string {
	return urlAttrWhitespaceRe.ReplaceAllStringFunc(html, func(match string) string {
		m := urlAttrWhitespaceRe.FindStringSubmatch(match)
		if len(m) < 5 {
			return match
		}
		v := strings.TrimSpace(m[3])
		v = strings.NewReplacer("\t", "", "\r", "", "\n", "", " ", "%20").Replace(v)
		return m[1] + m[2] + v + m[4]
	})
}

// SanitizeWithRemoteImageBlocking sanitizes HTML and replaces remote images with placeholders
func (s *Sanitizer) SanitizeWithRemoteImageBlocking(html string) string {
	// First sanitize
	sanitized := s.Sanitize(html)

	// Then replace remote images with placeholders
	return BlockRemoteImages(sanitized)
}

// removeScriptTags removes all script tags and their content
func removeScriptTags(html string) string {
	re := regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	return re.ReplaceAllString(html, "")
}

// removeStyleTags removes all style tags and their content
// Note: This removes <style> blocks but preserves inline style attributes
func removeStyleTags(html string) string {
	re := regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	return re.ReplaceAllString(html, "")
}

// BlockRemoteImages replaces remote image sources with a placeholder SVG,
// storing the original URL in a data-original-src attribute for later restoration.
func BlockRemoteImages(html string) string {
	// Match img tags with http/https sources
	re := regexp.MustCompile(`(?i)<img([^>]*)\ssrc=["'](https?://[^"']+)["']([^>]*)>`)

	result := re.ReplaceAllStringFunc(html, func(match string) string {
		// Extract the original src
		srcRe := regexp.MustCompile(`(?i)src=["'](https?://[^"']+)["']`)
		srcMatch := srcRe.FindStringSubmatch(match)
		if len(srcMatch) < 2 {
			return match
		}

		originalSrc := srcMatch[1]

		// Replace with a placeholder, storing original URL in data attribute
		return srcRe.ReplaceAllString(match, `src="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='100' height='100'%3E%3Crect fill='%23ddd' width='100' height='100'/%3E%3Ctext x='50%25' y='50%25' text-anchor='middle' dy='.3em' fill='%23666' font-size='12'%3EImage blocked%3C/text%3E%3C/svg%3E" data-original-src="`+escapeHTML(originalSrc)+`"`)
	})

	// Block remote URLs in CSS url() / image-set() references. Handles all
	// quote encodings: raw, decimal (&#39;/&#34;), hex (&#x27;/&#x22;), named
	// (&apos;/&quot;), plus scheme-relative "//host". Defence in depth for HTML
	// stored before the inline-style allowlist; the sanitizer policy is the
	// primary control (it drops every property that can carry a URL).
	cssURLRe := regexp.MustCompile(`(?i)url\(\s*(?:['"]|&#(?:39|x27|34|x22);|&(?:apos|quot);)?\s*(?:https?:)?//[^)]*?(?:['"]|&#(?:39|x27|34|x22);|&(?:apos|quot);)?\s*\)`)
	result = cssURLRe.ReplaceAllString(result, `url()`)
	cssImageSetRe := regexp.MustCompile(`(?i)(?:-webkit-)?image-set\([^)]*(?:https?:)?//[^)]*\)`)
	result = cssImageSetRe.ReplaceAllString(result, `none`)

	// Block HTML background attribute with remote URLs
	bgAttrRe := regexp.MustCompile(`(?i)\bbackground\s*=\s*["'](https?://[^"']+)["']`)
	result = bgAttrRe.ReplaceAllString(result, `background=""`)

	return result
}

// escapeHTML escapes HTML special characters for use in attributes
func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, `"`, "&quot;")
	s = strings.ReplaceAll(s, "'", "&#39;")
	return s
}

// ExtractPlainTextFromHTML converts HTML to plain text
func ExtractPlainTextFromHTML(html string) string {
	// Remove style and script content
	html = removeScriptTags(html)
	html = removeStyleTags(html)

	// Convert common block elements to newlines
	blockTags := regexp.MustCompile(`(?i)</(p|div|br|h[1-6]|li|tr)>`)
	html = blockTags.ReplaceAllString(html, "\n")

	// Handle <br> tags
	brTags := regexp.MustCompile(`(?i)<br[^>]*>`)
	html = brTags.ReplaceAllString(html, "\n")

	// Remove all remaining HTML tags
	tagRe := regexp.MustCompile(`<[^>]*>`)
	text := tagRe.ReplaceAllString(html, "")

	// Decode common HTML entities
	text = strings.ReplaceAll(text, "&nbsp;", " ")
	text = strings.ReplaceAll(text, "&amp;", "&")
	text = strings.ReplaceAll(text, "&lt;", "<")
	text = strings.ReplaceAll(text, "&gt;", ">")
	text = strings.ReplaceAll(text, "&quot;", `"`)
	text = strings.ReplaceAll(text, "&#39;", "'")

	// Collapse multiple whitespace
	wsRe := regexp.MustCompile(`[ \t]+`)
	text = wsRe.ReplaceAllString(text, " ")

	// Collapse multiple newlines
	nlRe := regexp.MustCompile(`\n{3,}`)
	text = nlRe.ReplaceAllString(text, "\n\n")

	return strings.TrimSpace(text)
}
