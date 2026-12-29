/**
 * TipTap editor configuration for the email composer
 */
import { Editor, Extension, Node } from '@tiptap/core'
import StarterKit from '@tiptap/starter-kit'
import Link from '@tiptap/extension-link'
import Underline from '@tiptap/extension-underline'
import Placeholder from '@tiptap/extension-placeholder'
import Image from '@tiptap/extension-image'
import TextStyle from '@tiptap/extension-text-style'
import Color from '@tiptap/extension-color'
import TextAlign from '@tiptap/extension-text-align'
import Table from '@tiptap/extension-table'
import TableRow from '@tiptap/extension-table-row'
import TableCell from '@tiptap/extension-table-cell'
import TableHeader from '@tiptap/extension-table-header'
import FontSize from 'tiptap-extension-font-size'
import { parseFileUris } from './composerUtils'
import { get } from 'svelte/store'
import { _ } from 'svelte-i18n'
import { bindings } from '$lib/keyboard/keymap'
import { toProseMirror } from '$lib/keyboard/chord'
import { Spellcheck } from '$lib/spellcheck/plugin'
import { syncSpellcheckLanguages } from '$lib/spellcheck/settings'

/**
 * Extended TextStyle to handle legacy <font> tags from signatures/pasted content
 */
export const ExtendedTextStyle = TextStyle.extend({
  parseHTML() {
    return [
      { tag: 'span' },
      { tag: 'font' },
    ]
  },
})

/**
 * Extended Color to handle legacy <font color="..."> tags
 */
