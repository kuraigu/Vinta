/**
 * @fileoverview Coordinates Game Mode backend configuration, stutter stabilizer activation,
 * and Vinta quiet-mode side effects whenever gaming state or settings change.
 */

import { get } from 'svelte/store'
import {
  CleanGameModeMemory,
  ConfigureGameModeStabilizer,
  SetGameModeConfig,
  SetGameModeFpsTargetExe,
  SetGameModeStabilizerActive,
  TrimMemory
} from '../../bindings/Vinta/backend/app'
import { Events } from '$lib/events'
import { t } from './i18n'
import { notifyMemoryCleaned } from './vintaNotification'
import {
  subscribeToTelemetry,
  systemTelemetryStore
} from '../stores/systemTelemetry'
import {
  gameLibraryStore,
  gameModeAutoPowerPlanStore,
  gameModeBelowNormalStore,
  gameModeBgAppsStore,
  gameModeEcoQoSStore,
  gameModeEnabledStore,
  gameModeFullscreenFallbackStore,
  gameModeHideVintaStore,
  gameModePauseSoundsStore,
  gameModeSuppressTimersStore,
  gamingStateStore,
  memoryCleanerConfigStore
} from '../store'
import { setGameModeAudioGuard } from './audioService'

export const BACKGROUND_APP_PRESETS = [
  'chrome.exe',
  'msedge.exe',
  'brave.exe',
  'firefox.exe',
  'steamwebhelper.exe',
  'EpicWebHelper.exe'
] as const

export function syncGameModeConfigToBackend(): void {
  if (typeof SetGameModeConfig !== 'function') return
  const enabledExes = get(gameLibraryStore)
    .filter((g) => g.enabled && g.exeName)
    .map((g) => g.exeName)
  const fallback = get(gameModeFullscreenFallbackStore)
  void SetGameModeConfig(enabledExes, fallback).catch(() => {})
}

export function syncStabilizerConfigToBackend(): void {
  if (typeof ConfigureGameModeStabilizer !== 'function') return
  void ConfigureGameModeStabilizer({
    backgroundApps: get(gameModeBgAppsStore),
    ecoQoS: get(gameModeEcoQoSStore),
    belowNormal: get(gameModeBelowNormalStore),
    autoPowerPlan: get(gameModeAutoPowerPlanStore)
  }).catch(() => {})
}

