/**
 * @fileoverview Hardware status synchronization (battery, wireless, and Windows DND follow).
 */

import { get } from 'svelte/store'
import {
  GetBatteryStatus,
  GetWirelessStatus,
  SetFollowWindowsDND
} from '../../../bindings/Vinta/backend/app.js'
import {
  batteryDataStore,
  followWindowsDndStore,
  homeWidgetsVisibilityStore,
  isSimulatingBatteryStore,
  isSimulatingWirelessStore,
  pageVisibilityStore,
  windowsDndActiveStore,
  wirelessDataStore,
  type BatteryData,
  type WirelessData
} from '../../store'

export type EventRegistrar = <T = unknown>(
  eventName: string,
  callback: (data: T) => void
) => () => void

/**
 * Binds battery, wireless, and Windows DND follow listeners.
 * Returns a cleanup function for DOM/battery listeners added outside `onEvent`.
 */
export function registerHardwareSync(
  onEvent: EventRegistrar,
  unsubs: (() => void)[],
  getIsHidden: () => boolean
): () => void {
  let batteryCapabilityDiscovered = false
  const updateBattery = (forceDiscovery = false) => {
    if (get(isSimulatingBatteryStore)) return
    if (getIsHidden() && !forceDiscovery) return
    const hwVis = get(homeWidgetsVisibilityStore)
    const pageVis = get(pageVisibilityStore)
    if (
      !forceDiscovery &&
      batteryCapabilityDiscovered &&
      !hwVis.battery &&
      !hwVis.actionCenter &&
      !pageVis.actioncenter
    ) {
      return
    }
    if (typeof GetBatteryStatus === 'function') {
      GetBatteryStatus()
        .then((status) => {
          batteryCapabilityDiscovered = true
          if (status && !get(isSimulatingBatteryStore)) {
            batteryDataStore.set(status as BatteryData)
          }
        })
        .catch(() => {})
    }
  }
  updateBattery(true)

  let disposed = false
  let cleanupBatteryEvents: (() => void) | undefined
  const nav = navigator as Navigator & {
    getBattery?: () => Promise<{
      addEventListener: (type: string, listener: () => void) => void
      removeEventListener: (type: string, listener: () => void) => void
    }>
  }
  if (typeof nav.getBattery === 'function') {
    nav
      .getBattery()
      .then((bat) => {
        if (disposed) return
        const onBatChange = () => updateBattery()
        bat.addEventListener('levelchange', onBatChange)
        bat.addEventListener('chargingchange', onBatChange)
        cleanupBatteryEvents = () => {
          bat.removeEventListener('levelchange', onBatChange)
          bat.removeEventListener('chargingchange', onBatChange)
        }
      })
      .catch(() => {})
  }
  onEvent<BatteryData>('battery-status', (status) => {
    if (!status || get(isSimulatingBatteryStore)) return
    batteryCapabilityDiscovered = true
    batteryDataStore.set(status)
  })

  const updateWireless = () => {
    if (getIsHidden() || get(isSimulatingWirelessStore)) return
    const hwVis = get(homeWidgetsVisibilityStore)
    const pageVis = get(pageVisibilityStore)
    if (!hwVis.wireless && !hwVis.actionCenter && !pageVis.actioncenter) return
    if (typeof GetWirelessStatus === 'function') {
      GetWirelessStatus()
        .then((status) => {
          if (status && !get(isSimulatingWirelessStore)) {
            wirelessDataStore.set(status as unknown as WirelessData)
          }
        })
        .catch(() => {})
    }
  }
  updateWireless()

  onEvent<WirelessData>('wireless-status', (status) => {
    if (!status || get(isSimulatingWirelessStore)) return
    wirelessDataStore.set(status)
  })

  const handleHardwareFocusOrResync = () => {
    if (!getIsHidden()) {
      updateBattery()
      updateWireless()
    }
  }
  window.addEventListener('focus', handleHardwareFocusOrResync)

  onEvent('windows-dnd-changed', (active: unknown) => {
    windowsDndActiveStore.set(Boolean(active))
  })
  const unsubFollowWindowsDnd = followWindowsDndStore.subscribe((enabled) => {
    if (!enabled) {
      windowsDndActiveStore.set(false)
    }
    if (typeof SetFollowWindowsDND === 'function') {
      SetFollowWindowsDND(Boolean(enabled))
        .then((active) => {
          windowsDndActiveStore.set(Boolean(active))
        })
        .catch(() => {})
    }
  })
  unsubs.push(unsubFollowWindowsDnd)

  return () => {
    disposed = true
    cleanupBatteryEvents?.()
    cleanupBatteryEvents = undefined
    window.removeEventListener('focus', handleHardwareFocusOrResync)
  }
}
