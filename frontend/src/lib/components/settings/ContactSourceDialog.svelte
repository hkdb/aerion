<script lang="ts">
  import Icon from '@iconify/svelte'
  import * as Dialog from '$lib/components/ui/dialog'
  import * as Select from '$lib/components/ui/select'
  import * as Tabs from '$lib/components/ui/tabs'
  import { Label } from '$lib/components/ui/label'
  import { Input } from '$lib/components/ui/input'
  import { Button } from '$lib/components/ui/button'
  import { addToast } from '$lib/stores/toast'
  import { _ } from '$lib/i18n'
  import { contactSourcesStore, type LinkedAccountInfo } from '$lib/stores/contactSources.svelte'
  // @ts-ignore - wailsjs runtime
  import { EventsOn, EventsOff } from '../../../../wailsjs/runtime/runtime'
  // @ts-ignore - wailsjs path
  import {
    DiscoverCardDAVAddressbooks,
    DiscoverCardDAVAddressbooksOAuth,
    GetCustomOAuthAccounts,
    AddContactSource,
    UpdateContactSource,
    GetSourceAddressbooks,
  } from '../../../../wailsjs/go/app/App.js'
  // @ts-ignore - wailsjs path
  import type { carddav } from '../../../../wailsjs/go/models'

  interface Props {
    open?: boolean
    editSource?: carddav.Source | null
    onClose?: () => void
  }

  let {
    open = $bindable(false),
    editSource = null,
    onClose,
  }: Props = $props()

  // Source type selection
  type SourceType = 'carddav' | 'google' | 'microsoft'
  let sourceType = $state<SourceType>('carddav')

  // CardDAV form state
  let name = $state('')
  let url = $state('')
  let username = $state('')
  let password = $state('')
  let syncInterval = $state(60)

  // CardDAV authentication method: Basic password, or reuse a custom-OAuth mail
  // account's bearer token (unified-grant servers like Stalwart).
  let cardDavAuthMethod = $state<'password' | 'oauth'>('password')
  let customOAuthAccounts = $state<LinkedAccountInfo[]>([])
  let selectedCustomAccountId = $state<string>('')
  let loadingCustomAccounts = $state(false)
  const cardDavIsOAuth = $derived(cardDavAuthMethod === 'oauth')


  // Discovery state
  let discovering = $state(false)
  let discoveredAddressbooks = $state<carddav.AddressbookInfo[]>([])
  let selectedAddressbooks = $state<Set<string>>(new Set())
  let discoveryError = $state<string | null>(null)
  let hasDiscovered = $state(false)

  // OAuth state
  let linkedAccounts = $state<LinkedAccountInfo[]>([])
  let selectedAccountId = $state<string>('')
  let loadingAccounts = $state(false)
  let oauthInProgress = $state(false)
  let oauthEmail = $state<string>('')

  // Save state
  let saving = $state(false)

  // Sync interval options (value is string for Select component)
  const syncIntervalOptions = $derived([
    { value: '0', label: $_('contactSource.manualOnly') },
    { value: '15', label: $_('contactSource.every15Min') },
    { value: '30', label: $_('contactSource.every30Min') },
    { value: '60', label: $_('contactSource.everyHour') },
    { value: '120', label: $_('contactSource.every2Hours') },
    { value: '360', label: $_('contactSource.every6Hours') },
    { value: '1440', label: $_('contactSource.daily') },
  ])

  // Convert between number state and string Select value
  let syncIntervalStr = $derived(String(syncInterval))

  function getSyncIntervalLabel(value: number): string {
    return syncIntervalOptions.find(opt => opt.value === String(value))?.label || $_('contactSource.minutesFallback', { values: { value } })
  }

  function handleSyncIntervalChange(value: string) {
    syncInterval = parseInt(value, 10)
  }

  // Computed: is editing an OAuth source
  let isEditingOAuthSource = $derived(
    editSource && (editSource.type === 'google' || editSource.type === 'microsoft')
  )

  // Load linked accounts when switching to OAuth tabs
  async function loadLinkedAccounts() {
    loadingAccounts = true
    try {
      linkedAccounts = await contactSourcesStore.getLinkedAccounts()
    } finally {
      loadingAccounts = false
    }
  }

  // Load custom-OAuth mail accounts (provider "custom") whose token can back a
  // CardDAV source on the same unified server.
  async function loadCustomOAuthAccounts() {
    loadingCustomAccounts = true
    try {
      customOAuthAccounts = (await GetCustomOAuthAccounts()) || []
    } catch (err) {
      console.error('Failed to load custom OAuth accounts:', err)
      customOAuthAccounts = []
    } finally {
      loadingCustomAccounts = false
    }
  }

  // Switch CardDAV auth method, resetting discovery (different auth → re-discover).
  function setCardDavAuth(method: 'password' | 'oauth') {
    if (cardDavAuthMethod === method) return
    cardDavAuthMethod = method
    hasDiscovered = false
    discoveredAddressbooks = []
    selectedAddressbooks = new Set()
    discoveryError = null
  }

  // Get available accounts for the selected provider (not already linked)
  let availableAccounts = $derived(
    linkedAccounts.filter(acc => acc.provider === sourceType && !acc.isLinked)
  )

  // Load existing source data when editing
  $effect(() => {
    if (open && editSource) {
      name = editSource.name || ''
      url = editSource.url || ''
      username = editSource.username || ''
      password = '' // Don't load password
      syncInterval = editSource.sync_interval || 60
      hasDiscovered = false
      discoveredAddressbooks = []
      selectedAddressbooks = new Set()
      discoveryError = null
      sourceType = editSource.type as SourceType || 'carddav'

      // Load existing addressbooks for CardDAV
      if (editSource.type === 'carddav') {
        loadExistingAddressbooks()
      }

      // CardDAV edit: account-linked sources authenticate via OAuth.
      cardDavAuthMethod = editSource.account_id ? 'oauth' : 'password'
      selectedCustomAccountId = editSource.account_id || ''
      loadCustomOAuthAccounts()
    } else if (open && !editSource) {
      // Reset for new source.
      name = ''
      url = ''
      username = ''
      password = ''
      syncInterval = 60
      hasDiscovered = false
      discoveredAddressbooks = []
      selectedAddressbooks = new Set()
      discoveryError = null
      sourceType = 'carddav'
      selectedAccountId = ''
      oauthInProgress = false
      oauthEmail = ''
      cardDavAuthMethod = 'password'
      selectedCustomAccountId = ''

      // Linked accounts power Google/MS tabs; custom-OAuth accounts power the
      // CardDAV "OAuth account" option.
      loadLinkedAccounts()
      loadCustomOAuthAccounts()
    }
  })

  // Set up OAuth event listeners
  $effect(() => {
    if (open) {
      // Listen for OAuth started — captures the auth URL so the user can copy
      // it as a fallback if the browser doesn't open automatically.
      EventsOn('contact-source-oauth:started', (data: { provider: string; authURL?: string }) => {
        oauthAuthURL = data.authURL ?? null
      })

      // Listen for OAuth success
      EventsOn('contact-source-oauth:success', (data: { provider: string; email: string }) => {
        oauthInProgress = false
        oauthAuthURL = null
        oauthEmail = data.email
        if (!name) {
          name = `${data.provider === 'google' ? 'Google' : 'Microsoft'} Contacts (${data.email})`
        }
      })

      // Listen for OAuth error
      EventsOn('contact-source-oauth:error', (data: { error: string }) => {
        oauthInProgress = false
        oauthAuthURL = null
        console.error('OAuth failed:', data.error)
        addToast({ type: 'error', message: $_('toast.oauthFailed') })
      })

      // Listen for OAuth cancelled
      EventsOn('contact-source-oauth:cancelled', () => {
        oauthInProgress = false
        oauthAuthURL = null
      })

      return () => {
        EventsOff('contact-source-oauth:started')
        EventsOff('contact-source-oauth:success')
        EventsOff('contact-source-oauth:error')
        EventsOff('contact-source-oauth:cancelled')
      }
    }
  })

  // Copy-link fallback for OAuth waiting state
  let oauthAuthURL = $state<string | null>(null)
  let oauthLinkCopied = $state(false)
  let oauthCopiedResetTimer: ReturnType<typeof setTimeout> | null = null
  async function handleCopyOAuthLink() {
    if (!oauthAuthURL) return
    try {
      await navigator.clipboard.writeText(oauthAuthURL)
      oauthLinkCopied = true
      if (oauthCopiedResetTimer) clearTimeout(oauthCopiedResetTimer)
      oauthCopiedResetTimer = setTimeout(() => { oauthLinkCopied = false }, 1500)
    } catch {
      addToast({ type: 'error', message: $_('viewer.failedToCopy') })
    }
  }

  async function loadExistingAddressbooks() {
    if (!editSource) return
    try {
      const addressbooks = await GetSourceAddressbooks(editSource.id)
      if (addressbooks) {
        // Convert to AddressbookInfo format
        discoveredAddressbooks = addressbooks.map((ab: carddav.Addressbook) => ({
          path: ab.path,
          name: ab.name,
          description: '',
        }))
        // Select all enabled ones
        selectedAddressbooks = new Set(
          addressbooks
            .filter((ab: carddav.Addressbook) => ab.enabled)
            .map((ab: carddav.Addressbook) => ab.path)
        )
        hasDiscovered = true
      }
    } catch (err) {
      console.error('Failed to load addressbooks:', err)
    }
  }

  async function handleDiscover() {
    if (cardDavIsOAuth && (!url || !selectedCustomAccountId)) {
      discoveryError = $_('contactSource.fillUrlAccount')
      return
    }
    if (!cardDavIsOAuth && (!url || !username || !password)) {
      discoveryError = $_('contactSource.fillUrlUserPass')
      return
    }

    discovering = true
    discoveryError = null
    discoveredAddressbooks = []
    selectedAddressbooks = new Set()

    try {
      const addressbooks = cardDavIsOAuth
        ? await DiscoverCardDAVAddressbooksOAuth(url, selectedCustomAccountId)
        : await DiscoverCardDAVAddressbooks(url, username, password)
      if (addressbooks && addressbooks.length > 0) {
        discoveredAddressbooks = addressbooks
        selectedAddressbooks = new Set(addressbooks.map((ab: carddav.AddressbookInfo) => ab.path))
        hasDiscovered = true
        return
      }
      discoveryError = $_('contactSource.noAddressbooksFound')
    } catch (err) {
      console.error('Discovery failed:', err)
      discoveryError = $_('contactSource.discoveryFailed')
    } finally {
      discovering = false
    }
  }

  function toggleAddressbook(path: string) {
    const newSet = new Set(selectedAddressbooks)
    if (newSet.has(path)) {
      newSet.delete(path)
    } else {
      newSet.add(path)
    }
    selectedAddressbooks = newSet
  }

  async function handleStartOAuth() {
    oauthInProgress = true
    try {
      await contactSourcesStore.startOAuthFlow(sourceType)
    } catch (err) {
      oauthInProgress = false
      console.error('Failed to start OAuth:', err)
      addToast({ type: 'error', message: $_('toast.failedToStartOAuth') })
    }
  }

  async function handleSave() {
    saving = true

    try {
      if (sourceType === 'carddav') {
        // CardDAV source — Basic password, or account-linked OAuth bearer.
        if (!name || !url) {
          addToast({ type: 'error', message: $_('toast.fillRequiredFields') })
          return
        }
        if (cardDavIsOAuth && !selectedCustomAccountId) {
          addToast({ type: 'error', message: $_('toast.selectOAuthAccount') })
          return
        }
        if (!cardDavIsOAuth && !username) {
          addToast({ type: 'error', message: $_('toast.fillRequiredFields') })
          return
        }
        if (!cardDavIsOAuth && !editSource && !password) {
          addToast({ type: 'error', message: $_('toast.passwordRequired') })
          return
        }

        if (selectedAddressbooks.size === 0) {
          addToast({ type: 'error', message: $_('toast.selectAddressbook') })
          return
        }

        const config = {
          name,
          type: 'carddav' as const,
          url,
          username: cardDavIsOAuth ? '' : username,
          password: cardDavIsOAuth ? '' : password,
          account_id: cardDavIsOAuth ? selectedCustomAccountId : '',
          enabled: true,
          // New sources default writable=true — Basic and account-linked OAuth
          // alike, now that the bearer write path is wired. Users toggle off
          // later via Contacts extension settings → Write Access (UpdateSource
          // ignores this field on edits).
          writable: true,
          sync_interval: syncInterval,
          enabled_addressbooks: Array.from(selectedAddressbooks),
          // Pass the discovered display names along so the stored rows keep
          // the server's names instead of the path's last segment (#366).
          addressbook_names: Object.fromEntries(
            discoveredAddressbooks
              .filter((ab) => selectedAddressbooks.has(ab.path) && ab.name)
              .map((ab) => [ab.path, ab.name])
          ),
        }

        if (editSource) {
          await UpdateContactSource(editSource.id, config)
          addToast({ type: 'success', message: $_('toast.contactSourceUpdated') })
        }
        if (!editSource) {
          await AddContactSource(config)
          addToast({ type: 'success', message: $_('toast.contactSourceAdded') })
        }
      }
      if (sourceType !== 'carddav') {
        // Google or Microsoft source
        if (editSource && isEditingOAuthSource) {
          // Editing existing OAuth source — name + sync interval only.
          // Writable is managed in Contacts extension settings, not here.
          const config = {
            name,
            type: editSource.type as 'google' | 'microsoft',
            url: '',
            username: '',
            password: '',
            enabled: true,
            // Preserve existing writable; UpdateSource ignores this field
            // anyway but keep the config shape correct.
            writable: !!editSource.writable,
            sync_interval: syncInterval,
            enabled_addressbooks: [],
          }
          await UpdateContactSource(editSource.id, config)
          addToast({ type: 'success', message: $_('toast.contactSourceUpdated') })
        } else if (selectedAccountId) {
          // Link to existing email account
          await contactSourcesStore.linkAccount(selectedAccountId, name, syncInterval)
          addToast({ type: 'success', message: $_('toast.contactSourceLinked') })
        } else if (oauthEmail) {
          // Complete standalone OAuth flow
          await contactSourcesStore.completeOAuthSetup(name, syncInterval)
          addToast({ type: 'success', message: $_('toast.contactSourceCreated') })
        } else {
          addToast({ type: 'error', message: $_('toast.linkAccountOrSignIn') })
          return
        }
      }

      open = false
      onClose?.()
    } catch (err) {
      console.error('Failed to save:', err)
      addToast({ type: 'error', message: $_('toast.failedToSave') })
    } finally {
      saving = false
    }
  }

  function handleCancel() {
    if (oauthInProgress) {
      contactSourcesStore.cancelOAuthFlow()
    }
    open = false
    onClose?.()
  }

  function handleOpenChange(isOpen: boolean) {
    open = isOpen
    if (!isOpen) {
      if (oauthInProgress) {
        contactSourcesStore.cancelOAuthFlow()
      }
      onClose?.()
    }
  }

  function handleTabChange(value: string) {
    sourceType = value as SourceType
    // Reset OAuth state when switching tabs
    selectedAccountId = ''
    oauthEmail = ''
    oauthInProgress = false
  }

  // Check if save is enabled
  let canSave = $derived(() => {
    if (sourceType === 'carddav') {
      return hasDiscovered && selectedAddressbooks.size > 0 && name
    }
    if (editSource && isEditingOAuthSource) {
      return !!name
    }
    return (selectedAccountId || oauthEmail) && name
  })
