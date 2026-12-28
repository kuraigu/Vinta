/**
 * @fileoverview Coordinates backend system events with the frontend UI.
 *
 * Listens for OS events from the Go backend (media updates, toast notifications,
 * display changes, battery/wireless status, hotkeys) and triggers UI updates.
 */

import type { Component } from 'svelte'
import { get } from 'svelte/store'
import { Events } from '$lib/events'
import {
  CheckPostUpdateInstalled,
  GetStagedUpdate,
  RequestMediaUpdate,
  IsPrivacySensitiveDisplayActive
} from '../../bindings/Vinta/backend/app.js'
import { registerFullscreenEvents } from './islandEvents/fullscreenEvents'
import { registerHardwareSync } from './islandEvents/hardwareSync'
import HomePage from '../pages/HomePage.svelte'
import MediaPage, { config as mediaConfig } from '../pages/MediaPage.svelte'
import Notification, {
  config as notifConfig
} from '../components/Notification.svelte'
import SettingsPage, {
  config as settingsConfig
} from '../pages/SettingsPage.svelte'
import FileShelfPage, {
  config as fileShelfConfig
} from '../pages/FileShelfPage.svelte'
import {
  initFileShelfStore,
  addFilesToShelf,
  consumePendingShelfPaths
} from '../stores/fileShelf'
import { playNotifChime } from './audioService'
import {
  themeStore,
  globalMediaStore,
  audioPeakStore,
  notifData,
  commitNotifications,
  notificationPermissionDenied,
  suppressExternalNotifications,
  notifSoundStore,
  effectiveDndStore,
  notifVolumeStore,
  notifAutoWakeStore,
  notifSatelliteEnabledStore,
  autoPrivacyModeStore,
  mutedNotifAppsStore,
  screenShareDetectedStore,
  activeOverlayStore,
  pageVisibilityStore,
  homeWidgetsVisibilityStore,
  hiddenPillOffsetXStore,
  activeSettingsTabStore,
  updateInfoStore,
  updateLifecycleStatusStore,
  updatePromptVisibleStore,
  downloadProgressStore,
  triggerUpdateCheck,
  triggerDownload,
  autoCheckUpdatesStore,
  autoDownloadUpdatesStore,
  appInfoStore,
  type IslandConfig,
  type MediaData,
  type MediaSessionItem,
  type UpdateCheckResult,
  type DownloadProgress,
  hasCompletedOnboardingStore
} from '../store'
import type { MonitorInfo } from '../../bindings/Vinta/backend/models.js'
import {
  notifyUpdateAvailable,
  notifyPostUpdateInstalled
} from './vintaNotification.js'
import { showSatelliteNotification } from '../stores/notificationSatellite'
import {
  createNotificationBurstShield,
  notifBurstSummaryStore,
  clearNotifBurstSummary
} from './notificationBurstShield'
import { getDeveloperAnnouncements } from './announcementsService'
import {
  triggerFullScreenshot,
  triggerRegionScreenshot,
  toggleScreenRecording
} from '../stores/captureStore'

/**
 * Callbacks provided by the island orchestrator to handle system and runtime events.
 */
export interface IslandEventCallbacks {
  showWidget: () => void
  hideWidget: () => void
  navigateTo: (page: Component, config: IslandConfig, expand?: boolean) => void
  triggerGlow: () => void
  getIsHidden: () => boolean
  getIsExpanded: () => boolean
  getActivePage: () => Component
  getIsPageDormant: () => boolean
  onHideTrigger: () => void
  onMonitorChanged: (mon: MonitorInfo) => void
  onRefreshDisplay: () => void
  onRelocateOffset?: (newOffset: number) => void
  onNotificationWake?: () => void
  onHotkeyToggle?: () => void
  onQuickNotesHotkey?: () => void
  onModeSwitchHotkey?: () => void
  onAppsLauncherHotkey?: () => void
  onDesktopAppsHotkey?: () => void
  onOmniSearchHotkey?: () => void
}

/**
 * Subscribes to OS background events, media updates, notifications, and hardware status polling.
 *
 * @param callbacks Orchestration callbacks for navigation, visibility, and display refreshes.
 * @returns Teardown function to clean up all active event subscriptions and timers.
 */
