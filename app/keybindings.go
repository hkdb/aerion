package app

import (
	"fmt"

	"github.com/hkdb/aerion/internal/keybindings"
)

// KeybindingsFile is what the frontend needs from keybindings.toml: the raw
// "section.key" → chord list map plus anything the parser could not use.
// Validation against the action table happens in the frontend, which owns it.
type KeybindingsFile struct {
	Path     string              `json:"path"`
	Exists   bool                `json:"exists"`
	Bindings map[string][]string `json:"bindings"`
	Warnings []string            `json:"warnings"`
}

// KeybindingEntry is one action as the frontend's table describes it; the
// backend merges these into the user's file as commented defaults.
type KeybindingEntry struct {
	Section            string `json:"section"`
	SectionDescription string `json:"sectionDescription"`
	Key                string `json:"key"`
	Description        string `json:"description"`
	DefaultLine        string `json:"defaultLine"`
}

// KeybindingsSyncResult reports where the file is and whether this start wrote it.
type KeybindingsSyncResult struct {
	Path    string `json:"path"`
	Changed bool   `json:"changed"`
}

func loadKeybindingsFile(path string) (*KeybindingsFile, error) {
	bindings, warnings, exists, err := keybindings.Load(path)
	if err != nil {
		return nil, err
	}
	return &KeybindingsFile{Path: path, Exists: exists, Bindings: bindings, Warnings: warnings}, nil
}

// GetKeybindings returns the parsed keybindings.toml (empty when absent).
func (a *App) GetKeybindings() (*KeybindingsFile, error) {
	return loadKeybindingsFile(a.paths.KeybindingsFilePath())
}

// SyncKeybindingsFile creates keybindings.toml on first run and, on later
// runs, adds commented defaults for actions the file does not mention yet and
// refreshes commented defaults that changed. User-written (uncommented) lines
// are never modified. Returns whether anything was written.
func (a *App) SyncKeybindingsFile(header string, entries []KeybindingEntry) (*KeybindingsSyncResult, error) {
	path := a.paths.KeybindingsFilePath()
	return syncKeybindingsFile(path, header, entries)
}

func syncKeybindingsFile(path, header string, entries []KeybindingEntry) (*KeybindingsSyncResult, error) {
	existing, err := readKeybindingsText(path)
	if err != nil {
		return nil, err
	}
	converted := make([]keybindings.Entry, 0, len(entries))
	for _, e := range entries {
		converted = append(converted, keybindings.Entry{
			Section:            e.Section,
			SectionDescription: e.SectionDescription,
			Key:                e.Key,
			Description:        e.Description,
			DefaultLine:        e.DefaultLine,
		})
	}
	out, changed := keybindings.Sync(existing, header, converted)
	if !changed {
		return &KeybindingsSyncResult{Path: path, Changed: false}, nil
	}
	if err := keybindings.WriteAtomic(path, out); err != nil {
		return nil, fmt.Errorf("write %s: %w", path, err)
	}
	return &KeybindingsSyncResult{Path: path, Changed: true}, nil
}

// GetKeybindings on the detached composer reads the same file; the composer
// never writes it (the main window has already synced and reported problems).
func (c *ComposerApp) GetKeybindings() (*KeybindingsFile, error) {
	return loadKeybindingsFile(c.paths.KeybindingsFilePath())
}