export const ExtendedColor = Color.extend({
  addGlobalAttributes() {
    return [
      {
        types: this.options.types,
        attributes: {
          color: {
            default: null,
            parseHTML: (element: HTMLElement) => {
              const styleColor = element.style.color?.replace(/['"]+/g, '')
              if (styleColor) return styleColor
              if (element.tagName === 'FONT') {
                return element.getAttribute('color')
              }
              return null
            },
            renderHTML: (attributes: Record<string, string>) => {
              if (!attributes.color) {
                return {}
              }
              return {
                style: `color: ${attributes.color}`,
              }
            },
          },
        },
      },
    ]
  },
})

/**
 * Extended Image that preserves the data-original-src attribute.
 * Used for blocked remote images: the placeholder SVG is in src,
 * the original URL is in data-original-src for restoration on send.
 */
/**
 * Map a position in `doc.textContent` (plain text, 0-indexed) to a ProseMirror
 * doc position (which includes block-boundary tokens between text nodes).
 *
 * Used by the WebKitGTK drop fallback below to convert "inserted text starts
 * here in the doc's plain text" into "delete here in ProseMirror's positional
 * coordinate system." Walks text nodes in document order, accumulating their
 * lengths until the cumulative length covers the target text position.
 *
 * Returns -1 if textPos is out of range (caller should bail in that case).
 */
function textPosToDocPos(doc: any, textPos: number): number {
  if (textPos < 0) return -1
  let cumulativeText = 0
  let docPos = -1
  doc.descendants((node: any, pos: number) => {
    if (docPos !== -1) return false
    if (node.isText && typeof node.text === 'string') {
      const nodeLen = node.text.length
      if (cumulativeText + nodeLen >= textPos) {
        docPos = pos + (textPos - cumulativeText)
        return false
      }
      cumulativeText += nodeLen
    }
    return true
  })
  // textPos exactly at the very end of all text → end of last text node
  if (docPos === -1 && cumulativeText === textPos) {
    docPos = doc.content.size
  }
  return docPos
}

export const ComposerImage = Image.extend({
  addAttributes() {
    return {
      ...this.parent?.(),
      // Explicit dimensions survive the round-trip (#110: signature icons
      // rendered at natural size because width/height were dropped).
      width: {
        default: null,
        parseHTML: (element: HTMLElement) => element.getAttribute('width') || element.style.width || null,
        renderHTML: (attributes: Record<string, string>) => (attributes.width ? { width: attributes.width } : {}),
      },
      height: {
        default: null,
        parseHTML: (element: HTMLElement) => element.getAttribute('height') || element.style.height || null,
        renderHTML: (attributes: Record<string, string>) => (attributes.height ? { height: attributes.height } : {}),
      },
      'data-original-src': {
        default: null,
        parseHTML: (element: HTMLElement) => element.getAttribute('data-original-src'),
        renderHTML: (attributes: Record<string, string>) => {
          if (!attributes['data-original-src']) return {}
          return { 'data-original-src': attributes['data-original-src'] }
        },
      },
    }
  },
})

/**
 * Extended Table extensions to preserve inline style attributes
 */
export const ExtendedTable = Table.extend({
  addAttributes() {
    return {
      ...this.parent?.(),
      ...passthroughAttributes(['cellpadding', 'cellspacing', 'border', 'width', 'align']),
      style: {
        default: null,
        parseHTML: (element: HTMLElement) => element.getAttribute('style'),
        renderHTML: (attributes: Record<string, string>) => {
          if (!attributes.style) return {}
          return { style: attributes.style }
        },
      },
    }
  },
})

export const ExtendedTableCell = TableCell.extend({
  addAttributes() {
    return {
      ...this.parent?.(),
      ...passthroughAttributes(['width', 'align', 'valign']),
      style: {
        default: null,
        parseHTML: (element: HTMLElement) => element.getAttribute('style'),
        renderHTML: (attributes: Record<string, string>) => {
          if (!attributes.style) return {}
          return { style: attributes.style }
        },
      },
    }
  },
})

export const ExtendedTableHeader = TableHeader.extend({
  addAttributes() {
    return {
      ...this.parent?.(),
      ...passthroughAttributes(['width', 'align', 'valign']),
      style: {
        default: null,
        parseHTML: (element: HTMLElement) => element.getAttribute('style'),
        renderHTML: (attributes: Record<string, string>) => {
          if (!attributes.style) return {}
          return { style: attributes.style }
        },
      },
    }
  },
})

/**
 * Attribute specs that copy plain HTML attributes through unchanged.
 */
function passthroughAttributes(names: string[]): Record<string, object> {
  const attrs: Record<string, object> = {}
  for (const name of names) {
    attrs[name] = {
      default: null,
      parseHTML: (element: HTMLElement) => element.getAttribute(name),
      renderHTML: (attributes: Record<string, string>) => (attributes[name] ? { [name]: attributes[name] } : {}),
    }
  }
  return attrs
}

/**
 * Drop the CSS declarations that have dedicated TipTap attributes (color,
 * font-size, font-family, text-align) from a raw style string, so a toolbar
 * change never fights a stale copy of the same declaration.
 */
export function stripDeclarations(style: string | null, names: string[]): string | null {
  if (!style) return null
  const kept = style
    .split(';')
    .map(d => d.trim())
    .filter(d => d && !names.includes(d.split(':')[0].trim().toLowerCase()))
  return kept.length ? kept.join('; ') : null
}

const DEDICATED_STYLE_PROPS = ['color', 'font-size', 'font-family', 'text-align']

/**
 * PreserveStyles keeps the inline `style` attribute on every node and mark
 * TipTap models, so signatures and pasted HTML survive the compose round-trip
 * (#110: divider borders, margins, white-space, link colours were all lost).
 * Declarations with their own TipTap attribute are stripped on parse; TipTap
 * merges the remaining string with those attributes' own style output.
 */
export const PreserveStyles = Extension.create({
  name: 'preserveStyles',
  addGlobalAttributes() {
    return [
      {
        types: ['paragraph', 'heading', 'blockquote', 'listItem', 'bulletList', 'orderedList', 'horizontalRule', 'tableRow', 'textStyle', 'link', 'image'],
        attributes: {
          style: {
            default: null,
            parseHTML: (element: HTMLElement) => stripDeclarations(element.getAttribute('style'), DEDICATED_STYLE_PROPS),
            renderHTML: (attributes: Record<string, string>) => (attributes.style ? { style: attributes.style } : {}),
          },
        },
      },
    ]
  },
})

/**
 * FontFamily keeps `font-family` from inline styles and legacy <font face>.
 */
export const FontFamily = Extension.create({
  name: 'fontFamilyPreserve',
  addGlobalAttributes() {
    return [
      {
        types: ['textStyle'],
        attributes: {
          fontFamily: {
            default: null,
            parseHTML: (element: HTMLElement) => {
              const styleFont = element.style.fontFamily
              if (styleFont) return styleFont
              if (element.tagName === 'FONT') return element.getAttribute('face')
              return null
            },
            renderHTML: (attributes: Record<string, string>) => (attributes.fontFamily ? { style: `font-family: ${attributes.fontFamily}` } : {}),
          },
        },
      },
    ]
  },
})

/**
 * Link that keeps target/rel (style comes from PreserveStyles).
 */
export const ExtendedLink = Link.extend({
  addAttributes() {
    return {
      ...this.parent?.(),
      ...passthroughAttributes(['target', 'rel']),
    }
  },
})

/**
 * StyledDiv models a <div style="..."> as a block container. Unstyled divs
 * keep collapsing into paragraphs as before, so quoted HTML mail only
 * changes where a div actually carries presentation (#110).
 */
export const StyledDiv = Node.create({
  name: 'styledDiv',
  group: 'block',
  content: 'block+',
  defining: true,
  addAttributes() {
    return {
      style: {
        default: null,
        parseHTML: (element: HTMLElement) => element.getAttribute('style'),
        renderHTML: (attributes: Record<string, string>) => (attributes.style ? { style: attributes.style } : {}),
      },
    }
  },
  parseHTML() {
    return [{ tag: 'div[style]' }]
  },
  renderHTML({ HTMLAttributes }) {
    return ['div', HTMLAttributes, 0]
  },
})

/**
 * RawStyle carries a <style> block (e.g. @font-face / @import for web fonts)
 * through the document verbatim. ProseMirror ignores <style> unless a rule
 * claims it; this one does. The editor view wraps it so the (invisible)
 * element has a sane host, while serialization emits the bare <style>.
 */
export const RawStyle = Node.create({
  name: 'rawStyle',
  group: 'block',
  atom: true,
  selectable: false,
  draggable: false,
  addAttributes() {
    return { css: { default: '' } }
  },
  parseHTML() {
    return [{ tag: 'style', getAttrs: (element) => ({ css: (element as HTMLElement).textContent || '' }) }]
  },
  renderHTML({ node }) {
    const el = document.createElement('style')
    el.textContent = node.attrs.css
    return el
  },
  addNodeView() {
    return ({ node }) => {
      const dom = document.createElement('div')
      dom.className = 'composer-raw-style'
      dom.contentEditable = 'false'
      const style = document.createElement('style')
      style.textContent = node.attrs.css
      dom.appendChild(style)
      return { dom }
    }
  },
})

/**
 * StylesheetLink carries a <link rel="stylesheet"> (web-font stylesheet)
 * through the document verbatim; the composer view loads it so the font
 * shows while writing.
 */
export const StylesheetLink = Node.create({
  name: 'stylesheetLink',
  group: 'block',
  atom: true,
  selectable: false,
  draggable: false,
  addAttributes() {
    return { href: { default: null } }
  },
  parseHTML() {
    return [{ tag: 'link[rel="stylesheet"]', getAttrs: (element) => ({ href: (element as HTMLElement).getAttribute('href') }) }]
  },
  renderHTML({ node }) {
    return ['link', { rel: 'stylesheet', href: node.attrs.href }]
  },
  addNodeView() {
    return ({ node }) => {
      const dom = document.createElement('div')
      dom.className = 'composer-stylesheet-link'
      dom.contentEditable = 'false'
      const link = document.createElement('link')
      link.rel = 'stylesheet'
      link.href = node.attrs.href
      dom.appendChild(link)
      return { dom }
    }
  },
})

export interface ComposerEditorHandlers {
  onUpdate?: () => void
  onPasteImage?: (file: File) => void
  onDropImage?: (file: File) => void
  onDropFile?: (file: File) => void
  onDropFilePaths?: (paths: string[]) => void
  onShiftTab?: () => void
}

/**
 * Create a configured TipTap editor for the composer
 */
export function createComposerEditor(
  element: HTMLElement,
  handlers: ComposerEditorHandlers = {}
): Editor {
  // Apply the user's spellcheck settings (on/off + enabled dictionaries).
  syncSpellcheckLanguages()

  return new Editor({
    element,
    extensions: [
      StarterKit,
      Spellcheck,
      Underline,
      ExtendedTextStyle,
      ExtendedColor,
      FontSize,
      FontFamily,
      PreserveStyles,
      StyledDiv,
      RawStyle,
      StylesheetLink,
      TextAlign.configure({
        types: ['paragraph'],
      }),
      ExtendedTable.configure({
        resizable: false,
      }),
      TableRow,
      ExtendedTableCell,
      ExtendedTableHeader,
      ExtendedLink.configure({
        openOnClick: false,
      }),
      ComposerImage.configure({
        inline: true,
        allowBase64: true,
      }),
      Placeholder.configure({
        placeholder: get(_)('composer.writePlaceholder'),
      }),
      Extension.create({
        // User-configurable editor keys ([editor] in keybindings.toml). Runs
        // before StarterKit/Underline (priority) so remapped chords win and
        // the built-in Mod-b/i/u are swallowed when the user moved them.
        name: 'composerKeymap',
        priority: 1000,
        addKeyboardShortcuts() {
          const shortcuts: Record<string, () => boolean> = {}
          const bind = (actionId: string, run: () => boolean) => {
            for (const chord of bindings(actionId)) {
              const pm = toProseMirror(chord)
              if (pm) shortcuts[pm] = run
            }
          }
          bind('editor.bold', () => this.editor.commands.toggleBold())
          bind('editor.italic', () => this.editor.commands.toggleItalic())
          bind('editor.underline', () => this.editor.commands.toggleUnderline())
          bind('editor.focus_back', () => {
            handlers.onShiftTab?.()
            return true
          })
          // Built-in formatting chords that the user has moved elsewhere
          // must not keep working under their old key.
          for (const builtin of ['Mod-b', 'Mod-i', 'Mod-u']) {
            if (!(builtin in shortcuts)) shortcuts[builtin] = () => true
          }
          // Send chords must not insert anything (Mod-Enter would be a hard
          // break); the composer's window handler performs the send.
          for (const chord of bindings('composer.send')) {
            const pm = toProseMirror(chord)
            if (pm && !(pm in shortcuts)) shortcuts[pm] = () => true
          }
          return shortcuts
        },
      }),
    ],
    content: '',
    editorProps: {
      attributes: {
        class: 'composer-editor focus:outline-none min-h-[200px] p-3',
        // Disable native webview spellcheck; the Spellcheck extension renders
        // its own (consistent, multi-language) squiggles in this surface.
        spellcheck: 'false',
      },
      // Handle paste events for images
      handlePaste: (view, event) => {
        // Try clipboardData.items first
        const items = event.clipboardData?.items
        if (items) {
          for (const item of items) {
            if (item.type.startsWith('image/')) {
              event.preventDefault()
              const file = item.getAsFile()
              if (file && handlers.onPasteImage) {
                handlers.onPasteImage(file)
              }
              return true
            }
          }
        }

        // Fallback: try clipboardData.files (WebKitGTK may populate this instead of items)
        const files = event.clipboardData?.files
        if (files && files.length > 0) {
          for (const file of Array.from(files)) {
            if (file.type.startsWith('image/')) {
              event.preventDefault()
              if (handlers.onPasteImage) {
                handlers.onPasteImage(file)
              }
              return true
            }
          }
        }

        return false
      },
      // Handle drop events for files (images inline, others as attachments)
      //
      // Three-tier approach for cross-platform compatibility:
      //  1. File objects via dataTransfer.files (macOS/Windows webviews)
      //  2. File URIs via getData('text/uri-list') (standard browsers)
      //  3. ProseMirror state cleanup (WebKitGTK fallback — neither #1 nor #2
      //     work because WebKitGTK provides empty files/getData and instead
      //     inserts file:/// URIs as plain text at the native GTK layer)
      handleDrop: (view, event, _slice, moved) => {
        if (moved) return false

        // Snapshot the doc's plain text BEFORE the drop. The WebKitGTK
        // fallback below uses this to compute the inserted region via a
        // prefix/suffix diff, which sidesteps the impossible boundary
        // problem the old regex-only approach had: when WebKitGTK inserts
        // a file:// URI directly adjacent to user text (e.g. dropping into
        // the middle of "Helloworld" with no space at the cursor), the
        // URI characters are syntactically indistinguishable from the
        // user's surrounding word. The diff knows where the URI starts
        // and ends because it knows what changed. See #224 follow-up.
        const beforeText = view.state.doc.textContent

        // WebKitGTK fallback: after ProseMirror syncs the native text
        // insertion into state, identify the inserted region (= the URI)
        // by diffing against the snapshot, then delete it and dispatch
        // the file paths to the Wails Go backend.
        setTimeout(() => {
          const { doc } = view.state
          const afterText = doc.textContent
          if (afterText === beforeText) return // no insertion; nothing to do

          // Prefix/suffix diff isolates the inserted span. The inserted
          // text is afterText.slice(prefixLen, afterText.length - suffixLen).
          let prefixLen = 0
          const maxPrefix = Math.min(beforeText.length, afterText.length)
          while (
            prefixLen < maxPrefix &&
            beforeText[prefixLen] === afterText[prefixLen]
          ) {
            prefixLen++
          }
          let suffixLen = 0
          const maxSuffix = Math.min(
            beforeText.length - prefixLen,
            afterText.length - prefixLen,
          )
          while (
            suffixLen < maxSuffix &&
            beforeText[beforeText.length - 1 - suffixLen] ===
              afterText[afterText.length - 1 - suffixLen]
          ) {
            suffixLen++
          }
          const insertedText = afterText.slice(
            prefixLen,
            afterText.length - suffixLen,
          )

          // Extract file URIs from the inserted region only. \S+ is safe
          // here because the region is delimited by the diff, not by
          // whatever happens to surround the URI in user content.
          const uris = Array.from(
            insertedText.matchAll(/file:\/\/\/\S+/g),
            m => m[0].trim(),
          )
          if (uris.length === 0) return // not a file drop

          // Map text positions to doc positions for the deletion.
          const startDocPos = textPosToDocPos(doc, prefixLen)
          const endDocPos = textPosToDocPos(
            doc,
            prefixLen + insertedText.length,
          )
          if (
            startDocPos < 0 ||
            endDocPos < 0 ||
            startDocPos >= endDocPos
          ) {
            return
          }

          view.dispatch(view.state.tr.delete(startDocPos, endDocPos))

          const paths = uris.map(uri => decodeURIComponent(uri.slice(7)))
          if (paths.length > 0) {
            handlers.onDropFilePaths?.(paths)
          }
        }, 200)

        // Case 1: File objects (macOS/Windows webviews)
        const files = event.dataTransfer?.files
        if (files?.length) {
          event.preventDefault()
          for (const file of Array.from(files)) {
            if (file.type.startsWith('image/')) {
              handlers.onDropImage?.(file)
              continue
            }
            handlers.onDropFile?.(file)
          }
          return true
        }

        // Case 2: File URIs via getData (standard browsers)
        const uriList = event.dataTransfer?.getData('text/uri-list')
        const textData = event.dataTransfer?.getData('text/plain')
        const pathData = uriList || textData
        if (pathData) {
          const paths = parseFileUris(pathData)
          if (paths.length > 0) {
            event.preventDefault()
            handlers.onDropFilePaths?.(paths)
            return true
          }
        }

        return false
      },
    },
    onUpdate: handlers.onUpdate,
  })
}
