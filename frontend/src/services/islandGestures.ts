/**
 * @fileoverview Dragging and display snapping logic for the island pill.
 *
 * Keeps the island inside screen boundaries, snaps to display centers on multi-monitor
 * setups, and handles smooth deceleration when dragged and released.
 */

import type { MonitorInfo } from '../../bindings/Vinta/backend/models.js'

/**
 * Bounds constraints for island placement.
 */
export interface AllowedOffsetRange {
  min: number
  max: number
}

/**
 * Calculates allowable coordinate bounds for the island on the active display monitor.
 */
export function computeAllowedOffsets(
  islandWidth: number,
  monitor: MonitorInfo,
  baseCenter: number,
  leftFootprint: number = 0,
  rightFootprint: number = 0,
  windowDpr: number = 1
): AllowedOffsetRange {
  const dpr = windowDpr > 0 ? windowDpr : 1
  const workLeft = monitor.workWidth > 0 ? monitor.workLeft : monitor.left
  const workWidth = monitor.workWidth > 0 ? monitor.workWidth : monitor.width
  const monLeft = workLeft / dpr
  const monWidth = workWidth / dpr
  const cssBaseCenter = baseCenter / dpr
  const halfW = islandWidth / 2
  const leftMargin = 12 + leftFootprint
  const rightMargin = 12 + rightFootprint
  const targetLeft = monLeft + leftMargin + halfW
  const targetRight = monLeft + monWidth - rightMargin - halfW

  if (targetLeft > targetRight) {
    const center = Math.floor(monLeft + monWidth / 2 - cssBaseCenter)
    return { min: center, max: center }
  }

  return {
    min: Math.floor(targetLeft - cssBaseCenter),
    max: Math.floor(targetRight - cssBaseCenter)
  }
}

/**
 * Calculates allowable vertical CSS pixel offsets (relative to the active monitor's top edge)
 * within the monitor's usable work area (excluding taskbar and docked appbars).
 */
export function computeAllowedYRange(
  islandHeight: number,
  monitor: MonitorInfo,
  windowDpr: number = 1
): AllowedOffsetRange {
  const dpr = windowDpr > 0 ? windowDpr : 1
  const workTop = monitor.workHeight > 0 ? monitor.workTop : monitor.top
  const workHeight =
    monitor.workHeight > 0 ? monitor.workHeight : monitor.height
  const minY = Math.max(6, Math.round((workTop - monitor.top) / dpr) + 6)
  const maxY = Math.max(
    minY,
    Math.floor((workTop - monitor.top + workHeight) / dpr - islandHeight - 12)
  )
  return { min: minY, max: maxY }
}

/**
 * Computes magnetic snap positions for monitor centers in CSS pixels.
 */
export function computeMonitorSnapOffsets(
  monitors: MonitorInfo[] | undefined,
  virtualLeft: number,
  primaryCenter: number,
  windowDpr: number = 1
): number[] {
  if (!monitors || monitors.length === 0) {
    return [0]
  }
  const dpr = windowDpr > 0 ? windowDpr : 1
  return monitors.map((mon) => {
    const monClientLeft = mon.left - virtualLeft
    const monCenter = monClientLeft + mon.width / 2
    return Math.round((monCenter - primaryCenter) / dpr)
  })
}

/**
 * Resolves the physical display monitor corresponding to a horizontal CSS offset.
 *
 * @param offset - Current horizontal live offset in CSS pixels from primary display center.
 * @param monitors - List of connected physical monitors.
 * @param baseCenter - Virtual center coordinate in physical pixels (virtualLeft + primaryCenter).
 * @param windowDpr - WebView2 devicePixelRatio converting CSS offset to physical pixels.
 * @returns The monitor enclosing the coordinate, or the nearest monitor.
 */
export function getMonitorForOffset(
  offset: number,
  monitors: MonitorInfo[] | undefined,
  baseCenter: number,
  windowDpr: number = 1
): MonitorInfo | undefined {
  if (!monitors || monitors.length === 0) {
    return undefined
  }
  const dpr = windowDpr > 0 ? windowDpr : 1
  const currentVirtualX = baseCenter + offset * dpr
  for (const mon of monitors) {
    if (currentVirtualX >= mon.left && currentVirtualX < mon.left + mon.width) {
      return mon
    }
  }

  let closestMon = monitors[0]
  let minDistance = Infinity
  for (const mon of monitors) {
    const monCenter = mon.left + mon.width / 2
    const dist = Math.abs(currentVirtualX - monCenter)
    if (dist < minDistance) {
      minDistance = dist
      closestMon = mon
    }
  }
  return closestMon
}

/**
 * Coordinates pointer dragging gestures, runway track region expansion,
 * and magnetic snapping across displays.
 */
