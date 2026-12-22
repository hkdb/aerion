import './app.css'
import { initI18n } from './lib/i18n'
import ComposerApp from './ComposerApp.svelte'
import { mount } from 'svelte'
// @ts-ignore - wailsjs path
import { GetKeybindings } from '../wailsjs/go/app/ComposerApp'
import { initKeymap } from './lib/keyboard/init'

// Initialize i18n and wait for locale to load before mounting
// ($_ throws if called before the locale is ready). The keymap is read-only
// here: the main window owns the file and reports its problems.
async function bootstrap() {
  await initI18n()
  await initKeymap({ load: GetKeybindings })
  mount(ComposerApp, { target: document.getElementById('app')! })
}

bootstrap()
