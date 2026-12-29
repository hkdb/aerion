// Package keybindings reads and maintains the user's keybindings.toml.
//
// The frontend owns the action table (ids, defaults, descriptions); this
// package only does file work: parse the TOML into "section.key" → chords,
// and keep the commented default lines in the user's file current without
// ever touching a line the user wrote (see Sync).
package keybindings

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/BurntSushi/toml"
)

// Load parses the file at path. A missing file is not an error: exists is
// false and bindings is empty. A file that fails to parse is reported through
// warnings (so the app starts with defaults and can show the problem) rather
// than through err, which is reserved for I/O failures.
func Load(path string) (bindings map[string][]string, warnings []string, exists bool, err error) {
	bindings = map[string][]string{}
	data, readErr := os.ReadFile(path)
	if errors.Is(readErr, os.ErrNotExist) {
		return bindings, nil, false, nil
	}
	if readErr != nil {
		return bindings, nil, false, fmt.Errorf("read %s: %w", path, readErr)
	}

	var raw map[string]any
	if _, decErr := toml.Decode(string(data), &raw); decErr != nil {
		return bindings, []string{decErr.Error()}, true, nil
	}

	// Deterministic order so warnings are stable across runs.
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, section := range keys {
		switch v := raw[section].(type) {
		case map[string]any:
			subKeys := make([]string, 0, len(v))
			for k := range v {
				subKeys = append(subKeys, k)
			}
			sort.Strings(subKeys)
			for _, key := range subKeys {
				id := section + "." + key
				chords, ok := chordList(v[key])
				if !ok {
					warnings = append(warnings, fmt.Sprintf("[%s] %s: value must be a string or a list of strings", section, key))
					continue
				}
				bindings[id] = chords
			}
		default:
			// A dotted top-level key ("list.next" = "j") is accepted as a full id.
			chords, ok := chordList(v)
			if !ok || !containsDot(section) {
				warnings = append(warnings, fmt.Sprintf("%s: expected a [section] table", section))
				continue
			}
			bindings[section] = chords
		}
	}
	return bindings, warnings, true, nil
}

func containsDot(s string) bool {
	for _, r := range s {
		if r == '.' {
			return true
		}
	}
	return false
}

func chordList(v any) ([]string, bool) {
	switch x := v.(type) {
	case string:
		return []string{x}, true
	case []any:
		out := make([]string, 0, len(x))
		for _, item := range x {
			s, ok := item.(string)
			if !ok {
				return nil, false
			}
			out = append(out, s)
		}
		return out, true
	default:
		return nil, false
	}
}

// WriteAtomic writes content to path (0600) via a temp file + rename so a
// crash mid-write never leaves a truncated keybindings file behind.
func WriteAtomic(path, content string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".keybindings-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		cleanup()
		return err
	}
	return nil
}
