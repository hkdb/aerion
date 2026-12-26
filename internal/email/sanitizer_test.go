package email

import (
	"strings"
	"testing"
)

func TestSanitize_RemovesScripts(t *testing.T) {
	s := NewSanitizer()
	input := `<p>Hello</p><script>alert('xss')</script><p>World</p>`
	result := s.Sanitize(input)

	if strings.Contains(result, "<script") {
		t.Fatalf("expected script tag removed, got: %s", result)
	}
	if strings.Contains(result, "alert") {
		t.Fatalf("expected script content removed, got: %s", result)
	}
}

func TestSanitize_PreservesBasicHTML(t *testing.T) {
	s := NewSanitizer()
	input := `<p><b>bold</b></p>`
	result := s.Sanitize(input)

	if !strings.Contains(result, "<p>") {
		t.Fatalf("expected <p> preserved, got: %s", result)
	}
	if !strings.Contains(result, "<b>") {
		t.Fatalf("expected <b> preserved, got: %s", result)
	}
	if !strings.Contains(result, "bold") {
		t.Fatalf("expected text preserved, got: %s", result)
	}
}

func TestSanitize_StripsStyleTags(t *testing.T) {
	s := NewSanitizer()
	input := `<style>.foo{color:red}</style><p>text</p>`
	result := s.Sanitize(input)

	if strings.Contains(result, "<style>") {
		t.Fatalf("expected <style> stripped, got: %s", result)
	}
	if !strings.Contains(result, "<p>text</p>") {
		t.Fatalf("expected <p> content preserved, got: %s", result)
	}
}

func TestSanitizeWithRemoteImageBlocking_BlocksHTTP(t *testing.T) {
	s := NewSanitizer()
	input := `<img src="https://example.com/img.png">`
	result := s.SanitizeWithRemoteImageBlocking(input)

	// The src attribute should now be the SVG placeholder, not the original URL
	if !strings.Contains(result, `src="data:image/svg+xml`) {
		t.Fatalf("expected SVG placeholder in src, got: %s", result)
	}
	if !strings.Contains(result, `data-original-src="https://example.com/img.png"`) {
		t.Fatalf("expected original URL in data-original-src, got: %s", result)
	}
}

// Movable Ink style personalised image URLs carry literal spaces in the
// query string; bluemonday would drop the whole src. The pre-pass encodes
// them the way a browser does, so the image survives and gets blocked
// like any other remote image.
func TestSanitizeWithRemoteImageBlocking_EncodesWhitespaceInSrc(t *testing.T) {
	s := NewSanitizer()
	input := `<img width="280" src="https://mi.example.com/p/rp/abc.png?mi_u=X&amp;mi_ign=26 December 2026&amp;q=1" alt="Sale">`
	result := s.SanitizeWithRemoteImageBlocking(input)

	if !strings.Contains(result, `data-original-src="https://mi.example.com/p/rp/abc.png?mi_u=X`) ||
		!strings.Contains(result, `mi_ign=26%20December%202026`) {
		t.Fatalf("expected space-encoded URL kept in data-original-src, got: %s", result)
	}
	if !strings.Contains(result, `src="data:image/svg+xml`) {
		t.Fatalf("expected remote image still blocked, got: %s", result)
	}
}

func TestSanitize_EncodesWhitespaceInHref(t *testing.T) {
	s := NewSanitizer()
	input := `<a href="https://example.com/a b?c=d e">link</a>`
	result := s.Sanitize(input)

	if !strings.Contains(result, `href="https://example.com/a%20b?c=d%20e"`) {
		t.Fatalf("expected space-encoded href, got: %s", result)
	}
}

// The pre-pass must not create a path for scheme smuggling: non-http(s)
// values are left alone and bluemonday's scheme allowlist still rejects them.
func TestSanitize_WhitespaceNormalizationLeavesOtherSchemesToPolicy(t *testing.T) {
	s := NewSanitizer()
	for _, input := range []string{
		"<a href=\"java\tscript:alert(1)\">x</a>",
		`<a href="javascript :alert(1)">x</a>`,
		"<img src=\"java\nscript:alert(1)\">",
	} {
		result := s.Sanitize(input)
		if strings.Contains(strings.ToLower(result), "script:") {
			t.Fatalf("expected dangerous scheme dropped for %q, got: %s", input, result)
		}
	}
	// data: URLs keep bluemonday's own whitespace handling (base64 line breaks).
	data := "<img src=\"data:image/png;base64,ab\ncd\">"
	if !strings.Contains(s.Sanitize(data), `src="data:image/png;base64,abcd"`) {
		t.Fatalf("expected data: URL untouched by the pre-pass, got: %s", s.Sanitize(data))
	}
}

func TestSanitizeWithRemoteImageBlocking_AllowsCID(t *testing.T) {
	s := NewSanitizer()
	input := `<img src="cid:abc123">`
	result := s.SanitizeWithRemoteImageBlocking(input)

	if !strings.Contains(result, `src="cid:abc123"`) {
		t.Fatalf("expected cid: src preserved, got: %s", result)
	}
}

func TestSanitizeWithRemoteImageBlocking_AllowsData(t *testing.T) {
	s := NewSanitizer()
	input := `<img src="data:image/png;base64,abc">`
	result := s.SanitizeWithRemoteImageBlocking(input)

	if !strings.Contains(result, `src="data:image/png;base64,abc"`) {
		t.Fatalf("expected data: src preserved, got: %s", result)
	}
}

