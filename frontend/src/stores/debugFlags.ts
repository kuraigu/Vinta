import { writable } from 'svelte/store'

export interface DebugHitRect {
  left: number
  top: number
  width: number
  height: number
}

export const debugBoundsOverlay = writable<boolean>(false)
export const debugLogs = writable<boolean>(false)
export const debugClassInspector = writable<boolean>(false)
export const debugHitRects = writable<DebugHitRect[]>([])
