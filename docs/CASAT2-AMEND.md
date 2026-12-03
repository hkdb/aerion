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
