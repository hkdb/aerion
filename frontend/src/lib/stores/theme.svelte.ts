// Theme store - centralizes all theme application and system theme detection logic
//
// Used by both App.svelte (main window) and ComposerApp.svelte (detached composer).
// The OS theme probe is injected by the caller because each Wails process binds a
// different Go struct (App vs ComposerApp), and importing the wrong binding at the
// module level silently fails at runtime.

import { getThemeMode, type ThemeMode } from './settings.svelte'

export type { ThemeMode }

/** The "System (…)" modes: follow the OS light/dark preference, but resolve to
 *  the named family's light or dark palette. Plain "system" is the purple
 *  default pair. To offer a new variant, add its pair here, the id to the
 *  ThemeMode union, the backend constants, the i18n label and the picker. */
export const SYSTEM_PAIRS: Partial<Record<ThemeMode, { light: ThemeMode; dark: ThemeMode }>> = {
  'system': { light: 'light', dark: 'dark' },
  'system-balanced': { light: 'light-balanced', dark: 'dark-balanced' },
  'system-adwaita': { light: 'adwaita-light', dark: 'adwaita-dark' },
  'system-breeze': { light: 'breeze-light', dark: 'breeze-dark' },
  'system-yaru': { light: 'yaru-light', dark: 'yaru-dark' },
  'system-solarized': { light: 'solarized-light', dark: 'solarized-dark' },
}

export function isSystemMode(mode: ThemeMode): boolean {
  return mode in SYSTEM_PAIRS
}

function resolveSystem(mode: ThemeMode, dark: boolean): ThemeMode {
  const pair = SYSTEM_PAIRS[mode] ?? SYSTEM_PAIRS.system!
  return dark ? pair.dark : pair.light
}

// Internal state for portal-based system theme (XDG Settings Portal on Linux)
let portalThemeAvailable = false
let portalTheme: 'light' | 'dark' = 'light'

// Reactive flag mirroring the `.dark` class on <html>. Consumers (e.g., the
// email-content dark-filter toggle) need a Svelte-reactive way to observe it.
let isDarkActive = $state<boolean>(false)

export function getIsDarkActive(): boolean {
  return isDarkActive
}

/** Apply a resolved theme to the document element. The dark/light classification
 *  is read from the CSS-declared `color-scheme` property on the matching
 *  [data-theme="..."] block, so each theme owns its own scheme — no JS list to
 *  maintain. We mirror it as the `.dark` class so Tailwind `dark:` variants and
 *  any `.dark mark`-style selectors keep working. */
export function applyTheme(themeName: ThemeMode) {
  document.documentElement.setAttribute('data-theme', themeName)
  const scheme = getComputedStyle(document.documentElement).colorScheme.trim()
  const dark = scheme === 'dark'
  document.documentElement.classList.toggle('dark', dark)
  isDarkActive = dark
}

/** Resolve a ThemeMode (which may be a System variant) to a concrete theme and apply it. */
export function applyThemeFromMode(mode: ThemeMode) {
  if (!isSystemMode(mode)) {
    applyTheme(mode)
    return
  }

  // System modes: use portal-based theme if available, otherwise fall back to matchMedia
  if (portalThemeAvailable) {
    applyTheme(resolveSystem(mode, portalTheme === 'dark'))
    return
  }

  const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
  applyTheme(resolveSystem(mode, mediaQuery.matches))
}

/**
 * Initialize the theme on mount.
 * Probes the XDG Settings Portal for system theme via the caller-supplied binding,
 * then applies the stored mode.
 */
export async function initTheme(
  storedMode: ThemeMode,
  getSystemTheme: () => Promise<string>,
) {
  try {
    const sysTheme = await getSystemTheme()
    if (sysTheme === 'light' || sysTheme === 'dark') {
      portalThemeAvailable = true
      portalTheme = sysTheme
    }
  } catch {
    // Portal not available, will use matchMedia fallback
  }

  applyThemeFromMode(storedMode)
}

/** Handle backend 'theme:system-preference' events (XDG Settings Portal changes). */
export function handleSystemThemeEvent(newTheme: string) {
  if (newTheme !== 'light' && newTheme !== 'dark') return

  portalThemeAvailable = true
  portalTheme = newTheme
  const mode = getThemeMode()
  if (isSystemMode(mode)) {
    applyTheme(resolveSystem(mode, portalTheme === 'dark'))
  }
}

/** Handle matchMedia 'change' events (fallback when portal is unavailable). */
export function handleMediaQueryChange(matches: boolean) {
  const mode = getThemeMode()
  if (!isSystemMode(mode) || portalThemeAvailable) return
  applyTheme(resolveSystem(mode, matches))
}

/** Handle 'theme:changed' IPC events for composer windows. */
export function handleThemeChanged(newTheme: string) {
  applyThemeFromMode(newTheme as ThemeMode)
}
