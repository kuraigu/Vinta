/**
 * @fileoverview Pure formatting and procedural artwork texture helpers for MediaPlayer.
 */

export interface TrackTextureResult {
  background: string
  accentColor: string
}

/**
 * Generates an SVG/CSS gradient texture background based on track title, artist, and source app hashes.
 */
export function getTrackTextureStyle(
  title?: string,
  artist?: string,
  sourceApp?: string
): TrackTextureResult {
  const str = `${title || ''}-${artist || ''}-${sourceApp || ''}`.trim()
  let hash = 0
  for (let i = 0; i < str.length; i++) {
    hash = str.charCodeAt(i) + ((hash << 5) - hash)
  }
  const h1 = Math.abs(hash % 360)
  const h2 = (h1 + 45 + Math.abs((hash >> 3) % 90)) % 360
  const h3 = (h1 + 180 + Math.abs((hash >> 5) % 60)) % 360

  const c1 = `hsl(${h1}, 75%, 28%)`
  const c2 = `hsl(${h2}, 80%, 20%)`
  const c3 = `hsl(${h3}, 70%, 15%)`
  const base = `hsl(${h1}, 40%, 12%)`

  const p1x = 20 + Math.abs((hash >> 2) % 60)
  const p1y = 20 + Math.abs((hash >> 4) % 60)
  const p2x = 80 - Math.abs((hash >> 6) % 50)
  const p2y = 75 - Math.abs((hash >> 8) % 45)

  return {
    background: `radial-gradient(circle at ${p1x}% ${p1y}%, ${c1} 0%, transparent 65%), radial-gradient(circle at ${p2x}% ${p2y}%, ${c2} 0%, transparent 60%), radial-gradient(circle at 50% 100%, ${c3} 0%, transparent 70%), ${base}`,
    accentColor: c1
  }
}

/**
 * Formats millisecond playback timestamps as `m:ss`.
 */
export function formatTime(ms: number): string {
  if (!ms || isNaN(ms) || ms <= 0) return '0:00'
  const totalSecs = Math.floor(ms / 1000)
  const mins = Math.floor(totalSecs / 60)
  const secs = totalSecs % 60
  return `${mins}:${secs < 10 ? '0' : ''}${secs}`
}
