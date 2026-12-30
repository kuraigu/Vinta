/**
 * @fileoverview LIFO dialog/drawer stack with focus trapping, Escape handling, and focus restoration.
 */

export interface DialogTrapOptions {
  onClose: () => void
  /** Optional override for whether the trap is active (defaults to true). */
  active?: boolean
  /** When true, skips focusing the first focusable element on mount. */
  skipInitialFocus?: boolean
}

export interface DialogStackEntry {
  node: HTMLElement
  onClose: () => void
  previousFocus: HTMLElement | null
}

const FOCUSABLE_SELECTOR = [
  'a[href]',
  'button:not([disabled])',
  'input:not([disabled]):not([type="hidden"])',
  'select:not([disabled])',
  'textarea:not([disabled])',
  '[tabindex]:not([tabindex="-1"])'
].join(', ')

const stack: DialogStackEntry[] = []
let keydownBound = false

function isElementVisible(el: HTMLElement): boolean {
  if (el.hidden || el.closest('[inert], [aria-hidden="true"]')) return false
  const style = window.getComputedStyle(el)
  if (style.display === 'none' || style.visibility === 'hidden') return false
  return el.getClientRects().length > 0
}

/**
 * Returns all visible, keyboard-focusable elements inside a container.
 */
export function getFocusableElements(container: HTMLElement): HTMLElement[] {
  const candidates = Array.from(
    container.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR)
  )
  return candidates.filter((el) => isElementVisible(el))
}

/**
 * Returns the top-most active dialog entry on the stack, if any.
 */
export function getTopDialogEntry(): DialogStackEntry | undefined {
  return stack[stack.length - 1]
}

/**
 * Returns true if the given node is the top-most dialog on the stack.
 */
export function isTopDialog(node: HTMLElement): boolean {
  return getTopDialogEntry()?.node === node
}

function handleStackKeydown(e: KeyboardEvent): void {
  const top = getTopDialogEntry()
  if (!top) return

  if (e.key === 'Escape') {
    e.preventDefault()
    e.stopPropagation()
    e.stopImmediatePropagation()
    top.onClose()
    return
  }

  if (e.key === 'Tab') {
    const focusables = getFocusableElements(top.node)
    if (focusables.length === 0) {
      e.preventDefault()
      if (top.node.tabIndex < 0) top.node.tabIndex = -1
      top.node.focus()
      return
    }

    const first = focusables[0]
    const last = focusables[focusables.length - 1]
    const active = document.activeElement as HTMLElement | null

    if (e.shiftKey) {
      if (!active || active === first || !top.node.contains(active)) {
        e.preventDefault()
        last.focus()
      }
    } else {
      if (!active || active === last || !top.node.contains(active)) {
        e.preventDefault()
        first.focus()
      }
    }
  }
}

function ensureKeydownListener(): void {
  if (keydownBound || typeof window === 'undefined') return
  window.addEventListener('keydown', handleStackKeydown)
  keydownBound = true
}

function releaseKeydownListenerIfEmpty(): void {
  if (!keydownBound || stack.length > 0 || typeof window === 'undefined') return
  window.removeEventListener('keydown', handleStackKeydown)
  keydownBound = false
}

/**
 * Svelte action that registers an open dialog or drawer on a LIFO stack,
 * focuses its first focusable element, traps Tab/Shift+Tab navigation,
 * dismisses only the top-most dialog on Escape, and restores focus on destroy.
 */
export function dialogTrap(node: HTMLElement, options: DialogTrapOptions) {
  let currentOptions = options
  let entry: DialogStackEntry | null = null
  let focusRafId: number | null = null

  function activate() {
    if (entry) return
    const previousFocus =
      document.activeElement instanceof HTMLElement
        ? document.activeElement
        : null
    entry = {
      node,
      onClose: () => currentOptions.onClose(),
      previousFocus
    }
    stack.push(entry)
    ensureKeydownListener()

    if (!currentOptions.skipInitialFocus) {
      focusRafId = requestAnimationFrame(() => {
        focusRafId = null
        if (!entry || getTopDialogEntry() !== entry) return
        if (
          document.activeElement instanceof HTMLElement &&
          node.contains(document.activeElement)
        ) {
          return
        }
        const focusables = getFocusableElements(node)
        if (focusables.length > 0) {
          focusables[0].focus()
        } else {
          if (node.tabIndex < 0) node.tabIndex = -1
          node.focus()
        }
      })
    }
  }

  function deactivate() {
    if (focusRafId !== null) {
      cancelAnimationFrame(focusRafId)
      focusRafId = null
    }
    if (!entry) return
    const idx = stack.lastIndexOf(entry)
    if (idx !== -1) {
      stack.splice(idx, 1)
    }
    const prev = entry.previousFocus
    entry = null
    releaseKeydownListenerIfEmpty()

    if (prev && prev.isConnected) {
      prev.focus()
    }
  }

  if (currentOptions.active !== false) {
    activate()
  }

  return {
    update(nextOptions: DialogTrapOptions) {
      currentOptions = nextOptions
      if (nextOptions.active === false) {
        deactivate()
      } else {
        activate()
      }
    },
    destroy() {
      deactivate()
    }
  }
}
