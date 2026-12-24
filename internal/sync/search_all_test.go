package sync

import (
	"context"
	"errors"
	"path/filepath"
	gosync "sync"
	"testing"
	"time"

	"github.com/hkdb/aerion/internal/account"
	"github.com/hkdb/aerion/internal/database"
	"github.com/hkdb/aerion/internal/folder"
	"github.com/hkdb/aerion/internal/message"
)

func TestSelectServerSearchFolders(t *testing.T) {
	plain := []*folder.Folder{
		{ID: "trash", Type: folder.TypeTrash},
		{ID: "work", Type: folder.TypeFolder},
		{ID: "inbox", Type: folder.TypeInbox},
		{ID: "sent", Type: folder.TypeSent},
	}
	got := selectServerSearchFolders(plain, "")
	if len(got) != 4 || got[0].ID != "inbox" || got[3].ID != "trash" {
		t.Fatalf("plain account order = %v", ids(got))
	}

	gmail := append([]*folder.Folder{{ID: "all", Type: folder.TypeAll}}, plain...)
	got = selectServerSearchFolders(gmail, "")
	if len(got) != 1 || got[0].ID != "all" {
		t.Fatalf("gmail should collapse to All Mail, got %v", ids(got))
	}

	got = selectServerSearchFolders(gmail, "work")
	if len(got) != 1 || got[0].ID != "work" {
		t.Fatalf("folder scope = %v", ids(got))
	}
	if got := selectServerSearchFolders(plain, "missing"); len(got) != 0 {
		t.Fatalf("unknown folder scope should yield nothing, got %v", ids(got))
	}
}

// Fan-out against real account/folder stores on a temp DB with the per-folder
// search stubbed: one event per folder, a final Finished event, per-folder
// errors reported without aborting, disabled accounts skipped, and no event
// after cancellation leaks past the Finished one.
func TestIMAPSearchAllFanOut(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	for _, a := range [][2]string{{"acct-a", "1"}, {"acct-b", "1"}, {"acct-off", "0"}} {
		if _, err := db.Exec(`INSERT INTO accounts (id, name, email, imap_host, smtp_host, username, enabled) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			a[0], a[0], a[0]+"@x", "imap", "smtp", a[0], a[1]); err != nil {
			t.Fatal(err)
		}
		for _, f := range []string{"inbox", "archive", "sent"} {
			if _, err := db.Exec(`INSERT INTO folders (id, account_id, name, path, folder_type) VALUES (?, ?, ?, ?, ?)`,
				a[0]+"-"+f, a[0], f, f, f); err != nil {
				t.Fatal(err)
			}
		}
	}
	e := NewEngine(nil, account.NewStore(db), folder.NewStore(db), message.NewStore(db), nil)

	var (
		mu     gosync.Mutex
		events []ServerSearchEvent
	)
	emit := func(ev ServerSearchEvent) {
		mu.Lock()
		defer mu.Unlock()
		events = append(events, ev)
	}
	stub := func(ctx context.Context, accountID, folderID, query string, limit int) (*IMAPSearchResponse, error) {
		if folderID == "acct-b-sent" {
			return nil, errors.New("boom")
		}
		return &IMAPSearchResponse{Results: []*IMAPSearchResult{{UID: 1, Subject: query, AccountID: accountID, FolderID: folderID}}, TotalCount: 1}, nil
	}

	if err := e.imapSearchAll(context.Background(), "run-1", ServerSearchScope{}, "invoice", 10, emit, stub); err != nil {
		t.Fatalf("imapSearchAll: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(events) != 7 { // 6 folders (2 enabled accounts × 3) + Finished
		t.Fatalf("got %d events, want 7: %+v", len(events), events)
	}
	last := events[len(events)-1]
	if !last.Finished || last.Done != 6 || last.Total != 6 || last.SearchID != "run-1" {
		t.Fatalf("final event = %+v", last)
	}
	var hits, errs int
	seenDone := map[int]bool{}
	for _, ev := range events[:6] {
		if ev.Finished || ev.Total != 6 || ev.SearchID != "run-1" {
			t.Fatalf("folder event malformed: %+v", ev)
		}
		if ev.AccountID == "acct-off" {
			t.Fatalf("disabled account searched: %+v", ev)
		}
		seenDone[ev.Done] = true
		switch {
		case ev.Error != "":
			errs++
		default:
			hits += len(ev.Results)
		}
	}
	if hits != 5 || errs != 1 || len(seenDone) != 6 {
		t.Fatalf("hits=%d errs=%d distinct done=%d", hits, errs, len(seenDone))
	}
}

func TestIMAPSearchAllCancel(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO accounts (id, name, email, imap_host, smtp_host, username, enabled) VALUES ('a','a','a@x','i','s','a',1)`); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"inbox", "archive", "sent", "work"} {
		if _, err := db.Exec(`INSERT INTO folders (id, account_id, name, path, folder_type) VALUES (?, 'a', ?, ?, 'folder')`, "a-"+f, f, f); err != nil {
			t.Fatal(err)
		}
	}
	e := NewEngine(nil, account.NewStore(db), folder.NewStore(db), message.NewStore(db), nil)

	ctx, cancel := context.WithCancel(context.Background())
	var mu gosync.Mutex
	var events []ServerSearchEvent
	emit := func(ev ServerSearchEvent) { mu.Lock(); events = append(events, ev); mu.Unlock() }
	slow := func(ctx context.Context, accountID, folderID, query string, limit int) (*IMAPSearchResponse, error) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
			return &IMAPSearchResponse{}, nil
		}
	}
	go func() { time.Sleep(50 * time.Millisecond); cancel() }()

	err = e.imapSearchAll(ctx, "run-2", ServerSearchScope{AccountID: "a"}, "x", 10, emit, slow)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(events) != 5 || !events[4].Finished {
		t.Fatalf("expected 4 folder events (as errors) + Finished, got %d: %+v", len(events), events)
	}
	for _, ev := range events[:4] {
		if ev.Error == "" {
			t.Fatalf("cancelled folder should report an error: %+v", ev)
		}
	}
}

func ids(fs []*folder.Folder) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.ID)
	}
	return out
}
