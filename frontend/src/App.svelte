<script lang="ts">
  // Load offline icon data before anything else
  import './lib/iconify-offline'

  import { onMount, tick, untrack } from 'svelte'
  import TitleBar from './lib/components/common/TitleBar.svelte'
  import Sidebar from './lib/components/sidebar/Sidebar.svelte'
  import MessageList from './lib/components/list/MessageList.svelte'
  import ConversationViewer from './lib/components/viewer/ConversationViewer.svelte'
  import Composer from './lib/components/composer/Composer.svelte'
  import ToastContainer from './lib/components/ui/toast/ToastContainer.svelte'
  import SpellSuggestionMenu from './lib/spellcheck/SpellSuggestionMenu.svelte'
  import TermsDialog from './lib/components/TermsDialog.svelte'
  import OAuthMissingDialog from './lib/components/OAuthMissingDialog.svelte'
  import WhatsNewDialog from './lib/components/WhatsNewDialog.svelte'
  import KeybindingsProblemsDialog from './lib/components/KeybindingsProblemsDialog.svelte'
  import CertificateDialog from './lib/components/settings/CertificateDialog.svelte'
  import ExtensionSettingsDialog from './lib/components/settings/ExtensionSettingsDialog.svelte'
  import ExtensionRail from './lib/components/rail/ExtensionRail.svelte'
  import ContactsPane from '$extensions/contacts/frontend/components/ContactsPane.svelte'
  import CalendarPane from '$extensions/calendar/frontend/components/CalendarPane.svelte'
  import { refreshExtensionRegistry, getRailTabs } from '$lib/stores/extensionRegistry.svelte'
  import { KEY } from '$lib/keyboard/shortcuts'
  import { matches, resolveAction, getKeymapProblems, getKeymapPath, type KeymapProblem } from '$lib/keyboard/keymap'
  import * as AlertDialog from '$lib/components/ui/alert-dialog'
  import { accountStore } from '$lib/stores/accounts.svelte'
  import { addToast } from '$lib/stores/toast'
  import { loadSettings, getThemeMode, getShowTitleBar, getNativeTitleBar, getComposerMode, getMailtoMode } from '$lib/stores/settings.svelte'
  import { loadImageAllowlist } from '$lib/stores/imageAllowlist.svelte'
  import { initTheme, applyThemeFromMode, handleSystemThemeEvent, handleMediaQueryChange } from '$lib/stores/theme.svelte'
  import { isLauncherOpen, toggleLauncher } from '$lib/stores/launcher.svelte'
  import CommandLauncher from './lib/components/launcher/CommandLauncher.svelte'
  import { loadUIState, saveUIState, paneConstraints, getActiveExtension, setActiveExtension } from '$lib/stores/uiState.svelte'
  import { setPendingDeepLink } from '$lib/stores/extensionDeepLink.svelte'
  import {
    type FocusablePane,
    getFocusedPane,
    setFocusedPane,
    focusPreviousPane,
    focusNextPane,
    isPaneFlashing,
    isInputElement,
    setComposerOpen,
    getPaneNav
  } from '$lib/stores/keyboard.svelte'
  import { isDialogGuardActive } from '$lib/stores/dialogGuard'
  import { dispatchExtensionShortcut } from '$lib/stores/extensionShortcuts.svelte'
  import { initLayout, getLayoutMode, getResponsiveView, showViewer, hideViewer, showSidebar, hideSidebar, isResponsive } from '$lib/stores/layout.svelte'
  // @ts-ignore - wailsjs path
  import { PrepareReply, GetPendingMailto, GetDraft, MarkAsRead, MarkAsUnread, Star, Unstar, Archive, MarkAsSpam, MarkAsNotSpam, Undo, GetTermsAccepted, SetTermsAccepted, RefreshWindowConstraints, AcceptCertificate, GetStartHiddenActive, CloseWindow, QuitApp, OpenComposerWindow, GetSystemTheme, NotifyStartupComplete, GetOAuthBuildStatus, GetOAuthWarningDisabled, SetOAuthWarningDisabled, GetLastSeenVersion, SetLastSeenVersion, GetAppInfo, TakeCustomThemeRejections } from '../wailsjs/go/app/App.js'
  // @ts-ignore - wailsjs path
  import { smtp, folder, certificate } from '../wailsjs/go/models'
  // @ts-ignore - wailsjs runtime
  import { WindowShow, WindowHide, EventsOn } from '../wailsjs/runtime/runtime'
  import { _ } from '$lib/i18n'
  import { logger } from '$lib/logger'

  // Component refs for keyboard navigation. Plain `let` (not $state) is
  // intentional: svelte-check warns "Changing its value will not correctly
  // trigger updates" but nothing here actually reads these refs in a reactive
  // context — they're only used inside event handlers. Making them $state
  // added bookkeeping cost (visible in idle-CPU profiling) without any benefit.
  let sidebarRef: Sidebar | null = null
  let messageListRef: MessageList | null = null
  let viewerRef: ConversationViewer | null = null
  let messageListContainerRef: HTMLElement | null = null

  // React to theme mode changes from settings store
  $effect(() => {
    const mode = getThemeMode()
    applyThemeFromMode(mode)
  })

  // Selected folder state
  let selectedAccountId = $state<string | null>(null)
  let selectedFolderId = $state<string | null>(null)
  let selectedFolderName = $state('Inbox')
  let selectedFolderType = $state<string | null>(null)
  // Track where the selection came from: 'unified' for unified section, 'account' for account tree
  let selectionSource = $state<'unified' | 'account' | null>(null)

  // Selected conversation state
  let selectedThreadId = $state<string | null>(null)
  let selectedConversationFolderId = $state<string | null>(null)
  let selectedConversationAccountId = $state<string | null>(null)

  // Composer state
  let showComposer = $state(false)
  let composerAccountId = $state<string | null>(null)
  let composerInitialMessage = $state<smtp.ComposeMessage | null>(null)
  let composerDraftId = $state<string | null>(null)
  let composerImagesLoaded = $state(false)

  // Mirror composer visibility into the keyboard store so the viewer can
  // suppress its Delete/Backspace shortcut during the composer's mount→focus race.
  $effect(() => {
    setComposerOpen(showComposer)
  })

  // Focus mode state — viewer (or single message) takes the whole window.
  // Always resets on conversation change, on Esc, on back-arrow, and on app reload.
  let focusMode = $state<'off' | 'thread' | 'message'>('off')
  let focusedMessageIdInFocus = $state<string | null>(null)
  const viewerIsOverlay = $derived(isResponsive() || focusMode !== 'off')
  const viewerIsVisible = $derived(getResponsiveView() === 'viewer' || focusMode !== 'off')

  function toggleThreadFocus() {
    if (focusMode === 'thread') {
      focusMode = 'off'
      focusedMessageIdInFocus = null
      return
    }
    focusMode = 'thread'
    focusedMessageIdInFocus = null
  }

  function toggleMessageFocus(messageId: string) {
    if (focusMode === 'message' && focusedMessageIdInFocus === messageId) {
      focusMode = 'off'
      focusedMessageIdInFocus = null
      return
    }
    focusMode = 'message'
    focusedMessageIdInFocus = messageId
  }

  // Auto-reset focus mode when the conversation changes (or is closed).
  // Prevents focus state from leaking across navigation.
  $effect(() => {
    void selectedThreadId
    focusMode = 'off'
    focusedMessageIdInFocus = null
  })

  // Route keyboard pane focus to the viewer while in focus mode so j/k/arrow
  // shortcuts scroll the viewer, then restore the prior pane on exit.
  let focusedPaneBeforeFocusMode: FocusablePane | null = null
  $effect(() => {
    const mode = focusMode
    if (mode !== 'off' && focusedPaneBeforeFocusMode === null) {
      focusedPaneBeforeFocusMode = untrack(() => getFocusedPane())
      setFocusedPane('viewer')
      return
    }
    if (mode === 'off' && focusedPaneBeforeFocusMode !== null) {
      setFocusedPane(focusedPaneBeforeFocusMode)
      focusedPaneBeforeFocusMode = null
    }
  })

  // Shutdown state
  let isShuttingDown = $state(false)

  // Terms acceptance state
  let showTermsDialog = $state(false)

  // Launch-time OAuth credentials warning state
  let showOAuthMissingDialog = $state(false)
  let oauthBuildStatus = $state({ google: true, microsoft: true, googleTesting: true })
  let pendingOAuthWarning = $state(false)

  // What's New (per-version) dialog state
  let showWhatsNewDialog = $state(false)
  let whatsNewVersion = $state('')
  let pendingWhatsNew = $state(false)

  // keybindings.toml problem report (once per launch, nothing persisted)
  let showKeybindingsDialog = $state(false)
  let pendingKeybindingsProblems = $state(false)
  let keybindingsProblems = $state<readonly KeymapProblem[]>([])

  // Certificate TOFU state (for background sync cert errors)
  let showCertDialog = $state(false)
  let pendingCertificate = $state<certificate.CertificateInfo | null>(null)
  let pendingCertAccountId = $state<string | null>(null)

  // Flatpak filesystem permission dialog state
  let showFlatpakFsDialog = $state(false)
  let flatpakFsDialogContext = $state<'open' | 'saveAll'>('open')

  // Handle window close button (title bar X) — hides if background mode, quits if not
  function handleClose() {
    CloseWindow()
  }

  // Handle forced quit (Ctrl+Q) — always quits regardless of background mode
  function handleQuit() {
    isShuttingDown = true
    setTimeout(() => QuitApp(), 100)
  }

  // Handle terms acceptance
  async function handleTermsAccepted() {
    try {
      await SetTermsAccepted(true)
      showTermsDialog = false
    } catch (err) {
      console.error('Failed to save terms acceptance:', err)
    }
  }

  // OAuth warning dismiss — optionally persists the opt-out so the warning
  // stops firing on future launches even when credentials remain missing.
  async function dismissOAuthWarning(dontShowAgain: boolean) {
    if (dontShowAgain) {
      try {
        await SetOAuthWarningDisabled(true)
      } catch (err) {
        console.error('Failed to persist OAuth warning preference:', err)
      }
    }
    showOAuthMissingDialog = false
  }

  // What's New acknowledgement — records the current version as seen.
  // Called ONLY on explicit OK click; ESC/outside-click leaves the version
  // unrecorded so the dialog fires again on next launch.
  async function acknowledgeWhatsNew() {
    try {
      await SetLastSeenVersion(whatsNewVersion)
    } catch (err) {
      console.error('Failed to persist last-seen version:', err)
    }
    showWhatsNewDialog = false
  }

  // Reactive sequencing: Terms → OAuth warning → keybindings problems → What's New.
  // Each gates on the previous being closed so users see them one at a
  // time, never stacked.
  $effect(() => {
    if (!showTermsDialog && pendingOAuthWarning && !showOAuthMissingDialog) {
      showOAuthMissingDialog = true
      pendingOAuthWarning = false
    }
  })

  $effect(() => {
    if (!showTermsDialog && !showOAuthMissingDialog && pendingKeybindingsProblems && !showKeybindingsDialog) {
      showKeybindingsDialog = true
      pendingKeybindingsProblems = false
    }
  })

  $effect(() => {
    if (!showTermsDialog && !showOAuthMissingDialog && !showKeybindingsDialog && !pendingKeybindingsProblems && pendingWhatsNew && !showWhatsNewDialog) {
      showWhatsNewDialog = true
      pendingWhatsNew = false
    }
  })

  // Certificate TOFU handlers for background sync
  async function handleBgCertAcceptOnce() {
    if (!pendingCertificate || !pendingCertAccountId) return
    try {
      const acc = accountStore.accounts.find(a => a.account.id === pendingCertAccountId)
      // Bind the trust to this account's own servers only
      const hosts = [acc?.account.imapHost || '', acc?.account.smtpHost || '']
      await AcceptCertificate(hosts, pendingCertificate, false)
    } catch (err) {
      console.error('Failed to accept certificate:', err)
    }
    showCertDialog = false
    pendingCertificate = null
    pendingCertAccountId = null
  }

  async function handleBgCertAcceptPermanently() {
    if (!pendingCertificate || !pendingCertAccountId) return
    try {
      const acc = accountStore.accounts.find(a => a.account.id === pendingCertAccountId)
      const hosts = [acc?.account.imapHost || '', acc?.account.smtpHost || '']
      await AcceptCertificate(hosts, pendingCertificate, true)
    } catch (err) {
      console.error('Failed to accept certificate:', err)
    }
    showCertDialog = false
    pendingCertificate = null
    pendingCertAccountId = null
  }

  function handleBgCertDecline() {
    showCertDialog = false
    pendingCertificate = null
    pendingCertAccountId = null
  }

  // Helper to find folder info by ID from account store
  function findFolderById(accountId: string, folderId: string): { name: string; type: string; path: string } | null {
    const acc = accountStore.accounts.find(a => a.account.id === accountId)
    if (!acc) return null

    function searchTree(trees: folder.FolderTree[]): { name: string; type: string; path: string } | null {
      for (const tree of trees) {
        if (tree.folder?.id === folderId) {
          return { name: tree.folder.name, type: tree.folder.type, path: tree.folder.path }
        }
        if (tree.children) {
          const found = searchTree(tree.children)
          if (found) return found
        }
      }
      return null
    }

    // Check if folders are loaded before searching
    if (!acc.folders || acc.folders.length === 0) return null
    return searchTree(acc.folders)
  }

  // Jump to a conversation anywhere: switch the rail to mail, select its
  // folder, open it, highlight it in the list, persist. Used by notification
  // clicks and by the command launcher.
  async function navigateToConversation(accountId: string, folderId: string, threadId: string) {
    const folderInfo = findFolderById(accountId, folderId)

    // Switch the rail back to mail in case the user was on an extension
    // tab — without this the message-list state below would update but
    // stay hidden behind the extension pane.
    setActiveExtension('mail')

    // Navigate to the folder. An inbox highlights under Unified Inbox (where
    // notifications land); any other folder highlights in the account tree,
    // which also needs the account store's selection kept in step.
    const folderType = folderInfo?.type || 'inbox'
    selectedAccountId = accountId
    selectedFolderId = folderId
    selectedFolderName = folderInfo?.name || 'Inbox'
    selectedFolderType = folderType
    selectionSource = folderType === 'inbox' ? 'unified' : 'account'
    if (selectionSource === 'account') {
      accountStore.selectFolder(accountId, folderId, folderInfo?.path || '', folderInfo?.name || '')
    }

    // Select the conversation
    selectedThreadId = threadId
    selectedConversationAccountId = accountId
    selectedConversationFolderId = folderId

    // Make the target visible in the sidebar: inboxes live under Unified
    // Inbox, anything else in the account tree (which expands as needed).
    if (selectionSource === 'unified') {
      void sidebarRef?.revealUnifiedAccount(folderId)
    }
    if (selectionSource === 'account') {
      void sidebarRef?.revealFolder(accountId, folderId)
    }

    saveUIState({
      selectedAccountId: accountId,
      selectedFolderId: folderId,
      selectedFolderName: folderInfo?.name || 'Inbox',
      selectedFolderType: folderType,
      selectedThreadId: threadId,
      selectedConversationAccountId: accountId,
      selectedConversationFolderId: folderId,
    })

    // Highlight the thread in the message list only after the new folder
    // props have flushed: a folder change has then already started its load,
    // so the list parks the request and resolves it against the new rows
    // instead of matching a same-id row in the list that is about to go.
    await tick()
    messageListRef?.selectThread(threadId)
  }

  onMount(async () => {
    // Listen for notification click events from backend
    EventsOn('notification:clicked', (data: { accountId: string; folderId: string; threadId: string }) => {
      navigateToConversation(data.accountId, data.folderId, data.threadId)
    })

    // Generic extension-routed notification clicks. The host switches the
    // rail tab here AND stashes the path in a pending-deep-link buffer.
    // The target extension's pane drains the buffer on mount (it isn't
    // mounted yet at the moment we set the tab). Extension-specific path
    // parsing lives in each extension's own pane component.
    EventsOn('extension:open', (data: { extensionId: string; path: string }) => {
      if (!data.extensionId) return
      if (data.path) setPendingDeepLink(data.extensionId, data.path)
      setActiveExtension(data.extensionId)
    })

    // Listen for window show requests (from single-instance activation, notification clicks)
    EventsOn('window:show', () => {
      window.focus()
    })

    // Listen for shutdown event from backend (triggered by OS close signal)
    EventsOn('app:shutting-down', () => {
      isShuttingDown = true
    })

    // Listen for untrusted certificate events from background sync
    EventsOn('certificate:untrusted', (data: { accountId: string; certificate: certificate.CertificateInfo }) => {
      // Only show if not already showing a cert dialog
      if (!showCertDialog) {
        pendingCertificate = data.certificate
        pendingCertAccountId = data.accountId
        showCertDialog = true
      }
    })

    // Listen for Flatpak filesystem permission dialog event. Optional payload
    // picks the wording: 'saveAll' (bulk attachment save, #384) vs the
    // original toast-open case (no payload).
    EventsOn('flatpak:filesystem-dialog', (context?: string) => {
      flatpakFsDialogContext = context === 'saveAll' ? 'saveAll' : 'open'
      showFlatpakFsDialog = true
    })

    // Listen for external mailto from second instance (routed through backend)
    EventsOn('mailto:external', (data: MailtoData) => {
      handleMailtoData(data)
    })

    // Toast confirmation when a detached composer sends a message
    EventsOn('composer:messageSent', () => {
      addToast({
        type: 'success',
        message: $_('composer.messageSent'),
      })
    })

    // Listen for escape-iframe-focus event (from EmailBody when navigating away from iframe)
    const handleEscapeIframeFocus = () => {
      // Focus the message list container to take keyboard focus away from iframe
      messageListContainerRef?.focus()
    }
    window.addEventListener('escape-iframe-focus', handleEscapeIframeFocus)

    // Load application settings (including theme mode) and apply theme
    const storedThemeMode = await loadSettings()
    await initTheme(storedThemeMode, GetSystemTheme)

    // Load image allowlist cache for synchronous checks in EmailBody
    loadImageAllowlist()

    // Check if terms have been accepted
    try {
      const termsAccepted = await GetTermsAccepted()
      if (!termsAccepted) {
        showTermsDialog = true
      }
    } catch (err) {
      console.error('Failed to check terms acceptance:', err)
      // Show dialog on error to be safe
      showTermsDialog = true
    }

    // OAuth credentials warning: surface missing provider creds on every
    // launch unless the user has explicitly opted out. The dialog shows
    // all three providers with a missing/present indicator, so the
    // trigger fires when ANY of them is missing. Actual opening is
    // deferred via $effect so Terms can resolve first.
    try {
      const status = await GetOAuthBuildStatus()
      const anyMissing = !status.google || !status.microsoft || !status.googleTesting
      if (anyMissing) {
        const disabled = await GetOAuthWarningDisabled()
        if (!disabled) {
          oauthBuildStatus = status
          pendingOAuthWarning = true
        }
      }
    } catch (err) {
      console.error('Failed to check OAuth build status:', err)
    }

    // What's New: fire whenever the stored last-seen version differs from
    // the current build's version — including the empty-string case so
    // existing users upgrading to v0.3.0 (or anyone whose DB predates the
    // last_seen_version key) see the release announcement on first launch.
    // The version isn't recorded until the user explicitly clicks OK in
    // the dialog (see acknowledgeWhatsNew); ESC/outside-click leaves it
    // unrecorded so the dialog fires again next launch.
    try {
      const appInfo = await GetAppInfo()
      const lastSeen = await GetLastSeenVersion()
      if (lastSeen !== appInfo.version) {
        whatsNewVersion = appInfo.version
        pendingWhatsNew = true
      }
    } catch (err) {
      console.error('Failed to check What\'s New state:', err)
    }

    // keybindings.toml was loaded in main.ts before mount; report anything
    // it could not use (defaults stay in force for those actions).
    keybindingsProblems = getKeymapProblems()
    if (keybindingsProblems.length > 0) {
      for (const p of keybindingsProblems) {
        logger.warn(`keybindings.toml: [${p.section}] ${p.key} ${p.kind} ${p.detail}${p.other ? ' (' + p.other + ' keeps it)' : ''}`)
      }
      pendingKeybindingsProblems = true
    }

    // Load persisted UI state
    const uiState = await loadUIState()

    // Load extension registry (enabled extensions, rail tabs) so the rail can
    // render synchronously when the layout mounts.
    await refreshExtensionRegistry()

    // Restore pane widths (already validated/clamped by loadUIState)
    sidebarWidth = uiState.sidebarWidth
    listWidth = uiState.listWidth

    // Restore folder selection if valid
    if (uiState.selectedAccountId && uiState.selectedFolderId) {
      // Validate account still exists (unless unified inbox)
      const isUnified = uiState.selectedAccountId === 'unified'
      const accountExists = isUnified || accountStore.accounts.some(
        a => a.account.id === uiState.selectedAccountId
      )

      if (accountExists) {
        selectedAccountId = uiState.selectedAccountId
        selectedFolderId = uiState.selectedFolderId
        selectedFolderName = uiState.selectedFolderName || 'Inbox'
        selectedFolderType = uiState.selectedFolderType

        // Restore conversation selection
        if (uiState.selectedThreadId) {
          selectedThreadId = uiState.selectedThreadId
          selectedConversationAccountId = uiState.selectedConversationAccountId
          selectedConversationFolderId = uiState.selectedConversationFolderId
        }
      }
    }

    // Listen for system theme changes from backend (XDG Settings Portal)
    EventsOn('theme:system-preference', (newTheme: string) => {
      handleSystemThemeEvent(newTheme)
    })

    // A user theme file failed validation (docs/THEMES.md). Surface it: the
    // default log level hides the warning and a silent rejection is undebuggable.
    const toastThemeRejection = (r: { file: string; reason: string }) => {
      addToast({
        type: 'error',
        message: $_('toast.customThemeRejected', { values: { file: r.file, reason: r.reason } }),
      })
    }
    EventsOn('theme:custom-theme-rejected', toastThemeRejection)
    // Files that were already broken when Aerion started were scanned before
    // this listener existed; fetch them once so they are not silently missing.
    TakeCustomThemeRejections()
      .then((list) => (list ?? []).forEach(toastThemeRejection))
      .catch(() => { /* log already has them */ })

    // Listen for system theme changes via matchMedia (fallback when portal unavailable)
    const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
    mediaQuery.addEventListener('change', (e) => {
      handleMediaQueryChange(e.matches)
    })

    // App is fully initialized — dismiss the inline boot splash from
    // index.html. The CSS transition fades it out; we remove the element
    // shortly after to free the DOM. Done BEFORE the start-hidden check
    // so users in background mode don't see the splash linger on screen
    // before the window hides.
    const splash = document.getElementById('boot-splash')
    if (splash) {
      splash.hidden = true
      setTimeout(() => splash.remove(), 250)
    }

    // main.ts called WindowShow() at module load so the splash was visible
    // during slow startup work (migrations etc.). If the user has start-
    // hidden background mode, undo that now. Otherwise the window is already
    // visible — calling WindowShow again is harmless.
    const shouldStartHidden = await GetStartHiddenActive()
    if (shouldStartHidden) {
      WindowHide()
    }
    if (!shouldStartHidden) {
      WindowShow()
    }

    // Clear the desktop-environment startup indicator. Called after WindowShow()
    // so KDE/Plasma sees the placeholder → real window handoff cleanly (#154).
    // Fired unconditionally so the indicator clears even when starting hidden.
    NotifyStartupComplete()

    // Remove GTK max size constraints that Wails v2 sets at startup
    RefreshWindowConstraints()

    // Initialize responsive layout breakpoint listeners
    initLayout()

    // Check for pending mailto: URL from command line
    try {
      const mailtoData = await GetPendingMailto()
      if (mailtoData && (mailtoData.to?.length > 0 || mailtoData.subject || mailtoData.body)) {
        // Wait a moment for accounts to load
        await new Promise(resolve => setTimeout(resolve, 100))
        handleMailtoData(mailtoData)
      }
    } catch (err) {
      console.error('Failed to check pending mailto:', err)
    }
  })

  // Handle folder selection from sidebar (account tree)
  function handleFolderSelect(
    accountId: string,
    folderId: string,
    folderPath: string,
    folderName: string,
    folderType: string
  ) {
    // The account tree draws its highlight from the account store's selected
    // folder (the sidebar's own handler sets it); keep it in step for jumps
    // that originate here (launcher, notifications, restored state).
    accountStore.selectFolder(accountId, folderId, folderPath, folderName)
    selectedAccountId = accountId
    selectedFolderId = folderId
    selectedFolderName = folderName
    selectedFolderType = folderType
    selectionSource = 'account'
    selectedThreadId = null // Clear conversation selection when changing folders
    selectedConversationFolderId = null
    selectedConversationAccountId = null
    hideSidebar()

    // Persist state
    saveUIState({
      selectedAccountId: accountId,
      selectedFolderId: folderId,
      selectedFolderName: folderName,
      selectedFolderType: folderType,
      selectedThreadId: null,
      selectedConversationAccountId: null,
      selectedConversationFolderId: null,
    })
  }

  // Handle folder selection from unified inbox section
  function handleUnifiedFolderSelect(
    accountId: string,
    folderId: string,
    folderPath: string,
    folderName: string,
    folderType: string
  ) {
    selectedAccountId = accountId
    selectedFolderId = folderId
    selectedFolderName = folderName
    selectedFolderType = folderType
    selectionSource = 'unified'
    selectedThreadId = null
    selectedConversationFolderId = null
    selectedConversationAccountId = null
    hideSidebar()

    // Persist state
    saveUIState({
      selectedAccountId: accountId,
      selectedFolderId: folderId,
      selectedFolderName: folderName,
      selectedFolderType: folderType,
      selectedThreadId: null,
      selectedConversationAccountId: null,
      selectedConversationFolderId: null,
    })
  }

  // Handle unified inbox selection from sidebar (All Inboxes)
  function handleUnifiedInboxSelect() {
    selectedAccountId = 'unified'
    selectedFolderId = 'inbox'
    selectedFolderName = 'All Inboxes'
    selectedFolderType = 'inbox'
    selectionSource = 'unified'
    selectedThreadId = null
    selectedConversationFolderId = null
    selectedConversationAccountId = null
    hideSidebar()

    // Persist state
    saveUIState({
      selectedAccountId: 'unified',
      selectedFolderId: 'inbox',
      selectedFolderName: 'All Inboxes',
      selectedFolderType: 'inbox',
      selectedThreadId: null,
      selectedConversationAccountId: null,
      selectedConversationFolderId: null,
    })
  }

  // Handle conversation selection from list
  function handleConversationSelect(threadId: string, folderId: string, accountId: string) {
    selectedThreadId = threadId
    selectedConversationFolderId = folderId
    selectedConversationAccountId = accountId
    showViewer()

    // Persist state
    saveUIState({
      selectedThreadId: threadId,
      selectedConversationAccountId: accountId,
      selectedConversationFolderId: folderId,
    })
  }

  // Resolve an account ID that may be 'unified' to a real account ID.
  // Returns the first real account ID if the input is 'unified' or falsy.
  function resolveAccountId(id: string | null): string | undefined {
    if (id && id !== 'unified') return id
    return accountStore.accounts[0]?.account.id
  }

  // Handle compose button click (new message)
  function handleCompose() {
    // Use the selected account, or the first account if none selected
    const accountId = resolveAccountId(selectedAccountId)
    if (!accountId) return

    // Check if detached mode is preferred
    if (getComposerMode() === 'detached') {
      OpenComposerWindow(accountId, 'new', '', '', '')
      return
    }

    composerAccountId = accountId
    composerInitialMessage = null
    composerDraftId = null
    showComposer = true
  }

  // Handle edit draft (opens composer with existing draft)
  async function handleEditDraft(draftId: string) {
    // Use conversation's account ID, fall back to selected account or first account
    const accountId = resolveAccountId(selectedConversationAccountId) || resolveAccountId(selectedAccountId)
    if (!accountId) return

    try {
      // Load the draft content from backend
      const loaded = await GetDraft(draftId)

      composerAccountId = accountId
      composerInitialMessage = loaded?.message || null
      // Carry the resolved draft row id, never the Drafts-folder message id (#525)
      composerDraftId = loaded?.draftId || draftId
      showComposer = true
    } catch (err) {
      console.error('Failed to load draft:', err)
      addToast({
        type: 'error',
        message: $_('composer.failedToLoadDraft'),
      })
    }
  }

  // Handle compose to a specific email address (from mailto: links in emails)
  function handleComposeToAddress(toAddress: string) {
    // Use conversation's account ID, or selected account, or first account
    const accountId = resolveAccountId(selectedConversationAccountId) || resolveAccountId(selectedAccountId)
    if (!accountId) return

    composerAccountId = accountId
    composerDraftId = null
    // Create a minimal ComposeMessage with just the To address
    composerInitialMessage = new smtp.ComposeMessage({
      from: new smtp.Address({ name: '', address: '' }),
      to: [new smtp.Address({ name: '', address: toAddress })],
      cc: [],
      bcc: [],
      subject: '',
      text_body: '',
      html_body: '',
      attachments: [],
      request_read_receipt: false,
    })
    showComposer = true
  }

  // Handle mailto: URL data (from command line launch)
  interface MailtoData {
    to?: string[]
    cc?: string[]
    bcc?: string[]
    subject?: string
    body?: string
  }

  function handleMailtoData(data: MailtoData, rawMailtoURL?: string) {
    // Use selected account or first account (resolve 'unified' to real account)
    const accountId = resolveAccountId(selectedAccountId)
    if (!accountId) {
      // No accounts available, can't compose
      addToast({
        type: 'error',
        message: $_('toast.noAccountConfigured'),
      })
      return
    }

    // Check if detached mode is preferred for mailto
    if (getMailtoMode() === 'detached' && rawMailtoURL) {
      OpenComposerWindow(accountId, 'new', '', '', rawMailtoURL)
      return
    }

    composerAccountId = accountId
    composerDraftId = null
    composerInitialMessage = new smtp.ComposeMessage({
      from: new smtp.Address({ name: '', address: '' }),
      to: (data.to || []).map(addr => new smtp.Address({ name: '', address: addr })),
      cc: (data.cc || []).map(addr => new smtp.Address({ name: '', address: addr })),
      bcc: (data.bcc || []).map(addr => new smtp.Address({ name: '', address: addr })),
      subject: data.subject || '',
      text_body: data.body || '',
      html_body: '',
      attachments: [],
      request_read_receipt: false,
    })
    showComposer = true
  }

  // Handle reply/reply-all/forward - calls backend API
  async function handleReply(mode: 'reply' | 'reply-all' | 'forward', messageId: string, imagesLoaded?: boolean) {
    // Use conversation's account ID (important for unified inbox), fall back to selected account or first account
    const accountId = resolveAccountId(selectedConversationAccountId) || resolveAccountId(selectedAccountId)
    if (!accountId) return

    // Force detached composer when in focus mode — preserves the focused view
    if (focusMode !== 'off') {
      OpenComposerWindow(accountId, mode, messageId, '', '')
      return
    }

    try {
      // Call backend to prepare the reply message (backend gets account from message)
      const composeMessage = await PrepareReply(messageId, mode)
      composerAccountId = accountId
      composerDraftId = null
      composerInitialMessage = composeMessage
      composerImagesLoaded = imagesLoaded || false
      showComposer = true
    } catch (err) {
      console.error(`Failed to prepare ${mode}:`, err)
      addToast({
        type: 'error',
        message: $_('toast.failedToPrepare', { values: { mode } }),
      })
      // Fallback: open blank composer
      composerAccountId = accountId
      composerDraftId = null
      composerInitialMessage = null
      showComposer = true
    }
  }

  // Close composer
  function closeComposer() {
    showComposer = false
    composerAccountId = null
    composerInitialMessage = null
  }

  // Pane sizing state
  let sidebarCollapsed = $state(false)

  onMount(() => {
    try {
      sidebarCollapsed = localStorage.getItem('aerion.mailSidebarCollapsed') === 'true'
    } catch {
      // Keep the sidebar usable when storage is unavailable.
    }
  })

  function toggleMailSidebar() {
    if (getLayoutMode() === 'narrow') {
      showSidebar()
      return
    }
    sidebarCollapsed = !sidebarCollapsed
    if (sidebarCollapsed) handlePaneClick('messageList')
    try {
      localStorage.setItem('aerion.mailSidebarCollapsed', String(sidebarCollapsed))
    } catch {
      // Storage failure must not prevent toggling the sidebar.
    }
  }

  // Keyboard pane navigation must reveal the folder pane before focusing it.
  $effect(() => {
    if (getFocusedPane() === 'sidebar' && sidebarCollapsed && getLayoutMode() !== 'narrow') {
      sidebarCollapsed = false
      try {
        localStorage.setItem('aerion.mailSidebarCollapsed', 'false')
      } catch {
        // The layout remains usable without persistent storage.
      }
    }
  })

  let sidebarWidth = $state(240)
  let listWidth = $state(420)

  // Resizing state
  let isResizingSidebar = $state(false)
  let isResizingList = $state(false)

  function startResizeSidebar(e: MouseEvent) {
    if (isResponsive()) return
    isResizingSidebar = true
    e.preventDefault()
  }

  function startResizeList(e: MouseEvent) {
    if (isResponsive()) return
    isResizingList = true
    e.preventDefault()
  }

  function handleMouseMove(e: MouseEvent) {
    if (isResizingSidebar) {
      sidebarWidth = Math.max(paneConstraints.sidebar.min, Math.min(paneConstraints.sidebar.max, e.clientX))
    } else if (isResizingList) {
      const listLeft = messageListContainerRef?.getBoundingClientRect().left ?? (sidebarCollapsed ? 0 : sidebarWidth)
      listWidth = Math.max(paneConstraints.list.min, Math.min(paneConstraints.list.max, e.clientX - listLeft))
    }
  }

  function handleMouseUp() {
    // Save pane widths if we were resizing
    if (isResizingSidebar || isResizingList) {
      saveUIState({ sidebarWidth, listWidth })
    }
    isResizingSidebar = false
    isResizingList = false
  }

  // After a synthetic contextmenu event, bits-ui mounts the portal asynchronously.
  // Poll until [role="menu"] appears, then focus the first menuitem.
  function focusContextMenu() {
    let attempts = 0
    const tryFocus = () => {
      const menu = document.querySelector('[role="menu"]') as HTMLElement | null
      if (menu) {
        const firstItem = menu.querySelector('[role="menuitem"]:not([data-disabled])') as HTMLElement | null
        ;(firstItem || menu).focus()
        return
      }
      if (attempts++ < 10) {
        requestAnimationFrame(tryFocus)
      }
    }
    requestAnimationFrame(tryFocus)
  }

  // Track Left Alt held state for Left Alt + Right Alt combo
  let leftAltHeld = false

  function handleGlobalKeyUp(e: KeyboardEvent) {
    if (e.code === 'AltLeft') {
      leftAltHeld = false
    }
  }

  // Scopes the keymap resolves against in the main window: `global` always;
  // `mail` and the focused pane's scope only while Mail is the active rail
  // pane (extension panes handle their own keys and must not trigger hidden
  // mail actions).
  function activeKeymapScopes(focusedPane: FocusablePane): string[] {
    if (getActiveExtension() !== 'mail') return ['global']
    const pane = focusedPane === 'messageList' ? 'list' : focusedPane
    return ['global', 'mail', pane]
  }

  // Ctrl+Tab / Ctrl+` cycle through rail items: Mail + enabled extensions.
  // (Ctrl+Shift+Tab is intercepted by webkit2gtk before the keydown event
  // reaches us, so backward defaults to Ctrl+`.)
  function cycleRail(step: 1 | -1) {
    const tabs = getRailTabs()
    const order = ['mail', ...tabs.map(t => t.extensionId)]
    if (order.length <= 1) return // only Mail — nothing to cycle
    const idx = order.indexOf(getActiveExtension())
    setActiveExtension(order[(idx + step + order.length) % order.length])
  }

  // Enter/Space on a DOM-focused button: let the button handle it only when
  // it lives in the focused pane; otherwise the pane action below wins.
  // Returns true when the button should keep the key.
  function buttonOwnsKey(e: KeyboardEvent, focusedPane: FocusablePane): boolean {
    if (document.activeElement?.tagName !== 'BUTTON') return false
    const btn = document.activeElement as HTMLElement
    const inMessageList = btn.closest('[data-pane="messageList"]')
    const inViewer = btn.closest('[data-pane="viewer"]')
    if ((focusedPane === 'messageList' && inMessageList) || (focusedPane === 'viewer' && inViewer)) {
      return true
    }
    e.preventDefault()
    return false
  }

  // Ids of the keyboard-focused or checked messages — the target set every
  // bulk action (read/unread, archive, spam, star, trash) uses.
  function actionTargetIds(): string[] {
    if (messageListRef?.hasCheckedMessages()) return messageListRef.getCheckedMessageIds()
    return messageListRef?.getSelectedMessageIds() ?? []
  }

  // Global keyboard shortcut handler. Key → action resolution goes through
  // the user-configurable keymap (keybindings.toml); this function only
  // decides WHEN an action may fire and WHAT it does.
  function handleGlobalKeyDown(e: KeyboardEvent) {
    // Track Left Alt press
    if (e.code === 'AltLeft') {
      leftAltHeld = true
    }
    const inInput = isInputElement(e.target)
    const focusedPane = getFocusedPane()
    const hasConversation = selectedThreadId !== null

    // TEMP: keypress-gate audit — remove in the fix commit. Names which gate
    // swallowed a silent first `d`/`j`/`k` after a long session. Logged at
    // error so `--log-level error --log-file <path>` captures only these
    // lines plus genuine failures over a multi-day session.
    if (e.key === 'j' || e.key === 'k' || e.key === 'd' || e.key === 'Delete' || e.key === 'Backspace') {
      const checkedCount = messageListRef?.getSelectedMessageIds().length ?? -1
      logger.error(
        `keygate key=${e.key} pane=${focusedPane} inInput=${inInput} target=${(e.target as HTMLElement)?.tagName ?? 'none'}` +
        ` menu=${!!document.querySelector('[role="menu"]')} guard=${isDialogGuardActive()} composer=${showComposer}` +
        ` ext=${getActiveExtension() ?? 'mail'} appThread=${selectedThreadId ?? 'null'} listThread=${messageListRef?.getSelectedThreadId() ?? 'null'}` +
        ` focusedIds=${checkedCount} viewerFocus=${viewerRef?.hasFocusedMessage() ?? 'n/a'}`
      )
    }

    // Don't intercept keyboard events when a context menu or dropdown is open
    // (bits-ui portals mount [role="menu"] only while open)
    if (document.querySelector('[role="menu"]')) return

    // Move/Copy toggle the message list's folder picker. While it's open the
    // dialog guard below swallows all keys, so close/switch is handled here.
    if (messageListRef?.isFolderPickerOpen()) {
      if (KEY.LIST_MOVE_TO(e)) {
        e.preventDefault()
        messageListRef.toggleMoveToDialog()
        return
      }
      if (KEY.LIST_COPY_TO(e)) {
        e.preventDefault()
        messageListRef.toggleCopyToDialog()
        return
      }
    }

    // Don't intercept while a modal dialog has the guard active — keystrokes
    // (especially Ctrl+A) should target dialog inputs, not the background.
    if (isDialogGuardActive()) return

    // Extension shortcut dispatch: when the active rail pane is NOT mail, let
    // the extension's registered shortcuts run first. dispatchExtensionShortcut
    // returns true when a handler matched — in that case we treat the event as
    // handled and skip mail's downstream dispatch. Skipped while typing in an
    // input element (consistent with mail's inInput guard below) so extension
    // shortcuts don't fire from inside text fields. See [[extension-sdk-pattern]]
    // and frontend/src/lib/stores/extensionShortcuts.svelte.ts.
    if (!inInput && dispatchExtensionShortcut(e)) {
      e.preventDefault()
      e.stopPropagation()
      return
    }

    // When the composer is open it owns the keyboard (it has its own handler).
    // Reply/forward chords are additionally prevented so the browser never
    // sees them while the composer is up.
    if (showComposer) {
      if (matches('mail.reply', e) || matches('mail.reply_all', e) || matches('mail.forward', e)) {
        e.preventDefault()
      }
      return
    }

    const isMailActive = () => getActiveExtension() === 'mail'
    const action = resolveAction(e, activeKeymapScopes(focusedPane), { leftAltHeld })

    // Context menus work even while typing (the key is dedicated to it).
    if (action === 'global.folder_context_menu' || action === 'global.context_menu') {
      e.preventDefault()

      // Folder menu: the dedicated combo from any pane, or the plain key
      // while the sidebar is the focused pane.
      if (action === 'global.folder_context_menu' || focusedPane === 'sidebar') {
        if (!selectedFolderId) return
        const folderEl = document.querySelector(
          `[data-sidebar-item="folder"][data-folder-id="${selectedFolderId}"], ` +
          `[data-sidebar-item="unified-account"][data-folder-id="${selectedFolderId}"]`
        ) as HTMLElement | null
        if (!folderEl) return
        const rect = folderEl.getBoundingClientRect()
        folderEl.dispatchEvent(new MouseEvent('contextmenu', {
          bubbles: true,
          clientX: rect.right,
          clientY: rect.top + rect.height / 2,
        }))
        focusContextMenu()
        return
      }

      switch (focusedPane) {
        case 'messageList': {
          messageListRef?.openContextMenu()
          focusContextMenu()
          return
        }
        case 'viewer': {
          viewerRef?.openContextMenu()
          focusContextMenu()
          return
        }
      }
      return
    }

    // While typing in an input, only chords with Ctrl/Cmd or Alt fire; plain
    // keys belong to the field.
    if (inInput && !(e.ctrlKey || e.metaKey || e.altKey)) return

    if (action === null) return

    switch (action) {
      // ---- global --------------------------------------------------------
      case 'global.quit':
        e.preventDefault()
        handleQuit()
        return
      case 'global.next_extension':
        e.preventDefault()
        cycleRail(1)
        return
      case 'global.prev_extension':
        e.preventDefault()
        cycleRail(-1)
        return
      case 'global.command_palette':
        e.preventDefault()
        toggleLauncher()
        return
      case 'global.search':
        // Mail dispatches to messageListRef; extensions via the pane-nav registry.
        e.preventDefault()
        if (isMailActive()) {
          messageListRef?.toggleSearchFocus()
          setFocusedPane('messageList')
          return
        }
        getPaneNav('messageList')?.focusSearch?.()
        setFocusedPane('messageList')
        return
      case 'global.pane_prev':
        // Pane navigation is meaningless in focus mode (other panes hidden)
        if (focusMode !== 'off') return
        e.preventDefault()
        if (isResponsive()) {
          const view = getResponsiveView()
          const mode = getLayoutMode()
          if (view === 'viewer') {
            hideViewer()
            setFocusedPane('messageList')
            return
          }
          if (mode === 'narrow' && view === 'default') {
            showSidebar()
            return
          }
        }
        focusPreviousPane()
        return
      case 'global.pane_next':
        if (focusMode !== 'off') return
        e.preventDefault()
        if (isResponsive()) {
          const view = getResponsiveView()
          const mode = getLayoutMode()
          if (mode === 'narrow' && view === 'sidebar') {
            hideSidebar()
            return
          }
          if (view === 'default' && selectedThreadId) {
            showViewer()
            return
          }
        }
        focusNextPane()
        return
      // Sidebar navigation from any pane. Dispatches to mail's concrete ref
      // when mail is active; otherwise to the kit pane registered as
      // 'sidebar' via registerPaneNav, so extensions get the same behaviour.
      case 'global.sidebar_prev':
        if (focusMode !== 'off') return
        e.preventDefault()
        if (isMailActive()) {
          sidebarRef?.selectPreviousFolder()
          return
        }
        getPaneNav('sidebar')?.navigatePrev?.()
        return
      case 'global.sidebar_next':
        if (focusMode !== 'off') return
        e.preventDefault()
        if (isMailActive()) {
          sidebarRef?.selectNextFolder()
          return
        }
        getPaneNav('sidebar')?.navigateNext?.()
        return
      case 'global.sidebar_first':
        if (focusMode !== 'off') return
        e.preventDefault()
        if (isMailActive()) {
          sidebarRef?.selectFirstFolder()
          return
        }
        getPaneNav('sidebar')?.navigateFirst?.()
        return
      case 'global.sidebar_last':
        if (focusMode !== 'off') return
        e.preventDefault()
        if (isMailActive()) {
          sidebarRef?.selectLastFolder()
          return
        }
        getPaneNav('sidebar')?.navigateLast?.()
        return
      case 'global.sidebar_toggle':
      case 'sidebar.toggle': {
        if (focusMode !== 'off' && action === 'global.sidebar_toggle') return
        if (action === 'sidebar.toggle' && buttonOwnsKey(e, focusedPane)) return
        // Toggle expand/collapse for focused account header or selected folder with children
        if (sidebarRef?.hasFocusedAccount()) {
          e.preventDefault()
          sidebarRef.toggleFocusedAccount()
          return
        }
        if (sidebarRef?.hasSelectedFolderWithChildren()) {
          e.preventDefault()
          sidebarRef.toggleSelectedFolderCollapse()
        }
        return
      }
      case 'global.back':
        // Progressive: focus mode, then responsive overlays, then checkboxes,
        // then the open conversation.
        if (focusMode !== 'off') {
          focusMode = 'off'
          focusedMessageIdInFocus = null
          return
        }
        if (isResponsive() && getResponsiveView() === 'viewer') {
          hideViewer()
          setFocusedPane('messageList')
          return
        }
        if (isResponsive() && getResponsiveView() === 'sidebar') {
          hideSidebar()
          return
        }
        if (messageListRef?.hasCheckedMessages()) {
          messageListRef.clearChecked()
          return
        }
        if (selectedThreadId) {
          selectedThreadId = null
          selectedConversationFolderId = null
          selectedConversationAccountId = null
        }
        return

      // ---- mail ----------------------------------------------------------
      case 'mail.compose':
        e.preventDefault()
        handleCompose()
        return
      case 'mail.reply':
      case 'mail.reply_all': {
        if (!hasConversation) return
        e.preventDefault()
        const all = action === 'mail.reply_all'
        if (focusedPane === 'viewer' && viewerRef?.hasFocusedMessage()) {
          if (all) {
            viewerRef.replyAll()
            return
          }
          viewerRef.reply()
          return
        }
        const msgId = getLastMessageId()
        if (!msgId) return
        handleReply(all ? 'reply-all' : 'reply', msgId, viewerRef?.isImagesLoaded(msgId) || false)
        return
      }
      case 'mail.forward': {
        if (!hasConversation) return
        e.preventDefault()
        if (focusedPane === 'viewer' && viewerRef?.hasFocusedMessage()) {
          viewerRef.forward()
          return
        }
        const msgId = getLastMessageId()
        if (msgId) handleReply('forward', msgId, viewerRef?.isImagesLoaded(msgId) || false)
        return
      }
      case 'mail.sync_folder':
        e.preventDefault()
        messageListRef?.toggleFolderSync()
        return
      case 'mail.sync_all':
        // Start sync of all accounts, or cancel if already running
        e.preventDefault()
        sidebarRef?.toggleSync()
        return
      case 'mail.load_images':
        e.preventDefault()
        viewerRef?.loadImages()
        return
      case 'mail.always_load_images':
        e.preventDefault()
        viewerRef?.openAlwaysLoadDropdown()
        return
      case 'mail.mark_read':
      case 'mail.mark_unread': {
        e.preventDefault()
        const ids = actionTargetIds()
        if (ids.length === 0) return
        if (action === 'mail.mark_unread') {
          handleBulkMarkUnread(ids)
          return
        }
        handleBulkMarkRead(ids)
        return
      }
      case 'mail.archive': {
        e.preventDefault()
        const ids = actionTargetIds()
        if (ids.length > 0) handleBulkArchive(ids)
        return
      }
      case 'mail.spam': {
        e.preventDefault()
        const ids = actionTargetIds()
        if (ids.length > 0) handleBulkSpam(ids)
        return
      }
      case 'mail.move_to':
        // Open path only: the picker sets the dialog guard, so the
        // close/switch press is handled pre-guard near the top of this handler.
        if (focusMode !== 'off') return
        e.preventDefault()
        messageListRef?.toggleMoveToDialog()
        return
      case 'mail.copy_to':
        if (focusMode !== 'off') return
        e.preventDefault()
        messageListRef?.toggleCopyToDialog()
        return
      case 'mail.star': {
        if (messageListRef?.hasCheckedMessages()) {
          handleBulkToggleStar(messageListRef.getCheckedMessageIds(), messageListRef.getCheckedHasUnstarred())
          return
        }
        const focusedIds = messageListRef?.getSelectedMessageIds() ?? []
        if (focusedIds.length === 0) return
        const isStarred = messageListRef?.isSelectedStarred() ?? false
        handleBulkToggleStar(focusedIds, !isStarred)
        return
      }
      case 'mail.focus_thread':
        // Toggle thread focus mode (only with a conversation open)
        if (!hasConversation) return
        e.preventDefault()
        toggleThreadFocus()
        return
      case 'mail.focus_message': {
        // Toggle message focus on the currently Tab-focused message
        // (falls back to last message if none focused)
        if (!hasConversation) return
        e.preventDefault()
        if (focusMode === 'message') {
          focusMode = 'off'
          focusedMessageIdInFocus = null
          return
        }
        const targetId = (focusedPane === 'viewer' && viewerRef?.hasFocusedMessage())
          ? viewerRef.getFocusedMessageId()
          : getLastMessageId()
        if (!targetId) return
        focusMode = 'message'
        focusedMessageIdInFocus = targetId
        return
      }
      case 'mail.trash':
      case 'mail.delete_permanently': {
        const permanent = action === 'mail.delete_permanently'
        if (focusedPane === 'viewer' && viewerRef?.hasFocusedMessage()) {
          if (permanent) {
            viewerRef.deletePermanently()
            return
          }
          viewerRef.trash()
          return
        }
        const ids = actionTargetIds()
        if (ids.length > 0) messageListRef?.requestDelete(ids, permanent)
        return
      }

      // ---- sidebar pane --------------------------------------------------
      case 'sidebar.prev':
        e.preventDefault()
        sidebarRef?.selectPreviousFolder()
        return
      case 'sidebar.next':
        e.preventDefault()
        sidebarRef?.selectNextFolder()
        return

      // ---- message list pane --------------------------------------------
      case 'list.prev':
        e.preventDefault()
        messageListRef?.selectPrevious()
        return
      case 'list.next':
        e.preventDefault()
        messageListRef?.selectNext()
        return
      case 'list.prev_check':
        e.preventDefault()
        messageListRef?.selectPreviousWithCheck()
        return
      case 'list.next_check':
        e.preventDefault()
        messageListRef?.selectNextWithCheck()
        return
      case 'list.first':
        e.preventDefault()
        messageListRef?.selectFirst()
        return
      case 'list.last':
        e.preventDefault()
        messageListRef?.selectLast()
        return
      case 'list.open':
        if (buttonOwnsKey(e, focusedPane)) return
        e.preventDefault()
        messageListRef?.openSelected()
        return
      case 'list.view':
        e.preventDefault()
        messageListRef?.openSelected()
        return
      case 'list.toggle_check':
        if (buttonOwnsKey(e, focusedPane)) return
        e.preventDefault()
        messageListRef?.toggleCheck()
        return
      case 'list.select_all':
        e.preventDefault()
        messageListRef?.selectAll()
        return

      // ---- conversation viewer pane -------------------------------------
      case 'viewer.scroll_up':
        e.preventDefault()
        viewerRef?.scrollUp()
        return
      case 'viewer.scroll_down':
        e.preventDefault()
        viewerRef?.scrollDown()
        return
      case 'viewer.select_all':
        e.preventDefault()
        viewerRef?.selectAllText()
        return
    }
  }

  // Get the last message ID from the current conversation (for reply/forward)
  function getLastMessageId(): string | null {
    return viewerRef?.getLastMessageId() ?? null
  }

  // Handle click on pane to set focus. A click that reaches the viewer pane
  // while it is a hidden overlay (the back arrow's click bubbling up after
  // hideViewer() ran) must not hand keyboard focus to the off-screen viewer (#510).
  function handlePaneClick(pane: FocusablePane) {
    if (pane === 'viewer' && viewerIsOverlay && !viewerIsVisible) return
    setFocusedPane(pane)
  }

  // Bulk action handlers
  async function handleBulkArchive(messageIds: string[]) {
    try {
      await Archive(messageIds)
      addToast({ type: 'success', message: $_('toast.archived'), actions: [{ label: $_('common.undo'), onClick: handleUndo }] })
      messageListRef?.clearChecked()
      messageListRef?.handleActionComplete(true)
    } catch (err) {
      console.error('Archive failed:', err)
      addToast({ type: 'error', message: $_('toast.failedToArchive') })
    }
  }

  async function handleBulkSpam(messageIds: string[]) {
    try {
      const isSpamFolder = selectedFolderType === 'spam'

      if (isSpamFolder) {
        // If we're in spam folder, mark as NOT spam
        await MarkAsNotSpam(messageIds)
        addToast({ type: 'success', message: $_('toast.markedAsNotSpam'), actions: [{ label: $_('common.undo'), onClick: handleUndo }] })
      } else {
        // Otherwise, mark as spam
        await MarkAsSpam(messageIds)
        addToast({ type: 'success', message: $_('toast.markedAsSpam'), actions: [{ label: $_('common.undo'), onClick: handleUndo }] })
      }

      messageListRef?.clearChecked()
      messageListRef?.handleActionComplete(true)
    } catch (err) {
      const isSpamFolder = selectedFolderType === 'spam'
      console.error('Spam toggle failed:', err)
      addToast({ type: 'error', message: $_(isSpamFolder ? 'toast.failedToMarkAsNotSpam' : 'toast.failedToMarkAsSpam') })
    }
  }

  async function handleBulkMarkRead(messageIds: string[]) {
    try {
      await MarkAsRead(messageIds)
      addToast({ type: 'success', message: $_('toast.markedAsRead') })
      messageListRef?.clearChecked()
      messageListRef?.handleActionComplete()
    } catch (err) {
      console.error('Mark as read failed:', err)
      addToast({ type: 'error', message: $_('toast.failedToMarkAsRead') })
    }
  }

  async function handleBulkMarkUnread(messageIds: string[]) {
    try {
      await MarkAsUnread(messageIds)
      addToast({ type: 'success', message: $_('toast.markedAsUnread') })
      messageListRef?.clearChecked()
      messageListRef?.handleActionComplete()
    } catch (err) {
      console.error('Mark as unread failed:', err)
      addToast({ type: 'error', message: $_('toast.failedToMarkAsUnread') })
    }
  }

  async function handleBulkToggleStar(messageIds: string[], shouldStar: boolean) {
    try {
      if (shouldStar) {
        await Star(messageIds)
        addToast({ type: 'success', message: $_('toast.starred') })
      } else {
        await Unstar(messageIds)
        addToast({ type: 'success', message: $_('toast.starRemoved') })
      }
      messageListRef?.clearChecked()
      messageListRef?.handleActionComplete()
    } catch (err) {
      console.error('Star toggle failed:', err)
      addToast({ type: 'error', message: $_('toast.failedToUpdateStar') })
    }
  }

  async function handleUndo() {
    try {
      const description = await Undo()
      addToast({ type: 'success', message: $_('toast.undone', { values: { description } }) })
      messageListRef?.handleActionComplete()
    } catch (err) {
      console.error('Undo failed:', err)
      addToast({ type: 'error', message: $_('toast.undoFailed') })
    }
  }