</script>

<Dialog.Root bind:open onOpenChange={handleOpenChange}>
  <Dialog.Content class="max-w-lg">
    <Dialog.Header>
      <Dialog.Title>{editSource ? $_('contactSource.editSource') : $_('contactSource.addSource')}</Dialog.Title>
      <Dialog.Description>
        {$_('contactSource.description')}
      </Dialog.Description>
    </Dialog.Header>

    {#if !editSource}
      <!-- Source type tabs (only for new sources) -->
      <Tabs.Root value={sourceType} onValueChange={handleTabChange} class="mt-4">
        <Tabs.List class="grid w-full grid-cols-3">
          <Tabs.Trigger value="carddav" class="flex items-center gap-1.5">
            <Icon icon="mdi:card-account-details" class="w-4 h-4" />
            CardDAV
          </Tabs.Trigger>
          <Tabs.Trigger value="google" class="flex items-center gap-1.5">
            <Icon icon="mdi:google" class="w-4 h-4" />
            Google
          </Tabs.Trigger>
          <Tabs.Trigger value="microsoft" class="flex items-center gap-1.5">
            <Icon icon="mdi:microsoft" class="w-4 h-4" />
            Microsoft
          </Tabs.Trigger>
        </Tabs.List>
      </Tabs.Root>
    {/if}

    <!-- Body scroll wrapper. Without max-h + overflow, mobile viewports can't
         reach the footer Save/Cancel. Footer stays outside this div so it
         stays pinned at the bottom regardless of body scroll position. -->
    <div class="space-y-4 py-4 max-h-[70vh] overflow-y-auto pr-1">
      {#if sourceType === 'carddav'}
        <!-- CardDAV Form -->
        <div class="space-y-2">
          <Label for="name">{$_('contactSource.name')}</Label>
          <Input
            id="name"
            bind:value={name}
            placeholder={$_('contactSource.namePlaceholder')}
          />
        </div>

        {#if !editSource}
          <!-- Authentication method -->
          <div class="space-y-2">
            <Label>{$_('contactSource.authentication')}</Label>
            <div class="flex gap-2">
              <Button
                type="button"
                variant={!cardDavIsOAuth ? 'default' : 'outline'}
                size="sm"
                class="flex-1"
                onclick={() => setCardDavAuth('password')}
              >
                <Icon icon="mdi:key" class="w-4 h-4 mr-2" />
                {$_('contactSource.authPassword')}
              </Button>
              <Button
                type="button"
                variant={cardDavIsOAuth ? 'default' : 'outline'}
                size="sm"
                class="flex-1"
                onclick={() => setCardDavAuth('oauth')}
              >
                <Icon icon="mdi:shield-key-outline" class="w-4 h-4 mr-2" />
                {$_('contactSource.authOAuth')}
              </Button>
            </div>
          </div>
        {/if}

        <div class="space-y-2">
          <Label for="url">{$_('contactSource.serverUrl')}</Label>
          <Input
            id="url"
            bind:value={url}
            placeholder="https://cloud.example.com"
            disabled={!!editSource}
          />
          <p class="text-xs text-muted-foreground">
            {$_('contactSource.serverUrlHelp')}
          </p>
          {#if url.trim().toLowerCase().startsWith('http://')}
            <p class="text-xs text-amber-500">{$_('contactSource.plainHttpWarning')}</p>
          {/if}
        </div>

        {#if cardDavIsOAuth}
          <!-- OAuth account: reuse a custom-OAuth mail account's token -->
          <div class="space-y-2">
            <Label>{$_('contactSource.oauthAccount')}</Label>
            {#if loadingCustomAccounts}
              <div class="flex items-center justify-center py-3">
                <Icon icon="mdi:loading" class="w-5 h-5 animate-spin text-muted-foreground" />
              </div>
            {:else if customOAuthAccounts.length === 0}
              <p class="text-xs text-muted-foreground">{$_('contactSource.noCustomAccounts')}</p>
            {:else}
              <div class="border border-border rounded-md divide-y divide-border">
                {#each customOAuthAccounts as acc (acc.accountId)}
                  <button
                    type="button"
                    class="w-full flex items-center gap-3 p-3 text-left hover:bg-muted/50 transition-colors disabled:opacity-60"
                    disabled={!!editSource}
                    onclick={() => {
                      selectedCustomAccountId = acc.accountId
                      if (!name) name = $_('contactSource.autoName', { values: { name: acc.name || acc.email } })
                    }}
                  >
                    <div class="w-4 h-4 border border-border rounded flex items-center justify-center {selectedCustomAccountId === acc.accountId ? 'bg-primary border-primary' : ''}">
                      {#if selectedCustomAccountId === acc.accountId}
                        <Icon icon="mdi:check" class="w-3 h-3 text-primary-foreground" />
                      {/if}
                    </div>
                    <div class="flex-1 min-w-0">
                      <div class="font-medium text-sm truncate">{acc.name || acc.email}</div>
                      <div class="text-xs text-muted-foreground truncate">{acc.email}</div>
                    </div>
                  </button>
                {/each}
              </div>
            {/if}
          </div>
        {:else}
          <div class="space-y-2">
            <Label for="username">{$_('contactSource.username')}</Label>
            <Input
              id="username"
              bind:value={username}
              placeholder="your@email.com"
              disabled={!!editSource}
            />
          </div>

          <div class="space-y-2">
            <Label for="password">{editSource ? $_('contactSource.passwordKeepCurrent') : $_('contactSource.password')}</Label>
            <Input
              id="password"
              type="password"
              bind:value={password}
              placeholder={editSource ? '********' : $_('contactSource.password')}
            />
          </div>
        {/if}

        <Button
          variant="outline"
          class="w-full"
          onclick={handleDiscover}
          disabled={discovering || !url || (cardDavIsOAuth ? !selectedCustomAccountId : (!username || !password))}
        >
          {#if discovering}
            <Icon icon="mdi:loading" class="w-4 h-4 mr-2 animate-spin" />
            {$_('contactSource.discovering')}
          {:else}
            <Icon icon="mdi:connection" class="w-4 h-4 mr-2" />
            {hasDiscovered ? $_('contactSource.reDiscover') : $_('contactSource.connectDiscover')}
          {/if}
        </Button>

        {#if discoveryError}
          <div class="p-3 bg-destructive/10 border border-destructive/30 rounded-md text-sm text-destructive">
            {discoveryError}
          </div>
        {/if}

        {#if hasDiscovered && discoveredAddressbooks.length > 0}
          <div class="space-y-2">
            <Label>{$_('contactSource.addressbooksToSync')}</Label>
            <div class="border border-border rounded-md divide-y divide-border max-h-40 overflow-y-auto">
              {#each discoveredAddressbooks as ab (ab.path)}
                <button
                  type="button"
                  class="w-full flex items-center gap-3 p-3 text-left hover:bg-muted/50 transition-colors"
                  onclick={() => toggleAddressbook(ab.path)}
                >
                  <div class="w-4 h-4 border border-border rounded flex items-center justify-center {selectedAddressbooks.has(ab.path) ? 'bg-primary border-primary' : ''}">
                    {#if selectedAddressbooks.has(ab.path)}
                      <Icon icon="mdi:check" class="w-3 h-3 text-primary-foreground" />
                    {/if}
                  </div>
                  <div class="flex-1 min-w-0">
                    <div class="font-medium text-sm truncate">{ab.name || ab.path}</div>
                    {#if ab.description}
                      <div class="text-xs text-muted-foreground truncate">{ab.description}</div>
                    {/if}
                  </div>
                </button>
              {/each}
            </div>
          </div>

          <div class="space-y-2">
            <Label>{$_('contactSource.syncInterval')}</Label>
            <Select.Root value={syncIntervalStr} onValueChange={handleSyncIntervalChange}>
              <Select.Trigger>
                <Select.Value placeholder={$_('contactSource.selectInterval')}>
                  {getSyncIntervalLabel(syncInterval)}
                </Select.Value>
              </Select.Trigger>
              <Select.Content>
                {#each syncIntervalOptions as opt (opt.value)}
                  <Select.Item value={opt.value} label={opt.label} />
                {/each}
              </Select.Content>
            </Select.Root>
          </div>

          <!-- Writable toggle moved out of the source-edit dialog into the
               Contacts extension settings (Settings → Extensions → Contacts
               → Write Access) for symmetric Enable/Disable + OAuth-consent
               handling across all source types. -->
        {/if}

      {:else}
        <!-- Google or Microsoft OAuth Form -->
        {#if editSource && isEditingOAuthSource}
          <!-- Editing existing OAuth source -->
          <div class="space-y-2">
            <Label for="name">{$_('contactSource.name')}</Label>
            <Input
              id="name"
              bind:value={name}
              placeholder={$_('contactSource.sourceName')}
            />
          </div>

          <div class="space-y-2">
            <Label>{$_('contactSource.syncInterval')}</Label>
            <Select.Root value={syncIntervalStr} onValueChange={handleSyncIntervalChange}>
              <Select.Trigger>
                <Select.Value placeholder={$_('contactSource.selectInterval')}>
                  {getSyncIntervalLabel(syncInterval)}
                </Select.Value>
              </Select.Trigger>
              <Select.Content>
                {#each syncIntervalOptions as opt (opt.value)}
                  <Select.Item value={opt.value} label={opt.label} />
                {/each}
              </Select.Content>
            </Select.Root>
          </div>

          <!-- Writable toggle lives in the Contacts extension settings now
               (Settings → Extensions → Contacts → Write Access). Same UI
               handles both enable (CardDAV: flag flip; Google/MS: OAuth
               consent) and disable for all source types. -->

        {:else}
          <!-- New OAuth source -->
          {#if loadingAccounts}
            <div class="flex items-center justify-center py-8">
              <Icon icon="mdi:loading" class="w-6 h-6 animate-spin text-muted-foreground" />
            </div>
          {:else}
            <!-- Link existing account section -->
            {#if availableAccounts.length > 0}
              <div class="space-y-3">
                <Label>{$_('contactSource.linkToExisting', { values: { provider: sourceType === 'google' ? 'Google' : 'Microsoft' } })}</Label>
                <div class="border border-border rounded-md divide-y divide-border">
                  {#each availableAccounts as account (account.accountId)}
                    <button
                      type="button"
                      class="w-full flex items-center gap-3 p-3 text-left hover:bg-muted/50 transition-colors"
                      onclick={() => {
                        selectedAccountId = account.accountId
                        oauthEmail = ''
                        if (!name) name = $_('contactSource.autoName', { values: { name: account.name || account.email } })
                      }}
                    >
                      <div class="w-4 h-4 border border-border rounded flex items-center justify-center {selectedAccountId === account.accountId ? 'bg-primary border-primary' : ''}">
                        {#if selectedAccountId === account.accountId}
                          <Icon icon="mdi:check" class="w-3 h-3 text-primary-foreground" />
                        {/if}
                      </div>
                      <div class="flex-1 min-w-0">
                        <div class="font-medium text-sm truncate">{account.name || account.email}</div>
                        <div class="text-xs text-muted-foreground truncate">{account.email}</div>
                      </div>
                      {#if !account.hasContactScope}
                        <span class="text-xs text-amber-500 flex items-center gap-1">
                          <Icon icon="mdi:alert" class="w-3 h-3" />
                          {$_('contactSource.reauthNeeded')}
                        </span>
                      {/if}
                    </button>
                  {/each}
                </div>
              </div>

              <div class="relative">
                <div class="absolute inset-0 flex items-center">
                  <span class="w-full border-t border-border"></span>
                </div>
                <div class="relative flex justify-center text-xs uppercase">
                  <span class="bg-background px-2 text-muted-foreground">{$_('contactSource.or')}</span>
                </div>
              </div>
            {/if}

            <!-- Sign in with OAuth -->
            <div class="space-y-3">
              <Label>
                {availableAccounts.length > 0 ? $_('contactSource.signInDifferent') : $_('contactSource.signInProvider', { values: { provider: sourceType === 'google' ? 'Google' : 'Microsoft' } })}
              </Label>

              {#if oauthInProgress}
                <div class="p-4 border border-border rounded-lg text-center space-y-2">
                  <Icon icon="mdi:loading" class="w-8 h-8 animate-spin text-primary mx-auto" />
                  <p class="text-sm text-muted-foreground">
                    {$_('contactSource.waitingForSignIn')}
                  </p>
                  {#if oauthAuthURL}
                    <button
                      type="button"
                      class="text-xs text-muted-foreground hover:text-foreground inline-flex items-center gap-1.5 transition-colors mx-auto"
                      onclick={handleCopyOAuthLink}
                    >
                      {oauthLinkCopied ? $_('account.linkCopied') : $_('viewer.copyLink')}
                      <Icon icon={oauthLinkCopied ? 'mdi:check' : 'mdi:content-copy'} class="w-3.5 h-3.5" />
                    </button>
                  {/if}
                  <Button variant="ghost" size="sm" onclick={() => {
                    contactSourcesStore.cancelOAuthFlow()
                    oauthInProgress = false
                    oauthAuthURL = null
                  }}>
                    {$_('common.cancel')}
                  </Button>
                </div>
              {:else if oauthEmail}
                <div class="p-3 border border-green-500/30 bg-green-500/10 rounded-lg flex items-center gap-3">
                  <Icon icon="mdi:check-circle" class="w-5 h-5 text-green-500" />
                  <div class="flex-1">
                    <div class="text-sm font-medium">{$_('contactSource.signedInAs')}</div>
                    <div class="text-sm text-muted-foreground">{oauthEmail}</div>
                  </div>
                  <Button variant="ghost" size="sm" onclick={() => {
                    oauthEmail = ''
                    name = ''
                  }}>
                    {$_('contactSource.change')}
                  </Button>
                </div>
              {:else}
                <Button
                  variant="outline"
                  class="w-full"
                  onclick={handleStartOAuth}
                >
                  <Icon icon={sourceType === 'google' ? 'mdi:google' : 'mdi:microsoft'} class="w-4 h-4 mr-2" />
                  {$_('contactSource.signInProvider', { values: { provider: sourceType === 'google' ? 'Google' : 'Microsoft' } })}
                </Button>
              {/if}
            </div>

            <!-- Name and sync interval (shown when account is selected or OAuth completed) -->
            {#if selectedAccountId || oauthEmail}
              <div class="space-y-4 pt-2">
                <div class="space-y-2">
                  <Label for="oauth-name">{$_('contactSource.name')}</Label>
                  <Input
                    id="oauth-name"
                    bind:value={name}
                    placeholder={$_('contactSource.sourceName')}
                  />
                </div>

                <div class="space-y-2">
                  <Label>{$_('contactSource.syncInterval')}</Label>
                  <Select.Root value={syncIntervalStr} onValueChange={handleSyncIntervalChange}>
                    <Select.Trigger>
                      <Select.Value placeholder={$_('contactSource.selectInterval')}>
                        {getSyncIntervalLabel(syncInterval)}
                      </Select.Value>
                    </Select.Trigger>
                    <Select.Content>
                      {#each syncIntervalOptions as opt (opt.value)}
                        <Select.Item value={opt.value} label={opt.label} />
                      {/each}
                    </Select.Content>
                  </Select.Root>
                </div>
              </div>
            {/if}
          {/if}
        {/if}
      {/if}
    </div>

    <!-- Actions -->
    <div class="flex items-center justify-end gap-2 pt-4 border-t border-border">
      <Button variant="ghost" onclick={handleCancel} disabled={saving}>
        {$_('common.cancel')}
      </Button>
      <Button
        onclick={handleSave}
        disabled={saving || !canSave()}
      >
        {#if saving}
          <Icon icon="mdi:loading" class="w-4 h-4 mr-2 animate-spin" />
        {/if}
        {editSource ? $_('contactSource.update') : $_('common.add')}
      </Button>
    </div>
  </Dialog.Content>
</Dialog.Root>
