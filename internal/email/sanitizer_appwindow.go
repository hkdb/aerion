package email

// SanitizeForAppWindow is Sanitize plus remote-image blocking for HTML that
// is rendered directly into the application window (extension content such
// as synced calendar descriptions) rather than into the isolated viewer
// iframe. There the app's own stylesheet applies, so class and id attributes
// are dropped: a sender could otherwise borrow utility classes (position
// fixed, inset-0, z-index) to draw over the UI. Inline styles stay
// restricted to the same allowlist as mail, and <style> blocks are dropped
// as they are everywhere.
func (s *Sanitizer) SanitizeForAppWindow(html string) string {
	html = removeScriptTags(html)
	html = normalizeURLWhitespace(html)
	return BlockRemoteImages(s.appPolicy.Sanitize(html))
}
