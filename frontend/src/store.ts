/**
 * @fileoverview Main store exports facade.
 *
 * Re-exports domain stores (settings, system, timer, calendar, telemetry)
 * so components can import common stores from a single place.
 */

import { derived } from 'svelte/store'
import { dndStore, followWindowsDndStore } from './stores/settings'
import { windowsDndActiveStore } from './stores/system'

export * from './stores/settings'
export * from './stores/system'

export const effectiveDndStore = derived(
  [dndStore, followWindowsDndStore, windowsDndActiveStore],
  ([$dnd, $follow, $winDnd]) => $dnd || ($follow && $winDnd)
)
export * from './stores/appState'
export * from './stores/ui'
export * from './stores/timerApp'
export * from './stores/calendarStore'
export * from './stores/systemTelemetry'
export * from './stores/fileShelf'
export * from './utils/dateFormatter'
export * from './services/i18n'
