package message

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// newAttachmentTestStore seeds account, folder and the given message IDs
// (attachments.message_id is a foreign key) and returns the attachment store.
func newAttachmentTestStore(t *testing.T, messageIDs ...string) *AttachmentStore {
	t.Helper()

	s, accountID, folderID := newBodyFailedTestStore(t)
	for i, id := range messageIDs {
		m := &Message{
			ID:          id,
			AccountID:   accountID,
			FolderID:    folderID,
			UID:         uint32(i + 1),
			Date:        time.Now(),
			BodyFetched: true,
		}
		if err := s.Create(m); err != nil {
			t.Fatalf("seed message %s: %v", id, err)
		}
	}
	return NewAttachmentStore(s.db)
}

func att(messageID, filename, contentID string) *Attachment {
	return &Attachment{
		ID:          uuid.New().String(),
		MessageID:   messageID,
		Filename:    filename,
		ContentType: "application/octet-stream",
		ContentID:   contentID,
		IsInline:    contentID != "",
	}
}

func byName(t *testing.T, s *AttachmentStore, messageID string) map[string]*Attachment {
	t.Helper()
	rows, err := s.GetByMessage(messageID)
	if err != nil {
		t.Fatalf("GetByMessage: %v", err)
	}
	m := make(map[string]*Attachment, len(rows))
	for _, r := range rows {
		m[r.Filename+"|"+r.ContentID] = r
	}
	if len(m) != len(rows) {
		t.Fatalf("duplicate rows for %s: %d rows, %d distinct", messageID, len(rows), len(m))
	}
	return m
}

// TestCreateBatchReconciles covers the re-fetch cases from #482: a message
// whose attachments are already stored must end up with exactly the freshly
// parsed set, keeping matched rows (ID + local path) and dropping stale ones.
func TestCreateBatchReconciles(t *testing.T) {
	const msg = "msg-1"
	const other = "msg-2"
	s := newAttachmentTestStore(t, msg, other)

	// First fetch: plain insert, plus an unrelated message in the same batch.
	first := []*Attachment{att(msg, "a.pdf", ""), att(msg, "b.docx", ""), att(other, "x.txt", "")}
	if err := s.CreateBatch(first); err != nil {
		t.Fatalf("first CreateBatch: %v", err)
	}
	got := byName(t, s, msg)
	if len(got) != 2 {
		t.Fatalf("after first batch: %d rows, want 2", len(got))
	}
	aID := got["a.pdf|"].ID
	if err := s.UpdateLocalPath(aID, "/tmp/a.pdf"); err != nil {
		t.Fatalf("UpdateLocalPath: %v", err)
	}

	// Re-fetch with fresh IDs and one new attachment: a.pdf keeps its row.
	second := []*Attachment{att(msg, "a.pdf", ""), att(msg, "b.docx", ""), att(msg, "c.docx", "")}
	if err := s.CreateBatch(second); err != nil {
		t.Fatalf("second CreateBatch: %v", err)
	}
	got = byName(t, s, msg)
	if len(got) != 3 {
		t.Fatalf("after second batch: %d rows, want 3", len(got))
	}
	if got["a.pdf|"].ID != aID {
		t.Errorf("a.pdf ID changed: %s → %s", aID, got["a.pdf|"].ID)
	}
	if got["a.pdf|"].LocalPath != "/tmp/a.pdf" {
		t.Errorf("a.pdf lost local path: %q", got["a.pdf|"].LocalPath)
	}
	if second[0].ID != aID {
		t.Errorf("matched attachment struct not given the stored ID: %s", second[0].ID)
	}
	if _, ok := got["c.docx|"]; !ok {
		t.Error("c.docx not inserted")
	}

	// Re-fetch that no longer has b.docx: its row is removed, a.pdf untouched.
	third := []*Attachment{att(msg, "a.pdf", ""), att(msg, "c.docx", "")}
	if err := s.CreateBatch(third); err != nil {
		t.Fatalf("third CreateBatch: %v", err)
	}
	got = byName(t, s, msg)
	if len(got) != 2 {
		t.Fatalf("after third batch: %d rows, want 2", len(got))
	}
	if _, ok := got["b.docx|"]; ok {
		t.Error("stale b.docx row not removed")
	}
	if got["a.pdf|"].ID != aID || got["a.pdf|"].LocalPath != "/tmp/a.pdf" {
		t.Error("a.pdf row changed on third batch")
	}

	// The unrelated message's row is untouched throughout.
	if otherRows := byName(t, s, other); len(otherRows) != 1 || otherRows["x.txt|"].ID != first[2].ID {
		t.Errorf("other message rows changed: %+v", otherRows)
	}
}

// TestCreateBatchSameFilename: two parts with the same filename but
// different content IDs are distinct rows and stay distinct on re-fetch.
func TestCreateBatchSameFilename(t *testing.T) {
	const msg = "msg-1"
	s := newAttachmentTestStore(t, msg)

	first := []*Attachment{att(msg, "image.png", "cid-1"), att(msg, "image.png", "cid-2")}
	if err := s.CreateBatch(first); err != nil {
		t.Fatalf("first CreateBatch: %v", err)
	}
	ids := map[string]string{}
	for k, r := range byName(t, s, msg) {
		ids[k] = r.ID
	}
	if len(ids) != 2 {
		t.Fatalf("want 2 rows, got %d", len(ids))
	}

	second := []*Attachment{att(msg, "image.png", "cid-1"), att(msg, "image.png", "cid-2")}
	if err := s.CreateBatch(second); err != nil {
		t.Fatalf("second CreateBatch: %v", err)
	}
	got := byName(t, s, msg)
	if len(got) != 2 {
		t.Fatalf("after re-batch: %d rows, want 2", len(got))
	}
	for k, id := range ids {
		if got[k].ID != id {
			t.Errorf("%s ID changed: %s → %s", k, id, got[k].ID)
		}
	}
}