export class IslandGestureController {
  public isDragging = false
  public isSettling = false
  public isTrackRegionActive = false
  public isInertia = false
  public dragMovedDistance = 0

  private dragStartX = 0
  private dragStartY = 0
  private dragStartOffset = 0
  private dragStartOffsetY = 0
  private undockAnchorY = 0
  private isUndockedDrag = false
  private detachedThisDrag = false
  private hasPointerCaptured = false
  private dragResetTimeout: number | undefined
  private dragWatchdogTimeout: number | undefined
  private onExpandRunwayCallback?: () => void
  private hasExpandedRunway = false
  private dragHistory: Array<{ x: number; y: number; time: number }> = []
  private inertiaAnimFrame: number | undefined
  private inertiaSafetyTimeout: number | undefined
  private pendingMovePos: { x: number; y: number } | undefined
  private pendingPullProgress: number = 0
  private moveRafId: number | undefined

  private cancelPendingMove(): void {
    if (this.moveRafId !== undefined) {
      cancelAnimationFrame(this.moveRafId)
      this.moveRafId = undefined
    }
    this.pendingMovePos = undefined
    this.pendingPullProgress = 0
  }

  /**
   * Evaluates whether an element or event can initiate dragging.
   */
  public canInitiateDrag(
    e: PointerEvent,
    allowDrag: boolean,
    expanded: boolean
  ): boolean {
    if (e.button !== 0 || !allowDrag) return false

    const target = e.target as HTMLElement
    const isDragHandle = Boolean(
      target.closest('.island-drag-handle, .dock-drag-handle')
    )
    const isAltDrag = e.altKey

    if (expanded && !isDragHandle && !isAltDrag) return false

    if (!isDragHandle) {
      if (
        target.closest(
          'button, input, select, textarea, a, .custom-select, .no-drag'
        )
      ) {
        return false
      }
      const roleBtn = target.closest('[role="button"]')
      if (
        roleBtn &&
        !roleBtn.classList.contains('notification-layout') &&
        !roleBtn.classList.contains('minimal-slot') &&
        !roleBtn.classList.contains('clickable-slot') &&
        !roleBtn.closest('.notification-layout, .banner-view-container')
      ) {
        return false
      }
    }

    return true
  }

  /**
   * Begins a dragging gesture and prepares 2D movement tracking.
   */
  public startDrag(
    e: PointerEvent,
    currentOffsetX: number,
    currentOffsetY: number,
    isUndocked: boolean,
    onExpandRunway: () => void,
    onWatchdogFailsafe: () => void
  ): void {
    this.stopInertia()
    this.cancelPendingMove()
    this.isDragging = true
    this.isSettling = false
    this.hasPointerCaptured = false
    this.dragMovedDistance = 0
    this.hasExpandedRunway = true
    this.isTrackRegionActive = true
    this.isUndockedDrag = isUndocked
    this.onExpandRunwayCallback = onExpandRunway
    clearTimeout(this.dragResetTimeout)
    this.resetWatchdog(onWatchdogFailsafe)

    this.dragStartX = e.screenX
    this.dragStartY = e.screenY
    this.dragStartOffset = currentOffsetX
    this.dragStartOffsetY = currentOffsetY
    this.undockAnchorY = 0
    this.detachedThisDrag = false
    this.dragHistory = [{ x: e.screenX, y: e.screenY, time: performance.now() }]

    // Immediately apply the 100% full-width runway corridor before pointer motion begins
    onExpandRunway()
  }

