/**
 * @fileoverview Pure DOM measurement helper for building physical-pixel hit-test rectangles.
 */

import { HitRect } from '../../../bindings/Vinta/backend/models.js'

/**
 * Measures physical client pixel bounds of the active island, satellites, menus, and folder windows.
 */
export function measureWindowHitRects(
  targetNode: HTMLElement | null,
  isHidden: boolean = false
): { hitRects: HitRect[]; hiddenSig?: string } {
  const dpr = window.devicePixelRatio || 1

  if (isHidden) {
    const hitRects: HitRect[] = []
    if (targetNode) {
      const rect = targetNode.getBoundingClientRect()
      if (rect.width > 0 && rect.height > 0) {
        const l = Math.max(0, Math.floor((rect.left - 2) * dpr))
        const r = Math.ceil((rect.right + 2) * dpr)
        const t = Math.max(0, Math.floor((rect.top - 2) * dpr))
        const b = Math.ceil((rect.bottom + 2) * dpr)
        hitRects.push(
          new HitRect({
            left: l,
            top: t,
            width: r - l,
            height: Math.max(1, b - t)
          })
        )
      }
    }
    if (typeof document !== 'undefined') {
      const contextMenu = document.querySelector<HTMLElement>(
        '.ctx-menu, .context-menu'
      )
      if (contextMenu) {
        const cRect = contextMenu.getBoundingClientRect()
        if (cRect.width > 0 && cRect.height > 0) {
          const l = Math.max(0, Math.floor(cRect.left * dpr))
          const t = Math.max(0, Math.floor(cRect.top * dpr))
          const r = Math.ceil(cRect.right * dpr)
          const b = Math.ceil(cRect.bottom * dpr)
          hitRects.push(
            new HitRect({
              left: l,
              top: t,
              width: r - l,
              height: b - t
            })
          )
        }
      }
    }
    const sig = hitRects
      .map((r) => `${r.left},${r.top},${r.width},${r.height}`)
      .join(';')
    return {
      hitRects,
      hiddenSig: `hidden:${sig || 'empty'}`
    }
  }

  const hitRects: HitRect[] = []

  if (targetNode) {
    const rect = targetNode.getBoundingClientRect()
    if (rect.width > 0 && rect.height > 0) {
      const l = Math.max(0, Math.floor((rect.left - 2) * dpr))
      const r = Math.ceil((rect.right + 2) * dpr)
      const t = Math.max(0, Math.floor((rect.top - 2) * dpr))
      const b = Math.ceil((rect.bottom + 4) * dpr)
      hitRects.push(
        new HitRect({
          left: l,
          top: t,
          width: r - l,
          height: Math.max(1, b - t)
        })
      )
    }
  }

  // Include all active satellite hosts (ControlsSatellite, MediaSatellite, etc.)
  if (typeof document !== 'undefined') {
    const satellites =
      document.querySelectorAll<HTMLElement>('.satellite-host')
    for (const sat of satellites) {
      const rect = sat.getBoundingClientRect()
      if (rect.width > 0 && rect.height > 0) {
        // Add a 4px perimeter margin and bridge the 12px gap to the main island
        // so clicks and fast cursor entry do not pass through to background apps.
        const pad = 4
        const l = Math.max(0, Math.floor((rect.left - 12 - pad) * dpr))
        const t = Math.max(0, Math.floor((rect.top - pad) * dpr))
        const r = Math.ceil((rect.right + pad) * dpr)
        const b = Math.ceil((rect.bottom + pad) * dpr)
        hitRects.push(
          new HitRect({
            left: l,
            top: t,
            width: r - l,
            height: b - t
          })
        )
      }
    }

    // Include active context menu and portaled popovers if present
    const floatingOverlays = document.querySelectorAll<HTMLElement>(
      '.ctx-menu, .context-menu, .vinta-date-popover, .vinta-time-popover, .custom-select-menu'
    )
    for (const overlay of floatingOverlays) {
      const rect = overlay.getBoundingClientRect()
      if (rect.width > 0 && rect.height > 0) {
        const l = Math.max(0, Math.floor(rect.left * dpr))
        const t = Math.max(0, Math.floor(rect.top * dpr))
        const r = Math.ceil(rect.right * dpr)
        const b = Math.ceil(rect.bottom * dpr)
        hitRects.push(
          new HitRect({
            left: l,
            top: t,
            width: r - l,
            height: b - t
          })
        )
      }
    }

    // Include simulated showcase desktop folder windows if present and visible
    const folderWindows = document.querySelectorAll<HTMLElement>(
      '.desktop-folder-window'
    )
    for (const win of folderWindows) {
      const rect = win.getBoundingClientRect()
      if (rect.width > 0 && rect.height > 0) {
        const l = Math.max(0, Math.floor(rect.left * dpr))
        const t = Math.max(0, Math.floor(rect.top * dpr))
        const r = Math.ceil(rect.right * dpr)
        const b = Math.ceil(rect.bottom * dpr)
        hitRects.push(
          new HitRect({
            left: l,
            top: t,
            width: r - l,
            height: b - t
          })
        )
      }
    }
  }

  return { hitRects }
}
