/**
 * @fileoverview Global hotkey and in-window keyboard shortcut handlers for App.svelte.
 */

import type { Component } from 'svelte'
import { get } from 'svelte/store'
import { Events } from '$lib/events'
import { FocusWindow } from '../../bindings/Vinta/backend/app.js'
import HomePage from '../pages/HomePage.svelte'
import NotesPage, { config as notesConfig } from '../pages/NotesPage.svelte'
import {
  activeOverlayStore,
  activePageIdStore,
  appsLauncherHotkeyStore,
  appsOverlayTabStore,
  omniSearchHotkeyStore,
  hasCompletedOnboardingStore,
  pageVisibilityStore,
  type AppsOverlayTab,
  type IslandConfig,
  type OverlayPageId
} from '../store'
import { getFallbackPage } from '../utils/navigation'
import { getFocusableElements, getTopDialogEntry } from '../utils/dialogStack'
import { PAGE_ID_BY_COMPONENT } from './pageRegistry'

export interface IslandHotkeyContext {
  getActivePage: () => Component
  setActivePage: (page: Component, config: IslandConfig) => void
  getExpanded: () => boolean
  setExpanded: (expanded: boolean) => void
  getIsHidden: () => boolean
  showWidget: () => void
  hideWidget: (reason?: 'manual' | 'auto') => void
  navigateTo: (page: Component, config: IslandConfig, expand?: boolean) => void
  openOverlay: (
    overlay: OverlayPageId,
    options?: { appsTab?: AppsOverlayTab; skipAnimation?: boolean }
  ) => void
  closeOverlay: () => void
  syncMinimalBounds: () => void
  toggleOmniSearch?: () => void
}

export interface WindowKeydownContext {
  getActivePage: () => Component
  getExpanded: () => boolean
  getIsHidden: () => boolean
  isGestureBusy: () => boolean
  finishDragGesture: () => void
  showWidget: () => void
  navigateTo: (page: Component, config: IslandConfig, expand?: boolean) => void
  openOverlay: (
    overlay: OverlayPageId,
    options?: { appsTab?: AppsOverlayTab; skipAnimation?: boolean }
  ) => void
  closeOverlay: () => void
  goBack: () => void
  goForward: () => void
  collapseMinimal: () => void
  toggleOmniSearch?: () => void
}

/**
 * Matches a KeyboardEvent against a configured accelerator string (e.g. `Alt+Shift+K`).
 */
export function matchesAccelerator(e: KeyboardEvent, accel: string): boolean {
  const trimmed = accel.trim()
  if (!trimmed) return false
  const parts = trimmed.split('+').map((p) => p.trim().toUpperCase())
  const keyPart = parts.pop()
  if (!keyPart) return false
  const needCtrl = parts.includes('CTRL') || parts.includes('CONTROL')
  const needAlt = parts.includes('ALT')
  const needShift = parts.includes('SHIFT')
  const needMeta = parts.includes('SUPER') || parts.includes('META')
  if (
    (e.ctrlKey || e.metaKey) !== (needCtrl || needMeta) ||
    e.altKey !== needAlt ||
    e.shiftKey !== needShift
  ) {
    return false
  }
  const pressed = e.key === ' ' ? 'SPACE' : e.key.toUpperCase()
  return pressed === keyPart
}

/**
 * Blocks default WebView browser reload/print/zoom/find shortcuts unless opted in.
 */
export function disableBrowserShortcuts(e: KeyboardEvent): void {
  if (e.defaultPrevented) return
  const target = e.target as HTMLElement | null
  if (target?.closest('[data-allow-browser-shortcut]')) return
  const mod = e.ctrlKey || e.metaKey
  const key = e.key.toLowerCase()
  if (
    e.key === 'F5' ||
    e.key === 'F3' ||
    (mod &&
      (key === 'p' ||
        key === 's' ||
        key === 'u' ||
        key === 'r' ||
        key === 'g' ||
        key === '=' ||
        key === '+' ||
        key === '-' ||
        key === '0'))
  ) {
    e.preventDefault()
  }
}

