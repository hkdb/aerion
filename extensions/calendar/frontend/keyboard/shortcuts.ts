// Calendar extension's keyboard actions.
//
// Self-contained inside the extension's directory: the action table below is
// registered into the host keymap at module load (panes are statically
// imported by App.svelte, so this runs before keybindings.toml is loaded),
// which makes every action remappable under [calendar] in that file. Handlers
// are bound at component mount via registerExtensionShortcut(extensionId,
// actionId, handler); the host dispatches them only while Calendar is the
// active rail pane, so these chords never collide with mail's.

import { registerActions } from '$lib/keyboard/keymap'
import type { ActionDef } from '$lib/keyboard/actions'

export const ACTIONS: ActionDef[] = [
  { id: 'calendar.today', defaults: ['t'], description: 'Jump the calendar view to today' },
  { id: 'calendar.prev', defaults: ['ArrowLeft'], description: 'Previous month / week / day' },
  { id: 'calendar.next', defaults: ['ArrowRight'], description: 'Next month / week / day' },
  { id: 'calendar.sync', defaults: ['Ctrl+r'], description: 'Sync all calendar sources' },
  { id: 'calendar.sync_all', defaults: ['Ctrl+Shift+a'], description: 'Sync all calendar sources (same chord as mail\'s "sync all accounts")' },
  { id: 'calendar.new_event', defaults: ['Ctrl+n'], description: 'Open the new-event composer' },
  { id: 'calendar.focus_toggle', defaults: ['f'], description: 'Toggle focus mode for the selected event' },
  { id: 'calendar.view_month', defaults: ['Alt+m'], description: 'Switch to month view' },
  { id: 'calendar.view_week', defaults: ['Alt+w'], description: 'Switch to week view' },
  { id: 'calendar.view_day', defaults: ['Alt+d'], description: 'Switch to day view' },
  { id: 'calendar.view_agenda', defaults: ['Alt+a'], description: 'Switch to agenda view' },
]

registerActions('calendar', ACTIONS)

// Action ids, grouped for the pane component's registrations.
export const KEY = {
  CALENDAR_TODAY: 'calendar.today',
  CALENDAR_PREV: 'calendar.prev',
  CALENDAR_NEXT: 'calendar.next',
  CALENDAR_SYNC: 'calendar.sync',
  CALENDAR_SYNC_ALL: 'calendar.sync_all',
  CALENDAR_NEW_EVENT: 'calendar.new_event',
  CALENDAR_FOCUS_TOGGLE: 'calendar.focus_toggle',
  CALENDAR_VIEW_MONTH: 'calendar.view_month',
  CALENDAR_VIEW_WEEK: 'calendar.view_week',
  CALENDAR_VIEW_DAY: 'calendar.view_day',
  CALENDAR_VIEW_AGENDA: 'calendar.view_agenda',
} as const
