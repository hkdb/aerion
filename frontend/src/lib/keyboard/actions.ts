// The action table: every user-remappable keyboard command in the core UI.
//
// This is the single source of truth for ids, default chords and the text
// written into keybindings.toml. The id's first segment is the TOML section
// ([global], [mail], …) and also the scope the dispatcher consults:
//   global   — always considered by the main window handler
//   mail     — only while the Mail rail pane is active
//   sidebar / list / viewer — only while that pane has keyboard focus
//   composer — the composer window handler (inline and detached)
//   editor   — the TipTap editor keymap inside the composer
// Extensions register their own tables under their extension id (see
// registerActions in keymap.ts); they are not listed here.
//
// Table order is resolution order when several active actions share a chord.

export interface ActionDef {
  /** "<section>.<key>", e.g. "list.next". */
  id: string
  /** Default chords in keybindings.toml syntax. Empty = unbound by default. */
  defaults: string[]
  /** One-line description, written as a comment above the default line. */
  description: string
}

export const SCOPE_DESCRIPTIONS: Record<string, string> = {
  global: 'Available everywhere in the main window',
  mail: 'Mail (only while the Mail rail pane is active)',
  sidebar: 'Sidebar pane (only while the sidebar has keyboard focus)',
  list: 'Message list pane (only while the list has keyboard focus); also used by extension list panes',
  viewer: 'Conversation viewer pane (only while the viewer has keyboard focus)',
  launcher: 'Command launcher (only while it is open)',
  composer: 'Composer window (inline and detached)',
  editor: 'Rich-text editor inside the composer',
}