export function startGameModeSync(opts?: {
  onHideVinta?: () => void
  onShowVinta?: () => void
}): () => void {
  syncGameModeConfigToBackend()
  syncStabilizerConfigToBackend()
  setGameModeAudioGuard({
    shouldPauseSounds: () =>
      get(gameModeEnabledStore) &&
      get(gamingStateStore).active &&
      get(gameModePauseSoundsStore),
    shouldSuppressTimers: () =>
      get(gameModeEnabledStore) &&
      get(gamingStateStore).active &&
      get(gameModeSuppressTimersStore)
  })

  let wasActive = false
  let hidForGame = false

  const unsubLib = gameLibraryStore.subscribe(() => {
    syncGameModeConfigToBackend()
  })
  const unsubFallback = gameModeFullscreenFallbackStore.subscribe(() => {
    syncGameModeConfigToBackend()
  })
  const unsubBgApps = gameModeBgAppsStore.subscribe(() => {
    syncStabilizerConfigToBackend()
  })
  const unsubEco = gameModeEcoQoSStore.subscribe(() => {
    syncStabilizerConfigToBackend()
  })
  const unsubBelow = gameModeBelowNormalStore.subscribe(() => {
    syncStabilizerConfigToBackend()
  })
  const unsubPower = gameModeAutoPowerPlanStore.subscribe(() => {
    syncStabilizerConfigToBackend()
  })

  let lastAutoCleanAt = 0

  function formatCleanMessage(freedBytes?: number): string {
    const freedMB = Math.round((freedBytes ?? 0) / (1024 * 1024))
    return freedMB > 0
      ? t('gamemode.mem_clean_freed', { size: `${freedMB} MB` })
      : t('gamemode.mem_clean_done')
  }

  function runAutoClean(cleanOpts?: { force?: boolean; scheduled?: boolean }) {
    const cfg = get(memoryCleanerConfigStore)
    if (typeof CleanGameModeMemory !== 'function') return
    if (!cleanOpts?.force && !cfg.autoCleanEnabled) return
    const now = Date.now()
    if (
      !cleanOpts?.force &&
      !cleanOpts?.scheduled &&
      now - lastAutoCleanAt < 5 * 60 * 1000
    ) {
      return
    }
    lastAutoCleanAt = now
    void CleanGameModeMemory({
      workingSets: cfg.workingSets,
      lowPriorityStandby: cfg.lowPriorityStandby,
      standbyList: cfg.standbyList,
      modifiedPageList: cfg.modifiedPageList,
      systemFileCache: cfg.systemFileCache,
      combinedPageList: cfg.combinedPageList,
      registryCache: cfg.registryCache,
      excludeProcesses: cfg.excludeProcesses
    })
      .then((res) => {
        memoryCleanerConfigStore.update((prev) => ({
          ...prev,
          lastCleanedAt: Date.now()
        }))
        notifyMemoryCleaned(formatCleanMessage(res?.freedBytes))
      })
      .catch(() => {})
  }

  const reconcileActiveState = () => {
    const gaming = get(gamingStateStore)
    const enabled = get(gameModeEnabledStore)
    const active = enabled && gaming.active

    if (active === wasActive) return
    wasActive = active

    if (typeof SetGameModeFpsTargetExe === 'function') {
      void SetGameModeFpsTargetExe(active ? gaming.exeName || '' : '').catch(
        () => {}
      )
    }

    if (typeof SetGameModeStabilizerActive === 'function') {
      void SetGameModeStabilizerActive(active, gaming.exeName || '').catch(
        () => {}
      )
    }

    if (active) {
      if (get(memoryCleanerConfigStore).autoCleanOnGameStart) {
        runAutoClean({ force: true })
      }
      if (get(gameModeHideVintaStore)) {
        hidForGame = true
        opts?.onHideVinta?.()
        if (typeof TrimMemory === 'function') {
          void TrimMemory().catch(() => {})
        }
      }
    } else if (hidForGame) {
      hidForGame = false
      opts?.onShowVinta?.()
    }
  }

  const unsubGaming = gamingStateStore.subscribe(reconcileActiveState)
  const unsubEnabled = gameModeEnabledStore.subscribe(reconcileActiveState)

  let intervalHandle: ReturnType<typeof setInterval> | null = null
  let lastIntervalHours = 0
  let unsubTelemetryFeed: (() => void) | null = null

  const syncAutoCleanSchedule = () => {
    const cfg = get(memoryCleanerConfigStore)
    const nextHours =
      cfg.autoCleanEnabled && cfg.autoCleanIntervalHours > 0
        ? cfg.autoCleanIntervalHours
        : 0
    if (nextHours !== lastIntervalHours) {
      lastIntervalHours = nextHours
      if (intervalHandle) {
        clearInterval(intervalHandle)
        intervalHandle = null
      }
      if (nextHours > 0) {
        intervalHandle = setInterval(
          () => runAutoClean({ scheduled: true }),
          nextHours * 60 * 60 * 1000
        )
      }
    }

    const needTelemetry =
      cfg.autoCleanEnabled && cfg.autoCleanThresholdPct > 0
    if (needTelemetry && !unsubTelemetryFeed) {
      unsubTelemetryFeed = subscribeToTelemetry()
    } else if (!needTelemetry && unsubTelemetryFeed) {
      unsubTelemetryFeed()
      unsubTelemetryFeed = null
    }
  }

  const unsubMemCfg = memoryCleanerConfigStore.subscribe(syncAutoCleanSchedule)
  const unsubTelemetry = systemTelemetryStore.subscribe((tel) => {
    const cfg = get(memoryCleanerConfigStore)
    if (!cfg.autoCleanEnabled) return
    if (tel.ramPercent >= cfg.autoCleanThresholdPct) {
      runAutoClean()
    }
  })

  const unsubMemCleaned = Events.OnGlobal('vinta:memory-cleaned', (ev) => {
    const res = ev?.data as { freedBytes?: number } | undefined
    memoryCleanerConfigStore.update((prev) => ({
      ...prev,
      lastCleanedAt: Date.now()
    }))
    notifyMemoryCleaned(formatCleanMessage(res?.freedBytes))
  })

  return () => {
    unsubLib()
    unsubFallback()
    unsubBgApps()
    unsubEco()
    unsubBelow()
    unsubPower()
    unsubGaming()
    unsubEnabled()
    unsubMemCfg()
    unsubTelemetry()
    if (unsubTelemetryFeed) {
      unsubTelemetryFeed()
      unsubTelemetryFeed = null
    }
    unsubMemCleaned()
    if (intervalHandle) clearInterval(intervalHandle)
    if (wasActive && typeof SetGameModeStabilizerActive === 'function') {
      void SetGameModeStabilizerActive(false, '').catch(() => {})
    }
  }
}
