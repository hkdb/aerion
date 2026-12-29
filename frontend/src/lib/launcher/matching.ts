/**
 * Pure matching helpers for the command launcher. No Svelte, no DOM.
 */

/** Lowercase and strip diacritics so "Ãœbersicht" matches "ubersicht". */
export function normalize(s: string): string {
  return s
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()
    .trim()
}

/**
 * Score how well `query` matches `text`. 0 means no match. Higher is better:
 * prefix (4) > word start (3) > substring (2) > ordered subsequence (1).
 * An empty query matches everything with a neutral score of 1.
 */
export function fuzzyScore(query: string, text: string): number {
  const q = normalize(query)
  const t = normalize(text)
  if (q === '') return 1
  if (t === '') return 0
  if (t.startsWith(q)) return 4
  const idx = t.indexOf(q)
  if (idx > 0 && /[\s._@/-]/.test(t[idx - 1] ?? '')) return 3
  if (idx >= 0) return 2
  // Ordered subsequence: every query char appears in order.
  let ti = 0
  for (const ch of q) {
    ti = t.indexOf(ch, ti)
    if (ti < 0) return 0
    ti++
  }
  return 1
}

/** Best score of `query` against several candidate strings. */
export function bestScore(query: string, ...candidates: Array<string | undefined>): number {
  let best = 0
  for (const c of candidates) {
    if (!c) continue
    const s = fuzzyScore(query, c)
    if (s > best) best = s
  }
  return best
}

export interface ParsedInput {
  /** The `@token` scope shortcut, without the `@`, or null. */
  scopeToken: string | null
  /** Whether the input is still just the `@token` with no search text after it. */
  scopeOnly: boolean
  /** The search text with any scope token removed. */
  text: string
}

/**
 * Split raw input into an optional leading `@account` token and the search
 * text. "@wo invoice" → { scopeToken: 'wo', text: 'invoice' }; "@wo" →
 * { scopeToken: 'wo', scopeOnly: true, text: '' }.
 */
export function parseInput(raw: string): ParsedInput {
  const trimmed = raw.replace(/^\s+/, '')
  if (!trimmed.startsWith('@')) {
    return { scopeToken: null, scopeOnly: false, text: raw.trim() }
  }
  const space = trimmed.indexOf(' ')
  if (space < 0) {
    return { scopeToken: trimmed.slice(1), scopeOnly: true, text: '' }
  }
  return { scopeToken: trimmed.slice(1, space), scopeOnly: false, text: trimmed.slice(space + 1).trim() }
}
