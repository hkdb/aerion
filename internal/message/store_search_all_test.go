package message

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/hkdb/aerion/internal/database"
)

// Two accounts, inbox + archive each, the second account disabled. The FTS
// table is filled by the insert triggers, so Create() is all the seeding
// the launcher's cross-folder search needs.
func newSearchAllTestStore(t *testing.T) *Store {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("database.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	for _, a := range [][2]string{{"acct-a", "1"}, {"acct-b", "0"}} {
		if _, err := db.Exec(
			`INSERT INTO accounts (id, name, email, imap_host, smtp_host, username, enabled) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			a[0], "Account "+a[0], a[0]+"@example.com", "imap.example.com", "smtp.example.com", a[0], a[1],
		); err != nil {
			t.Fatalf("seed account: %v", err)
		}
		for _, f := range [][2]string{{"inbox", "inbox"}, {"archive", "archive"}} {
			if _, err := db.Exec(
				`INSERT INTO folders (id, account_id, name, path, folder_type) VALUES (?, ?, ?, ?, ?)`,
				a[0]+"-"+f[0], a[0], f[0], f[0], f[1],
			); err != nil {
				t.Fatalf("seed folder: %v", err)
			}
		}
	}
	s := NewStore(db)
	seed := func(id, account, folder, subject string) {
		m := &Message{ID: id, AccountID: account, FolderID: account + "-" + folder, UID: 1, MessageID: "<" + id + "@x>", Subject: subject, FromName: "Acme Billing", Date: time.Now().UTC()}
		if err := s.Create(m); err != nil {
			t.Fatalf("Create %s: %v", id, err)
		}
	}
	seed("a-in", "acct-a", "inbox", "Lunch plans")
	seed("a-arc", "acct-a", "archive", "Invoice Q3 2026")
	seed("b-arc", "acct-b", "archive", "Invoice from disabled account")
	return s
}

func TestSearchConversationsAll(t *testing.T) {
	s := newSearchAllTestStore(t)

	// Everywhere: the archive hit is found, the disabled account is not.
	got, err := s.SearchConversationsAll("", "", "invoice", 0, 10)
	if err != nil {
		t.Fatalf("SearchConversationsAll: %v", err)
	}
	if len(got) != 1 || got[0].FolderID != "acct-a-archive" || got[0].AccountID != "acct-a" {
		t.Fatalf("everywhere = %+v, want the acct-a archive hit only", summarize(got))
	}
	if got[0].FolderName != "archive" || got[0].HighlightedSubject == "" {
		t.Fatalf("result missing folder name or highlighting: %+v", got[0])
	}

	// Account scope.
	got, err = s.SearchConversationsAll("acct-a", "", "lunch", 0, 10)
	if err != nil || len(got) != 1 || got[0].FolderID != "acct-a-inbox" {
		t.Fatalf("account scope = %+v (err %v)", summarize(got), err)
	}

	// Folder scope excludes the other folder of the same account.
	got, err = s.SearchConversationsAll("acct-a", "acct-a-inbox", "invoice", 0, 10)
	if err != nil || len(got) != 0 {
		t.Fatalf("folder scope = %+v (err %v), want none", summarize(got), err)
	}

	// Empty query is a no-op, bad limit falls back.
	if got, err := s.SearchConversationsAll("", "", "   ", 0, 10); err != nil || got != nil {
		t.Fatalf("empty query = %+v (err %v)", got, err)
	}
	if _, err := s.SearchConversationsAll("", "", "invoice", 0, 0); err != nil {
		t.Fatalf("zero limit: %v", err)
	}

	// Paging: with a page size of 1, page two is the other acct-a hit and page three is empty.
	older := &Message{ID: "a-in-2", AccountID: "acct-a", FolderID: "acct-a-inbox", UID: 7, MessageID: "<a-in-2@x>", Subject: "Invoice reminder", FromName: "x", Date: time.Now().UTC().Add(-time.Hour)}
	if err := s.Create(older); err != nil {
		t.Fatal(err)
	}
	p1, _ := s.SearchConversationsAll("acct-a", "", "invoice", 0, 1)
	p2, _ := s.SearchConversationsAll("acct-a", "", "invoice", 1, 1)
	p3, _ := s.SearchConversationsAll("acct-a", "", "invoice", 2, 1)
	if len(p1) != 1 || len(p2) != 1 || len(p3) != 0 || p1[0].ThreadID == p2[0].ThreadID {
		t.Fatalf("paging: p1=%v p2=%v p3=%v", summarize(p1), summarize(p2), summarize(p3))
	}
}

func summarize(rs []*ConversationSearchResult) []string {
	var out []string
	for _, r := range rs {
		out = append(out, r.AccountID+"/"+r.FolderID+": "+r.Subject)
	}
	return out
}
