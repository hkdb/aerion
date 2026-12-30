<script lang="ts">
  import { onMount } from 'svelte'
  import Icon from '@iconify/svelte'
  import { _ } from '$lib/i18n'
  import { Environment, WindowIsMaximised, WindowMinimise, WindowToggleMaximise } from '../../../../wailsjs/runtime/runtime'

  interface Props {
    title?: string
    icon?: string
    onClose: () => void
  }

  let { title = 'Aerion', icon = 'mdi:email-fast-outline', onClose }: Props = $props()

  let isWindows = $state(false)
  let isMaximized = $state(false)
  let resizeTimer: number

  async function syncMaximized() {
    try {
      isMaximized = await WindowIsMaximised()
    } catch (err) {
      console.error('Failed to read window state:', err)
    }
  }

  // Wait for Wails to apply the toggle and coalesce OS resize events.
  function scheduleSync() {
    clearTimeout(resizeTimer)
    resizeTimer = window.setTimeout(syncMaximized, 100)
  }

  function toggleMaximize() {
    WindowToggleMaximise()
    scheduleSync()
  }

  // Let the focused button handle activation before the mail pane shortcuts.
  function handleControlKey(e: KeyboardEvent) {
    if (e.ctrlKey || e.altKey || e.metaKey || e.shiftKey) return
    if (e.key === 'Enter' || e.key === ' ') e.stopPropagation()
  }

  onMount(() => {
    Environment()
      .then(({ platform }) => { isWindows = platform === 'windows' })
      .catch(err => console.error('Failed to detect window platform:', err))
    void syncMaximized()
    return () => clearTimeout(resizeTimer)
  })

  const caption = 'flex items-center justify-center w-[46px] h-full cursor-default focus-visible:-outline-offset-2'
  const captionButton = `${caption} hover:bg-foreground/10 active:bg-foreground/20`
  const closeButton = `${caption} hover:bg-[#c42b1c] hover:text-white active:bg-[#b02518]`
  const trafficLight = 'flex items-center justify-center w-3 h-3 rounded-full transition-all hover:brightness-90 active:brightness-75'
</script>

<svelte:window onresize={scheduleSync} />

<header class="h-10 flex items-center justify-between bg-muted/50 border-b border-border select-none shrink-0">
  <div class="flex-1 min-w-0 flex items-center gap-2 px-3 h-full" style="--wails-draggable: drag">
    <Icon {icon} class="w-5 h-5 shrink-0 text-primary" />
    <span class="truncate text-sm font-medium text-foreground">{title}</span>
  </div>

  <div
    class="group flex items-center shrink-0 h-full {isWindows ? '' : 'gap-2 px-3'}"
    role="group"
    aria-label={$_('aria.windowControls')}
  >
    <button
      class={isWindows ? captionButton : `${trafficLight} bg-[#FEBC2E]`}
      onclick={WindowMinimise}
      onkeydown={handleControlKey}
      title={$_('window.minimize')}
      aria-label={$_('aria.minimizeWindow')}
    >
      {#if isWindows}
        <svg width="10" height="10" viewBox="0 0 10 10" stroke="currentColor" aria-hidden="true">
          <path d="M0 5.5h10" />
        </svg>
      {:else}
        <span class="hidden group-hover:block text-[10px] font-bold text-black/60 leading-none">−</span>
      {/if}
    </button>

    <button
      class={isWindows ? captionButton : `${trafficLight} bg-[#28C840]`}
      onclick={toggleMaximize}
      onkeydown={handleControlKey}
      title={isMaximized ? $_('window.restore') : $_('window.maximize')}
      aria-label={isMaximized ? $_('aria.restoreWindow') : $_('aria.maximizeWindow')}
    >
      {#if isWindows}
        <svg width="10" height="10" viewBox="0 0 10 10" fill="none" stroke="currentColor" aria-hidden="true">
          {#if isMaximized}
            <path d="M2.5 2v-.5a1 1 0 0 1 1-1h5a1 1 0 0 1 1 1v5a1 1 0 0 1-1 1H8" />
            <rect x=".5" y="2.5" width="7" height="7" rx="1" />
          {:else}
            <rect x=".5" y=".5" width="9" height="9" rx="1" />
          {/if}
        </svg>
      {:else}
        <span class="hidden group-hover:block text-[10px] font-bold text-black/60 leading-none">+</span>
      {/if}
    </button>

    <button
      class={isWindows ? closeButton : `${trafficLight} bg-[#FF5F57]`}
      onclick={onClose}
      onkeydown={handleControlKey}
      title={$_('window.close')}
      aria-label={$_('aria.closeWindow')}
    >
      {#if isWindows}
        <svg width="10" height="10" viewBox="0 0 10 10" stroke="currentColor" aria-hidden="true">
          <path d="M.5 .5l9 9m0-9-9 9" />
        </svg>
      {:else}
        <span class="hidden group-hover:block text-[10px] font-bold text-black/60 leading-none">×</span>
      {/if}
    </button>
  </div>
</header>
