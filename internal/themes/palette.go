package themes

import (
	"fmt"
	"regexp"
	"strings"
)

// A theme file is a palette, not a stylesheet: a list of `name: value;`
// declarations that Aerion places inside the [data-theme="custom/<name>"]
// block it owns. Parsing instead of injecting the raw text is what keeps a
// downloaded theme to colours only — it can never load remote resources,
// restyle or hide UI, or escape its block.
//
// Colour values may be written as the bare HSL triplet Aerion uses
// ("205 69% 49%") or as #hex, rgb()/rgba() or hsl()/hsla(); the literal forms
// are normalised to the triplet because every variable is consumed as
// hsl(var(--x)). Alpha is ignored.

const (
	maxNameLen  = 64
	maxValueLen = 128
)

var (
	// customPropertyRe accepts CSS custom properties such as --background.
	customPropertyRe = regexp.MustCompile(`^--[A-Za-z0-9-]{1,64}$`)
	// valueRe accepts the bare triplet, numbers with units and plain keywords.
	// No '#', parentheses, quotes, braces, '@', ';' or backslashes, so url(),
	// calc(), @import, nested rules and escapes are impossible; colour
	// literals are handled (and normalised) before this check.
	valueRe = regexp.MustCompile(`^[A-Za-z0-9 .%,/-]{1,128}$`)
	// blockCommentRe strips /* ... */ comments, including multi-line ones.
	blockCommentRe = regexp.MustCompile(`(?s)/\*.*?\*/`)
)

// decl is one accepted declaration.
type decl struct {
	name  string
	value string
}

// parsePalette validates body against the palette grammar and returns the
// accepted declarations in file order. The error names the 1-based line of
// the first offending statement so the user can find it.
func parsePalette(body string) ([]decl, error) {
	if strings.ContainsRune(body, 0) {
		return nil, fmt.Errorf("file contains binary data")
	}

	// Replace comments with the same number of newlines so line numbers in
	// errors still match the file.
	stripped := blockCommentRe.ReplaceAllStringFunc(body, func(c string) string {
		return strings.Repeat("\n", strings.Count(c, "\n"))
	})
	if strings.Contains(stripped, "/*") || strings.Contains(stripped, "*/") {
		return nil, fmt.Errorf("unterminated comment")
	}

	var decls []decl
	for i, raw := range strings.Split(stripped, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		lineNo := i + 1

		// One declaration per line; a trailing ';' is optional on any line.
		stmt := strings.TrimSuffix(line, ";")
		if strings.ContainsAny(stmt, ";{}@\\\"'<>") {
			return nil, fmt.Errorf("line %d: only `name: value;` declarations are allowed", lineNo)
		}

		name, value, ok := strings.Cut(stmt, ":")
		if !ok {
			return nil, fmt.Errorf("line %d: expected `name: value;`", lineNo)
		}
		d := decl{name: strings.TrimSpace(name), value: strings.TrimSpace(value)}
		if err := validateDecl(&d); err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		decls = append(decls, d)
	}

	if len(decls) == 0 {
		return nil, fmt.Errorf("no declarations found")
	}
	return decls, nil
}

// validateDecl applies the palette grammar to one declaration and normalises
// colour literals to the bare triplet in place. It is the single gate every
// format (palette, GTK, KDE) passes through before serialisation.
func validateDecl(d *decl) error {
	switch {
	case d.name == "color-scheme":
		if d.value != "light" && d.value != "dark" {
			return fmt.Errorf("color-scheme must be light or dark")
		}
		return nil
	case !customPropertyRe.MatchString(d.name) || len(d.name) > maxNameLen:
		return fmt.Errorf("%q is not a custom property (--name) or color-scheme", d.name)
	}

	if len(d.value) > maxValueLen {
		return fmt.Errorf("value for %s is too long", d.name)
	}
	if c, ok := parseColorLiteral(d.value); ok {
		d.value = toTriplet(c)
		return nil
	}
	if !valueRe.MatchString(d.value) {
		return fmt.Errorf("value for %s contains characters that are not allowed", d.name)
	}
	return nil
}

// validateDecls re-checks a whole list (adapter output) through validateDecl.
func validateDecls(decls []decl) error {
	if len(decls) == 0 {
		return fmt.Errorf("no declarations found")
	}
	for i := range decls {
		if err := validateDecl(&decls[i]); err != nil {
			return err
		}
	}
	return nil
}

// schemeOf returns the declared color-scheme, defaulting to light.
func schemeOf(decls []decl) string {
	for _, d := range decls {
		if d.name == "color-scheme" {
			return d.value
		}
	}
	return "light"
}

// serialize renders the accepted declarations inside the theme's block.
func serialize(id string, decls []decl) string {
	var b strings.Builder
	fmt.Fprintf(&b, "[data-theme=%q] {\n", id)
	for _, d := range decls {
		fmt.Fprintf(&b, "  %s: %s;\n", d.name, d.value)
	}
	b.WriteString("}\n")
	return b.String()
}

// paletteDecls builds the standard variable set shared by the scheme adapters
// from resolved colours. Keys are the variable names without the leading "--".
type paletteColors struct {
	background, foreground     rgba
	card, cardFG               rgba
	popover, popoverFG         rgba
	primary, primaryFG         rgba
	secondary, secondaryFG     rgba
	mutedFG                    rgba
	destructive, destructiveFG rgba
	border                     rgba
}

func (p paletteColors) decls() []decl {
	scheme := "light"
	if isDark(p.background) {
		scheme = "dark"
	}
	out := []decl{
		{"color-scheme", scheme},
		{"--background", toTriplet(p.background)},
		{"--foreground", toTriplet(p.foreground)},
		{"--card", toTriplet(p.card)},
		{"--card-foreground", toTriplet(p.cardFG)},
		{"--popover", toTriplet(p.popover)},
		{"--popover-foreground", toTriplet(p.popoverFG)},
		{"--primary", toTriplet(p.primary)},
		{"--primary-foreground", toTriplet(p.primaryFG)},
		{"--secondary", toTriplet(p.secondary)},
		{"--secondary-foreground", toTriplet(p.secondaryFG)},
		{"--muted", toTriplet(p.secondary)},
		{"--muted-foreground", toTriplet(p.mutedFG)},
		{"--accent", toTriplet(p.secondary)},
		{"--accent-foreground", toTriplet(p.secondaryFG)},
		{"--destructive", toTriplet(p.destructive)},
		{"--destructive-foreground", toTriplet(p.destructiveFG)},
		{"--border", toTriplet(p.border)},
		{"--input", toTriplet(p.border)},
		{"--ring", toTriplet(p.primary)},
	}
	if scheme == "dark" {
		out = append(out, decl{"--dark-mail-bg-l", fmt.Sprint(lightnessPercent(p.card))})
	}
	return out
}
