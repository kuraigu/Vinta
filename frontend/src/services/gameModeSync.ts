/**
 * @fileoverview Coordinates Game Mode backend configuration, stutter stabilizer activation,
 * and Vinta quiet-mode side effects whenever gaming state or settings change.
 */

import { get } from 'svelte/store'
import { Call } from '@wailsio/runtime'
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
  gameModeDisableMouseAccelStore,
  gameModeEcoQoSStore,
  gameModeEnabledStore,
  gameModeFullscreenFallbackStore,
  gameModeLockPointerSpeedStore,
  gamingStateStore,
  memoryCleanerConfigStore,
  resolveEffectiveGameMode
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

export function syncStabilizerConfigToBackend(exeName?: string): void {
  if (typeof ConfigureGameModeStabilizer !== 'function') return
  const eff = resolveEffectiveGameMode(exeName)
  void ConfigureGameModeStabilizer({
    backgroundApps: get(gameModeBgAppsStore),
    ecoQoS: eff.ecoQoS,
    belowNormal: eff.belowNormal,
    autoPowerPlan: eff.autoPowerPlan
  }).catch(() => {})
}

function applyMouseStateForActive(active: boolean, exeName?: string): void {
  if (!active) {
    void Call.ByName('Vinta/backend.App.RestoreGameModeMouseState').catch(
      () => {}
    )
    return
  }
  const eff = resolveEffectiveGameMode(exeName)
  void Call.ByName(
    'Vinta/backend.App.SetGameModeMouseState',
    eff.disableMouseAccel,
    eff.lockPointerSpeed
  ).catch(() => {})
}

export function startGameModeSync(opts?: {
  onHideVinta?: () => void
  onShowVinta?: () => void
}): () => void {
  syncGameModeConfigToBackend()
  syncStabilizerConfigToBackend()
  setGameModeAudioGuard({
    shouldPauseSounds: () => {
      const gaming = get(gamingStateStore)
      return (
        get(gameModeEnabledStore) &&
        gaming.active &&
        resolveEffectiveGameMode(gaming.exeName).pauseSounds
      )
    },
    shouldSuppressTimers: () => {
      const gaming = get(gamingStateStore)
      return (
        get(gameModeEnabledStore) &&
        gaming.active &&
        resolveEffectiveGameMode(gaming.exeName).suppressTimers
      )
    }
  })

  let wasActive = false
  let lastActiveExe = ''
  let hidForGame = false

  const unsubLib = gameLibraryStore.subscribe(() => {
    syncGameModeConfigToBackend()
    if (wasActive) {
      syncStabilizerConfigToBackend(lastActiveExe)
      applyMouseStateForActive(true, lastActiveExe)
    }
  })
  const unsubFallback = gameModeFullscreenFallbackStore.subscribe(() => {
    syncGameModeConfigToBackend()
  })
  const unsubBgApps = gameModeBgAppsStore.subscribe(() => {
    syncStabilizerConfigToBackend(wasActive ? lastActiveExe : undefined)
  })
  const unsubEco = gameModeEcoQoSStore.subscribe(() => {
    syncStabilizerConfigToBackend(wasActive ? lastActiveExe : undefined)
  })
  const unsubBelow = gameModeBelowNormalStore.subscribe(() => {
    syncStabilizerConfigToBackend(wasActive ? lastActiveExe : undefined)
  })
  const unsubPower = gameModeAutoPowerPlanStore.subscribe(() => {
    syncStabilizerConfigToBackend(wasActive ? lastActiveExe : undefined)
  })
  const unsubMouseAccel = gameModeDisableMouseAccelStore.subscribe(() => {
    if (wasActive) applyMouseStateForActive(true, lastActiveExe)
  })
  const unsubMouseSpeed = gameModeLockPointerSpeedStore.subscribe(() => {
    if (wasActive) applyMouseStateForActive(true, lastActiveExe)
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
    const currentExe = active ? gaming.exeName || '' : ''

    if (active === wasActive && currentExe === lastActiveExe) return
    const newlyEntered = active && (!wasActive || currentExe !== lastActiveExe)
    wasActive = active
    lastActiveExe = currentExe

    syncStabilizerConfigToBackend(active ? currentExe : undefined)
    applyMouseStateForActive(active, active ? currentExe : undefined)

    if (typeof SetGameModeFpsTargetExe === 'function') {
      void SetGameModeFpsTargetExe(currentExe).catch(() => {})
    }

    if (typeof SetGameModeStabilizerActive === 'function') {
      void SetGameModeStabilizerActive(active, currentExe).catch(() => {})
    }

    if (active) {
      const eff = resolveEffectiveGameMode(currentExe)
      if (newlyEntered && eff.autoCleanOnGameStart) {
        runAutoClean({ force: true })
      }
      if (eff.hideVinta) {
        hidForGame = true
        opts?.onHideVinta?.()
        if (typeof TrimMemory === 'function') {
          void TrimMemory().catch(() => {})
        }
      } else if (hidForGame) {
        hidForGame = false
        opts?.onShowVinta?.()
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
    unsubMouseAccel()
    unsubMouseSpeed()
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
    if (wasActive) {
      applyMouseStateForActive(false)
    }
  }
}
