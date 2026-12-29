<script lang="ts">
  // Load offline icon data before anything else
  import './lib/iconify-offline'

  import { onMount, onDestroy } from 'svelte'
  import Icon from '@iconify/svelte'
  import Composer from './lib/components/composer/Composer.svelte'
  import ToastContainer from './lib/components/ui/toast/ToastContainer.svelte'
  import SpellSuggestionMenu from './lib/spellcheck/SpellSuggestionMenu.svelte'
  import { _ } from '$lib/i18n'
  import { createComposerWindowApi } from '$lib/composerApi'
  import { getShowTitleBar, getNativeTitleBar, setShowTitleBar, setNativeTitleBar, setDarkComposerBody } from '$lib/stores/settings.svelte'
  import { initTheme, handleThemeChanged, handleSystemThemeEvent, handleMediaQueryChange, type ThemeMode } from '$lib/stores/theme.svelte'
  import { initCustomThemes } from '$lib/stores/customThemes.svelte'
  // @ts-ignore - wailsjs imports
  import { GetComposeMode, PrepareReply, GetDraft, CloseWindow, GetThemeMode, GetSystemTheme, ListCustomThemes, GetShowTitleBar, GetNativeTitleBar, GetDarkComposerBody, RefreshWindowConstraints, NotifyStartupComplete } from '../wailsjs/go/app/ComposerApp.js'
  // @ts-ignore - wailsjs imports
  import { smtp, app } from '../wailsjs/go/models'
  // @ts-ignore - wailsjs runtime
  import { WindowMinimise, WindowToggleMaximise, WindowShow, WindowSetTitle, EventsOn, EventsOff } from '../wailsjs/runtime/runtime'

  // Compose mode info from backend
  let composeMode = $state<app.ComposeMode | null>(null)
  let initialMessage = $state<smtp.ComposeMessage | null>(null)
  let loading = $state(true)
  let error = $state<string | null>(null)

  // Window state
  let isMaximized = $state(false)
  let isHovering = $state(false)

  // Close request state - triggers Composer's close dialog
  let closeRequested = $state(false)

  // Dynamic title parts from Composer
  let titleTo = $state('')
  let titleSubject = $state('')

  // Window title based on mode + dynamic recipient/subject
  let windowTitle = $derived(() => {
    if (!composeMode) return $_('sidebar.compose')
    let base: string
    switch (composeMode.mode) {
      case 'reply': base = $_('composer.reply'); break
      case 'reply-all': base = $_('composer.replyAll'); break
      case 'forward': base = $_('composer.forward'); break
      default: base = composeMode.draftId ? $_('composer.editDraft') : $_('composer.newMessage')
    }
    if (!titleTo && !titleSubject) return base
    const detail = titleTo && titleSubject
      ? `${titleTo} | ${titleSubject}`
      : titleTo || titleSubject
    return `${base} — ${detail}`
  })

  function handleTitleChange(to: string, subject: string) {
    titleTo = to
    titleSubject = subject
    WindowSetTitle(windowTitle())
  }

  let systemThemeMediaQuery: MediaQueryList | null = null
  let unsubscribeCustomThemes: (() => void) | null = null
  function onSystemThemeMediaChange(e: MediaQueryListEvent) {
    handleMediaQueryChange(e.matches)
  }

  onMount(async () => {
    // Load title bar settings so the composer respects the user's preference
    try {
      const [stb, ntb, dcb] = await Promise.all([GetShowTitleBar(), GetNativeTitleBar(), GetDarkComposerBody()])
      setShowTitleBar(stb ?? true)
      setNativeTitleBar(ntb ?? false)
      setDarkComposerBody(dcb ?? false)
    } catch (err) {
      console.error('Failed to load title bar settings:', err)
    }

    // User theme files first, so a selected custom theme renders on first paint
    unsubscribeCustomThemes = await initCustomThemes(ListCustomThemes)

    // Load saved theme mode from backend and apply (probes XDG portal)
    try {
      const savedThemeMode = await GetThemeMode() as ThemeMode
      await initTheme(savedThemeMode, GetSystemTheme)
    } catch (err) {
      console.error('Failed to load theme mode:', err)
      await initTheme('system', GetSystemTheme)
    }

    // Show window after theme is applied (prevents white flash on startup)
    WindowShow()

    // Clear the desktop-environment startup indicator. Called after WindowShow()
    // so KDE/Plasma sees the placeholder → real window handoff cleanly (#154).
    NotifyStartupComplete()

    // Remove GTK max size constraints that Wails v2 sets at startup
    RefreshWindowConstraints()

    // Listen for theme changes from main window via IPC
    EventsOn('theme:changed', (newTheme: string) => {
      handleThemeChanged(newTheme)
    })

    // OS light/dark flips relayed by the main window's portal monitor, so a
    // System mode resolves here live instead of freezing at startup
    EventsOn('theme:system-preference', (newTheme: string) => {
      handleSystemThemeEvent(newTheme)
    })

    // matchMedia fallback when the portal is unavailable (macOS, Windows, bare Linux)
    systemThemeMediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
    systemThemeMediaQuery.addEventListener('change', onSystemThemeMediaChange)

    // The main window is quitting. Hand it to the composer's own close flow
    // (Save & Close / Discard / Keep Editing) instead of force-quitting: Keep
    // Editing leaves this composer running standalone with its own DB and SMTP.
    EventsOn('app:shutdown', (_reason: string) => {
      requestClose()
    })

    // Load compose mode and initial data
    try {
      composeMode = await GetComposeMode()

      // If editing a draft, load it
      if (composeMode?.draftId) {
        const draft = await GetDraft()
        if (draft) {
          initialMessage = draft
        }
      }
      // If replying/forwarding, prepare the message
      else if (composeMode?.mode !== 'new' && composeMode?.messageId) {
        const prepared = await PrepareReply()
        if (prepared) {
          initialMessage = prepared
        }
      }
      // For new message, PrepareReply returns a message with just the From address
      else {
        const prepared = await PrepareReply()
        if (prepared) {
          initialMessage = prepared
        }
      }
    } catch (err) {
      console.error('Failed to initialize composer:', err)
      error = String(err)
    } finally {
      loading = false
    }
  })

  onDestroy(() => {
    unsubscribeCustomThemes?.()
    EventsOff('theme:changed')
    EventsOff('theme:system-preference')
    EventsOff('app:shutdown')
    systemThemeMediaQuery?.removeEventListener('change', onSystemThemeMediaChange)
  })

  // Window control functions
  async function minimize() {
    await WindowMinimise()
  }

  async function toggleMaximize() {
    await WindowToggleMaximise()
    isMaximized = !isMaximized
  }

  // Request close - triggers Composer's close confirmation dialog
  function requestClose() {
    closeRequested = true
  }

  // Called when Composer has handled the close request (user made a choice)
  function handleCloseHandled() {
    closeRequested = false
  }

  // Handle composer close (after send or discard confirmation)
  function handleComposerClose() {
    CloseWindow()
  }

  // Handle message sent
  function handleMessageSent() {
    // The Composer component shows its own toast
    // Close the window after a brief delay
    setTimeout(() => {
      CloseWindow()
    }, 500)
  }
