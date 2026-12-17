// Clock-time formatting shared by every calendar surface that shows or
// accepts a time of day. The user's choice lives in calendarSettings
// (timeFormat: 'auto' | '12h' | '24h'); callers pass the resolved boolean
// (calendarSettings.effectiveHour12) so the three states never leak into
// components. Pure functions — no Svelte, no store imports (#527).

export type TimeFormatPref = 'auto' | '12h' | '24h'

/** Resolve the preference to a concrete hour12 flag. 'auto' follows what the
 *  UI language implies (en → 12h, de → 24h …). */
export function resolveHour12(pref: TimeFormatPref, locale: string | null | undefined): boolean {
  switch (pref) {
    case '12h':
      return true
    case '24h':
      return false
    default:
      return new Intl.DateTimeFormat(locale || undefined, { hour: 'numeric' }).resolvedOptions().hour12 ?? false
  }
}

/** Intl options for an hour:minute clock. 24h keeps the zero-padded hour
 *  (09:05); 12h reads naturally (9:05 AM). Spread into a formatter together
 *  with timeZone. */
export function clockOptions(hour12: boolean): Intl.DateTimeFormatOptions {
  return { hour: hour12 ? 'numeric' : '2-digit', minute: '2-digit', hour12 }
}

/** Render a "HH:MM" string (the composer's bound value) in the chosen format. */
export function formatHHMM(hhmm: string, hour12: boolean, locale: string | null | undefined): string {
  const parsed = parseClockInput(hhmm)
  if (!parsed) return hhmm
  const [h, m] = parsed.split(':').map(Number)
  // Format in UTC so the result depends only on the wall-clock digits
  const d = new Date(Date.UTC(2020, 0, 1, h, m, 0))
  return new Intl.DateTimeFormat(locale || undefined, { ...clockOptions(hour12), timeZone: 'UTC' }).format(d)
}

const clockRe = /^(\d{1,2})(?:[:.](\d{1,2}))?\s*(a|am|p|pm)?$/
const compactRe = /^(\d{3,4})\s*(a|am|p|pm)?$/

/** Lenient parser for typed times. Returns "HH:MM" or null.
 *  Accepts 22:00, 22.00, 2200, 9, 930, 9:30 pm, 9pm, 10p, 12am (→ 00:00),
 *  12 PM (→ 12:00). Bare numbers are read as 24h; an AM/PM suffix converts. */
export function parseClockInput(text: string): string | null {
  const s = text.trim().toLowerCase().replace(/\s+/g, '')
  if (s === '') return null

  let hour: number
  let minute = 0
  let suffix = ''

  const compact = compactRe.exec(s)
  const clock = clockRe.exec(s)
  switch (true) {
    case compact !== null: {
      const digits = compact![1]
      hour = Number(digits.slice(0, digits.length - 2))
      minute = Number(digits.slice(-2))
      suffix = compact![2] ?? ''
      break
    }
    case clock !== null:
      hour = Number(clock![1])
      minute = clock![2] === undefined ? 0 : Number(clock![2])
      suffix = clock![3] ?? ''
      break
    default:
      return null
  }

  if (suffix !== '') {
    if (hour < 1 || hour > 12) return null
    const pm = suffix.startsWith('p')
    if (hour === 12) hour = pm ? 12 : 0
    if (hour !== 12 && hour !== 0 && pm) hour += 12
  }
  if (hour < 0 || hour > 23 || minute < 0 || minute > 59) return null
  return `${String(hour).padStart(2, '0')}:${String(minute).padStart(2, '0')}`
}

/** Step a "HH:MM" value by whole minutes, wrapping within the day. */
export function stepHHMM(hhmm: string, deltaMinutes: number): string {
  const parsed = parseClockInput(hhmm) ?? '00:00'
  const [h, m] = parsed.split(':').map(Number)
  let total = (h * 60 + m + deltaMinutes) % 1440
  if (total < 0) total += 1440
  return `${String(Math.floor(total / 60)).padStart(2, '0')}:${String(total % 60).padStart(2, '0')}`
}
