// The live keymap: the action table (core + registered extensions) with the
// user's keybindings.toml overrides applied.
//
// Lifecycle: extensions call registerActions() at module load; main.ts calls
// loadKeymap() with the parsed file before mounting App; everything else
// asks matches() / resolveAction(). Problems found while loading are kept
// for the startup dialog (getKeymapProblems()).

import { CORE_ACTIONS, SCOPE_DESCRIPTIONS, type ActionDef } from './actions'
import { parseChord, matchesChord, formatChord, type Chord, type MatchOptions } from './chord'

export type KeymapProblemKind = 'unknown_action' | 'bad_chord' | 'bad_value' | 'conflict'

export interface KeymapProblem {
  kind: KeymapProblemKind
  /** TOML section ("list"); empty for file-level problems. */
  section: string
  /** Key inside the section ("next"); empty for file-level problems. */
  key: string
  /** The offending chord / action id / raw warning text. */
  detail: string
  /** For conflicts: the key that keeps the chord. */
  other?: string
}

/** Shape returned by the backend's GetKeybindings. */
export interface KeybindingsFileData {
  path: string
  exists: boolean
  bindings: Record<string, string[]>
  warnings?: string[]
}

/** One line of the generated file; the backend merges these into the user's file. */
export interface KeybindingEntry {
  section: string
  sectionDescription: string
  key: string
  description: string
  defaultLine: string
}

const table: ActionDef[] = [...CORE_ACTIONS]
const registeredExtensions = new Set<string>()
const compiled = new Map<string, Chord[]>()
let problems: KeymapProblem[] = []
let loadedPath = ''

// Problem text comes from the user's file and is shown in the dialog and
// written to the log: drop control characters (a TOML "\n" escape would
// otherwise forge a log line) and cap the length so nothing can stretch the UI.
// eslint-disable-next-line no-control-regex
const CONTROL_CHARS = /[\x00-\x1f\x7f]/g
function clean(s: string): string {
  return s.replace(CONTROL_CHARS, '').slice(0, 200)
}

function problem(p: KeymapProblem): KeymapProblem {
  return {
    kind: p.kind,
    section: clean(p.section),
    key: clean(p.key),
    detail: clean(p.detail),
    other: p.other === undefined ? undefined : clean(p.other),
  }
}

function sectionOf(id: string): string {
  return id.slice(0, id.indexOf('.'))
}

function keyOf(id: string): string {
  return id.slice(id.indexOf('.') + 1)
}

function compileDefaults(def: ActionDef): Chord[] {
  const out: Chord[] = []
  for (const text of def.defaults) {
    const chord = parseChord(text)
    if (!chord) {
      console.error(`[keymap] invalid default chord ${JSON.stringify(text)} for ${def.id}`)
      continue
    }
    out.push(chord)
  }
  return out
}

for (const def of table) compiled.set(def.id, compileDefaults(def))

/**
 * Register an extension's actions. Every id must be prefixed with the
 * extension id ("calendar.today"); duplicates and foreign prefixes are
 * developer errors and throw at module load.
 */
export function registerActions(extensionId: string, defs: ActionDef[]): void {
  for (const def of defs) {
    if (!def.id.startsWith(extensionId + '.') || def.id.indexOf('.') !== extensionId.length) {
      throw new Error(`[keymap] action ${def.id} must be prefixed with "${extensionId}."`)
    }
    if (compiled.has(def.id)) {
      throw new Error(`[keymap] action ${def.id} registered twice`)
    }
    table.push(def)
    compiled.set(def.id, compileDefaults(def))
  }
  registeredExtensions.add(extensionId)
}

export function getActionTable(): readonly ActionDef[] {
  return table
}

export function getKeymapProblems(): readonly KeymapProblem[] {
  return problems
}

export function getKeymapPath(): string {
  return loadedPath
}

/** Apply the parsed file. Returns the problems found (also kept for later). */
export function loadKeymap(file: KeybindingsFileData): KeymapProblem[] {
  loadedPath = file.path
  problems = []
  for (const def of table) compiled.set(def.id, compileDefaults(def))

  for (const [id, values] of Object.entries(file.bindings ?? {})) {
    const section = sectionOf(id)
    const key = keyOf(id)
    if (!compiled.has(id)) {
      problems.push(problem({ kind: 'unknown_action', section, key, detail: id }))
      continue
    }
    const chords: Chord[] = []
    let bad = false
    for (const text of values) {
      if (text.trim() === '') continue // "" / [] = unbound
      const chord = parseChord(text)
      if (!chord) {
        problems.push(problem({ kind: 'bad_chord', section, key, detail: text }))
        bad = true
        break
      }
      chords.push(chord)
    }
    if (bad) continue // default stays in force
    compiled.set(id, chords)
  }

  for (const warning of file.warnings ?? []) {
    problems.push(problem({ kind: 'bad_value', section: '', key: '', detail: warning }))
  }

  detectConflicts()
  return problems
}

