package keybindings

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "keybindings.toml")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoad_MissingFile(t *testing.T) {
	b, w, exists, err := Load(filepath.Join(t.TempDir(), "nope.toml"))
	if err != nil || exists || len(w) != 0 || len(b) != 0 {
		t.Fatalf("missing file: bindings=%v warnings=%v exists=%v err=%v", b, w, exists, err)
	}
}

func TestLoad_StringsArraysAndBadValues(t *testing.T) {
	// Top-level keys must precede the first table: a dotted quoted key is a
	// full id, a bare one is reported.
	p := writeTemp(t, `
"viewer.scroll_down" = "ArrowDown"
stray = "x"

[list]
next = "n"
prev = ["k", "ArrowUp"]
first = ""
bad = 42
also_bad = ["g", 7]

[mail]
compose = "Ctrl+N"
`)
	b, w, exists, err := Load(p)
	if err != nil || !exists {
		t.Fatalf("err=%v exists=%v", err, exists)
	}
	want := map[string][]string{
		"list.next":          {"n"},
		"list.prev":          {"k", "ArrowUp"},
		"list.first":         {""},
		"mail.compose":       {"Ctrl+N"},
		"viewer.scroll_down": {"ArrowDown"},
	}
	if !reflect.DeepEqual(b, want) {
		t.Fatalf("bindings = %v, want %v", b, want)
	}
	if len(w) != 3 {
		t.Fatalf("warnings = %v, want 3 (two bad values, one stray key)", w)
	}
}

func TestLoad_ParseErrorIsAWarningNotAnError(t *testing.T) {
	p := writeTemp(t, "[list\nnext = \"n\"\n")
	b, w, exists, err := Load(p)
	if err != nil || !exists || len(b) != 0 || len(w) != 1 {
		t.Fatalf("parse error: bindings=%v warnings=%v exists=%v err=%v", b, w, exists, err)
	}
}

func TestWriteAtomic_CreatesWithMode0600(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "keybindings.toml")
	if err := WriteAtomic(p, "x = 1\n"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, want 0600", info.Mode().Perm())
	}
	entries, _ := os.ReadDir(filepath.Dir(p))
	if len(entries) != 1 {
		t.Fatalf("temp file left behind: %v", entries)
	}
}
