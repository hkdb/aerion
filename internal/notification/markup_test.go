package notification

import "testing"

func TestEscapeMarkup(t *testing.T) {
	cases := map[string]string{
		"plain subject":                   "plain subject",
		"Q&A tomorrow":                    "Q&amp;A tomorrow",
		`a & <b>bold</b> > x`:             "a &amp; &lt;b&gt;bold&lt;/b&gt; &gt; x",
		`<a href="https://x.test">go</a>`: `&lt;a href="https://x.test"&gt;go&lt;/a&gt;`,
		"":                                "",
	}
	for in, want := range cases {
		if got := escapeMarkup(in); got != want {
			t.Errorf("escapeMarkup(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSupportsBodyMarkup(t *testing.T) {
	if !supportsBodyMarkup([]string{"actions", "body", "body-markup", "icon-static"}) {
		t.Fatal("body-markup present but not detected")
	}
	if supportsBodyMarkup([]string{"actions", "body"}) {
		t.Fatal("body-markup absent but reported")
	}
	if supportsBodyMarkup(nil) {
		t.Fatal("nil capabilities reported as markup")
	}
}
