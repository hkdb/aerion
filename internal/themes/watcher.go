package themes

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"time"

	"github.com/fsnotify/fsnotify"
)

// debounceDelay coalesces the burst of events an editor or an atomic
// write-then-rename produces into one rescan.
const debounceDelay = 75 * time.Millisecond

// Watcher watches the themes directory (not individual files) so atomic
// replacements, deletions and new files are all seen. Watching the directory
// rather than a single file follows riccardomarotti's custom.css watcher.
type Watcher struct {
	dir     string
	watcher *fsnotify.Watcher
}

// NewWatcher creates the themes directory when missing (so users can find it
// and fsnotify has something to attach to) and starts watching it.
func NewWatcher(dir string) (*Watcher, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("create themes directory: %w", err)
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("create themes watcher: %w", err)
	}
	if err := watcher.Add(dir); err != nil {
		watcher.Close()
		return nil, fmt.Errorf("watch themes directory: %w", err)
	}

	return &Watcher{dir: dir, watcher: watcher}, nil
}

// Run rescans the directory after each debounced burst of theme-file events and
// calls onChange with the full accepted set whenever it differs from the last
// one, and onReject for every file that failed validation in that scan.
// It returns when ctx is cancelled.
func (w *Watcher) Run(ctx context.Context, onChange func([]Theme), onReject func(Rejection), onError func(error)) {
	defer w.watcher.Close()

	last, _ := Scan(w.dir)

	timer := time.NewTimer(time.Hour)
	if !timer.Stop() {
		<-timer.C
	}
	defer timer.Stop()

	schedule := func() {
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(debounceDelay)
	}

	rescan := func() {
		themes, rejected := Scan(w.dir)
		for _, r := range rejected {
			if onReject != nil {
				onReject(r)
			}
		}
		if reflect.DeepEqual(themes, last) {
			return
		}
		last = themes
		if onChange != nil {
			onChange(themes)
		}
	}

	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}
			if !isThemeFile(event.Name) {
				continue
			}
			if event.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Remove|fsnotify.Rename|fsnotify.Chmod) != 0 {
				schedule()
			}
		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			if onError != nil {
				onError(fmt.Errorf("themes watcher: %w", err))
			}
		case <-timer.C:
			rescan()
		}
	}
}
