/**
 * @fileoverview Shared in-memory cache for discovered notification sender avatars.
 *
 * Loads persisted avatars once from localStorage and flushes updates on a debounce
 * timer so reactive components never parse localStorage synchronously during renders.
 */

const SENDER_AVATAR_STORAGE_KEY = 'vinta_sender_avatars'
const MAX_SENDER_AVATARS = 200

function loadInitialSenderAvatars(): Record<string, string> {
  if (typeof localStorage === 'undefined') return {}
  try {
    const raw = localStorage.getItem(SENDER_AVATAR_STORAGE_KEY)
    if (!raw) return {}
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object') return {}
    const result: Record<string, string> = {}
    for (const [k, v] of Object.entries(parsed as Record<string, unknown>)) {
      if (typeof v === 'string' && !k.toLowerCase().includes('vinta')) {
        result[k] = v
      }
    }
    return result
  } catch {
    return {}
  }
}

const senderAvatarCache: Record<string, string> = loadInitialSenderAvatars()
let flushTimer: ReturnType<typeof setTimeout> | null = null

/**
 * Returns the cached avatar URL for a normalized sender key, if known.
 */
export function getSenderAvatar(key: string): string | undefined {
  if (!key) return undefined
  return senderAvatarCache[key]
}

/**
 * Stores a resolved sender avatar URL in memory and schedules a debounced write.
 */
export function saveSenderAvatar(key: string, url: string): void {
  if (!key || !url) return
  if (senderAvatarCache[key] === url) return

  const keys = Object.keys(senderAvatarCache)
  if (keys.length >= MAX_SENDER_AVATARS && !senderAvatarCache[key]) {
    delete senderAvatarCache[keys[0]]
  }
  senderAvatarCache[key] = url

  if (flushTimer || typeof localStorage === 'undefined') return
  flushTimer = setTimeout(() => {
    flushTimer = null
    try {
      localStorage.setItem(
        SENDER_AVATAR_STORAGE_KEY,
        JSON.stringify(senderAvatarCache)
      )
    } catch {
      // Ignore storage write errors
    }
  }, 500)
}
