package themes

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// GTK / libadwaita themes expose their palette as `@define-color name value;`
// statements (Gradience and adw-gtk3 write them to ~/.config/gtk-4.0/gtk.css,
// GTK3 themes carry them at the top of gtk-3.0/gtk.css). Only those statements
// are read; the rest of the file is ignored and never injected. Values may be
// literals, @references, or the GTK colour functions alpha(), mix(), shade(),
// lighter() and darker(). Anything else leaves that colour undefined and the
// fallback chain below fills it in, so the result is best-effort by design.

var defineColorRe = regexp.MustCompile(`@define-color\s+([A-Za-z0-9_-]+)\s+([^;]+);`)

const maxGTKDepth = 10

// hasGTKDefineColors reports whether a .css body is a GTK theme rather than a
// palette file.
func hasGTKDefineColors(body string) bool {
	return strings.Contains(body, "@define-color")
}

// parseGTKTheme converts a GTK theme's named colours into palette declarations.
func parseGTKTheme(body string) ([]decl, error) {
	if strings.ContainsRune(body, 0) {
		return nil, fmt.Errorf("GTK theme: file contains binary data")
	}
	defs := map[string]string{}
	for _, m := range defineColorRe.FindAllStringSubmatch(body, -1) {
		defs[m[1]] = strings.TrimSpace(m[2])
	}
	if len(defs) == 0 {
		return nil, fmt.Errorf("GTK theme: no @define-color statements found")
	}

	r := gtkResolver{defs: defs, cache: map[string]*rgba{}}
	first := func(names ...string) (rgba, bool) {
		for _, n := range names {
			if c, ok := r.lookup(n); ok {
				return c, true
			}
		}
		return rgba{}, false
	}

	bg, ok := first("window_bg_color", "theme_bg_color")
	if !ok {
		return nil, fmt.Errorf("GTK theme: neither window_bg_color nor theme_bg_color is defined")
	}
	fg, ok := first("window_fg_color", "theme_fg_color")
	if !ok {
		return nil, fmt.Errorf("GTK theme: neither window_fg_color nor theme_fg_color is defined")
	}
	over := func(c rgba) rgba { // translucent named colours sit on the window background
		if c.A < 1 {
			return blendOver(c, bg)
		}
		return c
	}
	or := func(c rgba, ok bool, fallback rgba) rgba {
		if ok {
			return over(c)
		}
		return fallback
	}

	var p paletteColors
	p.background, p.foreground = over(bg), over(fg)

	card, okC := first("card_bg_color", "view_bg_color", "theme_base_color")
	p.card = or(card, okC, p.background)
	cardFG, okCF := first("card_fg_color", "view_fg_color", "theme_text_color")
	p.cardFG = or(cardFG, okCF, p.foreground)

	popover, okP := first("popover_bg_color", "headerbar_bg_color", "view_bg_color")
	p.popover = or(popover, okP, p.background)
	popoverFG, okPF := first("popover_fg_color")
	p.popoverFG = or(popoverFG, okPF, p.foreground)

	primary, okPr := first("accent_bg_color", "theme_selected_bg_color")
	p.primary = or(primary, okPr, parseHex("3584e4"))
	primaryFG, okPrF := first("accent_fg_color", "theme_selected_fg_color")
	p.primaryFG = or(primaryFG, okPrF, contrastFG(p.primary))

	secondary, okS := first("headerbar_bg_color")
	p.secondary = or(secondary, okS, mix(p.background, p.foreground, 0.08))
	secondaryFG, okSF := first("headerbar_fg_color")
	p.secondaryFG = or(secondaryFG, okSF, p.foreground)

	p.mutedFG = mix(p.foreground, p.background, 0.45)

	destructive, okD := first("destructive_bg_color", "error_bg_color", "error_color")
	p.destructive = or(destructive, okD, parseHex("c01c28"))
	destructiveFG, okDF := first("destructive_fg_color")
	p.destructiveFG = or(destructiveFG, okDF, contrastFG(p.destructive))

	border, okB := first("borders")
	p.border = or(border, okB, mix(p.background, p.foreground, 0.15))

	return p.decls(), nil
}

