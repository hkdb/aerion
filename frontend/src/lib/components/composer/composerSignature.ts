/**
 * Signature management utilities for the email composer
 */
// @ts-ignore - Wails generated imports
import { account } from '../../../../wailsjs/go/models'

// Re-export the Identity type for use in other files
export type Identity = account.Identity

export type ComposeMode = 'new' | 'reply' | 'reply-all' | 'forward'

/**
 * Signature marker - used to identify where signature starts for removal/swapping
 * Using three zero-width spaces as an invisible marker that TipTap preserves in text nodes
 */
export const SIGNATURE_MARKER = '\u200B\u200B\u200B'

/**
 * Build signature HTML from identity settings
 */
export function buildSignatureHtml(identity: Identity): string {
  if (!identity.signatureEnabled) return ''
  if (!identity.signatureHtml) return ''

  let html: string

  // Add separator line if enabled (with marker at the start)
  if (identity.signatureSeparator) {
    html = `<p>${SIGNATURE_MARKER}-- </p>`
  } else {
    // Inject marker into the first element of the signature
    // This ensures TipTap preserves it as text content
    html = identity.signatureHtml.replace(/^(<p[^>]*>)/, `$1${SIGNATURE_MARKER}`)
    // If signature doesn't start with <p>, wrap the marker
    if (!html.includes(SIGNATURE_MARKER)) {
      html = `<p>${SIGNATURE_MARKER}</p>` + identity.signatureHtml
    }
  }

  // If we added separator, append the rest of the signature
  if (identity.signatureSeparator) {
    html += identity.signatureHtml
  }

  return html
}

/**
 * Check if signature should be appended for the given compose mode
 */
export function shouldAppendSignature(identity: Identity, mode: ComposeMode): boolean {
  if (!identity.signatureEnabled) return false

  switch (mode) {
    case 'new':
      return identity.signatureForNew
    case 'reply':
    case 'reply-all':
      return identity.signatureForReply
    case 'forward':
      return identity.signatureForForward
    default:
      return false
  }
}

/**
 * Find where quoted material begins in editor content: the citation line
 * ("On DATE, SENDER wrote:"), the forwarded-message header, or the first
 * <blockquote>. Returns the start index of the enclosing <p> (or the
 * blockquote), or -1 when the content has no quote. The EARLIEST match wins so
 * nothing the user typed can be mistaken for quoted material. Shared by
 * signature insertion and removal so both agree on what the quote is.
 */
export function findQuoteStart(content: string): number {
  let start = -1
  const consider = (index: number) => {
    if (index > -1 && (start === -1 || index < start)) start = index
  }

  // Citation line: "wrote:" followed by optional <br> and the closing </p>.
  // Works regardless of compose mode or whether TipTap kept the blockquote.
  const wroteMatch = content.match(/wrote:\s*(<br[^>]*>)?\s*<\/p>/i)
  if (wroteMatch?.index !== undefined) {
    consider(content.lastIndexOf('<p', wroteMatch.index))
  }

  const fwdIndex = content.indexOf('---------- Forwarded message ----------')
  if (fwdIndex > -1) {
    consider(content.lastIndexOf('<p', fwdIndex))
  }

  consider(content.indexOf('<blockquote'))
  return start
}

/** True when the HTML carries no authored text: only empty paragraphs, <br>s and whitespace. */
function isBlankHtml(html: string): boolean {
  return html.replace(/<p>(?:\s|<br\s*\/?>)*<\/p>|<br\s*\/?>|\s+/gi, '') === ''
}

/** Drop trailing empty paragraphs so the gap before the signature is deterministic. */
function trimTrailingEmptyParagraphs(html: string): string {
  return html.replace(/(?:<p>(?:\s|<br\s*\/?>)*<\/p>\s*)+$/i, '')
}

/**
 * Place the signature between the authored text and the quote. Keeps whatever
 * the user typed above the quote (an identity switch after typing used to drop
 * it); a fresh reply with nothing typed keeps today's exact layout.
 */
function withSignatureAboveQuote(content: string, signatureHtml: string, quoteStart: number): string {
  const typed = content.slice(0, quoteStart)
  const quoted = content.slice(quoteStart)
  if (isBlankHtml(typed)) {
    // typing area + blank line below content + signature + 2 blank lines before citation
    return '<p></p><p></p>' + signatureHtml + '<p></p><p></p>' + quoted
  }
  return trimTrailingEmptyParagraphs(typed) + '<p></p>' + signatureHtml + '<p></p><p></p>' + quoted
}

/**
 * Insert signature into editor content based on compose mode and placement settings
 */
export function insertSignatureIntoContent(
  content: string,
  signatureHtml: string,
  mode: ComposeMode,
  placement: string = 'above'
): string {
  if (placement === 'above') {
    const quoteStart = findQuoteStart(content)
    if (quoteStart > -1) {
      return withSignatureAboveQuote(content, signatureHtml, quoteStart)
    }
  }

  // New message or no quoted content found
  const isEmpty = content === '<p></p>' || content === '' || content === '<p><br></p>'
  if (isEmpty) {
    // typing area + blank line below content + signature
    return '<p></p><p></p>' + signatureHtml
  }
  return content + '<p></p>' + signatureHtml
}

/**
 * Remove signature from content using the marker, preserving quoted content (replies/forwards)
 */
export function removeSignatureFromContent(content: string): string {
  const markerIndex = content.indexOf(SIGNATURE_MARKER)
  if (markerIndex === -1) return content

  // Find the start of the element containing the marker (the <p> tag)
  const beforeMarker = content.substring(0, markerIndex)
  const sigElementStart = beforeMarker.lastIndexOf('<p')
  if (sigElementStart === -1) {
    // Fallback: remove marker to end
    return content.substring(0, markerIndex).replace(/(<br\s*\/?>)+\s*$/, '')
  }

  // Quoted content after the signature (citation, forwarded header or
  // blockquote) must survive; everything from the signature to it goes.
  const quoteOffset = findQuoteStart(content.substring(markerIndex))
  const quotedStart = quoteOffset === -1 ? -1 : markerIndex + quoteOffset

  if (quotedStart === -1) {
    // No quoted content found - remove from signature start to end
    let result = content.substring(0, sigElementStart)
    result = result.replace(/(<p>\s*<\/p>\s*)+$/, '')
    result = result.replace(/(<br\s*\/?>)+\s*$/, '')
    return result
  }

  // Preserve quoted content, remove only the signature between
  const beforeSig = content.substring(0, sigElementStart)
  const quotedContent = content.substring(quotedStart)

  return beforeSig + quotedContent
}

/**
 * Check if content already contains a signature marker
 */
export function hasSignatureMarker(content: string): boolean {
  return content.includes(SIGNATURE_MARKER)
}
