package themes

import (
	"fmt"
	"strconv"
	"strings"
)

// KDE / Plasma colour schemes (*.colors, and the same groups inside
// ~/.config/kdeglobals) are INI files whose [Colors:*] groups hold "r,g,b"
// values. Every Aerion variable has a direct source, so the mapping is exact.

// parseKDEScheme converts a Plasma colour scheme into palette declarations.
func parseKDEScheme(body string) ([]decl, error) {
	if strings.ContainsRune(body, 0) {
		return nil, fmt.Errorf("KDE scheme: file contains binary data")
	}
	ini := parseINI(body)

	color := func(section, key string) (rgba, bool) {
		v, ok := ini[section][key]
		if !ok || strings.TrimSpace(v) == "" {
			return rgba{}, false
		}
		return parseKDEColor(v)
	}
	must := func(section, key string) (rgba, error) {
		c, ok := color(section, key)
		if !ok {
			return rgba{}, fmt.Errorf("KDE scheme: missing or invalid [%s] %s", section, key)
		}
		return c, nil
	}
	or := func(c rgba, ok bool, fallback rgba) rgba {
		if ok {
			return c
		}
		return fallback
	}

	bg, err := must("Colors:Window", "BackgroundNormal")
	if err != nil {
		return nil, err
	}
	fg, err := must("Colors:Window", "ForegroundNormal")
	if err != nil {
		return nil, err
	}
	selection, err := must("Colors:Selection", "BackgroundNormal")
	if err != nil {
		return nil, err
	}

	var p paletteColors
	p.background, p.foreground = bg, fg

	viewBG, okV := color("Colors:View", "BackgroundNormal")
	viewFG, okVF := color("Colors:View", "ForegroundNormal")
	p.card = or(viewBG, okV, bg)
	p.cardFG = or(viewFG, okVF, fg)
	p.popover, p.popoverFG = p.card, p.cardFG

	// Plasma 6 stores a global accent in [General]; empty means "use the scheme".
	accent, okA := color("General", "AccentColor")
	p.primary = or(accent, okA, selection)
	selFG, okS := color("Colors:Selection", "ForegroundNormal")
	p.primaryFG = or(selFG, okS, contrastFG(p.primary))

	buttonBG, okB := color("Colors:Button", "BackgroundNormal")
	buttonFG, okBF := color("Colors:Button", "ForegroundNormal")
	p.secondary = or(buttonBG, okB, mix(bg, fg, 0.08))
	p.secondaryFG = or(buttonFG, okBF, fg)

	inactive, okI := color("Colors:Window", "ForegroundInactive")
	p.mutedFG = or(inactive, okI, mix(fg, bg, 0.45))

	negative, okN := color("Colors:Window", "ForegroundNegative")
	p.destructive = or(negative, okN, parseHex("da4453"))
	p.destructiveFG = contrastFG(p.destructive)

	p.border = mix(bg, fg, 0.15)

	return p.decls(), nil
}

// parseKDEColor reads "r,g,b" or "r,g,b,a" with 0..255 components.
func parseKDEColor(v string) (rgba, bool) {
	parts := strings.Split(strings.TrimSpace(v), ",")
	if len(parts) != 3 && len(parts) != 4 {
		return rgba{}, false
	}
	var ch [4]float64
	ch[3] = 255
	for i, part := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n < 0 || n > 255 {
			return rgba{}, false
		}
		ch[i] = float64(n)
	}
	return rgba{R: ch[0] / 255, G: ch[1] / 255, B: ch[2] / 255, A: ch[3] / 255}, true
}

// parseINI is the minimal reader the scheme files need: sections in
// brackets, key=value lines, '#' or ';' comments. Keys keep their case.
func parseINI(body string) map[string]map[string]string {
	out := map[string]map[string]string{}
	section := ""
	for _, raw := range strings.Split(body, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case line == "", strings.HasPrefix(line, "#"), strings.HasPrefix(line, ";"):
			continue
		case strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]"):
			section = strings.TrimSpace(line[1 : len(line)-1])
			if out[section] == nil {
				out[section] = map[string]string{}
			}
		default:
			key, value, ok := strings.Cut(line, "=")
			if !ok || section == "" {
				continue
			}
			// kdeglobals may carry locale/flag suffixes like "Key[$e]"; strip them.
			key = strings.TrimSpace(key)
			if i := strings.Index(key, "["); i > 0 {
				key = key[:i]
			}
			out[section][key] = strings.TrimSpace(value)
		}
	}
	return out
}
