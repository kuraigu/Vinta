/**
 * @fileoverview File drag-over hold detection for opening FileShelfPage from MainIsland.
 */

export interface FileDropHoldContext {
  isFileShelfEnabled: () => boolean
  isHidden: () => boolean
  isOnFileShelfExpanded: () => boolean
  getIslandNode: () => HTMLElement | undefined
  onMouseEnter?: () => void
  onMouseLeave?: () => void
  onShowWidget?: () => void
  onOpenFileShelf: () => void
  onStateChange: (active: boolean, progress: number) => void
}

const FILE_HOLD_DURATION_MS = 950

/**
 * Creates file drag-over hold timer and DOM event handlers for MainIsland.
 */
export function createIslandFileDropController(ctx: FileDropHoldContext) {
  let fileHoldInterval: ReturnType<typeof setInterval> | null = null
  let fileHoldStartTime = 0
  let lastFileDragOverTime = 0

  function stopFileHoldTimer(): void {
    if (fileHoldInterval) {
      clearInterval(fileHoldInterval)
      fileHoldInterval = null
    }
    ctx.onStateChange(false, 0)
    fileHoldStartTime = 0
    lastFileDragOverTime = 0
  }

  function startOrRefreshFileHoldTimer(): void {
    if (!ctx.isFileShelfEnabled()) return
    ctx.onMouseEnter?.()
    if (ctx.isHidden()) {
      ctx.onShowWidget?.()
    }
    if (ctx.isOnFileShelfExpanded()) {
      stopFileHoldTimer()
      return
    }

    lastFileDragOverTime = Date.now()
    if (fileHoldInterval) return

    fileHoldStartTime = Date.now()
    ctx.onStateChange(true, 5)

    fileHoldInterval = setInterval(() => {
      const now = Date.now()
      if (now - lastFileDragOverTime > 240) {
        stopFileHoldTimer()
        return
      }
      const elapsed = now - fileHoldStartTime
      const pct = Math.min(100, (elapsed / FILE_HOLD_DURATION_MS) * 100)
      ctx.onStateChange(true, pct)
      if (elapsed >= FILE_HOLD_DURATION_MS) {
        stopFileHoldTimer()
        ctx.onOpenFileShelf()
      }
    }, 40)
  }

  function handleIslandDragEnter(e: DragEvent): void {
    if (!e.dataTransfer?.types?.includes('Files')) return
    startOrRefreshFileHoldTimer()
  }

  function handleIslandDragOver(e: DragEvent): void {
    if (!e.dataTransfer?.types?.includes('Files')) return
    startOrRefreshFileHoldTimer()
  }

  function handleIslandDragLeave(e: DragEvent): void {
    if (!e.dataTransfer?.types?.includes('Files')) return
    const nextTarget = e.relatedTarget as Node | null
    const node = ctx.getIslandNode()
    if (!nextTarget || !node?.contains(nextTarget)) {
      stopFileHoldTimer()
      ctx.onMouseLeave?.()
    }
  }

  function handleIslandDrop(): void {
    stopFileHoldTimer()
  }

  return {
    stopFileHoldTimer,
    handleIslandDragEnter,
    handleIslandDragOver,
    handleIslandDragLeave,
    handleIslandDrop
  }
}
