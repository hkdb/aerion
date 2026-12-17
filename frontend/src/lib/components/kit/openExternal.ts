// openExternal — the one way Aerion opens a URL outside the app.
//
// Every external link, in core and in extensions, goes through the backend
// OpenURL binding: it enforces the protocol allowlist (http, https, mailto),
// tries the XDG OpenURI portal first on Linux so links work inside the
// Flatpak sandbox, and falls back to xdg-open / the platform opener.
//
// Never call Wails' BrowserOpenURL directly: its scheme check is looser than
// the backend's, and inside Flatpak it cannot reach the host browser at all.

import { OpenURL } from '$wailsjs/go/app/App.js'
import { toasts } from '$lib/stores/toast'

const EXTERNAL_URL = /^(https?:|mailto:)/i

/** True for URLs the backend opener will accept (http, https, mailto). */
export function isExternalURL(url: string | null | undefined): boolean {
  return typeof url === 'string' && EXTERNAL_URL.test(url.trim())
}

/**
 * Opens url in the user's browser or mail handler via the backend. Rejects
 * anything that is not http(s)/mailto before touching the backend.
 */
export async function openExternalURL(url: string): Promise<void> {
  if (!isExternalURL(url)) {
    throw new Error(`refusing to open non-web URL: ${url}`)
  }
  await OpenURL(url.trim())
}

/**
 * Click handler for anchors that point outside the app. Stops the webview
 * from navigating, opens the URL through openExternalURL, and reports a
 * failure as a toast. Pass url explicitly or let it come from the anchor.
 */
export function onExternalLinkClick(e: MouseEvent, url?: string): void {
  e.preventDefault()
  e.stopPropagation()
  const target = url ?? (e.currentTarget as HTMLAnchorElement | null)?.getAttribute('href') ?? ''
  openExternalURL(target).catch((err: unknown) => {
    console.error('[openExternal] failed:', target, err)
    toasts.error((err as Error)?.message ?? String(err))
  })
}
