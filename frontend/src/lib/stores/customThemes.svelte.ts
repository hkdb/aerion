/**
 * Custom themes: user palette files from <config>/themes/ (see docs/THEMES.md).
 *
 * The backend validates each file and wraps it as a `[data-theme="custom/<name>"]`
 * block; this store injects the accepted set into one <style> element and
 * exposes the list so the Settings picker can offer them like built-ins.
 * Both windows call initCustomThemes() before the first applyTheme so a
 * custom theme renders from the first paint; later changes arrive as the
 * `theme:custom-themes-changed` event (main: from the watcher, composer:
 * relayed over IPC).
 */
import { EventsOn, EventsOff } from '../../../wailsjs/runtime/runtime'
import { refreshThemeClassification } from './theme.svelte'

export interface CustomTheme {
  id: string     // "custom/<name>"
  name: string   // file stem, shown in the picker
  scheme: string // "light" | "dark"
  css: string    // wrapped [data-theme] block, already validated by the backend
}

const STYLE_ELEMENT_ID = 'aerion-custom-themes'
const EVENT = 'theme:custom-themes-changed'

let customThemes = $state<CustomTheme[]>([])

export function getCustomThemes(): CustomTheme[] {
  return customThemes
}

export function isCustomThemeId(id: string): boolean {
  return id.startsWith('custom/')
}

/** Replace the injected stylesheet with the given set and re-derive dark/light. */
export function applyCustomThemes(list: CustomTheme[]): void {
  let style = document.getElementById(STYLE_ELEMENT_ID) as HTMLStyleElement | null
  if (!style) {
    style = document.createElement('style')
    style.id = STYLE_ELEMENT_ID
    document.head.appendChild(style)
  }
  // textContent only: the payload is CSS text, never parsed as HTML.
  style.textContent = list.map(t => t.css).join('\n')
  customThemes = list
  // The active theme may be one of these files and its color-scheme may
  // have changed, so the .dark class and isDarkActive need a re-read.
  refreshThemeClassification()
}

/** Load the current set and subscribe to live updates. Returns an unsubscribe. */
export async function initCustomThemes(load: () => Promise<CustomTheme[]>): Promise<() => void> {
  EventsOn(EVENT, (list: CustomTheme[]) => {
    applyCustomThemes(Array.isArray(list) ? list : [])
  })

  try {
    applyCustomThemes((await load()) ?? [])
  } catch (err) {
    console.warn('Failed to load custom themes:', err)
  }

  return () => EventsOff(EVENT)
}
