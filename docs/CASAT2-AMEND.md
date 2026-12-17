# CASA Tier 2 — Amendments to the Self-Assessment Record

[`CASAT2.md`](CASAT2.md) is the record of what was answered in the last CASA Tier 2 audit and is not edited after the fact. This file lists changes made since that audit that affect its answers, so the next assessment can start from an accurate picture.

---

## 2026-10-20 — §17 Debug Mode: additional logging opt-ins

**Change.** Two command-line flags and two environment variables were added alongside the existing `--debug` / `AERION_DEBUG=1`:

| Option | Effect |
|---|---|
| `--log-level <fatal\|error\|warn\|info\|debug>` / `AERION_LOG_LEVEL` | Selects the log level. Default remains `fatal`. `--debug` / `AERION_DEBUG=1` still force `debug` and take precedence. |
| `--log-file <path>` / `AERION_LOG_FILE` | Additionally writes log lines to the given file. Off by default. |

**Defaults unchanged.** With no flags or variables set, behaviour is identical to the audited state: fatal-only output to stderr, no file. Production and Flatpak builds set none of these.

**Log file properties.**
- Created by the application at the user-supplied path with mode `0600`; parent directories are created with mode `0700`.
- Human-readable console format (no colour codes), the same lines that would appear on stderr.
- Capped at 10 MB; on overflow the file is renamed to `<path>.1` (replacing any previous `.1`) and a fresh file is started. At most two generations exist on disk.
- A detached composer process receives the same level and writes to a sibling file (`<name>.composer.<ext>`), never to the main file.

**Debug output safety.** The statement in §17 that log output does not contain passwords, OAuth tokens, private keys, or email body content now also applies to the persistent log file, since it carries exactly the same lines. No new log content was introduced by this change beyond operational timing and lifecycle events.

**Level tiers.** Some existing debug lines (one-per-operation lifecycle events such as a scheduled sync starting or finishing, an IDLE connection being replaced, an OAuth token refresh) were moved to `info` so that level is usable without the full `debug` firehose. Per-message and per-command lines remain at `debug`.

---

## 2026-12-03 — §Credential storage: fallback encryption key and Flatpak

**What the record says.** Lines 28, 91, 124 and 462–467 of `CASAT2.md` describe the non-keyring path as "AES-256-GCM encrypted DB fallback", and §Encrypted token storage (line 38) as encrypted token storage.

**What was true at the time.** The fallback key was derived with PBKDF2 from the hostname, user name and uid — public inputs — and the derived key bytes were written next to the salt in `device.key`. The ciphertext therefore protected secrets only against readers who could not also read the data directory as the same user, i.e. not against a copied data directory. The Flatpak build had no access to the host keyring, so every Flatpak installation used this fallback. The switch to the fallback was logged but not shown to the user.

**Change.**
- The key file is now either 32 random bytes (`AKR1`) or, inside Flatpak, a random salt (`AKP1`) combined with the per-application secret from the XDG Secret portal via HKDF-SHA256; the portal secret is never written to disk. Existing legacy files are migrated once at startup: every fallback ciphertext is re-encrypted under the new key in a single transaction and the legacy file is replaced only after that commit.
- Every ciphertext is bound to its row (table, column, primary key) as AES-GCM associated data; a value moved to another row no longer decrypts.
- The key file is written atomically and is created only when none exists. A damaged or unreadable file is an error at startup instead of a silent regeneration that would strand all stored secrets.
- Settings → Accounts shows the active mode when it is not the OS keyring.

**Remaining limitation.** In random-key mode the key is still on the same disk as the database, so a copy of the whole data directory can be decrypted. The portal mode avoids this on Flatpak with a desktop that provides the Secret portal backend. A user passphrase mode is not offered.

---

## 2026-12-14 — Hardening since the assessment: transport, drafts, sending, OAuth (external security review)

An external security review of the code base was received in November 2026. The changes made in response that touch answers in `CASAT2.md` are listed here by section, so the next assessment starts from the current behaviour. Line numbers refer to `CASAT2.md`.

### Transport (lines 14, 35–36, 124, 251)

**What the record says.** IMAP and SMTP run over TLS / STARTTLS; Critical data is never transmitted in plaintext.

**Change.** When an account is set to STARTTLS and the server does not offer it, the connection is now closed instead of continuing without encryption. SMTP authentication (PLAIN, LOGIN and XOAUTH2 alike) refuses to run on a connection that is not TLS unless the account's security setting is explicitly None.

**Current limitation.** The security option None remains available for IMAP and SMTP. With it, traffic is unencrypted by the user's explicit configuration; the record's statement holds for every other setting.

### Encrypted drafts and sending (lines 101, 124, 467)

**What the record says.** When S/MIME or PGP is enabled, draft message bodies are encrypted to self before database storage.

**Change.** If encrypting a draft to self fails, the save now fails and nothing is written to the local database or uploaded to the IMAP Drafts folder. Likewise, a message the user asked to sign or encrypt is no longer sent when the certificate or key cannot be used; the send fails with an error instead. Both changes make the recorded behaviour hold on every path, not only when the cryptographic step succeeds. Locally stored S/MIME draft bodies now use AES-256-GCM; mail and IMAP-synced drafts keep AES-256-CBC for interoperability.

### OAuth2 callback and ID token (lines 38, 249, 415)

**Clarification of wording.** The `state` value in the callback is compared with the value generated for that flow; the PKCE code verifier is a separate check performed by the provider at token exchange. The local callback server binds `127.0.0.1`; the registered redirect URI uses the `localhost` name.

**Change.** The state comparison now happens inside the callback handler before a request is accepted as the flow's result, and provider-supplied error text on the result page is escaped. The ID token returned at token exchange is validated (issuer, audience, expiry and the per-flow nonce) before any identity is taken from it; re-authorization and incremental consent are refused when the signed-in identity differs from the account's. Removing an account or a standalone contact source revokes its grants at the provider and deletes every associated keyring entry. Custom OAuth endpoints must use https (http is accepted only for localhost), checked at setup, on discovery and on every token refresh.

### Fallback credential store (lines 28, 38, 91, 124, 462–467)

See the entry dated 2026-12-03 above: the fallback key is now random (or derived from the Flatpak Secret portal secret), each ciphertext is bound to its row, and the active storage mode is shown in Settings.

