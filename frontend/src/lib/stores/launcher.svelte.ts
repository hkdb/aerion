/**
 * Command launcher open/closed state. The launcher component is mounted only
 * while open (see App.svelte), so this is the whole cost of the feature when
 * it is not in use.
 */
let open = $state(false)

export function isLauncherOpen(): boolean {
  return open
}

export function openLauncher(): void {
  open = true
}

export function closeLauncher(): void {
  open = false
}

export function toggleLauncher(): void {
  open = !open
}
