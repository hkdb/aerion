// Calendar extension i18n registration.
//
// Auto-discovered by core's initI18n() via import.meta.glob — DO NOT add a
// manual import to frontend/src/lib/i18n/index.ts for new locales. Just add
// a register() line below and a matching locales/<code>.json file.
//
// Top-level key is "calendar" (see locales/en.json). No collision with the
// "contacts" namespace or core's keys.

import { register } from 'svelte-i18n'

export function registerExtensionI18n(): void {
  register('en', () => import('./locales/en.json'))
  register('cs', () => import('./locales/cs.json'))
  register('de', () => import('./locales/de.json'))
  register('es', () => import('./locales/es.json'))
  register('fr', () => import('./locales/fr.json'))
  register('it', () => import('./locales/it.json'))
  register('ja', () => import('./locales/ja.json'))
  register('nb', () => import('./locales/nb.json'))
  register('pl', () => import('./locales/pl.json'))
  register('pt-BR', () => import('./locales/pt-BR.json'))
  register('tr', () => import('./locales/tr.json'))
  register('vi', () => import('./locales/vi.json'))
  register('zh-CN', () => import('./locales/zh-CN.json'))
  register('zh-HK', () => import('./locales/zh-HK.json'))
  register('zh-TW', () => import('./locales/zh-TW.json'))
}
