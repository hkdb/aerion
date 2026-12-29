# Aerion Keyboard Shortcuts

Complete reference of all keyboard shortcuts in Aerion. The defaults work out
of the box; the `Id` column names each action for anyone who wants to remap it
(see [Customizing shortcuts](#customizing-shortcuts) at the end).

## Global Shortcuts

These work anywhere in the main window. They are disabled while the composer
is open (the composer has its own shortcuts).

### Application

| Shortcut | Action | Id |
|----------|--------|----|
| `Ctrl+Q` | Quit application | `global.quit` |
| `Ctrl+N` | Compose new message | `mail.compose` |
| `Ctrl+S` | Focus search bar | `global.search` |
| `Ctrl+Shift+P` | Open the command launcher (commands, accounts, folders, search everywhere) | `global.command_palette` |
| `Ctrl+Shift+A` | Sync all accounts | `mail.sync_all` |
| `Ctrl+Shift+S` | Sync selected folder | `mail.sync_folder` |
| `Ctrl+Tab` | Switch to next extension on the rail (Mail / Contacts / ...) | `global.next_extension` |
| `` Ctrl+` `` | Switch to previous extension on the rail | `global.prev_extension` |

### Pane Navigation

| Shortcut | Action | Id |
|----------|--------|----|
| `Alt+Left` / `Alt+H` | Focus previous pane (viewer -> list -> sidebar) | `global.pane_prev` |
| `Alt+Right` / `Alt+L` | Focus next pane (sidebar -> list -> viewer) | `global.pane_next` |

### Folder Navigation

| Shortcut | Action | Id |
|----------|--------|----|
| `Alt+Up` / `Alt+K` | Navigate to previous folder | `global.sidebar_prev` |
| `Alt+Down` / `Alt+J` | Navigate to next folder | `global.sidebar_next` |
| `Alt+G` | Jump to top of sidebar (All Inboxes when present) | `global.sidebar_first` |
| `Alt+Shift+G` | Jump to last visible folder (last account header if all trees are collapsed) | `global.sidebar_last` |
| `Alt+Enter` | Expand/collapse focused account folder tree | `global.sidebar_toggle` |
| `Alt(L)+Alt(R)` | Brings up context menu for the selected folder | `global.folder_context_menu` |

### Message Actions (when message is selected/focused)

| Shortcut | Action | Id |
|----------|--------|----|
| `Ctrl+R` | Reply to last message (requires viewed conversation) | `mail.reply` |
| `Ctrl+Shift+R` | Reply All to last message (requires viewed conversation) | `mail.reply_all` |
| `Ctrl+F` | Forward last message (requires viewed conversation) | `mail.forward` |
| `Ctrl+U` | Mark as read (keyboard-focused or checked messages) | `mail.mark_read` |
| `Ctrl+Shift+U` | Mark as unread (keyboard-focused or checked messages) | `mail.mark_unread` |
| `Ctrl+K` | Archive (keyboard-focused or checked messages) | `mail.archive` |
| `Ctrl+J` | Mark as spam (keyboard-focused or checked messages) | `mail.spam` |
| `Ctrl+L` | Load remote images in viewed message | `mail.load_images` |
| `Ctrl+Shift+L` | Open "Always Load Images" dropdown | `mail.always_load_images` |
| `Shift+F` | Toggle focus mode for the message | `mail.focus_message` |

---

## Pane-Specific Shortcuts

These depend on which pane is focused. Shortcuts without Ctrl or Alt are
disabled while typing in an input field.

### Sidebar (Folder List)

| Shortcut | Action | Id |
|----------|--------|----|
| `Up` / `K` | Navigate to previous folder | `sidebar.prev` |
| `Down` / `J` | Navigate to next folder | `sidebar.next` |
| `Alt+G` / `Alt+Shift+G` | Jump to top of sidebar / last visible folder | `global.sidebar_first` / `global.sidebar_last` |
| `Enter` / `Space` | Expand/collapse account (when account header is focused) | `sidebar.toggle` |
| `Alt(R)` / `ContextMenu` | Brings up context menu for the selected folder | `global.context_menu` |

### Message List

| Shortcut | Action | Id |
|----------|--------|----|
| `Up` / `K` | Select previous conversation | `list.prev` |
| `Down` / `J` | Select next conversation | `list.next` |
| `G` | Select + scroll to first conversation | `list.first` |
| `Shift+G` | Select + scroll to last loaded conversation (does not auto-load more) | `list.last` |
| `Shift+Up` / `Shift+K` | Select previous + toggle checkbox | `list.prev_check` |
| `Shift+Down` / `Shift+J` | Select next + toggle checkbox | `list.next_check` |
| `Space` | Toggle checkbox on current conversation | `list.toggle_check` |
| `Enter` | Open selected conversation in viewer | `list.open` |
| `V` | Open selected conversation in viewer (alias) | `list.view` |
| `D` / `Delete` / `Backspace` | Move selected/checked message(s) to Trash | `mail.trash` |
| `Ctrl+A` | Select all messages in folder | `list.select_all` |
| `Alt+M` | Toggle "Move to folder" dialog for the focused message | `mail.move_to` |
| `Alt+C` | Toggle "Copy to folder" dialog for the focused message | `mail.copy_to` |
| `Alt(R)` / `ContextMenu` | Brings up context menu for the selected message(s) | `global.context_menu` |

`list.*` actions also drive extension list panes (e.g., Contacts list, Calendar
agenda); `list.delete` (`Delete` / `Backspace`) is the delete key in those panes.

### Conversation Viewer

| Shortcut | Action | Id |
|----------|--------|----|
| `Up` / `K` | Scroll up | `viewer.scroll_up` |
| `Down` / `J` | Scroll down | `viewer.scroll_down` |
| `Tab` / `Shift+Tab` | Cycle through messages when focused on conversation viewer | `viewer.next_message` / `viewer.prev_message` |
| `Delete` / `Backspace` | Delete focused message when focused on conversation viewer | `viewer.delete` |
| `Ctrl+A` | Select all text of message in viewport | `viewer.select_all` |
| `Alt(R)` / `ContextMenu` | Brings up context menu for the message focused | `global.context_menu` |
| `F` | Toggles focus mode on the current thread (conversation) | `mail.focus_thread` |

Plain-letter shortcuts do not fire while the email body itself (the message
iframe) has keyboard focus; `Ctrl`/`Alt` chords and `Escape` do.

---

## Single-Key Shortcuts

These work when not in an input field. They apply to checked messages (bulk) or
the keyboard-focused message in the list.

| Shortcut | Action | Id |
|----------|--------|----|
| `S` | Toggle star | `mail.star` |
| `D` / `Backspace` / `Delete` | Move to trash | `mail.trash` |
| `Shift+Backspace` / `Shift+Delete` | Permanently delete | `mail.delete_permanently` |
| `Escape` | Leave focus mode, close overlays, clear checkboxes (first press), close conversation (second press) | `global.back` |

---

## Composer Shortcuts

These only work when the composer is open (inline or detached).

| Shortcut | Action | Id |
|----------|--------|----|
| `Ctrl+Enter` | Send message | `composer.send` |
| `Alt+T` | Activate/Deactivate toolbar mode | `composer.toolbar` |
| `Alt+A` | Attach a file | `composer.attach` |
| `Alt+P` | Toggle PGP security mode | `composer.pgp_mode` |
| `Alt+S` | Toggle S/MIME security mode | `composer.smime_mode` |
| `S` / `E` (in a security mode) | Toggle sign / encrypt | `composer.security_sign` / `composer.security_encrypt` |
| `Tab` (in the subject field) | Jump to the message body | `composer.subject_to_body` |
| `Ctrl+D` | Pop out/detach composer to separate window | `composer.detach` |
| `Escape` | Close composer (prompts to save draft if unsaved) | `composer.close` |

### Text Formatting

| Shortcut | Action | Id |
|----------|--------|----|
| `Ctrl+B` | Bold | `editor.bold` |
| `Ctrl+I` | Italic | `editor.italic` |
| `Ctrl+U` | Underline | `editor.underline` |
| `Shift+Tab` | Move focus from the body back to the subject | `editor.focus_back` |
| `F7` | Spelling suggestions for the misspelling nearest the cursor | `editor.spellcheck_suggest` |
| `Alt+T` | Toggle toolbar and follow hint to choose | `composer.toolbar` |

The hint letters shown in toolbar mode are part of that control and are not
remappable.

---

## Quick Reference Card

```
NAVIGATION
  Alt + Arrow Keys    Pane focus (Left/Right) or Folder nav (Up/Down)
  Alt + H/J/K/L       Vim-style: pane (H/L) or folder (J/K)
  Alt + G             Jump to top of sidebar (All Inboxes)
  Alt + Shift + G     Jump to last visible folder
  Alt(L) + Alt(R)     Brings context menu up for the selected folder
  Alt + Enter         Expand/collapse account
  Ctrl + Tab          Switch to next extension on rail
  Ctrl + `            Switch to previous extension on rail
  Arrow Keys / HJKL   Navigate within focused pane
  Enter               Open conversation / Expand account
  Space               Toggle checkbox / Expand account

COMPOSE & REPLY
  Ctrl + N            New message
  Ctrl + R            Reply
  Ctrl + Shift + R    Reply All
  Ctrl + F            Forward
  Ctrl + Enter        Send (in composer)
  Ctrl + D            Detach composer
  Alt  + T            Toggle format toolbar mode
  Alt + P             PGP mode (S/E to toggle sign/encrypt)
  Alt + S             S/MIME mode (S/E to toggle sign/encrypt)

SELECTION
  Ctrl + A            Select all messages (list) / text (viewer)

MESSAGE ACTIONS
  S                   Star/Unstar
  Ctrl + U            Mark read
  Ctrl + Shift + U    Mark unread
  Ctrl + K            Archive
  Ctrl + J            Spam
  V                   View message
  G / Shift + G       Jump to first / last loaded message
  Alt + M             Move to folder
  Alt + C             Copy to folder
  Delete / D          Trash
  Shift + Delete      Permanent delete
  Alt(R)              Context Menu

OTHER
  Ctrl + Shift + A    Sync all accounts
  Ctrl + Shift + S    Sync selected folder
  Ctrl + S            Search
  Ctrl + L            Load images
  Ctrl + Q            Quit
  Escape              Clear/Close
```

---

## Behavior Notes

### Pane Focus Model

The UI has three panes with visual focus indication:
1. **Sidebar** - Account/folder list
2. **Message List** - Conversations in selected folder
3. **Conversation Viewer** - Selected conversation content

Clicking a pane focuses it. Keyboard navigation between panes flashes a subtle
border on the pane that received focus.

### Folder Navigation

`Alt+Up/Down` navigates through all folders in visual order:
1. Unified Inbox (All Inboxes)
2. Individual account inboxes under Unified Inbox
3. Account 1 header
4. Account 1 folders (if expanded)
5. Account 2 header
6. Account 2 folders (if expanded)
7. ... and so on

Collapsed accounts show only their header (not folders) in navigation.

### Message Actions Hierarchy

Action shortcuts (Delete, Archive, Spam, Star, Read/Unread) follow this priority:

1. **Checked messages** - If any messages are checked (via Space or Shift+navigation), actions apply to ALL checked messages
2. **Keyboard-focused message** - Otherwise, actions apply to the message that's currently focused in the message list (the one with keyboard highlight from j/k navigation)
3. The message being viewed in the conversation pane is independent - you can navigate to and delete a different message without opening it first

First `Escape` clears checkboxes, second `Escape` closes the conversation viewer.

### Composer Blocking

While the composer is open it owns the keyboard: the main window's shortcuts,
including `Ctrl+Q`, do not fire, and `Ctrl+R` / `Ctrl+Shift+R` / `Ctrl+F` are
additionally suppressed so no accidental reply can start underneath it. Close
the composer (`Escape`) to get the global shortcuts back.

### Extension Rail Navigation

`Ctrl+Tab` cycles forward through the rail items: Mail → first enabled extension → next → wrap to Mail.
`` Ctrl+` `` cycles backward. Both are no-ops when no extensions are enabled (only Mail in the rail). Active extension is persisted across launches.

Composer state is preserved across switches: switching to an extension and back does not unmount or clear the composer.

### Unified Inbox

When viewing Unified Inbox and replying:
- Reply uses the account associated with the selected message
- This ensures replies come from the correct email address

---

## Extensions

Extension shortcuts only fire when the corresponding extension is the active rail pane (selected via `Ctrl+Tab` / `` Ctrl+` ``). They never trigger while Mail is active — so shortcuts that overlap with Mail's (like `Ctrl+N`, `Ctrl+Shift+A`, `Ctrl+Shift+S`) are unambiguous: the active rail decides which handler runs. For example, `Ctrl+Shift+A` syncs accounts in Mail, syncs all calendar sources in Calendar, and syncs all contact sources in Contacts.

Each extension has its own section in `keybindings.toml` (`[calendar]`, `[contacts]`), written on first run like the core sections. Pane-local navigation (Up/Down/J/K, Enter, Space, Alt+H/L for pane cycling, Alt+Up/Down for sidebar) uses the shared `list.*` / `global.*` actions Mail does — listed per-extension below for completeness, but they're not extension-specific re-implementations.

### Calendar

**Navigation (pane cycling)**

| Shortcut | Action | Id |
|----------|--------|----|
| `Alt+Left` / `Alt+H` | Focus previous pane | `global.pane_prev` |
| `Alt+Right` / `Alt+L` | Focus next pane | `global.pane_next` |

**Date / view navigation**

| Shortcut | Action | Id |
|----------|--------|----|
| `T` | Jump the calendar view to today | `calendar.today` |
| `←` | Previous view-unit (prev month / week / day) | `calendar.prev` |
| `→` | Next view-unit (next month / week / day) | `calendar.next` |
| `Alt+M` | Switch to month view | `calendar.view_month` |
| `Alt+W` | Switch to week view | `calendar.view_week` |
| `Alt+D` | Switch to day view | `calendar.view_day` |
| `Alt+A` | Switch to agenda view | `calendar.view_agenda` |

**Actions**

| Shortcut | Action | Id |
|----------|--------|----|
| `Ctrl+N` | Open the new-event composer | `calendar.new_event` |
| `Ctrl+R` | Sync all calendar sources | `calendar.sync` |
| `Ctrl+Shift+A` | Sync all calendar sources (same chord as Mail's "sync all accounts" — fires whichever handler matches the active rail) | `calendar.sync_all` |
| `F` | Toggle focus mode for the selected event | `calendar.focus_toggle` |

> The calendar sidebar uses checkbox toggles per calendar (not single-select navigation), so it doesn't follow the kit's `J`/`K` row-cycling pattern. Clicking a checkbox or row in the sidebar toggles visibility.

### Contacts

**Sidebar navigation (works from any pane)**

Mirrors mail's "Folder Navigation" shortcuts. These fire regardless of which contacts pane currently has keyboard focus — so you can scroll through addressbooks while the list or detail pane is focused.

| Shortcut | Action | Id |
|----------|--------|----|
| `Alt+Up` / `Alt+K` | Move to previous source / addressbook in the sidebar | `global.sidebar_prev` |
| `Alt+Down` / `Alt+J` | Move to next source / addressbook in the sidebar | `global.sidebar_next` |

**Pane cycling**

| Shortcut | Action | Id |
|----------|--------|----|
| `Alt+Left` / `Alt+H` | Focus previous pane (detail → list → sidebar) | `global.pane_prev` |
| `Alt+Right` / `Alt+L` | Focus next pane (sidebar → list → detail) | `global.pane_next` |

**Actions**

| Shortcut | Action | Id |
|----------|--------|----|
| `E` | Edit the currently-focused contact | `contacts.edit` |
| `Ctrl+N` | Open the new-contact dialog (pre-targeted to the sidebar-focused addressbook; falls back to local when the focused source isn't writable) | `contacts.new` |
| `Ctrl+Shift+A` | Sync all contact sources (same chord as Mail's "sync all accounts" — fires whichever handler matches the active rail) | `contacts.sync_all` |
| `Ctrl+Shift+S` | Sync the contact source currently focused in the sidebar (no-op with warning toast when a built-in entry like "All" / "Local" is focused) | `contacts.sync_source` |

> Within a focused pane, `Up`/`K` and `Down`/`J` cycle rows (contact list, sidebar sources) and `Enter` opens / activates — the same `list.*` actions Mail's list uses.

---

## Command launcher

`Ctrl+Shift+P` opens a centered launcher. Type to filter commands (Settings, Compose), accounts, and folders, and to search mail. Its keys live in the `[launcher]` section of `keybindings.toml` and are rebindable like every other shortcut:

| Key | Action | Id |
| --- | --- | --- |
| `↓` / `Alt+J` | Move the highlight down | `launcher.next` |
| `↑` / `Alt+K` | Move the highlight up | `launcher.prev` |
| `Enter` | Run the highlighted row (open the command, jump to the account's inbox or folder, open the message) | fixed |
| `Tab` | Scope to the highlighted account or folder (shown as a chip); typing then filters that account's folders and searches only inside the scope | `launcher.scope` |
| `@name` | Typed shortcut for an account scope, e.g. `@work invoice` | fixed |
| `Backspace` on an empty input | Remove one scope level | `launcher.back` |
| `Ctrl+Enter` | Search on the server (IMAP SEARCH) in the current scope, or everywhere when none is set; results stream in folder by folder | `launcher.server_search` |
| `Esc` | Close | fixed |

Local results come from Aerion's full-text index. Server search asks each folder of each account in turn (Gmail accounts are asked once, through All Mail), so on servers without full-text indexing a large folder can take a while; results appear as each folder finishes and the run stops after 45 seconds.

## Customizing shortcuts

Every shortcut below is an **action** with an id such as `list.next`. Aerion
writes a fully commented `keybindings.toml` into its config directory on first
run and keeps it up to date; edit it to change any binding, then restart Aerion.

| Platform | File |
|----------|------|
| Linux | `~/.config/aerion/keybindings.toml` |
| Linux (Flatpak) | `~/.var/app/io.github.hkdb.Aerion/config/aerion/keybindings.toml` |
| macOS | `~/Library/Application Support/Aerion/keybindings.toml` |
| Windows | `%LOCALAPPDATA%\aerion\keybindings.toml` |

```toml
[list]
# Select the next conversation
# next = ["J", "ArrowDown"]        ← a commented line is the default, maintained by Aerion
next = ["N", "ArrowDown"]          ← an uncommented line is yours and is never touched

[mail]
move_to = "Ctrl+Shift+M"           ← frees Alt+M for your window manager
star = ""                          ← an empty value removes the shortcut
```

Rules:

- **Commented line = default.** Aerion rewrites commented defaults when a
  release changes them and appends commented lines for new actions and new
  extensions, so the file always documents everything available.
- **Uncommented line = yours.** Uncommenting pins the value, even if it equals
  the default; later releases never modify it.
- **An override replaces the whole list.** `next = "N"` drops both `J` and
  `ArrowDown`; `["N", "ArrowDown"]` keeps the arrow.
- **Empty value = unbound.** Use `""` or `[]`; never delete a line.
- **Chord syntax:** `"Ctrl+Shift+A"`, `"Alt+J"`, `"J"`, `"Shift+G"`, `"Enter"`,
  `"Space"`, `"Escape"`, `"Tab"`, `"Delete"`, `"Backspace"`, `"ArrowDown"`,
  `"F7"`, `` "`" ``. Letters are case-insensitive; modifiers not listed must
  not be held; `Ctrl` also matches Cmd on macOS. `"AltLeft+AltRight"` means
  hold the left Alt key and press the right one.
- **Problems are reported at startup** in a dialog: unknown actions,
  shortcuts that cannot be parsed, and two actions in the same section bound
  to the same chord (the first one listed in the file's section keeps it).
  Aerion keeps the default for each affected action.
- **Scope:** the same chord may mean different things in different panes
  (`J` scrolls the viewer, selects the next message in the list, and selects
  the next folder in the sidebar). Keys that are part of how a control works
  (arrows and Enter inside menus, pickers, dialogs and inputs) are not
  shortcuts and cannot be remapped.