// Same chord bound to two actions in one section: table order decides at
// runtime (the earlier action wins), the later one is reported.
function detectConflicts(): void {
  const seen = new Map<string, ActionDef>() // "<section>|<chord>" → first owner
  for (const def of table) {
    const section = sectionOf(def.id)
    for (const chord of compiled.get(def.id) ?? []) {
      const sig = `${section}|${formatChord(chord)}`
      const owner = seen.get(sig)
      if (!owner) {
        seen.set(sig, def)
        continue
      }
      problems.push(problem({
        kind: 'conflict',
        section,
        key: keyOf(def.id),
        detail: formatChord(chord),
        other: keyOf(owner.id),
      }))
    }
  }
}

/** Chords currently bound to an action (defaults or user override). */
export function bindings(id: string): readonly Chord[] {
  return compiled.get(id) ?? []
}

/** True when the event matches any chord bound to the action. */
export function matches(id: string, e: KeyboardEvent, opts: MatchOptions = {}): boolean {
  const chords = compiled.get(id)
  if (!chords) return false
  for (const chord of chords) {
    if (matchesChord(e, chord, opts)) return true
  }
  return false
}

/**
 * First action (table order) whose section is in `scopes` and whose chords
 * match the event, or null. Sections not in `scopes` are ignored, so the
 * same chord can mean different things in different panes.
 */
export function resolveAction(e: KeyboardEvent, scopes: readonly string[], opts: MatchOptions = {}): string | null {
  for (const def of table) {
    if (!scopes.includes(sectionOf(def.id))) continue
    if (matches(def.id, e, opts)) return def.id
  }
  return null
}

// ---- template / sync ------------------------------------------------------

function tomlString(s: string): string {
  return '"' + s.replace(/\\/g, '\\\\').replace(/"/g, '\\"') + '"'
}

function tomlValue(chords: readonly string[]): string {
  if (chords.length === 0) return '""'
  if (chords.length === 1) return tomlString(chords[0])
  return '[' + chords.map(tomlString).join(', ') + ']'
}

function canonicalDefaults(def: ActionDef): string[] {
  return def.defaults
    .map(parseChord)
    .filter((c): c is Chord => c !== null)
    .map(formatChord)
}

function sectionDescription(section: string): string {
  const core = SCOPE_DESCRIPTIONS[section]
  if (core) return core
  return `${section} extension (only while it is the active rail pane)`
}

export const TEMPLATE_HEADER = `# Aerion keyboard shortcuts
#
# Lines starting with "#" show the current default for each action and are
# kept up to date by Aerion. To change a shortcut, uncomment the line and
# edit the value; an uncommented line is yours and is never touched again.
#
#   next = "N"                  replaces the whole default list
#   next = ["N", "ArrowDown"]   several chords for one action
#   next = ""                   removes the shortcut entirely
#
# Chord syntax: "Ctrl+Shift+A", "Alt+J", "j", "Shift+G", "Enter", "Space",
# "Escape", "Tab", "Delete", "Backspace", "ArrowDown", "F7", "\`".
# "Ctrl" also matches Cmd on macOS. Modifiers not listed must not be held.
# "AltLeft+AltRight" means: hold the left Alt key, press the right one.
#
# Changes apply after restarting Aerion. Problems are reported at startup.
`

/** Entries for the backend to merge into the user's file (creates it when missing). */
export function syncEntries(): KeybindingEntry[] {
  return table.map((def) => ({
    section: sectionOf(def.id),
    sectionDescription: sectionDescription(sectionOf(def.id)),
    key: keyOf(def.id),
    description: def.description,
    defaultLine: `${keyOf(def.id)} = ${tomlValue(canonicalDefaults(def))}`,
  }))
}

/** The complete generated file text (used for the first write and in tests). */
export function buildTemplate(): string {
  const lines: string[] = [TEMPLATE_HEADER.trimEnd()]
  let current = ''
  for (const def of table) {
    const section = sectionOf(def.id)
    if (section !== current) {
      current = section
      lines.push('', `[${section}]`, `# ${sectionDescription(section)}`)
    }
    lines.push('', `# ${def.description}`, `# ${keyOf(def.id)} = ${tomlValue(canonicalDefaults(def))}`)
  }
  lines.push('')
  return lines.join('\n')
}
