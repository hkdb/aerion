package app

import (
	"path/filepath"
	"testing"

	"github.com/hkdb/aerion/internal/account"
	"github.com/hkdb/aerion/internal/database"
	"github.com/hkdb/aerion/internal/draft"
	"github.com/hkdb/aerion/internal/folder"
	"github.com/hkdb/aerion/internal/message"
	"github.com/hkdb/aerion/internal/pgp"
	"github.com/hkdb/aerion/internal/smime"
	"github.com/rs/zerolog"
)

// newResolveOps: stores on a temp DB with one account, a Drafts folder and
// an Inbox folder.
func newResolveOps(t *testing.T) (*draftOps, *folder.Folder, *folder.Folder) {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("database.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO accounts (id, name, email, imap_host, smtp_host, username) VALUES ('acct', 'A', 'a@x.test', 'imap', 'smtp', 'a')`,
	); err != nil {
		t.Fatalf("seed account: %v", err)
	}
	folders := folder.NewStore(db)
	drafts := &folder.Folder{ID: "f-drafts", AccountID: "acct", Name: "Drafts", Path: "Drafts", Type: folder.TypeDrafts}
	inbox := &folder.Folder{ID: "f-inbox", AccountID: "acct", Name: "INBOX", Path: "INBOX", Type: folder.TypeInbox}
	for _, f := range []*folder.Folder{drafts, inbox} {
		if err := folders.Create(f); err != nil {
			t.Fatalf("create folder %s: %v", f.Name, err)
		}
	}
	ops := &draftOps{
		accountStore:   account.NewStore(db),
		folderStore:    folders,
		messageStore:   message.NewStore(db),
		draftStore:     draft.NewStore(db),
		smimeEncryptor: smime.NewEncryptor(smime.NewStore(db.DB, zerolog.Nop()), nil, zerolog.Nop()),
		pgpEncryptor:   pgp.NewEncryptor(pgp.NewStore(db.DB, zerolog.Nop()), nil, zerolog.Nop()),
	}
	return ops, drafts, inbox
}

func seedMessage(t *testing.T, ops *draftOps, id, folderID string, uid uint32) *message.Message {
	t.Helper()
	m := &message.Message{ID: id, AccountID: "acct", FolderID: folderID, UID: uid, MessageID: "<" + id + "@x.test>",
		Subject: "Re: hello", FromEmail: "a@x.test", ToList: `[{"name":"","address":"b@x.test"}]`, BodyText: "body", IsDraft: folderID == "f-drafts"}
	if err := ops.messageStore.Create(m); err != nil {
		t.Fatalf("create message %s: %v", id, err)
	}
	return m
}

// TestResolveDraft (#525): every id shape the composer may hold maps to the
// one local draft row that owns the server copy.
func TestResolveDraft(t *testing.T) {
	ops, drafts, inbox := newResolveOps(t)

	// (a) a draft row id resolves to itself
	row := &draft.Draft{AccountID: "acct", Subject: "s"}
	if err := ops.draftStore.Create(row); err != nil {
		t.Fatal(err)
	}
	got, err := ops.resolveDraft(row.ID)
	if err != nil || got == nil || got.ID != row.ID {
		t.Fatalf("row id: got %v, %v", got, err)
	}

	// (b) message id of a Drafts-folder copy that has a row → that row
	if err := ops.draftStore.UpdateSyncStatus(row.ID, draft.SyncStatusSynced, 41, drafts.ID, ""); err != nil {
		t.Fatal(err)
	}
	synced := seedMessage(t, ops, "msg-synced", drafts.ID, 41)
	got, err = ops.resolveDraft(synced.ID)
	if err != nil || got == nil || got.ID != row.ID {
		t.Fatalf("synced message id: got %v, %v (want row %s)", got, err, row.ID)
	}

	// (c) message id of a Drafts-folder copy with no row → a linked row is created
	foreign := seedMessage(t, ops, "msg-webmail", drafts.ID, 77)
	got, err = ops.resolveDraft(foreign.ID)
	if err != nil || got == nil {
		t.Fatalf("webmail draft: got %v, %v", got, err)
	}
	if got.IMAPUID != 77 || got.FolderID != drafts.ID || got.SyncStatus != draft.SyncStatusSynced || got.Subject != "Re: hello" {
		t.Fatalf("linked row = %+v", got)
	}
	again, _ := ops.resolveDraft(foreign.ID)
	if again == nil || again.ID != got.ID {
		t.Fatalf("second resolve created another row: %v vs %v", again, got)
	}

	// (d) a message outside the Drafts folder is not a draft
	other := seedMessage(t, ops, "msg-inbox", inbox.ID, 5)
	if got, err := ops.resolveDraft(other.ID); err != nil || got != nil {
		t.Fatalf("inbox message resolved to a draft: %v, %v", got, err)
	}

	// (e) unknown and empty ids
	if got, err := ops.resolveDraft("nope"); err != nil || got != nil {
		t.Fatalf("unknown id: %v, %v", got, err)
	}
	if got, err := ops.resolveDraft(""); err != nil || got != nil {
		t.Fatalf("empty id: %v, %v", got, err)
	}
}