/**
 * Creates the window keydown failsafe for launcher hotkey, Alt+Arrow history, Alt+1..9 dock jump, and Escape.
 */
export function createWindowKeydownHandler(ctx: WindowKeydownContext) {
  return (e: KeyboardEvent) => {
    if (e.defaultPrevented) return
    if (matchesAccelerator(e, get(omniSearchHotkeyStore))) {
      e.preventDefault()
      if (ctx.getIsHidden()) ctx.showWidget()
      ctx.toggleOmniSearch?.()
      return
    }

    if (matchesAccelerator(e, get(appsLauncherHotkeyStore))) {
      e.preventDefault()
      if (ctx.getIsHidden()) ctx.showWidget()
      if (get(activeOverlayStore) === 'apps') {
        appsOverlayTabStore.set('island')
        Events.Emit('vinta:focus-apps-search')
      } else {
        ctx.openOverlay('apps', { appsTab: 'island', skipAnimation: true })
      }
      return
    }
    if (e.altKey && !e.ctrlKey && !e.metaKey && e.key === 'ArrowLeft') {
      if (
        ctx.getExpanded() &&
        !ctx.getIsHidden() &&
        get(activeOverlayStore) === null
      ) {
        e.preventDefault()
        ctx.goBack()
      }
      return
    }
    if (e.altKey && !e.ctrlKey && !e.metaKey && e.key === 'ArrowRight') {
      if (
        ctx.getExpanded() &&
        !ctx.getIsHidden() &&
        get(activeOverlayStore) === null
      ) {
        e.preventDefault()
        ctx.goForward()
      }
      return
    }
    if (e.altKey && !e.ctrlKey && !e.metaKey && e.key >= '1' && e.key <= '9') {
      e.preventDefault()
      Events.Emit('vinta:dock-jump', { index: Number(e.key) - 1 })
      return
    }
    if (e.key === 'Tab' && !e.ctrlKey && !e.metaKey && !e.altKey) {
      if (getTopDialogEntry() || !ctx.getExpanded() || ctx.getIsHidden()) {
        return
      }
      const focusables = getFocusableElements(document.body)
      if (focusables.length === 0) return
      const first = focusables[0]
      const last = focusables[focusables.length - 1]
      const active = document.activeElement as HTMLElement | null
      if (e.shiftKey) {
        if (!active || active === document.body || active === first) {
          e.preventDefault()
          last.focus()
        }
      } else if (!active || active === document.body || active === last) {
        e.preventDefault()
        first.focus()
      }
      return
    }
    if (e.key === 'Escape') {
      if (
        document.querySelector(
          '.ctx-menu, .context-menu, [aria-modal="true"]:not(.overlay-page-shell), .cal-modal-backdrop, .editor-modal-backdrop'
        )
      ) {
        return
      }
      if (ctx.isGestureBusy()) {
        ctx.finishDragGesture()
        return
      }
      if (get(activeOverlayStore) !== null) {
        ctx.closeOverlay()
        return
      }
      if (ctx.getExpanded() && !ctx.getIsHidden()) {
        const fallback = getFallbackPage()
        if (ctx.getActivePage() !== fallback.page) {
          ctx.navigateTo(fallback.page as Component, fallback.config, true)
        } else {
          ctx.collapseMinimal()
        }
      }
    }
  }
}

