// Package themes loads user palettes from the themes directory inside
// Aerion's configuration directory and exposes them as theme ids
// ("custom/<name>") that slot into the picker and the System (Custom) pairs
// exactly like built-in themes. See docs/THEMES.md for the file format.
package themes

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	// DirName is the themes directory name inside the configuration directory.
	DirName = "themes"

	// IDPrefix marks custom theme ids: "custom/<file stem>".
	IDPrefix = "custom/"

	// MaxFileSize caps one theme file. Palettes are a few hundred bytes, but a
	// GTK3 theme's compiled gtk.css runs to hundreds of KB.
	MaxFileSize = 2 << 20

	// MaxTotal caps the bundle sent to the frontends per change.
	MaxTotal = 1 << 20
)

// stemRe constrains the file stem that becomes the theme name and id.
var stemRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._()-]{0,63}$`)

// Theme is one accepted palette, ready for injection.
type Theme struct {
	ID     string `json:"id"`     // "custom/<name>"
	Name   string `json:"name"`   // file stem, shown in the picker
	Scheme string `json:"scheme"` // "light" or "dark"
	Source string `json:"source"` // "palette", "gtk" or "kde" (which format the file was)
	CSS    string `json:"css"`    // the wrapped [data-theme] block
}

// isThemeFile reports whether a file name has one of the accepted extensions.
func isThemeFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".css", ".colors":
		return true
	default:
		return false
	}
}

// Rejection explains why a file in the themes directory was not accepted.
type Rejection struct {
	File   string `json:"file"`
	Reason string `json:"reason"`
}

// IsCustomID reports whether id names a custom theme with a valid stem.
func IsCustomID(id string) bool {
	if !strings.HasPrefix(id, IDPrefix) {
		return false
	}
	return stemRe.MatchString(strings.TrimPrefix(id, IDPrefix))
}

// Scan reads every theme file in dir (*.css palettes or GTK themes, *.colors
// KDE schemes) and returns the accepted themes sorted
// by name plus one Rejection per file that failed. A missing directory is an
// empty result, not an error.
func Scan(dir string) ([]Theme, []Rejection) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, []Rejection{{File: dir, Reason: fmt.Sprintf("read themes directory: %v", err)}}
	}

	var (
		themes   []Theme
		rejected []Rejection
		total    int
	)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !isThemeFile(name) {
			continue
		}
		theme, err := loadTheme(filepath.Join(dir, name))
		if err != nil {
			rejected = append(rejected, Rejection{File: name, Reason: err.Error()})
			continue
		}
		total += len(theme.CSS)
		if total > MaxTotal {
			rejected = append(rejected, Rejection{File: name, Reason: fmt.Sprintf("themes exceed %d bytes in total", MaxTotal)})
			continue
		}
		themes = append(themes, theme)
	}

	sort.Slice(themes, func(i, j int) bool { return themes[i].Name < themes[j].Name })
	return themes, rejected
}

// loadTheme reads, validates and wraps one palette file.
func loadTheme(path string) (Theme, error) {
	stem := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if !stemRe.MatchString(stem) {
		return Theme{}, fmt.Errorf("file name must be letters, digits, space, '.', '_', '-', '(' or ')' (max 64)")
	}

	file, err := os.Open(path)
	if err != nil {
		return Theme{}, fmt.Errorf("open: %w", err)
	}
	defer file.Close()

	body, err := io.ReadAll(io.LimitReader(file, MaxFileSize+1))
	if err != nil {
		return Theme{}, fmt.Errorf("read: %w", err)
	}
	if len(body) > MaxFileSize {
		return Theme{}, fmt.Errorf("file exceeds %d bytes", MaxFileSize)
	}

	// Pick the format by extension and content, then push every format's
	// output through the same validateDecls gate before serialising. Windows
	// editors often save UTF-8 with a byte-order mark; drop it so the first
	// line parses like any other.
	text := strings.TrimPrefix(string(body), "\ufeff")
	var (
		decls  []decl
		source string
	)
	switch {
	case strings.EqualFold(filepath.Ext(path), ".colors"):
		source = "kde"
		decls, err = parseKDEScheme(text)
	case hasGTKDefineColors(text):
		source = "gtk"
		decls, err = parseGTKTheme(text)
	default:
		source = "palette"
		decls, err = parsePalette(text)
	}
	if err != nil {
		return Theme{}, err
	}
	if err := validateDecls(decls); err != nil {
		return Theme{}, fmt.Errorf("%s conversion produced an invalid palette: %w", source, err)
	}

	id := IDPrefix + stem
	return Theme{
		ID:     id,
		Name:   stem,
		Scheme: schemeOf(decls),
		Source: source,
		CSS:    serialize(id, decls),
	}, nil
}