export const CORE_ACTIONS: ActionDef[] = [
  // ---- global ------------------------------------------------------------
  { id: 'global.quit', defaults: ['Ctrl+q'], description: 'Quit Aerion' },
  { id: 'global.next_extension', defaults: ['Ctrl+Tab'], description: 'Switch to the next rail item (Mail / extensions)' },
  { id: 'global.prev_extension', defaults: ['Ctrl+`'], description: 'Switch to the previous rail item' },
  { id: 'global.search', defaults: ['Ctrl+s'], description: 'Focus the search box of the active pane' },
  { id: 'global.command_palette', defaults: ['Ctrl+Shift+p'], description: 'Open the command launcher (commands, accounts, folders, search everywhere)' },
  { id: 'global.pane_next', defaults: ['Alt+l', 'Alt+ArrowRight'], description: 'Focus the next pane (sidebar → list → viewer)' },
  { id: 'global.pane_prev', defaults: ['Alt+h', 'Alt+ArrowLeft'], description: 'Focus the previous pane (viewer → list → sidebar)' },
  { id: 'global.sidebar_next', defaults: ['Alt+j', 'Alt+ArrowDown'], description: 'Select the next sidebar item from any pane' },
  { id: 'global.sidebar_prev', defaults: ['Alt+k', 'Alt+ArrowUp'], description: 'Select the previous sidebar item from any pane' },
  { id: 'global.sidebar_first', defaults: ['Alt+g'], description: 'Jump to the first sidebar item' },
  { id: 'global.sidebar_last', defaults: ['Alt+Shift+g'], description: 'Jump to the last visible sidebar item' },
  { id: 'global.sidebar_toggle', defaults: ['Alt+Enter'], description: 'Expand or collapse the focused account / selected folder' },
  { id: 'global.folder_context_menu', defaults: ['AltLeft+AltRight'], description: 'Open the context menu of the selected folder from any pane' },
  { id: 'global.context_menu', defaults: ['ContextMenu', 'AltRight'], description: 'Open the context menu for the focused item in the current pane' },
  { id: 'global.back', defaults: ['Escape'], description: 'Step back: leave focus mode, close overlays, clear checkboxes, close the conversation' },

  // ---- mail --------------------------------------------------------------
  { id: 'mail.compose', defaults: ['Ctrl+n'], description: 'Compose a new message' },
  { id: 'mail.reply', defaults: ['Ctrl+r'], description: 'Reply to the focused or last message' },
  { id: 'mail.reply_all', defaults: ['Ctrl+Shift+r'], description: 'Reply all to the focused or last message' },
  { id: 'mail.forward', defaults: ['Ctrl+f'], description: 'Forward the focused or last message' },
  { id: 'mail.sync_folder', defaults: ['Ctrl+Shift+s'], description: 'Sync the selected folder (or cancel a running sync)' },
  { id: 'mail.sync_all', defaults: ['Ctrl+Shift+a'], description: 'Sync all accounts (or cancel a running sync)' },
  { id: 'mail.load_images', defaults: ['Ctrl+l'], description: 'Load remote images in the viewed message' },
  { id: 'mail.always_load_images', defaults: ['Ctrl+Shift+l'], description: 'Open the "Always load images" menu' },
  { id: 'mail.mark_read', defaults: ['Ctrl+u'], description: 'Mark checked or focused messages as read' },
  { id: 'mail.mark_unread', defaults: ['Ctrl+Shift+u'], description: 'Mark checked or focused messages as unread' },
  { id: 'mail.archive', defaults: ['Ctrl+k'], description: 'Archive checked or focused messages' },
  { id: 'mail.spam', defaults: ['Ctrl+j'], description: 'Mark checked or focused messages as spam' },
  { id: 'mail.move_to', defaults: ['Alt+m'], description: 'Open the "Move to folder" picker for the focused message' },
  { id: 'mail.copy_to', defaults: ['Alt+c'], description: 'Open the "Copy to folder" picker for the focused message' },
  { id: 'mail.star', defaults: ['s'], description: 'Toggle star on checked or focused messages' },
  { id: 'mail.focus_thread', defaults: ['f'], description: 'Toggle focus mode for the open conversation' },
  { id: 'mail.focus_message', defaults: ['Shift+f'], description: 'Toggle focus mode for the focused message' },
  { id: 'mail.trash', defaults: ['d', 'Delete', 'Backspace'], description: 'Move checked or focused messages to Trash' },
  { id: 'mail.delete_permanently', defaults: ['Shift+Delete', 'Shift+Backspace'], description: 'Permanently delete checked or focused messages' },

  // ---- sidebar pane ------------------------------------------------------
  { id: 'sidebar.next', defaults: ['j', 'ArrowDown'], description: 'Select the next folder' },
  { id: 'sidebar.prev', defaults: ['k', 'ArrowUp'], description: 'Select the previous folder' },
  { id: 'sidebar.toggle', defaults: ['Enter', 'Space'], description: 'Expand or collapse the focused account / selected folder' },

  // ---- message list pane -------------------------------------------------
  { id: 'list.next', defaults: ['j', 'ArrowDown'], description: 'Select the next conversation' },
  { id: 'list.prev', defaults: ['k', 'ArrowUp'], description: 'Select the previous conversation' },
  { id: 'list.next_check', defaults: ['Shift+j', 'Shift+ArrowDown'], description: 'Select the next conversation and toggle its checkbox' },
  { id: 'list.prev_check', defaults: ['Shift+k', 'Shift+ArrowUp'], description: 'Select the previous conversation and toggle its checkbox' },
  { id: 'list.first', defaults: ['g'], description: 'Jump to the first conversation' },
  { id: 'list.last', defaults: ['Shift+g'], description: 'Jump to the last loaded conversation' },
  { id: 'list.toggle_check', defaults: ['Space'], description: 'Toggle the checkbox of the selected conversation' },
  { id: 'list.open', defaults: ['Enter'], description: 'Open the selected conversation' },
  { id: 'list.view', defaults: ['v'], description: 'Open the selected conversation (alias)' },
  { id: 'list.select_all', defaults: ['Ctrl+a'], description: 'Select all conversations in the list' },
  { id: 'list.delete', defaults: ['Delete', 'Backspace'], description: 'Delete the selected item (extension list panes)' },

  // ---- conversation viewer pane -----------------------------------------
  { id: 'viewer.scroll_down', defaults: ['j', 'ArrowDown'], description: 'Scroll the conversation down' },
  { id: 'viewer.scroll_up', defaults: ['k', 'ArrowUp'], description: 'Scroll the conversation up' },
  { id: 'viewer.next_message', defaults: ['Tab'], description: 'Focus the next message in the conversation' },
  { id: 'viewer.prev_message', defaults: ['Shift+Tab'], description: 'Focus the previous message in the conversation' },
  { id: 'viewer.select_all', defaults: ['Ctrl+a'], description: 'Select all text of the viewed message' },
  { id: 'viewer.delete', defaults: ['Delete', 'Backspace'], description: 'Delete the focused message' },

  // ---- launcher ----------------------------------------------------------
  { id: 'launcher.next', defaults: ['ArrowDown', 'Alt+j'], description: 'Move the highlight down' },
  { id: 'launcher.prev', defaults: ['ArrowUp', 'Alt+k'], description: 'Move the highlight up' },
  { id: 'launcher.scope', defaults: ['Tab'], description: 'Scope to the highlighted account or folder (shown as a chip)' },
  { id: 'launcher.server_search', defaults: ['Ctrl+Enter'], description: 'Search on the server in the current scope, or everywhere' },
  { id: 'launcher.back', defaults: ['Backspace'], description: 'Remove one scope level (only when the input is empty)' },

  // ---- composer ----------------------------------------------------------
  { id: 'composer.send', defaults: ['Ctrl+Enter'], description: 'Send the message' },
  { id: 'composer.detach', defaults: ['Ctrl+d'], description: 'Pop the composer out into its own window' },
  { id: 'composer.toolbar', defaults: ['Alt+t'], description: 'Toggle the formatting toolbar hint mode' },
  { id: 'composer.attach', defaults: ['Alt+a'], description: 'Attach files' },
  { id: 'composer.pgp_mode', defaults: ['Alt+p'], description: 'Toggle PGP security mode' },
  { id: 'composer.smime_mode', defaults: ['Alt+s'], description: 'Toggle S/MIME security mode' },
  { id: 'composer.security_sign', defaults: ['s'], description: 'Toggle signing while a security mode is open' },
  { id: 'composer.security_encrypt', defaults: ['e'], description: 'Toggle encryption while a security mode is open' },
  { id: 'composer.subject_to_body', defaults: ['Tab'], description: 'Jump from the subject field to the message body' },
  { id: 'composer.close', defaults: ['Escape'], description: 'Close the composer' },

  // ---- editor ------------------------------------------------------------
  { id: 'editor.bold', defaults: ['Ctrl+b'], description: 'Bold' },
  { id: 'editor.italic', defaults: ['Ctrl+i'], description: 'Italic' },
  { id: 'editor.underline', defaults: ['Ctrl+u'], description: 'Underline' },
  { id: 'editor.focus_back', defaults: ['Shift+Tab'], description: 'Move focus from the body back to the subject field' },
  { id: 'editor.spellcheck_suggest', defaults: ['F7'], description: 'Open spelling suggestions for the misspelling nearest the cursor' },
]