export function createIslandHotkeyHandlers(ctx: IslandHotkeyContext) {
  const handleHotkeyToggle = () => {
    if (
      !get(hasCompletedOnboardingStore) ||
      get(activePageIdStore) === 'onboarding'
    ) {
      if (ctx.getIsHidden()) {
        ctx.showWidget()
        FocusWindow().catch(() => {})
      } else {
        ctx.hideWidget('manual')
      }
      return
    }
    if (ctx.getExpanded() && !ctx.getIsHidden()) {
      const fallback = getFallbackPage()
      if (ctx.getActivePage() !== fallback.page) {
        ctx.setActivePage(fallback.page as Component, fallback.config)
        activePageIdStore.set(fallback.page === HomePage ? 'home' : 'media')
      }
      ctx.hideWidget('manual')
    } else {
      const fallback = getFallbackPage()
      ctx.navigateTo(fallback.page as Component, fallback.config, true)
      FocusWindow().catch(() => {})
    }
  }

  const handleQuickNotesHotkey = () => {
    if (
      !get(hasCompletedOnboardingStore) ||
      get(activePageIdStore) === 'onboarding' ||
      get(pageVisibilityStore).notes === false
    ) {
      return
    }
    if (
      ctx.getActivePage() === NotesPage &&
      ctx.getExpanded() &&
      !ctx.getIsHidden()
    ) {
      const fallback = getFallbackPage()
      ctx.navigateTo(fallback.page as Component, fallback.config, false)
    } else {
      ctx.navigateTo(NotesPage, notesConfig, true)
      FocusWindow().catch(() => {})
    }
  }

  const handleAppsLauncherHotkey = () => {
    if (
      !get(hasCompletedOnboardingStore) ||
      get(activePageIdStore) === 'onboarding'
    ) {
      return
    }
    if (
      ctx.getExpanded() &&
      !ctx.getIsHidden() &&
      get(activeOverlayStore) === 'apps' &&
      get(appsOverlayTabStore) === 'island'
    ) {
      ctx.closeOverlay()
      return
    }
    if (ctx.getIsHidden()) {
      ctx.showWidget()
    }
    ctx.openOverlay('apps', { appsTab: 'island', skipAnimation: true })
    FocusWindow().catch(() => {})
    Events.Emit('vinta:focus-apps-search')
  }

  const handleOmniSearchHotkey = () => {
    if (
      !get(hasCompletedOnboardingStore) ||
      get(activePageIdStore) === 'onboarding'
    ) {
      return
    }
    if (ctx.getIsHidden()) {
      ctx.showWidget()
    }
    ctx.toggleOmniSearch?.()
    FocusWindow().catch(() => {})
  }

  const handleDesktopAppsHotkey = () => {
    if (
      !get(hasCompletedOnboardingStore) ||
      get(activePageIdStore) === 'onboarding'
    ) {
      return
    }
    if (
      ctx.getExpanded() &&
      !ctx.getIsHidden() &&
      get(activeOverlayStore) === 'apps' &&
      get(appsOverlayTabStore) === 'desktop'
    ) {
      ctx.closeOverlay()
      return
    }
    if (ctx.getIsHidden()) {
      ctx.showWidget()
    }
    ctx.openOverlay('apps', { appsTab: 'desktop', skipAnimation: true })
    FocusWindow().catch(() => {})
  }

  const handleModeSwitchHotkey = () => {
    if (ctx.getIsHidden()) {
      ctx.showWidget()
      FocusWindow().catch(() => {})
      return
    }
    if (ctx.getExpanded()) {
      ctx.setExpanded(false)
      const fallback = getFallbackPage()
      if (ctx.getActivePage() !== fallback.page) {
        ctx.setActivePage(fallback.page as Component, fallback.config)
        activePageIdStore.set(
          PAGE_ID_BY_COMPONENT.get(fallback.page as Component) ?? 'home'
        )
      }
      ctx.syncMinimalBounds()
    } else {
      const fallback = getFallbackPage()
      ctx.navigateTo(fallback.page as Component, fallback.config, true)
      FocusWindow().catch(() => {})
    }
  }

  return {
    handleHotkeyToggle,
    handleQuickNotesHotkey,
    handleAppsLauncherHotkey,
    handleDesktopAppsHotkey,
    handleModeSwitchHotkey,
    handleOmniSearchHotkey
  }
}
