<script lang="ts">
  // Per-version release announcement. Shown once after the user upgrades
  // to a new Aerion version. Only the explicit OK click records
  // acknowledgement (via onAcknowledge → SetLastSeenVersion in App.svelte).
  // Closing via ESC or outside-click leaves the version unrecorded, so
  // the dialog fires again on next launch.
  //
  // Per-release update workflow: bump Version in app/state.go, then edit
  // the body markup below to be the new release announcement.
  import { Dialog as DialogPrimitive } from 'bits-ui'
  import { cn } from '$lib/utils'
  import { Button } from '$lib/components/ui/button'
  // @ts-ignore - wailsjs path
  import { openExternalURL } from '$lib/components/kit/openExternal'
  import { _ } from '$lib/i18n'
  import { dialogGuardOpen, dialogGuardClose } from '$lib/stores/dialogGuard'

  interface Props {
    open: boolean
    onAcknowledge: () => void
  }

  let { open = $bindable(false), onAcknowledge }: Props = $props()

  // Hold the dialog guard while open so global shortcuts (Ctrl+, etc.) don't
  // fire behind this modal. Effect cleanup releases it on close and on
  // unmount-while-open (same pattern as ConfirmDialog).
  $effect(() => {
    if (!open) return
    dialogGuardOpen()
    return () => dialogGuardClose()
  })

  const CHANGELOG_URL = 'https://github.com/hkdb/aerion/blob/main/CHANGELOG.md'
  // GitHub handles credited in the body; each renders as a link to the profile.
  const SECURITY_REPORTERS = ['ByAldon', 'PineappleEmperor', 'satyakommula96']

  // External links go through the kit's single hardened opener (backend
  // allowlist, portal-first on Linux so links work inside the Flatpak).
  function openExternal(url: string) {
    openExternalURL(url).catch((err: unknown) => console.error('Failed to open URL:', err))
  }
</script>

<DialogPrimitive.Root bind:open>
  <DialogPrimitive.Portal>
    <DialogPrimitive.Overlay
      class="fixed inset-0 z-50 bg-black/80 data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0"
    />
    <DialogPrimitive.Content
      preventScroll={false}
      class={cn(
        'fixed left-[50%] top-[50%] z-50 grid w-full max-w-lg translate-x-[-50%] translate-y-[-50%] gap-6 border bg-background p-8 shadow-lg duration-200 data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0 data-[state=closed]:zoom-out-95 data-[state=open]:zoom-in-95 data-[state=closed]:slide-out-to-left-1/2 data-[state=closed]:slide-out-to-top-[48%] data-[state=open]:slide-in-from-left-1/2 data-[state=open]:slide-in-from-top-[48%] sm:rounded-lg'
      )}
    >
      <div class="flex flex-col space-y-1.5 text-center sm:text-left">
        <h2 class="text-lg font-semibold leading-none tracking-tight">
          What's new?
        </h2>
      </div>

      <div class="space-y-4 max-h-[60vh] overflow-y-auto text-sm">
        <p>🚀 Welcome to Aerion v0.3.7!</p>

        <p>v0.3.7 is a majority security release that also includes some small additions and fixes. Here are the highlights of the release:</p>

        <ul class="list-disc pl-6 space-y-1">
          <li>⚗️ Pane borders only highlight on keyboard navigations now</li>
          <li>✅ Added Spanish, Polish, and Brazillian Portuguese spell-check dictionaries</li>
          <li>📖 Hovering over a sender or recipient will now show the address in hint</li>
          <li>
            ✏️ 29 security fixes - reported by
            {#each SECURITY_REPORTERS as handle, i (handle)}{i === 0 ? ' ' : i === SECURITY_REPORTERS.length - 1 ? ', and ' : ', '}<button
                type="button"
                class="text-primary hover:underline focus:outline-none focus-visible:outline-none focus:ring-0"
                onclick={() => openExternal(`https://github.com/${handle}`)}
              >@{handle}</button>{/each}
          </li>
          <li>⏳ Calendar: Unified configurable time format (12 hr vs 24 hr)</li>
          <li>🐛 Bug fixes and other improvements</li>
        </ul>

        <p>🏷 See the full change log here:</p>

        <p>
          <button
            type="button"
            class="text-primary hover:underline break-all focus:outline-none focus-visible:outline-none focus:ring-0"
            onclick={() => openExternal(CHANGELOG_URL)}
          >
            https://github.com/hkdb/aerion/blob/main/CHANGELOG.md
          </button>
        </p>
      </div>

      <div class="flex flex-col-reverse sm:flex-row sm:justify-end sm:space-x-2">
        <Button onclick={onAcknowledge}>{$_('common.ok')}</Button>
      </div>
    </DialogPrimitive.Content>
  </DialogPrimitive.Portal>
</DialogPrimitive.Root>