  /**
   * Processes pointer motion, expands runway corridor on threshold, snaps to magnetic centers,
   * and detaches into 2D floating capsule mode when dragged downward past the threshold.
   */
  public handlePointerMove(
    e: PointerEvent,
    virtualMinX: number,
    virtualMaxX: number,
    virtualMaxY: number,
    snapOffsets: number[],
    onUpdatePosition: (newX: number, newY: number) => void,
    onPointerUp: (e: PointerEvent) => void,
    onUndockDrag?: () => void,
    onUndockPull?: (progress: number) => void
  ): void {
    if (!this.isDragging) return
    if (e.buttons === 0) {
      onPointerUp(e)
      return
    }

    if (this.isUndockedDrag) {
      const now = performance.now()
      this.dragHistory.push({ x: e.screenX, y: e.screenY, time: now })
      if (this.dragHistory.length > 35) {
        this.dragHistory.shift()
      }
    } else {
      const now = performance.now()
      this.dragHistory.push({ x: e.screenX, y: e.screenY, time: now })
      if (this.dragHistory.length > 35) {
        this.dragHistory.shift()
      }
    }

    const dx = e.screenX - this.dragStartX
    const dy = e.screenY - this.dragStartY
    this.dragMovedDistance = Math.max(
      this.dragMovedDistance,
      Math.hypot(dx, dy)
    )

    const UNDOCK_THRESHOLD = 48
    let pullProgress = 0
    if (!this.isUndockedDrag && onUndockDrag) {
      if (dy > UNDOCK_THRESHOLD && dy > Math.abs(dx) * 1.1) {
        this.isUndockedDrag = true
        this.detachedThisDrag = true
        this.undockAnchorY = Math.max(0, dy - 16)
        this.pendingPullProgress = 0
        onUndockPull?.(0)
        onUndockDrag()
      } else if (dy > 6 && dy > Math.abs(dx) * 0.85) {
        pullProgress = Math.min(1, (dy - 6) / (UNDOCK_THRESHOLD - 6))
      }
    }

    if (this.dragMovedDistance > 2) {
      if (!this.hasExpandedRunway) {
        this.hasExpandedRunway = true
        this.isTrackRegionActive = true
        this.onExpandRunwayCallback?.()
      }

      const rawOffsetX = this.dragStartOffset + dx
      let targetOffsetX = rawOffsetX

      if (!this.isUndockedDrag) {
        for (const snap of snapOffsets) {
          if (Math.abs(rawOffsetX - snap) <= 28) {
            targetOffsetX = snap
            break
          }
        }
      }

      const clampedX = Math.max(
        virtualMinX,
        Math.min(virtualMaxX, targetOffsetX)
      )
      const clampedY = this.isUndockedDrag
        ? Math.max(
            0,
            Math.min(
              virtualMaxY,
              this.dragStartOffsetY + dy - this.undockAnchorY
            )
          )
        : 0

      this.pendingMovePos = { x: clampedX, y: clampedY }
      this.pendingPullProgress = pullProgress
      if (this.moveRafId === undefined) {
        this.moveRafId = requestAnimationFrame(() => {
          this.moveRafId = undefined
          if (!this.isDragging || this.pendingMovePos === undefined) {
            return
          }
          const next = this.pendingMovePos
          const nextPull = this.pendingPullProgress
          this.pendingMovePos = undefined
          if (!this.isUndockedDrag) {
            onUndockPull?.(nextPull)
          }
          onUpdatePosition(next.x, next.y)
        })
      }
    }
  }

  /**
   * Handles pointer release, calculating release velocity and starting 1D/2D inertia glide if flicked.
   */
  public handlePointerUp(
    e: PointerEvent,
    currentX: number,
    currentY: number,
    virtualMinX: number,
    virtualMaxX: number,
    virtualMaxY: number,
    _snapOffsets: number[],
    onUpdatePosition: (newX: number, newY: number) => void,
    onComplete: () => void,
    onStartInertia?: (
      startOffset: number,
      targetOffset: number,
      velocity: number
    ) => void,
    onGlideStep?: (liveX: number, liveY: number) => void
  ): void {
    const pending = this.pendingMovePos
    this.cancelPendingMove()
    if (pending !== undefined) {
      currentX = pending.x
      currentY = pending.y
      onUpdatePosition(pending.x, pending.y)
    }

    if (this.isInertia) {
      return
    }

    if (!this.isDragging && !this.isTrackRegionActive) {
      onComplete()
      return
    }

    this.isDragging = false
    const undocked = this.isUndockedDrag
    const detachedNow = this.detachedThisDrag

    if (detachedNow) {
      this.stopInertia()
      onComplete()
      return
    }

    const now = performance.now()
    this.dragHistory.push({ x: e.screenX, y: e.screenY, time: now })

    // Sample points within the last 150ms of release
    const recent = this.dragHistory.filter((p) => now - p.time <= 150)
    let vx = 0
    let vy = 0

    if (recent.length >= 2) {
      const oldest = recent[0]
      const newest = recent[recent.length - 1]
      const dt = newest.time - oldest.time
      if (dt > 10) {
        vx = (newest.x - oldest.x) / dt
        if (undocked) {
          vy = (newest.y - oldest.y) / dt
        }
      }
    }

    const maxVelocity = 2.5
    vx = Math.max(-maxVelocity, Math.min(maxVelocity, vx))
    vy = Math.max(-maxVelocity, Math.min(maxVelocity, vy))

    const snappedOnRelease = _snapOffsets.some(
      (snap) => Math.abs(currentX - snap) <= 2
    )
    const speed = Math.hypot(vx, vy)
    if (!undocked && snappedOnRelease && Math.abs(vx) < 0.35) {
      this.stopInertia()
      onComplete()
      return
    }

    if (speed >= 0.04 && this.dragMovedDistance > 3) {
      this.isInertia = true
      this.isTrackRegionActive = true

      const friction = undocked ? 0.0052 : 0.0028
      let lastFrameTime = performance.now()
      let liveX = currentX
      let liveY = currentY

      const stoppingDistX = vx / friction
      const targetOffsetX = Math.max(
        virtualMinX,
        Math.min(virtualMaxX, currentX + stoppingDistX)
      )
      onStartInertia?.(currentX, targetOffsetX, vx)

      clearTimeout(this.inertiaSafetyTimeout)
      this.inertiaSafetyTimeout = window.setTimeout(() => {
        this.stopInertia()
        onComplete()
      }, 1500)

      const runInertiaStep = (currentTime: number) => {
        if (!this.isInertia) return

        const frameDt = Math.min(32, currentTime - lastFrameTime)
        lastFrameTime = currentTime

        if (frameDt > 0) {
          const decay = Math.exp(-friction * frameDt)
          vx *= decay
          vy *= decay
          liveX = Math.max(
            virtualMinX,
            Math.min(virtualMaxX, liveX + vx * frameDt)
          )
          if (undocked) {
            liveY = Math.max(0, Math.min(virtualMaxY, liveY + vy * frameDt))
          }

          if (!undocked && (liveX <= virtualMinX || liveX >= virtualMaxX)) {
            this.stopInertia()
            onUpdatePosition(liveX, liveY)
            onComplete()
            return
          }

          if (Math.hypot(vx, vy) < 0.03) {
            let finalX = liveX
            for (const snap of _snapOffsets) {
              if (Math.abs(liveX - snap) <= 20) {
                finalX = snap
                break
              }
            }
            this.stopInertia()
            onUpdatePosition(finalX, liveY)
            onComplete()
            return
          }

          if (onGlideStep) {
            onGlideStep(liveX, liveY)
          } else {
            onUpdatePosition(liveX, liveY)
          }
        }

        this.inertiaAnimFrame = requestAnimationFrame(runInertiaStep)
      }

      this.inertiaAnimFrame = requestAnimationFrame(runInertiaStep)
    } else {
      this.stopInertia()
      onComplete()
    }
  }

