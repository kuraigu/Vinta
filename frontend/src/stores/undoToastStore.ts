/**
 * @fileoverview Non-blocking in-island Undo toast store for destructive actions.
 */

import { writable, get } from 'svelte/store'

export interface UndoToastState {
  id: number
  message: string
  onUndo: (() => void | Promise<void>) | null
}

export const undoToastStore = writable<UndoToastState | null>(null)

let timer: ReturnType<typeof setTimeout> | null = null
let nextId = 1

/**
 * Displays a non-blocking undo toast for a destructive action.
 */
export function showUndoToast(
  message: string,
  onUndo: () => void | Promise<void>,
  durationMs = 5500
): void {
  if (timer) {
    clearTimeout(timer)
    timer = null
  }
  const id = nextId++
  undoToastStore.set({ id, message, onUndo })
  timer = setTimeout(() => {
    const current = get(undoToastStore)
    if (current?.id === id) {
      undoToastStore.set(null)
    }
    timer = null
  }, durationMs)
}

/**
 * Executes the active undo callback and dismisses the toast.
 */
export async function triggerUndoToast(): Promise<void> {
  const current = get(undoToastStore)
  if (!current) return
  if (timer) {
    clearTimeout(timer)
    timer = null
  }
  undoToastStore.set(null)
  if (current.onUndo) {
    await current.onUndo()
  }
}

/**
 * Dismisses any active undo toast without undoing.
 */
export function dismissUndoToast(): void {
  if (timer) {
    clearTimeout(timer)
    timer = null
  }
  undoToastStore.set(null)
}
