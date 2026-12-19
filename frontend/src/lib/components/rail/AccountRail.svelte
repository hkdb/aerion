<script lang="ts">
  import { onMount } from 'svelte'
  import Icon from '@iconify/svelte'
  import * as Dialog from '$lib/components/ui/dialog'
  import { _ } from '$lib/i18n'
  import { accountStore, type AccountWithFolders } from '$lib/stores/accounts.svelte'
  import type { folder } from '../../../../wailsjs/go/models'

  let { selectedAccountId, active, onSelect }: {
    selectedAccountId: string | null
    active: boolean
    onSelect: (accountId: string, inbox: folder.Folder) => void
  } = $props()

  const icons = ['email', 'account', 'home', 'briefcase', 'star', 'heart', 'school', 'code-tags', 'gamepad-variant', 'shopping', 'bank', 'earth', 'rocket-launch', 'shield', 'camera', 'music']
  const storageKey = 'aerion.accountRailIcons'
  let chosenIcons = $state<Record<string, string>>({})
  let pickerOpen = $state(false)
  let editingId = $state('')

  onMount(() => {
    try {
      const saved: unknown = JSON.parse(localStorage.getItem(storageKey) || '{}')
      if (saved && typeof saved === 'object' && !Array.isArray(saved)) {
        chosenIcons = Object.fromEntries(Object.entries(saved).filter(([, value]) => typeof value === 'string' && icons.includes(value)))
      }
    } catch {
      // Default icons remain available if storage is unavailable.
    }
  })

  function findInbox(trees: folder.FolderTree[]): folder.Folder | undefined {
    for (const tree of trees) {
      if (tree.folder?.type === 'inbox') return tree.folder
      const nested = findInbox(tree.children || [])
      if (nested) return nested
    }
  }

  function selectAccount(entry: AccountWithFolders) {
    const inbox = findInbox(entry.folders)
    if (inbox) onSelect(entry.account.id, inbox)
  }

  function accountIcon(accountId: string): string {
    const index = Math.max(0, accountStore.accounts.findIndex(entry => entry.account.id === accountId))
    return chosenIcons[accountId] || icons[index % icons.length]
  }

  function openPicker() {
    editingId = accountStore.accounts.some(entry => entry.account.id === selectedAccountId)
      ? selectedAccountId! : accountStore.accounts[0]?.account.id || ''
    pickerOpen = true
  }

  function chooseIcon(icon: string) {
    if (!editingId) return
    chosenIcons = { ...chosenIcons, [editingId]: icon }
    try {
      localStorage.setItem(storageKey, JSON.stringify(chosenIcons))
    } catch {
      // Keep the selection for this session when persistence is unavailable.
    }
  }
</script>

{#if accountStore.accounts.length > 0}
  <div class="mx-2 my-2 border-t border-border"></div>
  <div class="flex-1 min-h-0 overflow-y-auto">
    {#each accountStore.accounts as entry (entry.account.id)}
      {@const selected = active && selectedAccountId === entry.account.id}
      <button
        type="button"
        class="flex items-center justify-center w-full h-12 shrink-0 border-l-[3px] transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary focus-visible:-outline-offset-2 disabled:opacity-40 {selected ? 'border-l-primary bg-accent/40' : 'border-l-transparent hover:bg-accent/30'}"
        title="{entry.account.name} ({entry.account.email})"
        aria-label="{entry.account.name} ({entry.account.email})"
        aria-pressed={selected}
        disabled={!findInbox(entry.folders)}
        onclick={() => selectAccount(entry)}
      >
        <span class="text-primary" style:color={entry.account.color || undefined}>
          <Icon icon="mdi:{accountIcon(entry.account.id)}" width="22" height="22" />
        </span>
      </button>
    {/each}
  </div>
  <button
    type="button"
    class="flex items-center justify-center w-full h-12 shrink-0 text-muted-foreground hover:text-foreground hover:bg-accent/30 focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary focus-visible:-outline-offset-2"
    title={$_('accountRail.customize')}
    aria-label={$_('accountRail.customize')}
    onclick={openPicker}
  >
    <Icon icon="mdi:palette-outline" width="20" height="20" />
  </button>
{/if}

<Dialog.Root bind:open={pickerOpen}>
  <Dialog.Content class="max-w-sm">
    <Dialog.Header>
      <Dialog.Title>{$_('accountRail.customize')}</Dialog.Title>
      <Dialog.Description>{$_('accountRail.description')}</Dialog.Description>
    </Dialog.Header>
    <label class="text-sm font-medium" for="rail-icon-account">{$_('accountRail.account')}</label>
    <select id="rail-icon-account" bind:value={editingId} class="w-full rounded-md border border-border bg-background p-2 text-foreground">
      {#each accountStore.accounts as entry (entry.account.id)}
        <option value={entry.account.id}>{entry.account.name} ({entry.account.email})</option>
      {/each}
    </select>
    <div class="grid grid-cols-4 gap-2">
      {#each icons as icon (icon)}
        <button
          type="button"
          class="flex items-center justify-center h-12 rounded-md border hover:bg-accent focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary {accountIcon(editingId) === icon ? 'border-primary bg-accent text-primary' : 'border-border'}"
          aria-label={$_(`accountRail.icons.${icon}`)}
          title={$_(`accountRail.icons.${icon}`)}
          aria-pressed={accountIcon(editingId) === icon}
          onclick={() => chooseIcon(icon)}
        >
          <Icon icon="mdi:{icon}" width="24" height="24" />
        </button>
      {/each}
    </div>
  </Dialog.Content>
</Dialog.Root>
