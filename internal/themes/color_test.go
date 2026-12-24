package themes

import (
	"math"
	"testing"
)

func TestParseColorLiteral(t *testing.T) {
	cases := []struct {
		in   string
		want string // triplet
		ok   bool
	}{
		{"#3584e4", "213 76% 55%", true},
		{"#FFF", "0 0% 100%", true},
		{"#000000ff", "0 0% 0%", true},
		{"rgb(53, 132, 228)", "213 76% 55%", true},
		{"rgb(53 132 228)", "213 76% 55%", true},
		{"rgba(53,132,228,0.5)", "213 76% 55%", true},
		{"rgb(100%, 0%, 0%)", "0 100% 50%", true},
		{"hsl(213, 76%, 55%)", "213 76% 55%", true},
		{"hsl(213 76% 55%)", "213 76% 55%", true},
		{"hsl(213deg 76% 55% / 0.4)", "213 76% 55%", true},
		{"hsla(0, 0%, 0%, 1)", "0 0% 0%", true},
		{"205 69% 49%", "", false}, // bare triplet is not a literal; the palette grammar handles it
		{"url(https://evil.example/x.png)", "", false},
		{"calc(1 + 2)", "", false},
		{"#zzz", "", false},
		{"rgb(1,2)", "", false},
		{"rgb(300,0,0)", "", false},
		{"hsl(1 2 3)", "", false},
		{"rgb(1,2,3) rgb(4,5,6)", "", false},
	}
	for _, tc := range cases {
		c, ok := parseColorLiteral(tc.in)
		if ok != tc.ok {
			t.Errorf("parseColorLiteral(%q) ok = %v, want %v", tc.in, ok, tc.ok)
			continue
		}
		if ok && toTriplet(c) != tc.want {
			t.Errorf("parseColorLiteral(%q) = %q, want %q", tc.in, toTriplet(c), tc.want)
		}
	}
}

func TestTripletRoundTrip(t *testing.T) {
	// Built-in Solarized blue: 205 69% 49% must survive HSL → RGB → HSL.
	c := hslToRGB(205, 0.69, 0.49)
	if got := toTriplet(c); got != "205 69% 49%" {
		t.Fatalf("round trip = %q", got)
	}
	if got := toTriplet(parseHex("242424")); got != "0 0% 14%" {
		t.Fatalf("grey = %q", got)
	}
}

func TestColorHelpers(t *testing.T) {
	white := rgba{1, 1, 1, 1}
	black := rgba{0, 0, 0, 1}
	if !isDark(parseHex("242424")) || isDark(parseHex("fafafa")) {
		t.Fatal("isDark misclassified Adwaita backgrounds")
	}
	if got := blendOver(rgba{1, 1, 1, 0.5}, black); math.Abs(got.R-0.5) > 1e-9 || got.A != 1 {
		t.Fatalf("blendOver = %+v", got)
	}
	if got := mix(black, white, 0.25); math.Abs(got.R-0.25) > 1e-9 {
		t.Fatalf("mix = %+v", got)
	}
	if got := shade(rgba{0.5, 0.5, 0.5, 1}, 0.5); math.Abs(got.R-0.25) > 1e-9 {
		t.Fatalf("shade = %+v", got)
	}
	if contrastFG(black) != white || contrastFG(white) == white {
		t.Fatal("contrastFG picked the wrong text colour")
	}
	if lightnessPercent(parseHex("1e1e1e")) != 12 {
		t.Fatalf("lightnessPercent = %d", lightnessPercent(parseHex("1e1e1e")))
	}
}