func TestExtractPlainTextFromHTML(t *testing.T) {
	input := `<p>Hello</p><p>World</p>`
	result := ExtractPlainTextFromHTML(input)

	if !strings.Contains(result, "Hello") {
		t.Fatalf("expected 'Hello' in result, got: %s", result)
	}
	if !strings.Contains(result, "World") {
		t.Fatalf("expected 'World' in result, got: %s", result)
	}
}

func TestExtractPlainTextFromHTML_Entities(t *testing.T) {
	input := `<p>&amp; &lt;</p>`
	result := ExtractPlainTextFromHTML(input)

	if !strings.Contains(result, "& <") {
		t.Fatalf("expected '& <' in result, got: %s", result)
	}
}

// TestSanitize_InlineStyleAllowlist (security report item 15): inline CSS is
// limited to an explicit property list, so a style can no longer reference a
// remote resource through escapes, image-set() or scheme-relative URLs that
// the url() regex does not see.
func TestSanitize_InlineStyleAllowlist(t *testing.T) {
	s := NewSanitizer()

	kept := s.Sanitize(`<p style="color:#333; font-size:14px; padding:4px; border:1px solid #ccc; background-color:#fff; -webkit-border-radius:4px">x</p>`)
	// Vendor prefixes are stripped before matching, so -webkit-border-radius is
	// validated as border-radius and emitted as written.
	for _, want := range []string{"color: #333", "font-size: 14px", "padding: 4px", "border: 1px solid #ccc", "background-color: #fff", "-webkit-border-radius: 4px"} {
		if !strings.Contains(kept, want) {
			t.Errorf("safe declaration %q dropped:\n%s", want, kept)
		}
	}

	dropped := []string{
		`background-image:url(\68ttps://evil.test/x)`,
		`background:url(//evil.test/x)`,
		`background-image:image-set("https://evil.test/x" 1x)`,
		`background: u\72l(https://evil.test/x)`,
		`cursor:url(https://evil.test/c.cur), auto`,
		`list-style:url(https://evil.test/b.png)`,
		`position:absolute; z-index:9999`,
	}
	for _, decl := range dropped {
		out := s.Sanitize(`<td style="` + decl + `">x</td>`)
		if strings.Contains(out, "evil.test") || strings.Contains(out, "url(") || strings.Contains(out, "image-set") || strings.Contains(out, "position") {
			t.Errorf("unsafe declaration survived: %q ->\n%s", decl, out)
		}
	}
}

// TestSanitize_BackgroundAttribute: the HTML background attribute only
// survives as a canonical http(s) URL, which BlockRemoteImages then
// neutralises; scheme-relative values are dropped outright.
func TestSanitize_BackgroundAttribute(t *testing.T) {
	s := NewSanitizer()
	if out := s.Sanitize(`<table background="//evil.test/x"><tr><td>x</td></tr></table>`); strings.Contains(out, "evil.test") {
		t.Errorf("scheme-relative background attribute survived:\n%s", out)
	}
	out := s.SanitizeWithRemoteImageBlocking(`<table background="https://evil.test/x"><tr><td>x</td></tr></table>`)
	if strings.Contains(out, "evil.test") {
		t.Errorf("remote background attribute not neutralised:\n%s", out)
	}
}

// TestBlockRemoteImages_CSSVariants: defence in depth on already-stored HTML
// — scheme-relative and image-set() references are blanked; cid:/data: stay.
func TestBlockRemoteImages_CSSVariants(t *testing.T) {
	cases := map[string]bool{
		`<p style="background:url(//evil.test/x)">x</p>`:                        false,
		`<p style="background-image:image-set('https://evil.test/x' 1x)">x</p>`: false,
		`<p style="background:url(https://evil.test/x)">x</p>`:                  false,
		`<p style="background:url(cid:part1)">x</p>`:                            true,
		`<p style="background:url(data:image/png;base64,AAAA)">x</p>`:           true,
	}
	for in, mustKeep := range cases {
		out := BlockRemoteImages(in)
		keptURL := strings.Contains(out, "evil.test") || strings.Contains(out, "cid:part1") || strings.Contains(out, "data:image")
		if keptURL != mustKeep {
			t.Errorf("BlockRemoteImages(%q) = %q, keep=%v", in, out, mustKeep)
		}
	}
}

// TestSanitizeForAppWindow_DropsClassAndID: HTML rendered in the application
// window cannot carry class/id (it would borrow the app's stylesheet), while
// the viewer variant keeps them.
func TestSanitizeForAppWindow_DropsClassAndID(t *testing.T) {
	s := NewSanitizer()
	input := `<div class="fixed inset-0 z-50" id="x" style="color:red;position:fixed">hi</div>`

	app := s.SanitizeForAppWindow(input)
	for _, bad := range []string{"class=", "id=", "position"} {
		if strings.Contains(app, bad) {
			t.Fatalf("app-window output still contains %q: %s", bad, app)
		}
	}
	if !strings.Contains(app, "color: red") || !strings.Contains(app, "hi") {
		t.Fatalf("app-window output lost allowed content: %s", app)
	}

	viewer := s.Sanitize(input)
	if !strings.Contains(viewer, `class="fixed inset-0 z-50"`) || !strings.Contains(viewer, `id="x"`) {
		t.Fatalf("viewer variant must keep class/id: %s", viewer)
	}
}
