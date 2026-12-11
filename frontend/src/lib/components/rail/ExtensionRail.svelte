<script lang="ts">
  import AccountRail from './AccountRail.svelte'
  import { accountStore } from '$lib/stores/accounts.svelte'
  import type { folder } from '../../../../wailsjs/go/models'

  import RailButton from './RailButton.svelte'
  import { getRailTabs, isRailVisible } from '$lib/stores/extensionRegistry.svelte'
  import { getActiveExtension, setActiveExtension } from '$lib/stores/uiState.svelte'

  let { selectedAccountId = null, onAccountSelect }: {
    selectedAccountId?: string | null
    onAccountSelect: (accountId: string, inbox: folder.Folder) => void
  } = $props()

  // Mail is always present and always first; extensions follow in their
  // registered Order. Account shortcuts keep the rail available even when
  // no extensions are enabled.
  let active = $derived(getActiveExtension())
  let visible = $derived(isRailVisible())
  let tabs = $derived(getRailTabs())

  function select(name: string) {
    setActiveExtension(name)
  }
</script>

{#if visible || accountStore.accounts.length > 0}
  <nav
    class="flex flex-col items-stretch w-12 min-h-0 flex-shrink-0 bg-muted/30 border-r border-border pt-2"
    aria-label="Active extension"
  >
    <RailButton
      icon="mdi:email"
      label="Mail"
      active={active === 'mail'}
      onclick={() => select('mail')}
    />
    {#each tabs as tab (tab.extensionId)}
      <RailButton
        icon={tab.icon || 'mdi:puzzle'}
        label={tab.label}
        active={active === tab.extensionId}
        onclick={() => select(tab.extensionId)}
      />
    {/each}
    <AccountRail
      {selectedAccountId}
      active={active === 'mail'}
      onSelect={(accountId, inbox) => {
        select('mail')
        onAccountSelect(accountId, inbox)
      }}
    />
  </nav>
{/if}
