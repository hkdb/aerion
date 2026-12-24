package themes

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// rgba is a colour with components in 0..1.
type rgba struct{ R, G, B, A float64 }

var (
	hexRe  = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)
	funcRe = regexp.MustCompile(`^(rgba?|hsla?)\(\s*([^()]*?)\s*\)$`)
	sepRe  = regexp.MustCompile(`\s*[,/]\s*|\s+`)
)

// parseColorLiteral accepts the literal colour forms a palette or a scheme
// file may contain: #rgb, #rrggbb, #rrggbbaa, rgb()/rgba() with ints or
// percentages, hsl()/hsla() with comma or space separators ("deg" tolerated).
// Anything else, including url() and calc(), returns false.
func parseColorLiteral(s string) (rgba, bool) {
	s = strings.TrimSpace(s)
	if m := hexRe.FindStringSubmatch(s); m != nil {
		return parseHex(m[1]), true
	}
	m := funcRe.FindStringSubmatch(s)
	if m == nil {
		return rgba{}, false
	}
	parts := sepRe.Split(strings.TrimSpace(m[2]), -1)
	if len(parts) != 3 && len(parts) != 4 {
		return rgba{}, false
	}
	switch strings.ToLower(m[1]) {
	case "rgb", "rgba":
		return parseRGBParts(parts)
	default:
		return parseHSLParts(parts)
	}
}

// parseHex reads a 3-, 6- or 8-digit hex string without the leading '#'.
func parseHex(h string) rgba {
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	v, _ := strconv.ParseUint(h[:6], 16, 32)
	c := rgba{
		R: float64(v>>16&0xff) / 255,
		G: float64(v>>8&0xff) / 255,
		B: float64(v&0xff) / 255,
		A: 1,
	}
	if len(h) == 8 {
		a, _ := strconv.ParseUint(h[6:], 16, 32)
		c.A = float64(a) / 255
	}
	return c
}

func parseRGBParts(parts []string) (rgba, bool) {
	var ch [3]float64
	for i := 0; i < 3; i++ {
		v, ok := parseChannel(parts[i], 255)
		if !ok {
			return rgba{}, false
		}
		ch[i] = v
	}
	c := rgba{R: ch[0], G: ch[1], B: ch[2], A: 1}
	if len(parts) == 4 {
		a, ok := parseAlpha(parts[3])
		if !ok {
			return rgba{}, false
		}
		c.A = a
	}
	return c, true
}

func parseHSLParts(parts []string) (rgba, bool) {
	hs := strings.TrimSuffix(strings.ToLower(parts[0]), "deg")
	h, err := strconv.ParseFloat(hs, 64)
	if err != nil {
		return rgba{}, false
	}
	s, ok1 := parsePercent(parts[1])
	l, ok2 := parsePercent(parts[2])
	if !ok1 || !ok2 {
		return rgba{}, false
	}
	c := hslToRGB(h, s, l)
	if len(parts) == 4 {
		a, ok := parseAlpha(parts[3])
		if !ok {
			return rgba{}, false
		}
		c.A = a
	}
	return c, true
}

// parseChannel reads "128" (0..max) or "50%" into 0..1.
func parseChannel(s string, max float64) (float64, bool) {
	if p, ok := parsePercent(s); ok {
		return p, true
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v < 0 || v > max {
		return 0, false
	}
	return v / max, true
}

// parsePercent reads "55%" into 0..1; the % is required.
func parsePercent(s string) (float64, bool) {
	if !strings.HasSuffix(s, "%") {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
	if err != nil || v < 0 || v > 100 {
		return 0, false
	}
	return v / 100, true
}

// parseAlpha reads "0.5" or "50%" into 0..1.
func parseAlpha(s string) (float64, bool) {
	if p, ok := parsePercent(s); ok {
		return p, true
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v < 0 || v > 1 {
		return 0, false
	}
	return v, true
}

func hslToRGB(h, s, l float64) rgba {
	h = math.Mod(math.Mod(h, 360)+360, 360) / 360
	if s == 0 {
		return rgba{R: l, G: l, B: l, A: 1}
	}
	q := l + s - l*s
	if l < 0.5 {
		q = l * (1 + s)
	}
	p := 2*l - q
	hue := func(t float64) float64 {
		if t < 0 {
			t++
		}
		if t > 1 {
			t--
		}
		switch {
		case t < 1.0/6:
			return p + (q-p)*6*t
		case t < 0.5:
			return q
		case t < 2.0/3:
			return p + (q-p)*(2.0/3-t)*6
		default:
			return p
		}
	}
	return rgba{R: hue(h + 1.0/3), G: hue(h), B: hue(h - 1.0/3), A: 1}
}

func rgbToHSL(c rgba) (h, s, l float64) {
	max := math.Max(c.R, math.Max(c.G, c.B))
	min := math.Min(c.R, math.Min(c.G, c.B))
	l = (max + min) / 2
	if max == min {
		return 0, 0, l
	}
	d := max - min
	s = d / (max + min)
	if l > 0.5 {
		s = d / (2 - max - min)
	}
	switch max {
	case c.R:
		h = (c.G - c.B) / d
		if c.G < c.B {
			h += 6
		}
	case c.G:
		h = (c.B-c.R)/d + 2
	default:
		h = (c.R-c.G)/d + 4
	}
	return h * 60, s, l
}

// toTriplet renders a colour as the bare "h s% l%" form Aerion's variables use.
func toTriplet(c rgba) string {
	h, s, l := rgbToHSL(c)
	return fmt.Sprintf("%d %d%% %d%%", int(math.Round(h))%360, int(math.Round(s*100)), int(math.Round(l*100)))
}

// lightnessPercent returns the HSL lightness as an integer percentage.
func lightnessPercent(c rgba) int {
	_, _, l := rgbToHSL(c)
	return int(math.Round(l * 100))
}

// luminance is the WCAG relative luminance (0 = black, 1 = white).
func luminance(c rgba) float64 {
	lin := func(v float64) float64 {
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// isDark reports whether a background colour reads as dark.
func isDark(c rgba) bool { return luminance(c) < 0.5 }

// blendOver composites fg (with alpha) over an opaque bg.
func blendOver(fg, bg rgba) rgba {
	a := fg.A
	return rgba{
		R: fg.R*a + bg.R*(1-a),
		G: fg.G*a + bg.G*(1-a),
		B: fg.B*a + bg.B*(1-a),
		A: 1,
	}
}

// mix interpolates from a toward b by t (0 = a, 1 = b), GTK mix() semantics.
func mix(a, b rgba, t float64) rgba {
	return rgba{
		R: a.R + (b.R-a.R)*t,
		G: a.G + (b.G-a.G)*t,
		B: a.B + (b.B-a.B)*t,
		A: a.A + (b.A-a.A)*t,
	}
}

// shade scales lightness, GTK shade() semantics (1 = unchanged).
func shade(c rgba, f float64) rgba {
	h, s, l := rgbToHSL(c)
	out := hslToRGB(h, s, math.Min(1, math.Max(0, l*f)))
	out.A = c.A
	return out
}

// contrastFG picks white or near-black text for a background.
func contrastFG(bg rgba) rgba {
	if isDark(bg) {
		return rgba{R: 1, G: 1, B: 1, A: 1}
	}
	return rgba{R: 0.1, G: 0.1, B: 0.1, A: 1}
}
