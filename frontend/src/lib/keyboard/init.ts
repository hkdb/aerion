// Startup wiring for the keymap. Both windows call initKeymap() before
// mounting their root component; the main window also syncs the file
// (creating it on first run, topping up commented defaults later). Any
// failure here must never block startup: the app falls back to defaults and
// the error is logged.

import { loadKeymap, syncEntries, TEMPLATE_HEADER, type KeybindingsFileData, type KeybindingEntry } from './keymap'

export interface KeymapBackend {
  load: () => Promise<KeybindingsFileData>
  /** Main window only; the detached composer never writes the file. */
  sync?: (header: string, entries: KeybindingEntry[]) => Promise<unknown>
}

export async function initKeymap(backend: KeymapBackend): Promise<void> {
  try {
    if (backend.sync) {
      await backend.sync(TEMPLATE_HEADER, syncEntries())
    }
  } catch (err) {
    console.error('[keymap] failed to sync keybindings.toml:', err)
  }
  try {
    const file = await backend.load()
    loadKeymap(file)
  } catch (err) {
    console.error('[keymap] failed to load keybindings.toml, using defaults:', err)
  }
}
