package themes

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	darkPalette  = "color-scheme: dark;\n--background: 192 100% 11%;\n--primary: 205 69% 49%;\n"
	lightPalette = "--background: 44 87% 94%;\n--primary: 205 69% 49%;\n"
)

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestScan(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "zeta.css", lightPalette)
	write(t, dir, "ocean.css", darkPalette)
	write(t, dir, "Nord (Light).css", lightPalette)
	write(t, dir, "notes.txt", "ignored")
	write(t, dir, "bad name!.css", lightPalette)
	write(t, dir, "broken.css", "body { display: none }")
	write(t, dir, "huge.css", strings.Repeat("--x: 1;\n", MaxFileSize/8+1))

	themes, rejected := Scan(dir)

	if len(themes) != 3 {
		t.Fatalf("accepted %d themes, want 3: %+v", len(themes), themes)
	}
	if themes[0].Name != "Nord (Light)" || themes[1].Name != "ocean" || themes[2].Name != "zeta" {
		t.Fatalf("themes not sorted by name: %q, %q, %q", themes[0].Name, themes[1].Name, themes[2].Name)
	}
	if themes[1].ID != "custom/ocean" || themes[1].Scheme != "dark" {
		t.Fatalf("ocean: id=%q scheme=%q", themes[1].ID, themes[1].Scheme)
	}
	if themes[2].Scheme != "light" {
		t.Fatalf("zeta scheme = %q, want light", themes[2].Scheme)
	}
	if !strings.HasPrefix(themes[1].CSS, `[data-theme="custom/ocean"] {`) {
		t.Fatalf("ocean CSS not wrapped: %q", themes[1].CSS)
	}
	if !strings.HasPrefix(themes[0].CSS, `[data-theme="custom/Nord (Light)"] {`) {
		t.Fatalf("parenthesised name not wrapped: %q", themes[0].CSS)
	}

	got := map[string]string{}
	for _, r := range rejected {
		got[r.File] = r.Reason
	}
	for _, f := range []string{"bad name!.css", "broken.css", "huge.css"} {
		if got[f] == "" {
			t.Errorf("expected a rejection for %s, got %v", f, rejected)
		}
	}
	if len(rejected) != 3 {
		t.Errorf("got %d rejections, want 3: %+v", len(rejected), rejected)
	}
}

func TestScanStripsBOMAndCRLF(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "win.css", "\ufeffcolor-scheme: dark;\r\n--background: #242424;\r\n")
	write(t, dir, "win.colors", "\ufeff[Colors:Window]\r\nBackgroundNormal=42,46,50\r\nForegroundNormal=252,252,252\r\n[Colors:Selection]\r\nBackgroundNormal=61,174,233\r\n")

	themes, rejected := Scan(dir)
	if len(rejected) != 0 {
		t.Fatalf("BOM/CRLF files rejected: %+v", rejected)
	}
	if len(themes) != 2 || themes[0].Scheme != "dark" || themes[1].Scheme != "dark" {
		t.Fatalf("unexpected result: %+v", themes)
	}
}

func TestScanMissingDir(t *testing.T) {
	themes, rejected := Scan(filepath.Join(t.TempDir(), "nope"))
	if themes != nil || rejected != nil {
		t.Fatalf("missing dir should be empty, got %+v / %+v", themes, rejected)
	}
}

func TestWatcherLifecycle(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "themes") // does not exist yet: NewWatcher must create it
	w, err := NewWatcher(dir)
	if err != nil {
		t.Fatalf("NewWatcher: %v", err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("themes dir not created: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	changes := make(chan []Theme, 10)
	rejects := make(chan Rejection, 10)
	errs := make(chan error, 1)
	done := make(chan struct{})
	go func() {
		w.Run(ctx, func(th []Theme) { changes <- th }, func(r Rejection) { rejects <- r }, func(e error) { errs <- e })
		close(done)
	}()

	expectNames := func(want ...string) {
		t.Helper()
		select {
		case th := <-changes:
			var names []string
			for _, x := range th {
				names = append(names, x.Name)
			}
			if strings.Join(names, ",") != strings.Join(want, ",") {
				t.Fatalf("themes = %v, want %v", names, want)
			}
		case err := <-errs:
			t.Fatalf("watcher error: %v", err)
		case <-time.After(3 * time.Second):
			t.Fatalf("timed out waiting for themes %v", want)
		}
	}

	// Unrelated file: no change event.
	write(t, dir, "README.txt", "hi")
	select {
	case th := <-changes:
		t.Fatalf("unexpected change for unrelated file: %+v", th)
	case <-time.After(3 * debounceDelay):
	}

	write(t, dir, "ocean.css", darkPalette)
	expectNames("ocean")

	// Edit in place.
	write(t, dir, "ocean.css", darkPalette+"--ring: 205 69% 49%;\n")
	expectNames("ocean")

	// Atomic replace of a second theme.
	write(t, dir, "day.css.tmp", lightPalette)
	if err := os.Rename(filepath.Join(dir, "day.css.tmp"), filepath.Join(dir, "day.css")); err != nil {
		t.Fatal(err)
	}
	expectNames("day", "ocean")

	// Broken file: rejection reported, accepted set unchanged (no change event).
	write(t, dir, "broken.css", ":root { --x: 1 }")
	select {
	case r := <-rejects:
		if r.File != "broken.css" {
			t.Fatalf("rejection for %q, want broken.css", r.File)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for rejection")
	}
	select {
	case th := <-changes:
		t.Fatalf("broken file must not change the accepted set: %+v", th)
	case <-time.After(3 * debounceDelay):
	}

	if err := os.Remove(filepath.Join(dir, "ocean.css")); err != nil {
		t.Fatal(err)
	}
	expectNames("day")

	cancel()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("watcher did not stop")
	}
}