</script>

<svelte:window onmousemove={handleMouseMove} onmouseup={handleMouseUp} onkeydown={handleGlobalKeyDown} onkeyup={handleGlobalKeyUp} />

<div class="flex flex-col h-full w-full overflow-hidden bg-background">
  <!-- Custom Title Bar -->
  {#if getShowTitleBar() && !getNativeTitleBar()}
    <TitleBar onClose={handleClose} />
  {/if}

  <!-- Main Content -->
  <div class="flex flex-1 min-h-0 overflow-hidden relative">
    <ExtensionRail
      {selectedAccountId}
      onAccountSelect={(accountId, inbox) => {
        hideViewer()
        handleFolderSelect(accountId, inbox.id, inbox.path, inbox.name, inbox.type)
        handlePaneClick('messageList')
      }}
    />

    {#if getActiveExtension() === 'contacts'}
      <ContactsPane />
    {/if}

    {#if getActiveExtension() === 'calendar'}
      <CalendarPane />
    {/if}

    <!-- Mail layout is ALWAYS mounted; only its visibility is toggled when an
         extension takes over the pane. Unmounting+remounting the mail tree on
         every extension switch was leaking state (zombie listeners) and pinning
         the main thread on the second mount. display:contents keeps the flex
         children as direct flex items so the layout doesn't shift. -->
    <div style:display={getActiveExtension() === 'mail' ? 'contents' : 'none'}>
    <!-- Sidebar (Folder List) -->
    <aside
      id="mail-sidebar"
      style:display={getLayoutMode() !== 'narrow' && sidebarCollapsed ? 'none' : undefined}
      class="{getLayoutMode() === 'narrow' ? `responsive-sidebar-overlay w-72 border-r border-border bg-background ${getResponsiveView() === 'sidebar' ? 'responsive-sidebar-visible' : ''}` : 'flex-shrink-0 border-r border-border bg-muted/30'}"
      style="{getLayoutMode() === 'full' ? `width: ${sidebarWidth}px` : ''}"
      role="presentation"
      onclick={() => handlePaneClick('sidebar')}
    >
      <Sidebar
        bind:this={sidebarRef}
        onFolderSelect={handleFolderSelect}
        onUnifiedFolderSelect={handleUnifiedFolderSelect}
        onCompose={handleCompose}
        onUnifiedInboxSelect={handleUnifiedInboxSelect}
        onMessagesMoved={() => messageListRef?.handleActionComplete(false)}
        selectedAccountId={selectedAccountId}
        selectedFolderId={selectedFolderId}
        selectionSource={selectionSource}
        isFocused={getFocusedPane() === 'sidebar'}
        isFlashing={isPaneFlashing('sidebar')}
        showBackButton={getLayoutMode() === 'narrow'}
        onBack={hideSidebar}
      />
    </aside>

    <!-- Scrim for narrow sidebar overlay -->
    {#if getLayoutMode() === 'narrow'}
      <!-- svelte-ignore a11y_click_events_have_key_events -->
      <div
        role="button"
        tabindex="-1"
        class="responsive-scrim {getResponsiveView() === 'sidebar' ? 'responsive-scrim-visible' : ''}"
        onclick={hideSidebar}
        aria-label={$_('aria.closeSidebar')}
      ></div>
    {/if}

    <!-- Sidebar Resize Handle -->
    {#if getLayoutMode() === 'full' && !sidebarCollapsed}
    <button
      type="button"
      class="w-1 cursor-col-resize hover:bg-primary/20 active:bg-primary/40 transition-colors border-0 p-0 {isResizingSidebar
        ? 'bg-primary/40'
        : ''}"
      onmousedown={startResizeSidebar}
      aria-label={$_('aria.resizeSidebar')}
    ></button>
    {/if}

    <!-- Message List -->
    <section
      bind:this={messageListContainerRef}
      class="{isResponsive() ? 'flex-1 min-w-0 border-r border-border bg-background' : 'flex-shrink-0 border-r border-border bg-background'}"
      style="{getLayoutMode() === 'full' ? `width: ${listWidth}px` : ''}"
      role="presentation"
      data-pane="messageList"
      tabindex="-1"
      onclick={() => handlePaneClick('messageList')}
    >
      <MessageList
        bind:this={messageListRef}
        accountId={selectedAccountId}
        folderId={selectedFolderId}
        folderName={selectedFolderName}
        folderType={selectedFolderType || 'inbox'}
        onConversationSelect={handleConversationSelect}
        onReply={handleReply}
        onRowActionComplete={() => viewerRef?.refreshFlags()}
        isFocused={getFocusedPane() === 'messageList'}
        isFlashing={isPaneFlashing('messageList')}
        showFolderToggle={true}
        sidebarExpanded={getLayoutMode() === 'narrow' ? getResponsiveView() === 'sidebar' : !sidebarCollapsed}
        onToggleSidebar={toggleMailSidebar}
      />
    </section>

    <!-- List Resize Handle -->
    {#if getLayoutMode() === 'full'}
    <button
      type="button"
      class="w-1 cursor-col-resize hover:bg-primary/20 active:bg-primary/40 transition-colors border-0 p-0 {isResizingList
        ? 'bg-primary/40'
        : ''}"
      onmousedown={startResizeList}
      aria-label={$_('aria.resizeMessageList')}
    ></button>
    {/if}

    <!-- Conversation Viewer -->
    <main
      class="{viewerIsOverlay ? `responsive-viewer-overlay bg-background ${viewerIsVisible ? 'responsive-viewer-visible' : ''}` : 'flex-1 min-w-0 bg-background'}"
      role="presentation"
      data-pane="viewer"
      onclick={() => handlePaneClick('viewer')}
    >
      <ConversationViewer
        bind:this={viewerRef}
        threadId={selectedThreadId}
        folderId={selectedConversationFolderId}
        folderType={selectedFolderType}
        accountId={selectedConversationAccountId}
        onReply={handleReply}
        onComposeToAddress={handleComposeToAddress}
        onEditDraft={handleEditDraft}
        onActionComplete={(autoSelectNext) => messageListRef?.handleActionComplete(autoSelectNext)}
        isFocused={getFocusedPane() === 'viewer'}
        isFlashing={isPaneFlashing('viewer')}
        showBackButton={isResponsive()}
        onBack={() => { focusMode = 'off'; focusedMessageIdInFocus = null; hideViewer(); setFocusedPane('messageList') }}
        inFocusMode={focusMode !== 'off'}
        focusModeKind={focusMode === 'off' ? null : focusMode}
        focusedMessageIdInFocus={focusedMessageIdInFocus}
        onToggleThreadFocus={toggleThreadFocus}
        onToggleMessageFocus={toggleMessageFocus}
      />
    </main>
    </div>
  </div>
</div>

<!-- Resize cursor overlay when dragging -->
{#if isResizingSidebar || isResizingList}
  <div class="fixed inset-0 cursor-col-resize z-50"></div>
{/if}

<!-- Toast notifications -->
<ToastContainer />

<!-- Spellcheck right-click suggestion menu (composer) -->
<SpellSuggestionMenu />

<!-- Per-extension settings dialog dispatcher (Settings → Extensions → Edit) -->
<ExtensionSettingsDialog />

{#if isLauncherOpen()}
  <CommandLauncher
    onOpenSettings={() => sidebarRef?.openSettings()}
    onCompose={handleCompose}
    onSelectUnifiedInbox={handleUnifiedInboxSelect}
    onSelectAccountInbox={(accountId, f) => { handleUnifiedFolderSelect(accountId, f.id, f.path, f.name, f.type); void sidebarRef?.revealUnifiedAccount(f.id) }}
    onSelectFolder={(accountId, f) => { handleFolderSelect(accountId, f.id, f.path, f.name, f.type); void sidebarRef?.revealFolder(accountId, f.id) }}
    onOpenConversation={navigateToConversation}
  />
{/if}

<!-- Composer Modal -->
{#if showComposer && composerAccountId}
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
    <div class="{getLayoutMode() === 'narrow' ? 'w-full h-full bg-background overflow-hidden' : 'w-full max-w-3xl h-[80vh] bg-background rounded-lg shadow-xl overflow-hidden'}">
      <Composer
        accountId={composerAccountId}
        initialMessage={composerInitialMessage}
        draftId={composerDraftId}
        imagesLoaded={composerImagesLoaded}
        onClose={closeComposer}
        onSent={closeComposer}
      />
    </div>
  </div>
{/if}

<!-- Shutdown Overlay -->
{#if isShuttingDown}
  <div class="fixed inset-0 z-[100] flex items-center justify-center bg-black/80">
    <p class="text-white/90 text-sm font-medium">{$_('window.shuttingDown')}</p>
  </div>
{/if}

<!-- Terms Acceptance Dialog -->
<TermsDialog bind:open={showTermsDialog} onAccept={handleTermsAccepted} />

<!-- Launch-time OAuth credentials warning. Shows on every launch when one
     or more provider credentials weren't compiled in, unless the user
     opts out via "Don't show again". -->
<OAuthMissingDialog
  bind:open={showOAuthMissingDialog}
  oauthStatus={oauthBuildStatus}
  onDismiss={dismissOAuthWarning}
/>

<!-- keybindings.toml problems found at startup; defaults stay in force. -->
<KeybindingsProblemsDialog
  bind:open={showKeybindingsDialog}
  path={getKeymapPath()}
  problems={keybindingsProblems}
  onDismiss={() => (showKeybindingsDialog = false)}
/>

<!-- Per-version release announcement. OK click records acknowledgement;
     closing without OK leaves the version unrecorded so the dialog
     fires again next launch. -->
<WhatsNewDialog
  bind:open={showWhatsNewDialog}
  onAcknowledge={acknowledgeWhatsNew}
/>

<!-- Certificate TOFU Dialog (for background sync cert errors) -->
<CertificateDialog
  bind:open={showCertDialog}
  certificate={pendingCertificate}
  onAcceptOnce={handleBgCertAcceptOnce}
  onAcceptPermanently={handleBgCertAcceptPermanently}
  onDecline={handleBgCertDecline}
/>

<!-- Flatpak Filesystem Permission Dialog -->
<AlertDialog.Root bind:open={showFlatpakFsDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>{$_('attachment.flatpakOpenTitle')}</AlertDialog.Title>
      <AlertDialog.Description>
        <p class="mb-3">{flatpakFsDialogContext === 'saveAll' ? $_('attachment.flatpakSaveAllDescription') : $_('attachment.flatpakOpenDescription')}</p>
        <pre class="mb-3 rounded bg-muted p-2 text-sm overflow-x-auto"><code>flatpak override --user --filesystem=home io.github.hkdb.Aerion</code></pre>
        <p class="mb-3 text-sm text-destructive">{$_('attachment.flatpakOpenSecurityWarning')}</p>
        <p class="text-sm text-muted-foreground">{flatpakFsDialogContext === 'saveAll' ? $_('attachment.flatpakSaveAllAlternative') : $_('attachment.flatpakOpenAlternative')}</p>
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Action onclick={() => showFlatpakFsDialog = false}>{$_('common.ok')}</AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
