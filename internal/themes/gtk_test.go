package themes

import (
	"strings"
	"testing"
)

// The shape adw-gtk3 / Gradience write to ~/.config/gtk-4.0/gtk.css.
const adwDark = `@define-color accent_color #78aeed;
@define-color accent_bg_color #3584e4;
@define-color accent_fg_color #ffffff;
@define-color destructive_bg_color #c01c28;
@define-color destructive_fg_color #ffffff;
@define-color window_bg_color #242424;
@define-color window_fg_color #ffffff;
@define-color view_bg_color #1e1e1e;
@define-color view_fg_color #ffffff;
@define-color headerbar_bg_color #303030;
@define-color headerbar_fg_color #ffffff;
@define-color card_bg_color rgba(255, 255, 255, 0.08);
@define-color card_fg_color #ffffff;
@define-color popover_bg_color #383838;
@define-color popover_fg_color #ffffff;
@define-color borders rgba(255, 255, 255, 0.15);

/* anything else in the file is ignored */
window.background { background-color: @window_bg_color; }
`

// GTK3 themes use the theme_* names, reference each other, and lean on
// shade()/mix()/alpha().
const gtk3Light = `@define-color theme_fg_color #2e3436;
@define-color theme_bg_color #f6f5f4;
@define-color theme_base_color #ffffff;
@define-color theme_text_color black;
@define-color theme_selected_bg_color #3584e4;
@define-color theme_selected_fg_color #ffffff;
@define-color borders mix(@theme_fg_color, @theme_bg_color, 0.8);
@define-color error_color #cc0000;
@define-color unused shade(@theme_bg_color, 0.9);
@define-color loop_a @loop_b;
@define-color loop_b @loop_a;
`

func TestParseGTKThemeLibadwaita(t *testing.T) {
	decls, err := parseGTKTheme(adwDark)
	if err != nil {
		t.Fatalf("parseGTKTheme: %v", err)
	}
	if err := validateDecls(decls); err != nil {
		t.Fatalf("adapter output failed the palette gate: %v", err)
	}
	m := declMap(decls)
	want := map[string]string{
		"color-scheme":         "dark",
		"--background":         toTriplet(parseHex("242424")),
		"--foreground":         "0 0% 100%",
		"--primary":            toTriplet(parseHex("3584e4")),
		"--primary-foreground": "0 0% 100%",
		"--popover":            toTriplet(parseHex("383838")),
		"--secondary":          toTriplet(parseHex("303030")),
		"--destructive":        toTriplet(parseHex("c01c28")),
		"--card":               toTriplet(blendOver(rgba{1, 1, 1, 0.08}, parseHex("242424"))),
		"--border":             toTriplet(blendOver(rgba{1, 1, 1, 0.15}, parseHex("242424"))),
	}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("%s = %q, want %q", k, m[k], v)
		}
	}
	if m["--dark-mail-bg-l"] == "" {
		t.Error("dark theme should set --dark-mail-bg-l")
	}
}

func TestParseGTKThemeGTK3(t *testing.T) {
	decls, err := parseGTKTheme(gtk3Light)
	if err != nil {
		t.Fatalf("parseGTKTheme: %v", err)
	}
	m := declMap(decls)
	if m["color-scheme"] != "light" {
		t.Errorf("scheme = %q, want light", m["color-scheme"])
	}
	if m["--background"] != toTriplet(parseHex("f6f5f4")) || m["--card"] != "0 0% 100%" {
		t.Errorf("background/card = %q / %q", m["--background"], m["--card"])
	}
	if m["--primary"] != toTriplet(parseHex("3584e4")) {
		t.Errorf("primary = %q", m["--primary"])
	}
	wantBorder := toTriplet(mix(parseHex("2e3436"), parseHex("f6f5f4"), 0.8))
	if m["--border"] != wantBorder {
		t.Errorf("border = %q, want %q (mix() not evaluated)", m["--border"], wantBorder)
	}
	if m["--destructive"] != toTriplet(parseHex("cc0000")) {
		t.Errorf("destructive = %q (error_color fallback)", m["--destructive"])
	}
	if m["--dark-mail-bg-l"] != "" {
		t.Error("light theme must not set --dark-mail-bg-l")
	}
}

func TestParseGTKThemeFallbacksAndErrors(t *testing.T) {
	// Only background + foreground: everything else derives.
	decls, err := parseGTKTheme("@define-color window_bg_color #ffffff;\n@define-color window_fg_color #000000;\n")
	if err != nil {
		t.Fatal(err)
	}
	m := declMap(decls)
	if m["--primary"] != toTriplet(parseHex("3584e4")) || m["--card"] != "0 0% 100%" {
		t.Errorf("fallbacks: primary=%q card=%q", m["--primary"], m["--card"])
	}

	if _, err := parseGTKTheme("@define-color accent_bg_color #3584e4;\n"); err == nil || !strings.Contains(err.Error(), "window_bg_color") {
		t.Fatalf("expected missing background error, got %v", err)
	}
	if _, err := parseGTKTheme("body { color: red }"); err == nil {
		t.Fatal("expected no-define-color error")
	}

	// A cycle or an unknown function leaves that colour missing, never panics.
	r := gtkResolver{defs: map[string]string{"a": "@b", "b": "@a", "f": "foo(#fff)", "u": "url(x)"}, cache: map[string]*rgba{}}
	for _, n := range []string{"a", "f", "u", "missing"} {
		if _, ok := r.lookup(n); ok {
			t.Errorf("%q should be unresolvable", n)
		}
	}
}

func TestSplitCall(t *testing.T) {
	fn, args, ok := splitCall("mix(rgb(1, 2, 3), @x, 0.5)")
	if !ok || fn != "mix" || len(args) != 3 || args[0] != "rgb(1, 2, 3)" || args[1] != "@x" || args[2] != "0.5" {
		t.Fatalf("splitCall = %q %q %v", fn, args, ok)
	}
	if _, _, ok := splitCall("mix(a, b"); ok {
		t.Fatal("unbalanced call accepted")
	}
}
