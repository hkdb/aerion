// Shared keyboard shortcut predicates — the compatibility surface over the
// user-configurable keymap. Consumed by mail's handler (App.svelte) and by the
// kit components (frontend/src/lib/components/kit/).
//
// Every predicate asks the keymap for the action's current chords, so a user
// override in keybindings.toml changes behaviour everywhere at once. The
// action table lives in ./actions.ts; the loader in ./keymap.ts.

import { matches } from './keymap'

// Modifier-state helpers, kept for callers that compose ad-hoc predicates.
export function noMods(e: KeyboardEvent): boolean {
  return !e.ctrlKey && !e.metaKey && !e.altKey && !e.shiftKey
}

export function ctrlOrMeta(e: KeyboardEvent): boolean {
  return (e.ctrlKey || e.metaKey) && !e.altKey
}

export function altOnly(e: KeyboardEvent): boolean {
  return e.altKey && !e.ctrlKey && !e.metaKey
}

const bound = (id: string) => (e: KeyboardEvent): boolean => matches(id, e)

// List/pane navigation — shared between mail's MessageList AND kit's ListPane,
// and mail's Sidebar AND kit's SourceSidebar.
export const LIST_NEXT = bound('list.next')
export const LIST_PREV = bound('list.prev')
export const LIST_NEXT_CHECK = bound('list.next_check')
export const LIST_PREV_CHECK = bound('list.prev_check')
export const LIST_FIRST = bound('list.first')
export const LIST_LAST = bound('list.last')
export const LIST_TOGGLE_CHECK = bound('list.toggle_check')
export const LIST_OPEN = bound('list.open')
export const LIST_VIEW = bound('list.view')
export const LIST_SELECT_ALL = bound('list.select_all')
export const LIST_DELETE = bound('list.delete')

// Pane focus cycling
export const PANE_FOCUS_NEXT = bound('global.pane_next')
export const PANE_FOCUS_PREV = bound('global.pane_prev')

// Sidebar navigation from any pane
export const SIDEBAR_NEXT = bound('global.sidebar_next')
export const SIDEBAR_PREV = bound('global.sidebar_prev')
export const SIDEBAR_FIRST = bound('global.sidebar_first')
export const SIDEBAR_LAST = bound('global.sidebar_last')

// Move/Copy folder-picker for the focused message-list row
export const LIST_MOVE_TO = bound('mail.move_to')
export const LIST_COPY_TO = bound('mail.copy_to')

export const KEY = {
  LIST_NEXT,
  LIST_PREV,
  LIST_NEXT_CHECK,
  LIST_PREV_CHECK,
  LIST_FIRST,
  LIST_LAST,
  LIST_TOGGLE_CHECK,
  LIST_OPEN,
  LIST_VIEW,
  LIST_SELECT_ALL,
  LIST_DELETE,
  PANE_FOCUS_NEXT,
  PANE_FOCUS_PREV,
  SIDEBAR_NEXT,
  SIDEBAR_PREV,
  SIDEBAR_FIRST,
  SIDEBAR_LAST,
  LIST_MOVE_TO,
  LIST_COPY_TO,
}

export function matchesAny(e: KeyboardEvent, defs: Array<(e: KeyboardEvent) => boolean>): boolean {
  return defs.some(def => def(e))
}
