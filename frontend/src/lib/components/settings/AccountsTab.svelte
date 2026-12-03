<script lang="ts">
  import Icon from '@iconify/svelte'
  import { Button } from '$lib/components/ui/button'
  import { accountStore } from '$lib/stores/accounts.svelte'
  import AccountDialog from './AccountDialog.svelte'
  import DeleteAccountDialog from './DeleteAccountDialog.svelte'
  import AerionCoreOAuthSection from './AerionCoreOAuthSection.svelte'
  // @ts-ignore - wailsjs path
  import type { account } from '../../../../wailsjs/go/models'
  import { GetCredentialStorageMode } from '../../../../wailsjs/go/app/App'
  import { onMount } from 'svelte'
  import { _ } from '$lib/i18n'

  // Where account secrets live: 'keyring' (nothing to show), 'portal'
  // (Flatpak Secret portal) or 'file' (key file beside the database).
  let storageMode = $state('keyring')
  onMount(async () => {
    try { storageMode = await GetCredentialStorageMode() } catch (err) {
      console.error('Failed to read credential storage mode:', err)
    }
  })

  // Filter out shared mailboxes — they're managed from the parent account's Identity tab
  const regularAccounts = $derived(accountStore.accounts.filter(acc => !acc.account.sharedMailboxParentId))

  // Dialog state
  let showAccountDialog = $state(false)
  let editingAccount = $state<account.Account | null>(null)

  // Delete confirmation state. Reuses the same DeleteAccountDialog that
  // the sidebar's 3-dot menu uses, so both entry points share the warning
  // copy, destructive styling, and accountStore.removeAccount cleanup.
  let showDeleteDialog = $state(false)
  let deletingAccount = $state<account.Account | null>(null)

  function openEdit(acc: account.Account) {
    editingAccount = acc
    showAccountDialog = true
  }

  function openAdd() {
    editingAccount = null
    showAccountDialog = true
  }

  function openDelete(acc: account.Account) {
    deletingAccount = acc
    showDeleteDialog = true
  }

  function handleDialogClose() {
    showAccountDialog = false
    editingAccount = null
  }

  function handleDeleteDialogClose() {
    showDeleteDialog = false
    deletingAccount = null
  }

  async function moveUp(index: number) {
    if (index <= 0) return
    const ids = accountStore.accounts.map(a => a.account.id)
    // Swap with previous
    ;[ids[index - 1], ids[index]] = [ids[index], ids[index - 1]]
    await accountStore.reorderAccounts(ids)
  }

  async function moveDown(index: number) {
    if (index >= accountStore.accounts.length - 1) return
    const ids = accountStore.accounts.map(a => a.account.id)
    // Swap with next
    ;[ids[index], ids[index + 1]] = [ids[index + 1], ids[index]]
    await accountStore.reorderAccounts(ids)
  }
</script>

<div class="space-y-4">
  <h3 class="text-sm font-medium flex items-center gap-2">
    <Icon icon="mdi:email-multiple" class="w-4 h-4" />
    {$_('settingsAccounts.emailAccounts')}
  </h3>

  {#if storageMode === 'file'}
    <div class="flex items-start gap-2 px-3 py-2 rounded-md border border-amber-200 dark:border-amber-800 bg-amber-50 dark:bg-amber-950/30 text-xs text-amber-700 dark:text-amber-300">
      <Icon icon="mdi:shield-alert" class="w-4 h-4 flex-shrink-0 mt-0.5" />
      <span>{$_('settingsAccounts.storageFile')}</span>
    </div>
  {:else if storageMode === 'portal'}
    <div class="flex items-start gap-2 px-3 py-2 rounded-md border border-border bg-muted/30 text-xs text-muted-foreground">
      <Icon icon="mdi:shield-lock" class="w-4 h-4 flex-shrink-0 mt-0.5" />
      <span>{$_('settingsAccounts.storagePortal')}</span>
    </div>
  {/if}

  {#if accountStore.loading}
    <div class="flex items-center justify-center py-4">
      <Icon icon="mdi:loading" class="w-5 h-5 animate-spin text-muted-foreground" />
    </div>
  {:else if regularAccounts.length === 0}
    <div class="text-sm text-muted-foreground py-4 text-center">
      <p class="mb-3">{$_('settingsAccounts.noAccountsConfigured')}</p>
      <Button size="sm" onclick={openAdd}>
        <Icon icon="mdi:plus" class="w-4 h-4 mr-1" />
        {$_('settingsAccounts.addAccount')}
      </Button>
    </div>
  {:else}
    <div class="space-y-2">
      {#each regularAccounts as accWithFolders, index (accWithFolders.account.id)}
        {@const acc = accWithFolders.account}
        <div class="p-3 border border-border rounded-lg flex items-center gap-3">
          <!-- Order number -->
          <div class="w-6 h-6 rounded-full bg-muted flex items-center justify-center text-xs font-medium text-muted-foreground">
            {index + 1}
          </div>

          <!-- Account color dot -->
          <div
            class="w-3 h-3 rounded-full shrink-0"
            style:background-color={acc.color || '#6b7280'}
          ></div>

          <!-- Account info -->
          <div class="flex-1 min-w-0">
            <div class="font-medium text-sm truncate">{acc.name}</div>
            <div class="text-xs text-muted-foreground truncate">{acc.email}</div>
          </div>

          <!-- Up/Down buttons -->
          <div class="flex items-center gap-1">
            <Button
              size="icon"
              variant="ghost"
              class="h-7 w-7"
              onclick={() => moveUp(index)}
              disabled={index === 0}
              title={$_('settingsAccounts.moveUp')}
            >
              <Icon icon="mdi:chevron-up" class="w-4 h-4" />
            </Button>
            <Button
              size="icon"
              variant="ghost"
              class="h-7 w-7"
              onclick={() => moveDown(index)}
              disabled={index === accountStore.accounts.length - 1}
              title={$_('settingsAccounts.moveDown')}
            >
              <Icon icon="mdi:chevron-down" class="w-4 h-4" />
            </Button>
          </div>

          <!-- Edit button -->
          <Button
            size="icon"
            variant="ghost"
            class="h-7 w-7"
            onclick={() => openEdit(acc)}
            title={$_('settingsAccounts.editAccount')}
          >
            <Icon icon="mdi:pencil" class="w-4 h-4" />
          </Button>

          <!-- Delete button -->
          <Button
            size="icon"
            variant="ghost"
            class="h-7 w-7 text-destructive hover:text-destructive hover:bg-destructive/10"
            onclick={() => openDelete(acc)}
            title={$_('settingsAccounts.deleteAccount')}
          >
            <Icon icon="mdi:delete-outline" class="w-4 h-4" />
          </Button>
        </div>
      {/each}

      <!-- Add button -->
      <Button size="sm" variant="outline" class="w-full" onclick={openAdd}>
        <Icon icon="mdi:plus" class="w-4 h-4 mr-1" />
        {$_('settingsAccounts.addAccount')}
      </Button>
    </div>
  {/if}

  <!-- Aerion core OAuth credentials (advanced, collapsed by default) -->
  <AerionCoreOAuthSection />
</div>

<!-- Account Dialog -->
<AccountDialog
  bind:open={showAccountDialog}
  editAccount={editingAccount}
  onClose={handleDialogClose}
/>

<!-- Delete confirmation (same dialog used by the sidebar 3-dot menu) -->
<DeleteAccountDialog
  bind:open={showDeleteDialog}
  account={deletingAccount}
  onClose={handleDeleteDialogClose}
/>