</script>

<div class="h-screen flex flex-col bg-background text-foreground">
  <!-- Custom Title Bar for frameless window -->
  {#if getShowTitleBar() && !getNativeTitleBar()}
    <header class="h-10 flex items-center justify-between bg-muted/50 border-b border-border select-none shrink-0">
      <!-- Drag region - left side with title -->
      <div class="flex-1 flex items-center gap-2 px-3 h-full" style="--wails-draggable: drag">
        <Icon icon="mdi:email-edit-outline" class="w-5 h-5 text-primary" />
        <span class="text-sm font-medium text-foreground">{windowTitle()}</span>
      </div>

      <!-- Mac-style traffic light controls -->
      <div
        class="flex items-center gap-2 px-3 h-full"
        role="group"
        aria-label={$_('aria.windowControls')}
        onmouseenter={() => isHovering = true}
        onmouseleave={() => isHovering = false}
      >
        <!-- Minimize (yellow) -->
        <button
          class="w-3 h-3 rounded-full flex items-center justify-center transition-all bg-[#FEBC2E] hover:brightness-90 active:brightness-75"
          onclick={minimize}
          title={$_('window.minimize')}
          aria-label={$_('aria.minimizeWindow')}
        >
          {#if isHovering}
            <span class="text-[10px] font-bold text-black/60 leading-none">−</span>
          {/if}
        </button>

        <!-- Maximize/Restore (green) -->
        <button
          class="w-3 h-3 rounded-full flex items-center justify-center transition-all bg-[#28C840] hover:brightness-90 active:brightness-75"
          onclick={toggleMaximize}
          title={isMaximized ? $_('window.restore') : $_('window.maximize')}
          aria-label={isMaximized ? $_('aria.restoreWindow') : $_('aria.maximizeWindow')}
        >
          {#if isHovering}
            <span class="text-[10px] font-bold text-black/60 leading-none">+</span>
          {/if}
        </button>

        <!-- Close (red) -->
        <button
          class="w-3 h-3 rounded-full flex items-center justify-center transition-all bg-[#FF5F57] hover:brightness-90 active:brightness-75"
          onclick={requestClose}
          title={$_('window.close')}
          aria-label={$_('aria.closeWindow')}
        >
          {#if isHovering}
            <span class="text-[10px] font-bold text-black/60 leading-none">×</span>
          {/if}
        </button>
      </div>
    </header>
  {/if}

  <!-- Main content -->
  <main class="flex-1 min-h-0 overflow-hidden">
    {#if loading}
      <div class="h-full flex items-center justify-center">
        <div class="flex flex-col items-center gap-3">
          <Icon icon="mdi:loading" class="w-8 h-8 animate-spin text-primary" />
          <span class="text-sm text-muted-foreground">{$_('common.loading')}</span>
        </div>
      </div>
    {:else if error}
      <div class="h-full flex items-center justify-center">
        <div class="flex flex-col items-center gap-3 text-center px-4">
          <Icon icon="mdi:alert-circle" class="w-12 h-12 text-destructive" />
          <p class="text-sm text-destructive">{error}</p>
          <button
            onclick={() => CloseWindow()}
            class="px-4 py-2 text-sm bg-muted hover:bg-muted/80 rounded-md transition-colors"
          >
            {$_('window.closeWindow')}
          </button>
        </div>
      </div>
    {:else if composeMode}
      <Composer
        accountId={composeMode.accountId}
        initialMessage={initialMessage}
        draftId={composeMode.draftId || null}
        messageId={composeMode.messageId || null}
        onClose={handleComposerClose}
        onSent={handleMessageSent}
        api={createComposerWindowApi(composeMode.accountId)}
        isDetached={true}
        closeRequested={closeRequested}
        onCloseHandled={handleCloseHandled}
        onTitleChange={handleTitleChange}
      />
    {/if}
  </main>
</div>

<!-- Toast notifications -->
<ToastContainer />

<!-- Spellcheck right-click suggestion menu -->
<SpellSuggestionMenu />
