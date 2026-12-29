// Contacts extension's keyboard actions.
//
// Lives inside the extension's own directory so the Contacts extension is
// self-contained — adding/removing the extension doesn't require touching
// host-side keyboard files. The action table is registered into the host
// keymap at module load, which makes every action remappable under
// [contacts] in keybindings.toml. Handlers are bound at component mount via
// registerExtensionShortcut(extensionId, actionId, handler); the host
// dispatches them only while Contacts is the active rail pane.

import { registerActions } from '$lib/keyboard/keymap'
import type { ActionDef } from '$lib/keyboard/actions'

export const ACTIONS: ActionDef[] = [
  { id: 'contacts.edit', defaults: ['e'], description: 'Edit the focused contact' },
  { id: 'contacts.new', defaults: ['Ctrl+n'], description: 'Open the new-contact dialog (pre-targeted to the focused address book)' },
  { id: 'contacts.sync_all', defaults: ['Ctrl+Shift+a'], description: 'Sync every contact source (same chord as mail\'s "sync all accounts")' },
  { id: 'contacts.sync_source', defaults: ['Ctrl+Shift+s'], description: 'Sync the contact source focused in the sidebar' },
]

registerActions('contacts', ACTIONS)

// Action ids, grouped for the pane component's registrations.
export const KEY = {
  CONTACT_EDIT: 'contacts.edit',
  CONTACT_NEW: 'contacts.new',
  CONTACT_SYNC_ALL: 'contacts.sync_all',
  CONTACT_SYNC_FOCUSED: 'contacts.sync_source',
} as const