// gtkResolver evaluates @define-color expressions with reference and cycle handling.
type gtkResolver struct {
	defs  map[string]string
	cache map[string]*rgba // nil entry = known unresolvable (or in progress)
}

func (r *gtkResolver) lookup(name string) (rgba, bool) {
	if c, seen := r.cache[name]; seen {
		if c == nil {
			return rgba{}, false
		}
		return *c, true
	}
	expr, ok := r.defs[name]
	if !ok {
		return rgba{}, false
	}
	r.cache[name] = nil // in progress: a cycle resolves to "missing"
	c, ok := r.eval(expr, 0)
	if !ok {
		return rgba{}, false
	}
	r.cache[name] = &c
	return c, true
}

func (r *gtkResolver) eval(expr string, depth int) (rgba, bool) {
	expr = strings.TrimSpace(expr)
	if depth > maxGTKDepth || expr == "" {
		return rgba{}, false
	}
	switch {
	case strings.HasPrefix(expr, "@"):
		return r.lookup(strings.TrimPrefix(expr, "@"))
	case expr == "transparent":
		return rgba{}, true
	case expr == "white":
		return rgba{R: 1, G: 1, B: 1, A: 1}, true
	case expr == "black":
		return rgba{A: 1}, true
	}
	if c, ok := parseColorLiteral(expr); ok {
		return c, true
	}

	fn, args, ok := splitCall(expr)
	if !ok {
		return rgba{}, false
	}
	switch strings.ToLower(fn) {
	case "alpha":
		if len(args) != 2 {
			return rgba{}, false
		}
		c, ok := r.eval(args[0], depth+1)
		a, err := strconv.ParseFloat(args[1], 64)
		if !ok || err != nil || a < 0 || a > 1 {
			return rgba{}, false
		}
		c.A = c.A * a
		return c, true
	case "mix":
		if len(args) != 3 {
			return rgba{}, false
		}
		a, ok1 := r.eval(args[0], depth+1)
		b, ok2 := r.eval(args[1], depth+1)
		t, err := strconv.ParseFloat(args[2], 64)
		if !ok1 || !ok2 || err != nil || t < 0 || t > 1 {
			return rgba{}, false
		}
		return mix(a, b, t), true
	case "shade":
		if len(args) != 2 {
			return rgba{}, false
		}
		c, ok := r.eval(args[0], depth+1)
		f, err := strconv.ParseFloat(args[1], 64)
		if !ok || err != nil || f < 0 || f > 5 {
			return rgba{}, false
		}
		return shade(c, f), true
	case "lighter", "darker":
		if len(args) != 1 {
			return rgba{}, false
		}
		c, ok := r.eval(args[0], depth+1)
		if !ok {
			return rgba{}, false
		}
		if strings.EqualFold(fn, "lighter") {
			return shade(c, 1.3), true
		}
		return shade(c, 0.7), true
	default:
		return rgba{}, false
	}
}

// splitCall parses "fn(a, b, c)" into its name and top-level comma-separated
// arguments, honouring nested parentheses.
func splitCall(expr string) (string, []string, bool) {
	open := strings.IndexByte(expr, '(')
	if open <= 0 || !strings.HasSuffix(expr, ")") {
		return "", nil, false
	}
	fn := strings.TrimSpace(expr[:open])
	inner := expr[open+1 : len(expr)-1]
	var (
		args  []string
		depth int
		start int
	)
	for i, ch := range inner {
		switch ch {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return "", nil, false
			}
		case ',':
			if depth == 0 {
				args = append(args, strings.TrimSpace(inner[start:i]))
				start = i + 1
			}
		}
	}
	if depth != 0 {
		return "", nil, false
	}
	args = append(args, strings.TrimSpace(inner[start:]))
	return fn, args, true
}
