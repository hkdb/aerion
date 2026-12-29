<script lang="ts">
  // Launch-time report for keybindings.toml problems: unknown actions,
  // unparsable chords, same-section conflicts, bad value types. Aerion keeps
  // the default for each affected action; the fix is editing the file and
  // restarting, so nothing is persisted here. Shown once per launch in the
  // startup dialog chain (after Terms / OAuth warning, before What's New).
  import * as AlertDialog from '$lib/components/ui/alert-dialog'
  import { Button } from '$lib/components/ui/button'
  import { _ } from '$lib/i18n'
  import { dialogGuardOpen, dialogGuardClose } from '$lib/stores/dialogGuard'
  import type { KeymapProblem } from '$lib/keyboard/keymap'

  interface Props {
    open: boolean
    path: string
    problems: readonly KeymapProblem[]
    onDismiss: () => void
  }

  let { open = $bindable(false), path, problems, onDismiss }: Props = $props()

  // Hold the dialog guard while open so global shortcuts don't fire behind
  // this modal. Effect cleanup releases it on close and on unmount-while-open
  // (same pattern as ConfirmDialog / OAuthMissingDialog).
  $effect(() => {
    if (!open) return
    dialogGuardOpen()
    return () => dialogGuardClose()
  })

  function describe(p: KeymapProblem): string {
    const where = p.section ? `[${p.section}] ` : ''
    switch (p.kind) {
      case 'unknown_action':
        return `${where}${p.key} — ${$_('keybindings.problemUnknownAction')}`
      case 'bad_chord':
        return `${where}${p.key} = "${p.detail}" — ${$_('keybindings.problemBadChord')}`
      case 'conflict':
        return `${where}${$_('keybindings.problemConflict', { values: { key: p.key, other: p.other ?? '', chord: p.detail } })}`
      default:
        return p.detail
    }
  }
</script>

<AlertDialog.Root bind:open>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>{$_('keybindings.problemsTitle')}</AlertDialog.Title>
      <AlertDialog.Description>
        <p class="mb-3">{$_('keybindings.problemsIntro', { values: { path } })}</p>
        <ul class="space-y-1.5 pl-2 text-sm font-mono break-all max-h-[40vh] overflow-y-auto">
          {#each problems as p, i (i)}
            <li>{describe(p)}</li>
          {/each}
        </ul>
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <Button onclick={onDismiss}>{$_('common.ok')}</Button>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
