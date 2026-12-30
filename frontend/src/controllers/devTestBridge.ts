import type { Component } from 'svelte'
import { get } from 'svelte/store'
import { Events } from '$lib/events'
import {
  SaveNotifications,
  SendMediaControl
} from '../../bindings/Vinta/backend/app.js'
import { loadPageEntry } from './pageRegistry'
import { getFallbackPage } from '../utils/navigation'
import { refreshStylesheetsAndTheme } from '../themes/engine'
import {
  startAlarmRingingChime,
  stopAlarmRingingChime
} from '../services/audioService'
import { fileShelfStore, clearFileShelf } from '../stores/fileShelf'
import {
  addAlarm,
  cleanShowcaseAlarms,
  dismissRingingAlarm,
  type AlarmRepeat,
  type TimerAppTab
} from '../stores/timerApp'
import { calendarStore } from '../stores/calendarStore'
import {
  debugBoundsOverlay,
  debugLogs,
  debugClassInspector
} from '../stores/debugFlags'
import {
  activePageIdStore,
  alarmSoundPresetStore,
  alarmVolumeStore,
  batteryDataStore,
  devPinnedStore,
  globalMediaStore,
  hasCompletedOnboardingStore,
  isSimulatingBatteryStore,
  isSimulatingWirelessStore,
  notifData,
  simulatedClockStore,
  simulateOfflineStore,
  simulateWeatherStore,
  themeStore,
  timerAppStore,
  timezoneStore,
  weatherLocationStore,
  weatherUnitStore,
  wirelessDataStore,
  type BatteryData,
  type IslandConfig,
  type OverlayPageId,
  type TemperatureUnit,
  type WeatherLocation,
  type WirelessData
} from '../store'

export interface DevTestBridgeContext {
  navigateTo: (page: Component, config: IslandConfig, expand: boolean) => void
  openOverlay: (id: OverlayPageId) => void
  getExpanded: () => boolean
}

/**
 * Unwraps Wails event payloads that may arrive nested inside `.data` or a single-element array.
 */
export function unwrapEventData<T = unknown>(
  ev: { data?: unknown } | unknown
): T {
  const e = ev as { data?: unknown } | undefined
  const raw =
    e?.data !== undefined ? (Array.isArray(e.data) ? e.data[0] : e.data) : ev
  const unwrapped = Array.isArray(raw)
    ? raw[0]
    : ((raw as { data?: unknown })?.data ?? raw)
  return unwrapped as T
}

/**
 * Registers all `devtest-*` Wails event listeners for automated UI verification and showcase scripts.
 */
