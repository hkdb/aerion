<script lang="ts">
  /**
   * Command launcher: a centered overlay with one input. Rows change with the
   * text: commands, accounts, folders (inside an account scope), local search
   * hits, and an explicit server search (Ctrl+Enter) that streams results in.
   *
   * Scope chips: Tab on an account → [ Account ], Tab on a folder → [ Account ›
   * Folder ]; "@token" is the typed shortcut for the account chip. Backspace on
   * an empty input pops one chip level.
   *
   * Everything this component does to the app goes through the callbacks in
   * its props; it holds no app state of its own.
   */
  import { untrack } from 'svelte'
  import { Command } from 'bits-ui'
  import Icon from '@iconify/svelte'
  import { _ } from '$lib/i18n'
  import * as Dialog from '$lib/components/ui/dialog'
  import { accountStore } from '$lib/stores/accounts.svelte'
  import { getMessageListDensity } from '$lib/stores/settings.svelte'
  import { closeLauncher } from '$lib/stores/launcher.svelte'
  import { dialogGuardOpen, dialogGuardClose } from '$lib/stores/dialogGuard'
  import { matches, bindings } from '$lib/keyboard/keymap'
  import { formatChord } from '$lib/keyboard/chord'
  import { bestScore, fuzzyScore, parseInput } from '$lib/launcher/matching'
  import { formatRelativeDate } from '$lib/utils/date'
  import { SearchAllMail, StartServerSearch, CancelServerSearch, FetchServerMessage, GetMessage } from '../../../../wailsjs/go/app/App'
  import { EventsOn, EventsOff } from '../../../../wailsjs/runtime/runtime'
  import type { folder, message, sync } from '../../../../wailsjs/go/models'

  /** Payload of the "search:server" event (internal/sync.ServerSearchEvent). Event
   *  payloads are not part of the generated bindings, so the shape lives here. */
  interface ServerSearchEvent {
    searchId: string
    accountId?: string
    accountName?: string
    folderId?: string
    folderName?: string
    results?: sync.IMAPSearchResult[]
    totalCount: number
    error?: string
    done: number
    total: number
    finished: boolean
  }

  interface Props {
    onOpenSettings: () => void
    onCompose: () => void
    onSelectUnifiedInbox: () => void
    onSelectAccountInbox: (accountId: string, inbox: folder.Folder) => void
    onSelectFolder: (accountId: string, f: folder.Folder) => void
    onOpenConversation: (accountId: string, folderId: string, threadId: string) => void
  }
  let { onOpenSettings, onCompose, onSelectUnifiedInbox, onSelectAccountInbox, onSelectFolder, onOpenConversation }: Props = $props()

  // ---- density -------------------------------------------------------------
  // Text and padding follow the message-list density setting (the launcher's
  // original sizing is the compact step); the dialog footprint itself stays
  // at the large size so the palette does not shrink with the content. Row
  // padding/gap and kbd chips scale through the data-density attribute (see
  // the styles at the bottom); everything else through these classes.
  const density = $derived(getMessageListDensity())
  const D = {
    input: { micro: 'h-11 px-4 text-xs', compact: 'h-14 px-5 text-sm', standard: 'h-16 px-6 text-base', large: 'h-[4.5rem] px-7 text-lg' },
    list: { micro: 'px-2 py-1.5 text-xs', compact: 'px-3 py-2 text-sm', standard: 'px-4 py-3 text-base', large: 'px-5 py-4 text-lg' },
    heading: { micro: 'px-2 pt-2 pb-1 text-[10px]', compact: 'px-3 pt-3 pb-1.5 text-[11px]', standard: 'px-4 pt-4 pb-2 text-xs', large: 'px-5 pt-5 pb-2.5 text-sm' },
    sub: { micro: 'px-2 text-[10px]', compact: 'px-3 text-xs', standard: 'px-4 text-sm', large: 'px-5 text-base' },
    icon: { micro: 'w-3.5 h-3.5', compact: 'w-4 h-4', standard: 'w-5 h-5', large: 'w-6 h-6' },
    dot: { micro: 'w-2 h-2', compact: 'w-2.5 h-2.5', standard: 'w-3 h-3', large: 'w-3.5 h-3.5' },
    secondary: { micro: 'text-[10px]', compact: 'text-xs', standard: 'text-sm', large: 'text-base' },
    footer: { micro: 'px-4 py-2 text-[10px]', compact: 'px-5 py-3 text-[11px]', standard: 'px-6 py-3.5 text-xs', large: 'px-7 py-4 text-sm' },
    // The results region scrolls on its own below the fixed command/account/folder rows.
    results: { micro: 'max-h-[44vh]', compact: 'max-h-[46vh]', standard: 'max-h-[48vh]', large: 'max-h-[50vh]' },
  } as const
  const headingClass = $derived(`${D.heading[density]} font-medium uppercase tracking-wide text-muted-foreground`)
  const iconClass = $derived(`${D.icon[density]} text-muted-foreground`)

  // ---- input and scope -----------------------------------------------------
  let raw = $state('')
  let highlighted = $state('') // Command.Root value = the highlighted item's value
  let scopeAccountId = $state<string | null>(null)
  let scopeFolderId = $state<string | null>(null)

  const parsed = $derived(parseInput(raw))
  // With a chip set, "@" has no meaning; the whole input is search text.
  const text = $derived(scopeAccountId ? raw.trim() : parsed.text)
  const atToken = $derived(scopeAccountId ? null : parsed.scopeToken)

  const scopeAccount = $derived(scopeAccountId ? accountStore.getAccount(scopeAccountId) : undefined)
  const scopeFolder = $derived(scopeAccountId && scopeFolderId ? accountStore.getFolder(scopeAccountId, scopeFolderId) : null)
  const scopeLabel = $derived.by(() => {
    if (!scopeAccount) return ''
    if (scopeFolder) return `${scopeAccount.account.name} › ${scopeFolder.name}`
    return scopeAccount.account.name
  })

  // ---- rows ----------------------------------------------------------------
  const commands = $derived([
    { id: 'cmd:settings', icon: 'mdi:cog-outline', label: $_('launcher.cmdSettings'), keywords: $_('launcher.cmdSettingsKeywords'), run: onOpenSettings },
    { id: 'cmd:compose', icon: 'mdi:email-edit-outline', label: $_('launcher.cmdCompose'), keywords: $_('launcher.cmdComposeKeywords'), run: onCompose },
  ])
  const commandRows = $derived.by(() => {
    if (scopeAccountId || atToken !== null) return []
    return commands
      .map(c => ({ ...c, score: bestScore(text, c.label, c.keywords) }))
      .filter(c => c.score > 0)
      .sort((a, b) => b.score - a.score)
  })

  function inboxUnread(acc: { folders: folder.FolderTree[] }): number {
    const inbox = flatten(acc.folders).find(f => f.type === 'inbox')
    return inbox?.unreadCount ?? 0
  }
  function inboxFolder(acc: { folders: folder.FolderTree[] }): folder.Folder | null {
    const all = flatten(acc.folders)
    return all.find(f => f.type === 'inbox') ?? all[0] ?? null
  }
  function flatten(trees: folder.FolderTree[]): folder.Folder[] {
    const out: folder.Folder[] = []
    const walk = (nodes: folder.FolderTree[]) => {
      for (const n of nodes) {
        if (n.folder) out.push(n.folder)
        if (n.children?.length) walk(n.children)
      }
    }
    walk(trees)
    return out
  }

  const accountRows = $derived.by(() => {
    if (scopeAccountId) return []
    const q = atToken ?? text
    return accountStore.accounts
      .map(a => ({ acc: a, score: bestScore(q, a.account.name, a.account.email) }))
      .filter(r => r.score > 0)
      .sort((a, b) => b.score - a.score)
  })
  const showUnified = $derived(!scopeAccountId && atToken === null && (text === '' || fuzzyScore(text, $_('launcher.unifiedInbox')) > 0 || fuzzyScore(text, 'inbox') > 0))

  const folderRows = $derived.by(() => {
    if (!scopeAccount || scopeFolderId) return []
    return flatten(scopeAccount.folders)
      .map(f => ({ f, score: bestScore(text, f.name, f.path) }))
      .filter(r => r.score > 0)
      .sort((a, b) => b.score - a.score)
      .slice(0, 8)
  })

  // ---- local search --------------------------------------------------------
  // One page of PAGE hits per query; "Show more" appends the next page. A page
  // is cheap (same FTS match, LIMIT only trims), so the first page is generous.
  const PAGE = 30
  let hits = $state<message.ConversationSearchResult[]>([])
  let hasMore = $state(false)
  let loadingMore = $state(false)
  let searching = $state(false)
  let searchSeq = 0
  const searchable = $derived(text.length >= 2 && atToken === null)

  $effect(() => {
    const q = text
    const acc = scopeAccountId ?? ''
    const fol = scopeFolderId ?? ''
    if (!searchable) {
      hits = []
      hasMore = false
      searching = false
      return
    }
    const seq = ++searchSeq
    searching = true
    const timer = setTimeout(async () => {
      try {
        const res = await SearchAllMail(acc, fol, q, 0, PAGE)
        if (seq !== searchSeq) return
        pinHighlight()
        hits = res ?? []
        hasMore = hits.length === PAGE
      } catch (err) {
        if (seq === searchSeq) {
          console.error('[launcher] local search failed:', err)
          hits = []
          hasMore = false
        }
      } finally {
        if (seq === searchSeq) searching = false
      }
    }, 150)
    return () => clearTimeout(timer)
  })

  /** Append the next page of local hits; the "Show more" row stays highlighted
   *  so repeated Enter keeps paging. */
  async function loadMore() {
    if (loadingMore || !hasMore || !searchable) return
    const seq = searchSeq
    loadingMore = true
    try {
      const res = await SearchAllMail(scopeAccountId ?? '', scopeFolderId ?? '', text, hits.length, PAGE)
      if (seq !== searchSeq) return // query changed meanwhile
      const page = res ?? []
      // Land on the first new result; an empty page keeps the current row.
      const first = page[0]
      const target = first ? hitValue(first) : highlighted
      pinHighlight(target)
      hits = [...hits, ...page]
      hasMore = page.length === PAGE
      if (first) {
        highlighted = target
        revealRow(target)
      }
    } catch (err) {
      console.error('[launcher] load more failed:', err)
    } finally {
      loadingMore = false
    }
  }

  // ---- server search -------------------------------------------------------
  interface ServerGroup { key: string; accountName: string; folderName: string; results: sync.IMAPSearchResult[]; error: string }
  let serverRunId = $state<string | null>(null) // 'pending' until the backend returns the real id
  let serverKey = $state('') // scope+text the current run was started for
  let serverDone = $state(0)
  let serverTotal = $state(0)
  let serverFinished = $state(false)
  let serverGroups = $state<ServerGroup[]>([])
  let fetchingUid = $state<number | null>(null)
  const serverHits = $derived(serverGroups.reduce((n, g) => n + g.results.length, 0))

  function resetServer() {
    if (serverRunId && !serverFinished) {
      CancelServerSearch().catch(() => {})
    }
    serverRunId = null
    serverDone = 0
    serverTotal = 0
    serverFinished = false
    serverGroups = []
  }

  const currentServerKey = $derived(`${scopeAccountId ?? ''}|${scopeFolderId ?? ''}|${text}`)

  async function startServerSearch() {
    if (!searchable) return
    resetServer()
    // Show the group and spinner immediately; events match on the real id.
    serverKey = currentServerKey
    serverRunId = 'pending'
    try {
      const id = await StartServerSearch(scopeAccountId ?? '', scopeFolderId ?? '', text)
      if (serverRunId !== 'pending') return // reset while in flight
      serverRunId = id
    } catch (err) {
      console.error('[launcher] server search failed to start:', err)
      serverRunId = null
    }
  }

  function handleServerEvent(ev: ServerSearchEvent) {
    if (!serverRunId || ev.searchId !== serverRunId) return
    serverDone = ev.done
    serverTotal = ev.total
    if (ev.finished) {
      serverFinished = true
      return
    }
    if ((!ev.results || ev.results.length === 0) && !ev.error) return
    pinHighlight()
    serverGroups = [
      ...serverGroups,
      { key: `${ev.accountId}/${ev.folderId}`, accountName: ev.accountName ?? '', folderName: ev.folderName ?? '', results: ev.results ?? [], error: ev.error ?? '' },
    ]
  }

  // Typing or re-scoping invalidates a server run (its query no longer
  // matches). Only the key is tracked: resetServer reads run state that this
  // effect must not depend on, or starting a run would cancel itself.
  $effect(() => {
    const key = currentServerKey
    untrack(() => {
      if (serverRunId && serverKey !== key) resetServer()
    })
  })

  // ---- actions -------------------------------------------------------------
  function finish(action: () => void) {
    closeLauncher()
    action()
  }

  function setAccountScope(accountId: string) {
    scopeAccountId = accountId
    scopeFolderId = null
    raw = ''
  }
  function setFolderScope(f: folder.Folder) {
    scopeFolderId = f.id
    raw = ''
  }
  function popScope() {
    if (scopeFolderId) {
      scopeFolderId = null
      return
    }
    scopeAccountId = null
  }

  async function openHit(hit: message.ConversationSearchResult) {
    const accountId = hit.accountId
    const folderId = hit.folderId
    if (!accountId || !folderId) return
    finish(() => onOpenConversation(accountId, folderId, hit.threadId))
  }

  async function openServerHit(r: sync.IMAPSearchResult) {
    try {
      fetchingUid = r.uid
      const msg = r.isLocal && r.messageId
        ? await GetMessage(r.messageId)
        : await FetchServerMessage(r.accountId, r.folderId, r.uid)
      const threadId = msg?.threadId || msg?.id
      if (!threadId) return
      finish(() => onOpenConversation(r.accountId, r.folderId, threadId))
    } catch (err) {
      console.error('[launcher] failed to open server result:', err)
    } finally {
      fetchingUid = null
    }
  }

  /** Hover highlights a row only on a real pointer movement. bits-ui's own
   *  per-item pointermove selection is disabled (disablePointerSelection):
   *  WebKit fires synthetic mouse moves after scroll/layout changes under an
   *  idle cursor, which let whatever row sat under the mouse steal a
   *  keyboard-driven highlight. */
  function hoverSelect(node: HTMLElement) {
    let lastX = NaN
    let lastY = NaN
    const onMove = (e: PointerEvent) => {
      const row = (e.target as HTMLElement | null)?.closest('[data-command-item]') as HTMLElement | null
      const value = row?.dataset.value
      const same = e.clientX === lastX && e.clientY === lastY
      if (same) return
      lastX = e.clientX
      lastY = e.clientY
      if (value && value !== highlighted) {
        clearPin()
        highlighted = value
      }
    }
    const onLeave = () => { lastX = NaN; lastY = NaN }
    node.addEventListener('pointermove', onMove)
    node.addEventListener('pointerleave', onLeave)
    return () => {
      node.removeEventListener('pointermove', onMove)
      node.removeEventListener('pointerleave', onLeave)
    }
  }

  /** Find a row by its bits-ui value in the LIVE document. Not via a bound
   *  list ref: bits-ui re-keys the Command.List element when the search goes
   *  from empty to non-empty, and its ref keeps pointing at the detached old
   *  node (useRefById only re-resolves when the id changes). */
  function findRow(value: string): Element | null {
    return document.querySelector(`[data-command-item][data-value="${CSS.escape(value)}"]`)
  }

  /** bits-ui re-selects the first row whenever items mount, after a chain of
   *  ticks of its own. Instead of racing it, pin the user's row around every
   *  programmatic list change and veto bits-ui's change in onValueChange while
   *  the pin is live. User navigation (keys, real hover) clears the pin. */
  let pin: { value: string; until: number } | null = null
  const PIN_MS = 800

  function pinHighlight(value: string = highlighted) {
    if (!value) return
    pin = { value, until: performance.now() + PIN_MS }
  }

  /** bits-ui scrolls only on its own value changes; programmatic ones need this. */
  function revealRow(value: string) {
    requestAnimationFrame(() => {
      findRow(value)?.scrollIntoView({ block: 'nearest' })
    })
  }

  function hitValue(h: message.ConversationSearchResult): string {
    return `hit:${h.accountId}/${h.folderId}/${h.threadId}`
  }
  function clearPin() {
    pin = null
  }
  function onRootValueChange(v: string) {
    const p = pin
    if (!p || v === p.value) return
    if (performance.now() > p.until) {
      pin = null
      return
    }
    const still = findRow(p.value)
    if (!still) {
      // The pinned row is momentarily unmounted (bits-ui treats that as
      // "selection lost" and picks the first row). Keep the pin and re-assert
      // as soon as the row is back, giving up only when the pin expires.
      const retry = () => {
        if (pin !== p) return
        if (performance.now() > p.until) {
          pin = null
          return
        }
        if (findRow(p.value)) {
          if (highlighted !== p.value) highlighted = p.value
          revealRow(p.value)
          return
        }
        requestAnimationFrame(retry)
      }
      requestAnimationFrame(retry)
      return
    }
    queueMicrotask(() => {
      if (pin !== p || highlighted === p.value) return
      highlighted = p.value
      revealRow(p.value)
    })
  }

  /** Every key the launcher acts on is a rebindable action (keybindings.toml
   *  [launcher]); the root's own arrow handling stays for the stock arrows. */
  function handleInputKeydown(e: KeyboardEvent) {
    const swallow = () => { e.preventDefault(); e.stopPropagation() }
    if (matches('global.command_palette', e)) {
      swallow()
      closeLauncher()
      return
    }
    if (matches('launcher.next', e) || matches('launcher.prev', e)) {
      const key = matches('launcher.next', e) ? 'ArrowDown' : 'ArrowUp'
      clearPin() // the user is steering; a pending list change must not snap back
      if (e.key === key) return // the stock arrow: let bits-ui handle it natively
      swallow()
      e.currentTarget?.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }))
      return
    }
    if (matches('launcher.scope', e)) {
      swallow()
      if (highlighted.startsWith('acct:')) {
        setAccountScope(highlighted.slice('acct:'.length))
        return
      }
      if (highlighted.startsWith('folder:')) {
        const f = folderRows.find(r => `folder:${r.f.id}` === highlighted)?.f
        if (f) setFolderScope(f)
      }
      return
    }
    if (matches('launcher.server_search', e)) {
      swallow()
      void startServerSearch()
      return
    }
    if (matches('launcher.back', e) && raw === '' && scopeAccountId) {
      swallow()
      popScope()
    }
  }

  /** Human-readable chords for the footer, reflecting any rebinding. */
  function hint(id: string): string {
    const parts = bindings(id).map(c => formatChord(c).replace(/^ArrowDown$/, '↓').replace(/^ArrowUp$/, '↑').replace(/Enter$/, '↵').replace(/^Tab$/, '⇥').replace(/^Backspace$/, '⌫').replace(/^Escape$/, 'esc'))
    return parts.join(' / ').toLowerCase()
  }

  // Global shortcuts stay quiet while the launcher owns the keyboard.
  $effect(() => {
    dialogGuardOpen()
    EventsOn('search:server', handleServerEvent)
    return () => {
      dialogGuardClose()
      EventsOff('search:server')
      if (serverRunId && !serverFinished) CancelServerSearch().catch(() => {})
    }
  })

  function hitDate(d: unknown): string {
    if (!d) return ''
    const date = d instanceof Date ? d : new Date(String(d))
    return isNaN(date.getTime()) ? '' : formatRelativeDate(date)
  }
