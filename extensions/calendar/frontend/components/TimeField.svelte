<script lang="ts">
  // Clock-time input that follows the calendar's 12h/24h setting (#527).
  // The bound value is always "HH:MM" so callers keep working with one
  // shape; the field shows it in the chosen format and parses whatever the
  // user types on blur or Enter. Invalid input snaps back to the last
  // committed value. Arrow keys step by 15 minutes.
  import { _, locale } from 'svelte-i18n'
  import { Input } from '$lib/components/ui/input'
  import { formatHHMM, parseClockInput, stepHHMM } from '$extensions/calendar/frontend/lib/timeFormat'

  interface Props {
    value: string
    hour12: boolean
    id?: string
    disabled?: boolean
    /** Called after a new value has been committed (blur/Enter/arrow). */
    onCommit?: () => void
  }

  let { value = $bindable(''), hour12, id, disabled = false, onCommit }: Props = $props()

  let text = $state('')

  // Mirror external changes (initial load, duration-preserving end shift,
  // format toggle) into the visible text.
  $effect(() => {
    text = value ? formatHHMM(value, hour12, $locale) : ''
  })

  function commit() {
    const parsed = parseClockInput(text)
    if (parsed === null) {
      text = value ? formatHHMM(value, hour12, $locale) : ''
      return
    }
    const changed = parsed !== value
    value = parsed
    text = formatHHMM(parsed, hour12, $locale)
    if (changed) onCommit?.()
  }

  function step(deltaMinutes: number) {
    value = stepHHMM(value || '00:00', deltaMinutes)
    text = formatHHMM(value, hour12, $locale)
    onCommit?.()
  }

  function onKeydown(e: KeyboardEvent) {
    switch (e.key) {
      case 'Enter':
        e.preventDefault()
        commit()
        break
      case 'ArrowUp':
        e.preventDefault()
        step(15)
        break
      case 'ArrowDown':
        e.preventDefault()
        step(-15)
        break
    }
  }
</script>

<Input
  {id}
  type="text"
  inputmode="numeric"
  autocomplete="off"
  placeholder={hour12 ? $_('calendar.composer.timePlaceholder12h') : $_('calendar.composer.timePlaceholder24h')}
  bind:value={text}
  onblur={commit}
  onkeydown={onKeydown}
  {disabled}
/>