export function initIslandEvents(callbacks: IslandEventCallbacks): () => void {
  const unsubs: (() => void)[] = []

  function onEvent<T = unknown>(
    eventName: string,
    callback: (data: T) => void
  ): () => void {
    const unsub = Events.OnGlobal(eventName, (ev: any) => {
      const data =
        ev?.data !== undefined
          ? Array.isArray(ev.data)
            ? ev.data[0]
            : ev.data
          : ev
      callback(data)
    })
    unsubs.push(unsub)
    return unsub
  }

  // Cross-window suppression of external notifications during showcase
  if (__VINTA_DEVTEST__) {
    onEvent('devtest-suppress-notifications', (data: any) => {
      const suppress = typeof data?.suppress === 'boolean' ? data.suppress : true
      suppressExternalNotifications.set(suppress)
    })
  }

  // System Tray & Theme toggles
  onEvent('toggle-theme', () => {
    themeStore.update((t) => (t === 'dark-gold' ? 'nord-frost' : 'dark-gold'))
  })

  onEvent('show-pill', () => {
    callbacks.showWidget()
  })

  onEvent('open-settings', () => {
    callbacks.showWidget()
    callbacks.navigateTo(SettingsPage, settingsConfig, true)
  })

  onEvent('reset-position', () => {
    hiddenPillOffsetXStore.set(0)
    callbacks.onRelocateOffset?.(0)
    callbacks.showWidget()
  })

  onEvent('open-onboarding', () => {
    hasCompletedOnboardingStore.set(false)
    callbacks.showWidget()
  })

  // Pre-warm developer announcements cache so HomePage renders at stable height
  void getDeveloperAnnouncements()

  onEvent('hotkey-toggle-island', () => {
    if (callbacks.onHotkeyToggle) {
      callbacks.onHotkeyToggle()
    } else if (callbacks.getIsHidden()) {
      callbacks.showWidget()
    } else {
      callbacks.hideWidget()
    }
  })

  onEvent('hotkey-quick-notes', () => {
    callbacks.onQuickNotesHotkey?.()
  })

  onEvent('hotkey-mode-switch', () => {
    callbacks.onModeSwitchHotkey?.()
  })

  onEvent('hotkey-apps-launcher', () => {
    callbacks.onAppsLauncherHotkey?.()
  })

  onEvent('hotkey-desktop-apps', () => {
    callbacks.onDesktopAppsHotkey?.()
  })

  onEvent('hotkey-omni-search', () => {
    callbacks.onOmniSearchHotkey?.()
  })

  onEvent('hotkey-capture-full', () => {
    void triggerFullScreenshot()
  })

  onEvent('hotkey-capture-region', () => {
    void triggerRegionScreenshot()
  })

  onEvent('hotkey-capture-record', () => {
    void toggleScreenRecording()
  })

  registerFullscreenEvents(onEvent, callbacks)

  // Media Playback Updates
  let prevIsPlaying = false
  onEvent('media-update', (data: Record<string, unknown>) => {
    if (!data) return

    const title = ((data.title as string) || '').trim()
    const artist = ((data.artist as string) || '').trim()
    const hasValidTrackInfo = title.length > 0 || artist.length > 0
    const hasPlaybackControls =
      Boolean(data.canPlay) ||
      Boolean(data.canPause) ||
      Boolean(data.canGoNext) ||
      Boolean(data.canGoPrev)

    const isIncomingAvailable =
      data.isAvailable !== false && hasValidTrackInfo && hasPlaybackControls
    const isIncomingPlaying = Boolean(data.isPlaying) && isIncomingAvailable
    if (
      callbacks.getIsPageDormant() &&
      !isIncomingPlaying &&
      !get(globalMediaStore).isPlaying
    ) {
      return
    }

    globalMediaStore.update((m) => {
      const isLocked = Boolean(
        (m as unknown as Record<string, unknown>)._isPlayStateLocked
      )
      const incomingTitle = ((data.title as string) || '').trim()
      const incomingArtist = ((data.artist as string) || '').trim()
      const incomingArt = (data.albumArt as string) || ''
      const incomingSourceApp = (data.sourceApp as string) || ''
      const currentTitle = (m.title || '').trim()
      const currentArtist = (m.artist || '').trim()

      const isSameTrack =
        incomingTitle === currentTitle &&
        (incomingArtist === currentArtist ||
          !incomingArtist ||
          !currentArtist) &&
        (!incomingSourceApp ||
          !m.sourceApp ||
          incomingSourceApp === m.sourceApp)

      const resolvedAlbumArt = incomingArt
        ? incomingArt
        : isSameTrack && m.albumArt
          ? m.albumArt
          : isIncomingAvailable && incomingTitle === currentTitle && m.albumArt
            ? m.albumArt
            : ''

      if (!isIncomingAvailable) {
        return {
          ...m,
          isAvailable: false,
          isPlaying: false,
          _isPlayStateLocked: false
        }
      }

      const filteredSessions = Array.isArray(data.sessions)
        ? (data.sessions as Array<Record<string, unknown>>).filter((s) => {
            const sTitle = ((s.title as string) || '').trim()
            const sArtist = ((s.artist as string) || '').trim()
            return sTitle.length > 0 || sArtist.length > 0
          })
        : []

      return {
        ...(data as unknown as MediaData),
        sessions: filteredSessions as unknown as MediaSessionItem[],
        albumArt: resolvedAlbumArt,
        isPlaying: isLocked ? m.isPlaying : Boolean(data.isPlaying),
        _isPlayStateLocked: isLocked
      }
    })

    const isPlaying = isIncomingPlaying
    if (
      isPlaying &&
      !prevIsPlaying &&
      !callbacks.getIsExpanded() &&
      callbacks.getActivePage() === HomePage &&
      get(pageVisibilityStore).media &&
      get(hasCompletedOnboardingStore)
    ) {
      callbacks.navigateTo(MediaPage, mediaConfig, false)
    } else if (!isPlaying && prevIsPlaying) {
      callbacks.onHideTrigger()
    }
    prevIsPlaying = isPlaying
  })

  // Audio Peak Visualizer Feed
  onEvent('audio-peak', (data: Record<string, unknown>) => {
    const activePage = callbacks.getActivePage()
    const isMediaOnMediaPage =
      activePage === MediaPage && get(pageVisibilityStore).media !== false
    const isMediaOnHomePage =
      activePage === HomePage &&
      callbacks.getIsExpanded() &&
      get(homeWidgetsVisibilityStore).media !== false
    if (
      callbacks.getIsHidden() ||
      callbacks.getIsPageDormant() ||
      (!isMediaOnMediaPage && !isMediaOnHomePage)
    ) {
      return
    }
    if (data && typeof data.peak === 'number') {
      audioPeakStore.set(data.peak as number)
    }
  })

  // System Notifications (with in-place burst summary & alert cooldown)
  const NOTIF_CHIME_COOLDOWN_MS = 1500
  const NOTIF_GLOW_COOLDOWN_MS = 1500
  const PRIVACY_CHECK_COOLDOWN_MS = 3000
  const BURST_BATCH_FLUSH_MS = 250
  const BURST_SUMMARY_RESET_MS = 10000
  const burstShield = createNotificationBurstShield()
  let lastChimeAt = 0
  let lastGlowAt = 0
  let lastPrivacyCheckAt = 0
  let burstSummaryResetTimer: ReturnType<typeof setTimeout> | null = null
  let pendingBurstNotifs: Array<{
    notif: {
      id: number
      nativeId?: number
      appName: string
      aumid: string
      icon?: string
      appLogo: string
      title: string
      message: string
      heroImage?: string
      timestamp: number
    }
    isVintaSelf: boolean
  }> = []
  let pendingBurstSummary: {
    appKey: string
    appName: string
    count: number
  } | null = null
  let burstFlushTimer: ReturnType<typeof setTimeout> | null = null

  function flushPendingBurstNotifications(): void {
    burstFlushTimer = null
    if (pendingBurstNotifs.length > 0) {
      const batch = pendingBurstNotifs
      pendingBurstNotifs = []
      commitNotifications((items) => {
        const next = [...items]
        for (const { notif, isVintaSelf } of batch) {
          if (notif.nativeId) {
            if (next.some((item) => item.nativeId === notif.nativeId)) continue
          }
          if (isVintaSelf) {
            const idx = next.findIndex(
              (item) =>
                item.title === notif.title &&
                item.appName.toLowerCase().startsWith('vinta')
            )
            if (idx !== -1) {
              if (notif.nativeId && !next[idx].nativeId) {
                next[idx] = { ...next[idx], nativeId: notif.nativeId }
              }
              continue
            }
          }
          next.unshift(notif)
        }
        return next
      })
    }
    if (pendingBurstSummary) {
      notifBurstSummaryStore.set(pendingBurstSummary)
      pendingBurstSummary = null
    }
  }

  unsubs.push(() => {
    if (burstFlushTimer) clearTimeout(burstFlushTimer)
    if (burstSummaryResetTimer) clearTimeout(burstSummaryResetTimer)
  })

  const recentAppLogos = new Map<string, string>()

  type IncomingNotifPayload = {
    id?: number
    appName?: string
    aumid?: string
    icon?: string
    appLogo?: string
    title?: string
    message?: string
    heroImage?: string
    isShowcase?: boolean
  }

  function handleIncomingNotification(p: IncomingNotifPayload): void {
      if (!p || (get(suppressExternalNotifications) && !p.isShowcase)) {
        return
      }

      const appName = p.appName || ''
      const aumid = p.aumid || ''
      const title = p.title || ''
      const message = p.message || ''

      const mutedList = get(mutedNotifAppsStore) || []
      const appKey = (aumid || appName).trim().toLowerCase()
      const nameKey = appName.trim().toLowerCase()
      if (
        !p.isShowcase &&
        mutedList.some((m) => {
          const mk = m.trim().toLowerCase()
          return mk && (mk === appKey || mk === nameKey)
        })
      ) {
        return
      }

      let resolvedAppLogo = p.appLogo || ''
      if (appKey) {
        if (resolvedAppLogo) {
          if (recentAppLogos.size >= 64 && !recentAppLogos.has(appKey)) {
            const oldest = recentAppLogos.keys().next().value
            if (oldest !== undefined) recentAppLogos.delete(oldest)
          }
          recentAppLogos.set(appKey, resolvedAppLogo)
        } else {
          resolvedAppLogo = recentAppLogos.get(appKey) || ''
        }
      }

      const now = Date.now()
      const shieldState = p.isShowcase
        ? { shielded: false, justTripped: false, burstCount: 1 }
        : burstShield.evaluate(appKey || 'unknown', now)

      const newNotif = {
        id: now + Math.floor(Math.random() * 100000),
        nativeId: p.id,
        appName,
        aumid,
        icon: p.icon || resolvedAppLogo || undefined,
        appLogo: resolvedAppLogo,
        title,
        message,
        heroImage: p.heroImage,
        timestamp: now
      }

      const isVintaSelf =
        aumid.toLowerCase().includes('freematrixstudios.vinta') ||
        appName.toLowerCase().startsWith('vinta')

      // During a burst, keep the pill mounted and batch inbox commits + summary updates
      // instead of re-animating, chiming, or hiding the island on every message.
      if (shieldState.shielded) {
        pendingBurstNotifs.push({ notif: newNotif, isVintaSelf })
        pendingBurstSummary = {
          appKey: appKey || 'unknown',
          appName: appName || 'Notification',
          count: shieldState.burstCount
        }
        if (burstSummaryResetTimer) clearTimeout(burstSummaryResetTimer)
        burstSummaryResetTimer = setTimeout(() => {
          burstSummaryResetTimer = null
          clearNotifBurstSummary()
        }, BURST_SUMMARY_RESET_MS)
        if (!burstFlushTimer) {
          burstFlushTimer = setTimeout(
            flushPendingBurstNotifications,
            BURST_BATCH_FLUSH_MS
          )
        }
        return
      }

      clearNotifBurstSummary()

      if (
        get(autoPrivacyModeStore) &&
        now - lastPrivacyCheckAt >= PRIVACY_CHECK_COOLDOWN_MS
      ) {
        lastPrivacyCheckAt = now
        IsPrivacySensitiveDisplayActive()
          .then((active) => {
            screenShareDetectedStore.set(Boolean(active))
          })
          .catch(() => {})
      }

      let isDuplicate = false
      commitNotifications((items) => {
        if (p.id) {
          const idx = items.findIndex((item) => item.nativeId === p.id)
          if (idx !== -1) {
            isDuplicate = true
            return items
          }
        }
        if (isVintaSelf) {
          const idx = items.findIndex(
            (item) =>
              item.title === title &&
              item.appName.toLowerCase().startsWith('vinta')
          )
          if (idx !== -1) {
            isDuplicate = true
            // If already added by in-app dispatch, update its nativeId rather than duplicating
            if (p.id && !items[idx].nativeId) {
              items[idx] = { ...items[idx], nativeId: p.id }
            }
            return items
          }
        }
        return [newNotif, ...items]
      })

      if (isDuplicate) {
        return
      }

      const isNotifEnabled = get(pageVisibilityStore).notifications
      const currentPage = callbacks.getActivePage()
      const isExpanded = callbacks.getIsExpanded()
      const mediaIsActive =
        currentPage === MediaPage && get(globalMediaStore).isPlaying

      const isNotifOverlayOpen = get(activeOverlayStore) === 'notifications'

      const shouldShowSatellite =
        !get(effectiveDndStore) &&
        isNotifEnabled &&
        get(notifSatelliteEnabledStore) &&
        (isExpanded || mediaIsActive) &&
        !isNotifOverlayOpen &&
        currentPage !== Notification

      if (shouldShowSatellite) {
        showSatelliteNotification(newNotif)
      } else if (
        !get(effectiveDndStore) &&
        get(notifAutoWakeStore) &&
        isNotifEnabled &&
        !isExpanded &&
        !mediaIsActive &&
        get(hasCompletedOnboardingStore)
      ) {
        if (currentPage !== Notification || callbacks.getIsHidden()) {
          callbacks.onNotificationWake?.()
          callbacks.showWidget()
          callbacks.navigateTo(Notification, notifConfig, false)
        }
        if (now - lastGlowAt >= NOTIF_GLOW_COOLDOWN_MS) {
          lastGlowAt = now
          callbacks.triggerGlow()
        }
      }

      if (
        get(notifSoundStore) &&
        !get(effectiveDndStore) &&
        isNotifEnabled &&
        now - lastChimeAt >= NOTIF_CHIME_COOLDOWN_MS
      ) {
        lastChimeAt = now
        playNotifChime(get(notifVolumeStore))
      }
      if (isNotifEnabled && (!callbacks.getIsHidden() || shouldShowSatellite)) {
        callbacks.showWidget()
        callbacks.onHideTrigger()
      }
  }

  onEvent('notification', (payload: IncomingNotifPayload) => {
    const p = (Array.isArray(payload) ? payload[0] : payload) || {}
    handleIncomingNotification(p)
  })

  onEvent(
    'notification_batch',
    (payload: { items?: IncomingNotifPayload[] } | IncomingNotifPayload[]) => {
      const items = Array.isArray(payload) ? payload : payload?.items
      if (!Array.isArray(items)) return
      for (const item of items) {
        if (item) handleIncomingNotification(item)
      }
    }
  )

  onEvent(
    'notification_update',
    (payload: {
      id?: number
      appName?: string
      aumid?: string
      icon?: string
      appLogo?: string
      title?: string
      message?: string
      heroImage?: string
    }) => {
      if (!payload) return
      notifData.update((items) => {
        let updated = false
        const next = items.map((it) => {
          const matchesId = payload.id && it.nativeId === payload.id
          const matchesContent =
            !it.nativeId &&
            it.title === payload.title &&
            (it.appName === payload.appName || it.aumid === payload.aumid)
          if (matchesId || matchesContent) {
            updated = true
            return {
              ...it,
              appName: payload.appName || it.appName,
              aumid: payload.aumid || it.aumid,
              icon: payload.icon || it.icon,
              appLogo: payload.appLogo || it.appLogo,
              heroImage:
                payload.heroImage !== undefined
                  ? payload.heroImage
                  : it.heroImage
            }
          }
          return it
        })
        return updated ? next : items
      })
    }
  )

  onEvent('notification_permission_denied', () => {
    notificationPermissionDenied.set(true)
    if (get(pageVisibilityStore).notifications) {
      callbacks.showWidget()
      callbacks.navigateTo(Notification, notifConfig, true)
    }
  })

  // Navigation to Settings via Events bus
  onEvent<{ tab?: string }>('vinta:navigate-settings', (data) => {
    if (data?.tab) {
      activeSettingsTabStore.set(data.tab)
    }
    callbacks.showWidget()
    callbacks.navigateTo(SettingsPage, settingsConfig, true)
  })

  // Application Updates
  const AUTO_UPDATE_INTERVAL_MS = 3 * 60 * 60 * 1000
  let lastAutoUpdateCheckMs = 0

  function autoStageUpdateIfEligible(data: UpdateCheckResult): void {
    if (
      !data.updateAvailable ||
      !get(autoDownloadUpdatesStore) ||
      !get(appInfoStore).isOfficialBuild
    ) {
      return
    }
    const downloadUrl = data.isPortable
      ? data.release?.portableUrl || ''
      : data.release?.installerUrl || ''
    if (!downloadUrl || downloadUrl.includes('mock.vinta.app')) return
    const curStatus = get(updateLifecycleStatusStore)
    if (
      curStatus === 'idle' ||
      curStatus === 'available' ||
      curStatus === 'error'
    ) {
      void triggerDownload(downloadUrl, data.release?.checksumsUrl || '')
    }
  }

  function runAutoUpdateCheck(force: boolean): void {
    if (!get(autoCheckUpdatesStore)) return
    lastAutoUpdateCheckMs = Date.now()
    void triggerUpdateCheck(force)
      .then((res) => {
        if (res && res.updateAvailable && get(autoCheckUpdatesStore)) {
          updatePromptVisibleStore.set(true)
          notifyUpdateAvailable(res.latestVersion)
          callbacks.showWidget()
          autoStageUpdateIfEligible(res)
        }
      })
      .catch(() => {})
  }

  onEvent('update:download-progress', (data: DownloadProgress) => {
    if (!data) return
    downloadProgressStore.set(data)
    if (
      data.status === 'downloading' ||
      data.status === 'paused' ||
      data.status === 'verifying' ||
      data.status === 'ready' ||
      data.status === 'error'
    ) {
      updateLifecycleStatusStore.set(data.status)
    }
  })

  onEvent('update:available', (data: UpdateCheckResult) => {
    if (data && data.updateAvailable) {
      lastAutoUpdateCheckMs = Date.now()
      updateInfoStore.set(data)
      const curStatus = get(updateLifecycleStatusStore)
      if (curStatus === 'idle' || curStatus === 'error') {
        updateLifecycleStatusStore.set('available')
      }
      if (get(autoCheckUpdatesStore)) {
        updatePromptVisibleStore.set(true)
        notifyUpdateAvailable(data.latestVersion)
        callbacks.showWidget()
        autoStageUpdateIfEligible(data)
      }
    }
  })

  if (typeof GetStagedUpdate === 'function') {
    GetStagedUpdate()
      .then((staged) => {
        if (staged?.assetPath) {
          updateLifecycleStatusStore.set('ready')
          downloadProgressStore.set({
            status: 'ready',
            downloadedBytes: 100,
            totalBytes: 100,
            percentage: 100,
            speedBytesPerSec: 0
          })
        }
      })
      .catch(() => {})
  }

  if (get(autoCheckUpdatesStore)) {
    runAutoUpdateCheck(false)
  }

  function handleUpdateWakeCheck(): void {
    if (document.hidden) return
    if (Date.now() - lastAutoUpdateCheckMs >= AUTO_UPDATE_INTERVAL_MS) {
      runAutoUpdateCheck(true)
    }
  }

  window.addEventListener('focus', handleUpdateWakeCheck)
  document.addEventListener('visibilitychange', handleUpdateWakeCheck)

  if (typeof CheckPostUpdateInstalled === 'function') {
    CheckPostUpdateInstalled()
      .then((newVer: string) => {
        if (newVer) {
          notifyPostUpdateInstalled(newVer)
          callbacks.showWidget()
        }
      })
      .catch(() => {})
  }

  // Monitor Display Geometry
  onEvent('monitor-changed', (mon: MonitorInfo) => {
    if (mon && mon.id) {
      callbacks.onMonitorChanged(mon)
    }
  })

  // Native File Drop into File Holding Shelf
  void initFileShelfStore().then(() =>
    consumePendingShelfPaths().then((added) => {
      if (added.length > 0 && get(pageVisibilityStore).fileshelf !== false) {
        callbacks.showWidget()
        callbacks.triggerGlow()
        callbacks.navigateTo(FileShelfPage, fileShelfConfig, true)
      }
    })
  )
  onEvent('vinta-files-dropped', (rawPayload: unknown) => {
    const droppedPaths: string[] = Array.isArray(rawPayload)
      ? rawPayload
      : typeof rawPayload === 'string'
        ? [rawPayload]
        : []
    if (droppedPaths.length === 0) return
    if (get(pageVisibilityStore).fileshelf === false) return
    void addFilesToShelf(droppedPaths).then((added) => {
      if (added.length > 0) {
        callbacks.showWidget()
        callbacks.triggerGlow()
        callbacks.navigateTo(FileShelfPage, fileShelfConfig, true)
      }
    })
  })

  // Immediate Media State Query
  if (typeof RequestMediaUpdate === 'function') {
    RequestMediaUpdate()
  }

  const cleanupHardwareSync = registerHardwareSync(
    onEvent,
    unsubs,
    callbacks.getIsHidden
  )

  return () => {
    cleanupHardwareSync()
    window.removeEventListener('focus', handleUpdateWakeCheck)
    document.removeEventListener('visibilitychange', handleUpdateWakeCheck)
    unsubs.forEach((unsub) => {
      try {
        unsub()
      } catch {
        // Ignore unsubscription error
      }
    })
    unsubs.length = 0
  }
}