</script>

<Dialog.Root open={true} onOpenChange={(v) => { if (!v) closeLauncher() }}>
  <Dialog.Content class="max-w-3xl p-0 gap-0 overflow-hidden rounded-xl shadow-2xl" overlayClass="bg-black/50" preventCloseAutoFocus>
    <Command.Root
      shouldFilter={false}
      disablePointerSelection
      loop
      bind:value={highlighted}
      onValueChange={onRootValueChange}
      label={$_('launcher.placeholder')}
      class="flex flex-col min-w-0"
      data-density={density}
    >
      <!-- Input row with scope chip -->
      <div class="flex items-center gap-2 border-b {D.input[density]}">
        <Icon icon="mdi:chevron-right" class="{D.icon[density]} text-muted-foreground shrink-0" />
        {#if scopeAccount}
          <button
            type="button"
            class="flex items-center gap-1 rounded-md bg-accent px-2 py-0.5 {D.secondary[density]} text-accent-foreground shrink-0 max-w-[40%] truncate"
            onclick={popScope}
            title={$_('launcher.hintBack')}
          >
            <span class="truncate">{scopeLabel}</span>
            <Icon icon="mdi:backspace-outline" class="w-3.5 h-3.5 opacity-70" />
          </button>
        {/if}
        <Command.Input
          bind:value={raw}
          placeholder={$_('launcher.placeholder')}
          autofocus
          class="flex-1 h-full bg-transparent outline-none placeholder:text-muted-foreground"
          onkeydown={handleInputKeydown}
        />
        {#if searching}
          <Icon icon="mdi:loading" class="{D.icon[density]} animate-spin text-muted-foreground shrink-0" />
        {/if}
      </div>

      <Command.List class="{D.list[density]} overflow-hidden" {@attach hoverSelect}>
        {#if commandRows.length > 0}
          <Command.Group>
            <Command.GroupHeading class={headingClass}>{$_('launcher.commands')}</Command.GroupHeading>
            <Command.GroupItems>
              {#each commandRows as c (c.id)}
                <Command.Item value={c.id} onSelect={() => finish(c.run)} class="launcher-row">
                  <Icon icon={c.icon} class={iconClass} />
                  <span class="flex-1 truncate">{c.label}</span>
                  <kbd class="launcher-kbd">↵</kbd>
                </Command.Item>
              {/each}
            </Command.GroupItems>
          </Command.Group>
        {/if}

        {#if accountRows.length > 0 || showUnified}
          <Command.Group>
            <Command.GroupHeading class={headingClass}>{$_('launcher.accounts')}</Command.GroupHeading>
            <Command.GroupItems>
              {#each accountRows as r (r.acc.account.id)}
                {@const unread = inboxUnread(r.acc)}
                <Command.Item
                  value={`acct:${r.acc.account.id}`}
                  onSelect={() => { const f = inboxFolder(r.acc); if (f) finish(() => onSelectAccountInbox(r.acc.account.id, f)) }}
                  class="launcher-row"
                >
                  <span class="{D.dot[density]} rounded-full shrink-0" style="background: {r.acc.account.color || 'hsl(var(--primary))'}"></span>
                  <span class="truncate">{r.acc.account.name}</span>
                  <span class="truncate text-muted-foreground {D.secondary[density]} flex-1">{r.acc.account.email}</span>
                  {#if unread > 0}<span class="{D.secondary[density]} text-muted-foreground">{$_('launcher.unread', { values: { count: unread } })}</span>{/if}
                  <kbd class="launcher-kbd">⇥</kbd>
                </Command.Item>
              {/each}
              {#if showUnified}
                <Command.Item value="unified" onSelect={() => finish(onSelectUnifiedInbox)} class="launcher-row">
                  <Icon icon="mdi:inbox-multiple-outline" class={iconClass} />
                  <span class="flex-1 truncate">{$_('launcher.unifiedInbox')}</span>
                  <kbd class="launcher-kbd">↵</kbd>
                </Command.Item>
              {/if}
            </Command.GroupItems>
          </Command.Group>
        {/if}

        {#if folderRows.length > 0}
          <Command.Group>
            <Command.GroupHeading class={headingClass}>{$_('launcher.folders')}</Command.GroupHeading>
            <Command.GroupItems>
              {#each folderRows as r (r.f.id)}
                <Command.Item value={`folder:${r.f.id}`} onSelect={() => finish(() => onSelectFolder(scopeAccountId!, r.f))} class="launcher-row">
                  <Icon icon="mdi:folder-outline" class={iconClass} />
                  <span class="flex-1 truncate">{r.f.path || r.f.name}</span>
                  {#if r.f.unreadCount > 0}<span class="{D.secondary[density]} text-muted-foreground">{r.f.unreadCount}</span>{/if}
                  <kbd class="launcher-kbd">⇥</kbd>
                </Command.Item>
              {/each}
            </Command.GroupItems>
          </Command.Group>
        {/if}

        {#if searchable}
        <!-- Results scroll on their own so the rows above stay in place -->
        <div class="{D.results[density]} overflow-y-auto">
          <Command.Group>
            <Command.GroupHeading class="{headingClass} sticky top-0 z-10 bg-background">{$_('launcher.resultsLocal')}{#if hits.length > 0} ({hits.length}{#if hasMore}+{/if}){/if}</Command.GroupHeading>
            <Command.GroupItems>
              <Command.Item value="server-search" onSelect={() => startServerSearch()} class="launcher-row">
                <Icon icon="mdi:cloud-search-outline" class={iconClass} />
                <span class="flex-1 truncate">
                  {#if scopeLabel}{$_('launcher.serverSearchIn', { values: { scope: scopeLabel } })}{:else}{$_('launcher.serverSearchEverywhere')}{/if}
                </span>
                <kbd class="launcher-kbd">{hint('launcher.server_search')}</kbd>
              </Command.Item>
              {#each hits as h (`${h.accountId}/${h.folderId}/${h.threadId}`)}
                <Command.Item value={`hit:${h.accountId}/${h.folderId}/${h.threadId}`} onSelect={() => openHit(h)} class="launcher-row">
                  <span class="{D.dot[density]} rounded-full shrink-0 self-start mt-[0.45em]" style="background: {h.accountColor || 'hsl(var(--primary))'}"></span>
                  <div class="flex-1 min-w-0 flex flex-col gap-0.5">
                    <div class="flex items-center gap-2 min-w-0">
                      <span class="truncate {D.secondary[density]} text-muted-foreground max-w-[18%]">{h.accountName}</span>
                      <span class="truncate max-w-[28%]">{h.participants?.[0]?.name || h.participants?.[0]?.email || ''}</span>
                      <span class="truncate flex-1">{h.subject || $_('messageList.noSubject')}</span>
                      <span class="truncate {D.secondary[density]} text-muted-foreground max-w-[18%]">{h.folderName}</span>
                      <span class="{D.secondary[density]} text-muted-foreground shrink-0">{hitDate(h.latestDate)}</span>
                    </div>
                    {#if h.snippet}
                      <div class="truncate {D.secondary[density]} text-muted-foreground">{h.snippet}</div>
                    {/if}
                  </div>
                </Command.Item>
              {/each}
              <div class="{D.sub[density]} py-2 text-muted-foreground" hidden={searching || hits.length > 0}>{$_('launcher.noLocalResults')}</div>
              <!-- Always mounted: unmounting the highlighted row makes bits-ui
                   treat the selection as lost and jump to the first row.
                   Hidden + disabled when there is no further page, which also
                   keeps it out of arrow navigation. -->
              <Command.Item value="show-more" disabled={!hasMore} onSelect={() => loadMore()} class="launcher-row {hasMore ? '' : 'hidden'}">
                {#if loadingMore}
                  <Icon icon="mdi:loading" class="{D.icon[density]} animate-spin text-muted-foreground" />
                {:else}
                  <Icon icon="mdi:chevron-double-down" class={iconClass} />
                {/if}
                <span class="flex-1 truncate text-muted-foreground">{$_('launcher.showMore', { values: { count: PAGE } })}</span>
                <kbd class="launcher-kbd">↵</kbd>
              </Command.Item>
            </Command.GroupItems>
          </Command.Group>

        {#if serverRunId}
          <Command.Group>
            <Command.GroupHeading class="{headingClass} flex items-center gap-2 sticky top-0 z-10 bg-background">
              <span>{$_('launcher.resultsServer')}</span>
              <span class="normal-case tracking-normal font-normal">· {$_('launcher.serverProgress', { values: { done: serverDone, total: serverTotal, hits: serverHits } })}</span>
              {#if !serverFinished}<Icon icon="mdi:loading" class="w-3 h-3 animate-spin" />{/if}
            </Command.GroupHeading>
            <Command.GroupItems>
              {#each serverGroups as g (g.key)}
                <div class="{D.sub[density]} pt-2 pb-0.5 text-muted-foreground truncate">{g.accountName} › {g.folderName}{#if g.error} · {$_('launcher.serverFolderFailed')}{/if}</div>
                {#each g.results as r (`${g.key}/${r.uid}`)}
                  <Command.Item value={`srv:${g.key}/${r.uid}`} onSelect={() => openServerHit(r)} class="launcher-row">
                    {#if fetchingUid === r.uid}
                      <Icon icon="mdi:loading" class="{D.icon[density]} animate-spin text-muted-foreground self-start mt-[0.15em]" />
                    {:else}
                      <Icon icon={r.isLocal ? 'mdi:email-outline' : 'mdi:cloud-download-outline'} class="{iconClass} self-start mt-[0.15em]" />
                    {/if}
                    <div class="flex-1 min-w-0 flex flex-col gap-0.5">
                      <div class="flex items-center gap-2 min-w-0">
                        <span class="truncate max-w-[30%]">{r.fromName || r.fromEmail}</span>
                        <span class="truncate flex-1">{r.subject || $_('messageList.noSubject')}</span>
                        <span class="{D.secondary[density]} text-muted-foreground shrink-0">{hitDate(r.date)}</span>
                      </div>
                      {#if r.snippet}
                        <div class="truncate {D.secondary[density]} text-muted-foreground">{r.snippet}</div>
                      {/if}
                    </div>
                  </Command.Item>
                {/each}
              {/each}
              {#if serverFinished && serverHits === 0}
                <div class="{D.sub[density]} py-2 text-muted-foreground">{$_('launcher.noServerResults')}</div>
              {/if}
            </Command.GroupItems>
          </Command.Group>
        {/if}
        </div>
        {/if}
      </Command.List>

      <div class="flex flex-wrap items-center gap-x-4 gap-y-1 border-t {D.footer[density]} text-muted-foreground">
        <span><kbd class="launcher-kbd">{hint('launcher.prev')} · {hint('launcher.next')}</kbd> {$_('launcher.hintNavigate')}</span>
        <span><kbd class="launcher-kbd">↵</kbd> {$_('launcher.hintOpen')}</span>
        {#if scopeAccountId}
          <span><kbd class="launcher-kbd">{hint('launcher.back')}</kbd> {$_('launcher.hintBack')}</span>
        {:else}
          <span><kbd class="launcher-kbd">{hint('launcher.scope')}</kbd> {$_('launcher.hintScope')}</span>
        {/if}
        <span><kbd class="launcher-kbd">{hint('launcher.server_search')}</kbd> {$_('launcher.hintServer')}</span>
        <span class="ml-auto"><kbd class="launcher-kbd">esc</kbd> {$_('launcher.hintClose')}</span>
      </div>
    </Command.Root>
  </Dialog.Content>
</Dialog.Root>

<style>
  :global(.launcher-row) {
    display: flex;
    align-items: center;
    gap: 0.625rem;
    padding: 0.6rem 0.75rem;
    border-radius: 0.5rem;
    cursor: pointer;
    user-select: none;
  }
  :global(.launcher-row[data-selected]) {
    background: hsl(var(--accent));
    color: hsl(var(--accent-foreground));
  }
  :global(.launcher-kbd) {
    font-family: inherit;
    font-size: 10px;
    line-height: 1;
    padding: 2px 5px;
    border-radius: 4px;
    border: 1px solid hsl(var(--border));
    color: hsl(var(--muted-foreground));
    background: hsl(var(--muted));
    white-space: nowrap;
  }
  /* Density steps (compact is the base above). */
  :global([data-density="micro"] .launcher-row) { gap: 0.5rem; padding: 0.45rem 0.6rem; border-radius: 0.375rem; }
  :global([data-density="micro"] .launcher-kbd) { font-size: 9px; padding: 1px 4px; }
  :global([data-density="standard"] .launcher-row) { gap: 0.75rem; padding: 0.75rem 1rem; }
  :global([data-density="standard"] .launcher-kbd) { font-size: 11px; padding: 2px 6px; }
  :global([data-density="large"] .launcher-row) { gap: 1rem; padding: 0.9rem 1.25rem; border-radius: 0.625rem; }
  :global([data-density="large"] .launcher-kbd) { font-size: 12px; padding: 3px 7px; }
</style>