export function registerDevTestBridge(ctx: DevTestBridgeContext): void {
  Events.On('devtest-navigate', (ev) => {
    const data = unwrapEventData<{ mode?: string; expand?: boolean }>(ev)
    if (!data?.mode) return

    const expand = Boolean(data.expand)
    if (
      !expand &&
      (data.mode === 'fileshelf' ||
        data.mode === 'notes' ||
        data.mode === 'apps' ||
        data.mode === 'settings')
    ) {
      const fallback = getFallbackPage()
      devPinnedStore.set(false)
      ctx.navigateTo(fallback.page as Component, fallback.config, false)
      return
    }

    if (data.mode === 'apps' && expand) {
      hasCompletedOnboardingStore.set(true)
      devPinnedStore.set(true)
      ctx.openOverlay('apps')
      return
    }

    void loadPageEntry(data.mode).then((match) => {
      if (match) {
        hasCompletedOnboardingStore.set(true)
        devPinnedStore.set(true)
        ctx.navigateTo(match.page, match.config, expand)
      }
    })
  })

  Events.On('devtest-pin', (ev) => {
    const data = unwrapEventData<{ pinned?: boolean }>(ev)
    if (typeof data?.pinned === 'boolean') {
      devPinnedStore.set(data.pinned)
    }
  })

  Events.On('devtest-theme', (ev) => {
    const data = (ev as { data?: { theme?: string } })?.data
    if (data?.theme) {
      themeStore.set(data.theme)
    }
  })

  Events.On('devtest-reload-css', async (ev) => {
    const data = (
      ev as {
        data?: {
          theme?: string
          mode?: string
          expand?: boolean
          pinned?: boolean
        }
      }
    )?.data
    const targetTheme = data?.theme || get(themeStore) || 'dark-gold'
    await refreshStylesheetsAndTheme(targetTheme)
    try {
      sessionStorage.setItem(
        'vinta_devtest_reload_state',
        JSON.stringify({
          mode: data?.mode || get(activePageIdStore) || 'home',
          expand:
            typeof data?.expand === 'boolean' ? data.expand : ctx.getExpanded(),
          pinned:
            typeof data?.pinned === 'boolean'
              ? data.pinned
              : get(devPinnedStore)
        })
      )
    } catch {}
    window.location.reload()
  })

  Events.On('devtest-bounds-overlay', (ev) => {
    const data = (ev as { data?: { show?: boolean } })?.data
    if (typeof data?.show === 'boolean') {
      debugBoundsOverlay.set(data.show)
      document.body.classList.toggle('debug-bounds-overlay', data.show)
    }
  })

  Events.On('devtest-logs', (ev) => {
    const data = (ev as { data?: { enabled?: boolean } })?.data
    if (typeof data?.enabled === 'boolean') {
      debugLogs.set(data.enabled)
    }
  })

  Events.On('devtest-class-inspector', (ev) => {
    const data = (ev as { data?: { enabled?: boolean } })?.data
    if (typeof data?.enabled === 'boolean') {
      debugClassInspector.set(data.enabled)
    }
  })

  Events.On('devtest-battery', (ev) => {
    const data = (
      ev as {
        data?: { isSimulating?: boolean; data?: BatteryData }
      }
    )?.data
    if (typeof data?.isSimulating === 'boolean') {
      isSimulatingBatteryStore.set(data.isSimulating)
      if (data.data) batteryDataStore.set(data.data)
    }
  })

  Events.On('devtest-wireless', (ev) => {
    const data = (
      ev as {
        data?: { isSimulating?: boolean; data?: WirelessData }
      }
    )?.data
    if (typeof data?.isSimulating === 'boolean') {
      isSimulatingWirelessStore.set(data.isSimulating)
      if (data.data) wirelessDataStore.set(data.data)
    }
  })

  Events.On('devtest-weather', (ev) => {
    const data = (
      ev as {
        data?: {
          location?: WeatherLocation
          unit?: TemperatureUnit
          timezone?: string
          simulateOffline?: boolean
        }
      }
    )?.data
    if (data?.location) weatherLocationStore.set(data.location)
    if (data?.unit) weatherUnitStore.set(data.unit)
    if (data?.timezone) timezoneStore.set(data.timezone)
    if (typeof data?.simulateOffline === 'boolean') {
      simulateOfflineStore.set(data.simulateOffline)
    }
  })

  Events.On('devtest-weather-mock', (ev) => {
    const data = (ev as { data?: { mock?: unknown } })?.data
    simulateWeatherStore.set((data?.mock as any) ?? null)
  })

  Events.On('devtest-clock', (ev) => {
    const data = unwrapEventData<{ time?: number | string }>(ev)
    if (data?.time) {
      const d = new Date(data.time)
      if (!isNaN(d.getTime())) {
        simulatedClockStore.set(d)
        return
      }
    }
    simulatedClockStore.set(null)
  })

  Events.On('devtest-trigger-ringing-alarm', (ev) => {
    const data = unwrapEventData<{ label?: string; time?: string }>(ev)
    try {
      SendMediaControl('pause')
    } catch {}
    globalMediaStore.update((m) => ({ ...m, isPlaying: false }))
    timerAppStore.update((s) => ({
      ...s,
      ringingAlarm: {
        id: 'showcase-alarm',
        alarmId: 'mock_alarm_1',
        label: data?.label || '16:00 Launch Review',
        time: data?.time || '16:00',
        days: [],
        repeat: 'once',
        triggeredAt: Date.now()
      }
    }))
    startAlarmRingingChime(get(alarmVolumeStore), get(alarmSoundPresetStore))
  })

  Events.On('devtest-dismiss-alarm', () => {
    stopAlarmRingingChime()
    dismissRingingAlarm()
  })

  Events.On('devtest-timer-state', (ev) => {
    const data = unwrapEventData<{
      activeTab?: TimerAppTab
      newAlarm?: {
        time: string
        label: string
        repeat?: AlarmRepeat
        days?: number[]
      }
    }>(ev)
    if (data?.activeTab) {
      timerAppStore.update((s) => ({ ...s, activeTab: data.activeTab! }))
    }
    if (data?.newAlarm) {
      addAlarm(
        data.newAlarm.time,
        data.newAlarm.label,
        data.newAlarm.repeat || 'once',
        data.newAlarm.days || []
      )
    }
  })

  Events.On('devtest-media-state', (ev) => {
    const data = unwrapEventData<Record<string, unknown>>(ev) || {}
    globalMediaStore.update((m) => ({ ...m, ...data }))
  })

  Events.On('devtest-mock-fileshelf', (ev) => {
    const data = unwrapEventData<{ singleFile?: boolean }>(ev) || {}
    const now = Date.now()
    const pdfItem = {
      path: 'C:\\Projects\\proposal_final.pdf',
      name: 'proposal_final.pdf',
      size: 2450000,
      extension: 'pdf',
      isDir: false,
      category: 'document' as const,
      addedAt: now
    }
    const items = data.singleFile
      ? [pdfItem]
      : [
          pdfItem,
          {
            path: 'C:\\Projects\\hero_render_4k.png',
            name: 'hero_render_4k.png',
            size: 8900000,
            extension: 'png',
            isDir: false,
            category: 'image' as const,
            addedAt: now
          }
        ]
    fileShelfStore.update((s) => ({ ...s, items }))
  })

  Events.On('devtest-clear-fileshelf', () => {
    clearFileShelf()
  })

  Events.On('devtest-file-drop-hold', (ev) => {
    const data = (ev as { data?: { active?: boolean; progress?: number } })
      ?.data
    Events.Emit('devtest:file-hold', data)
  })

  Events.On('devtest-clear-notifications', () => {
    notifData.set([])
    try {
      localStorage.removeItem('vinta_notifications')
    } catch {}
    if (typeof SaveNotifications === 'function') {
      SaveNotifications('[]').catch(() => {})
    }
  })

  Events.On('devtest-cleanup', () => {
    simulatedClockStore.set(null)
    cleanShowcaseAlarms()
    calendarStore.update((s) => ({
      ...s,
      events: s.events.filter(
        (e) =>
          !e.title.toLowerCase().includes('showcase') &&
          !e.title.toLowerCase().includes('launch') &&
          !e.title.toLowerCase().includes('vinta') &&
          !e.title.toLowerCase().includes('demo')
      )
    }))
    timerAppStore.update((s) => ({
      ...s,
      ringingAlarm: null,
      queuedRingingAlarms: [],
      focus: {
        ...s.focus,
        isRunning: false,
        timeRemaining: 0
      }
    }))
    fileShelfStore.update((s) => ({ ...s, items: [] }))
    try {
      localStorage.removeItem('vinta_file_shelf_paths')
    } catch {}
    notifData.set([])
    try {
      localStorage.removeItem('vinta_notifications')
    } catch {}
    if (typeof SaveNotifications === 'function') {
      SaveNotifications('[]').catch(() => {})
    }
    stopAlarmRingingChime()
  })
}
