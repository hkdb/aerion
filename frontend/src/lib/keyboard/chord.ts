// Chord parsing and matching for user-configurable keyboard shortcuts.
//
// A chord is the text form a user writes in keybindings.toml: "Ctrl+Shift+A",
// "Alt+J", "j", "Shift+G", "Enter", "Space", "F7", "`". Modifiers not listed
// must be absent for a match (the same strictness the hand-written predicates
// had via noMods / ctrlOrMeta / altOnly). "Ctrl" matches Ctrl or Cmd.
//
// Two special tokens exist for the Alt-key combos the UI already supports:
//   - key "AltLeft" / "AltRight": matched on e.code, because both report
//     e.key === "Alt". e.altKey is ignored for these chords (pressing Alt
//     sets it).
//   - modifier "AltLeft+": "left Alt is held", matched against the caller's
//     leftAltHeld flag rather than e.altKey. "AltLeft+AltRight" is the
//     folder context-menu combo.

export interface Chord {
  /** Normalised key: lowercase single character, or a DOM KeyboardEvent.key name. */
  key: string
  /** e.code to match instead of e.key (AltLeft / AltRight only). */
  code?: string
  ctrl: boolean
  alt: boolean
  shift: boolean
  /** Requires the caller's leftAltHeld flag. */
  altLeftHeld: boolean
}

export interface MatchOptions {
  leftAltHeld?: boolean
}

// Aliases users are likely to type → DOM KeyboardEvent.key names.
const KEY_ALIASES: Record<string, string> = {
  space: ' ',
  spacebar: ' ',
  esc: 'Escape',
  escape: 'Escape',
  return: 'Enter',
  enter: 'Enter',
  tab: 'Tab',
  del: 'Delete',
  delete: 'Delete',
  backspace: 'Backspace',
  up: 'ArrowUp',
  down: 'ArrowDown',
  left: 'ArrowLeft',
  right: 'ArrowRight',
  arrowup: 'ArrowUp',
  arrowdown: 'ArrowDown',
  arrowleft: 'ArrowLeft',
  arrowright: 'ArrowRight',
  home: 'Home',
  end: 'End',
  pageup: 'PageUp',
  pagedown: 'PageDown',
  insert: 'Insert',
  contextmenu: 'ContextMenu',
  menu: 'ContextMenu',
  backquote: '`',
  grave: '`',
  minus: '-',
  equal: '=',
  comma: ',',
  period: '.',
  slash: '/',
  backslash: '\\',
  semicolon: ';',
  quote: "'",
  bracketleft: '[',
  bracketright: ']',
}

const CODE_KEYS: Record<string, string> = {
  altleft: 'AltLeft',
  altright: 'AltRight',
}

/** Parse a chord string. Returns null when the text is not a valid chord. */
export function parseChord(text: string): Chord | null {
  const raw = text.trim()
  if (!raw) return null
  const tokens = raw.split('+')
  // A trailing "+" as the key itself ("Ctrl++") yields an empty last token
  // followed by nothing; "Shift+=" is the supported spelling for that key.
  if (tokens.length === 0 || tokens[tokens.length - 1] === '') return null

  const chord: Chord = { key: '', ctrl: false, alt: false, shift: false, altLeftHeld: false }
  for (let i = 0; i < tokens.length - 1; i++) {
    const mod = tokens[i].trim().toLowerCase()
    switch (mod) {
      case 'ctrl':
      case 'control':
      case 'cmd':
      case 'command':
      case 'meta':
      case 'mod':
        if (chord.ctrl) return null
        chord.ctrl = true
        break
      case 'alt':
      case 'option':
        if (chord.alt) return null
        chord.alt = true
        break
      case 'shift':
        if (chord.shift) return null
        chord.shift = true
        break
      case 'altleft':
        if (chord.altLeftHeld) return null
        chord.altLeftHeld = true
        break
      default:
        return null
    }
  }

  const keyToken = tokens[tokens.length - 1].trim()
  if (!keyToken) return null
  const lower = keyToken.toLowerCase()
  if (CODE_KEYS[lower]) {
    chord.code = CODE_KEYS[lower]
    chord.key = chord.code
    return chord
  }
  if (keyToken.length === 1) {
    chord.key = lower
    return chord
  }
  if (/^f([1-9]|1[0-9]|2[0-4])$/.test(lower)) {
    chord.key = 'F' + lower.slice(1)
    return chord
  }
  const alias = KEY_ALIASES[lower]
  if (alias) {
    chord.key = alias
    return chord
  }
  return null
}

/** True when the event matches the chord (strict modifiers). */
export function matchesChord(e: KeyboardEvent, chord: Chord, opts: MatchOptions = {}): boolean {
  const ctrl = e.ctrlKey || e.metaKey
  if (ctrl !== chord.ctrl) return false
  if (e.shiftKey !== chord.shift) return false
  if (chord.altLeftHeld && !opts.leftAltHeld) return false

  if (chord.code) {
    // Alt itself is the key; e.altKey is set by definition.
    return e.code === chord.code
  }
  if (e.altKey !== chord.alt) return false

  if (chord.key.length === 1) {
    const k = e.key
    if (k.length !== 1) return false
    return k.toLowerCase() === chord.key
  }
  return e.key === chord.key
}

const DISPLAY_NAMES: Record<string, string> = {
  ' ': 'Space',
  '`': '`',
}

/** Canonical text form, used when generating the template. */
export function formatChord(chord: Chord): string {
  const parts: string[] = []
  if (chord.altLeftHeld) parts.push('AltLeft')
  if (chord.ctrl) parts.push('Ctrl')
  if (chord.alt) parts.push('Alt')
  if (chord.shift) parts.push('Shift')
  if (chord.code) {
    parts.push(chord.code)
  } else if (DISPLAY_NAMES[chord.key] !== undefined) {
    parts.push(DISPLAY_NAMES[chord.key])
  } else if (chord.key.length === 1) {
    // Letters are matched case-insensitively; show them the conventional way.
    parts.push(chord.key.toUpperCase())
  } else {
    parts.push(chord.key)
  }
  return parts.join('+')
}

// ProseMirror keymap names: "Mod-b", "Shift-Tab", "F7". Letters are lowercase,
// named keys keep their DOM names, space is "Space".
const PM_KEY_NAMES: Record<string, string> = {
  ' ': 'Space',
}

/** Convert to a ProseMirror keymap string, or null when the chord cannot be expressed there. */
export function toProseMirror(chord: Chord): string | null {
  if (chord.code || chord.altLeftHeld) return null
  const parts: string[] = []
  if (chord.shift) parts.push('Shift')
  if (chord.alt) parts.push('Alt')
  if (chord.ctrl) parts.push('Mod')
  parts.push(PM_KEY_NAMES[chord.key] ?? chord.key)
  return parts.join('-')
}
