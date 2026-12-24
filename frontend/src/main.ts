/**
 * @fileoverview Application entry point.
 *
 * Mounts the main Vinta island or the developer test window depending on
 * whether the '?window=devtest' query parameter is present in the URL.
 */

import { mount } from 'svelte'
import './style.css'

const urlParams = new URLSearchParams(window.location.search)
const isDevTestWindow =
  __VINTA_DEVTEST__ && urlParams.get('window') === 'devtest'

if (isDevTestWindow && typeof document !== 'undefined') {
  document.documentElement.classList.add('devtest-window-root')
  document.body.classList.add('devtest-window-body')
}

async function bootstrap() {
  const { default: RootComponent } =
    __VINTA_DEVTEST__ && isDevTestWindow
      ? await import('./devtest/DevTestWindow.svelte')
      : await import('./App.svelte')
  return mount(RootComponent, {
    target: document.getElementById('app')!
  })
}

const app = bootstrap()

export default app