  /**
   * Cancels active inertia velocity loop and timers.
   */
  public stopInertia(): void {
    if (this.inertiaAnimFrame !== undefined) {
      cancelAnimationFrame(this.inertiaAnimFrame)
      this.inertiaAnimFrame = undefined
    }
    clearTimeout(this.inertiaSafetyTimeout)
    this.inertiaSafetyTimeout = undefined
    this.isInertia = false
    clearTimeout(this.dragResetTimeout)
    this.dragResetTimeout = window.setTimeout(() => {
      this.dragMovedDistance = 0
    }, 50)
  }

  /**
   * Interrupts an active inertia glide immediately, restoring gesture state.
   */
  public interruptInertia(): void {
    this.stopInertia()
    this.isTrackRegionActive = false
    this.hasExpandedRunway = false
    this.dragMovedDistance = 0
    clearTimeout(this.dragWatchdogTimeout)
    this.dragWatchdogTimeout = undefined
    clearTimeout(this.dragResetTimeout)
  }

  /**
   * Concludes the dragging gesture and triggers resting completion.
   */
  public finishDrag(e?: PointerEvent, onComplete?: () => void): void {
    this.stopInertia()
    clearTimeout(this.dragWatchdogTimeout)
    this.dragWatchdogTimeout = undefined
    this.isDragging = false
    this.isSettling = false
    this.isTrackRegionActive = false
    this.hasExpandedRunway = false
    this.undockAnchorY = 0
    this.detachedThisDrag = false
    this.onExpandRunwayCallback = undefined

    onComplete?.()

    clearTimeout(this.dragResetTimeout)
    this.dragResetTimeout = window.setTimeout(() => {
      this.dragMovedDistance = 0
    }, 50)
  }

  /**
   * Concludes the settling phase after drag release and restores normal state tracking.
   */
  public finishSettling(): void {
    this.isSettling = false
    this.isTrackRegionActive = false
  }

  /**
   * Resets the drag inactivity watchdog timer.
   */
  public resetWatchdog(onFailsafe: () => void): void {
    clearTimeout(this.dragWatchdogTimeout)
    this.dragWatchdogTimeout = window.setTimeout(() => {
      if (this.isDragging || this.isSettling || this.isInertia) {
        this.stopInertia()
        onFailsafe()
      }
    }, 6000)
  }

  /**
   * Cleans up active gesture timers.
   */
  public cleanup(): void {
    this.stopInertia()
    clearTimeout(this.dragResetTimeout)
    clearTimeout(this.dragWatchdogTimeout)
    this.isDragging = false
    this.isSettling = false
    this.isTrackRegionActive = false
    this.hasExpandedRunway = false
    this.undockAnchorY = 0
    this.detachedThisDrag = false
    this.onExpandRunwayCallback = undefined
  }
}
