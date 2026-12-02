package app

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/hkdb/aerion/internal/database"
	"github.com/hkdb/aerion/internal/pgp"
	"github.com/hkdb/aerion/internal/smime"
	"github.com/hkdb/aerion/internal/smtp"
	"github.com/rs/zerolog"
)

func newDraftEncryptOps(t *testing.T) *draftOps {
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
	return &draftOps{
		smimeEncryptor: smime.NewEncryptor(smime.NewStore(db.DB, zerolog.Nop()), nil, zerolog.Nop()),
		pgpEncryptor:   pgp.NewEncryptor(pgp.NewStore(db.DB, zerolog.Nop()), nil, zerolog.Nop()),
	}
}

// TestEncryptDraftBody_FailsClosed: a draft the user asked to encrypt must
// never be saved in plaintext when encryption is impossible — the save fails
// with a reason instead (#7 of the 2026-11 security report).
func TestEncryptDraftBody_FailsClosed(t *testing.T) {
	ops := newDraftEncryptOps(t)
	base := smtp.ComposeMessage{HTMLBody: "<p>secret</p>", TextBody: "secret", Subject: "s"}

	smimeMsg := base
	smimeMsg.EncryptMessage = true
	res, err := ops.encryptDraftBody("acct", "a@x.test", smimeMsg)
	if err == nil || !strings.Contains(err.Error(), "cannot encrypt draft") {
		t.Fatalf("S/MIME without certificate: err = %v, want fail-closed error", err)
	}
	if res != nil {
		t.Fatalf("S/MIME without certificate returned a result: %+v", res)
	}

	pgpMsg := base
	pgpMsg.PGPEncryptMessage = true
	res, err = ops.encryptDraftBody("acct", "a@x.test", pgpMsg)
	if err == nil || !strings.Contains(err.Error(), "cannot PGP-encrypt draft") {
		t.Fatalf("PGP without key: err = %v, want fail-closed error", err)
	}
	if res != nil {
		t.Fatalf("PGP without key returned a result: %+v", res)
	}

	// No encryption requested: plaintext save is the correct outcome.
	res, err = ops.encryptDraftBody("acct", "a@x.test", base)
	if err != nil {
		t.Fatalf("plain draft: %v", err)
	}
	if res.encrypted || res.pgpEncrypted || res.bodyHTML != base.HTMLBody || res.bodyText != base.TextBody {
		t.Fatalf("plain draft result altered: %+v", res)
	}
}
