/**
 * @fileoverview Pure tile tooltip and extension badge formatters for FileShelfPage.
 */

import type { ShelfFileItem } from '../../store'

export function formatTileTooltip(item: ShelfFileItem): string {
  const filename = item.name || 'Unknown'
  const modDate = item.modifiedTime
    ? new Date(item.modifiedTime)
    : new Date(item.addedAt)
  const dateFormatted = modDate.toLocaleString(undefined, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })

  let location = item.path
  const lastSlash = Math.max(
    location.lastIndexOf('\\'),
    location.lastIndexOf('/')
  )
  if (lastSlash > 0) {
    location = location.slice(0, lastSlash)
  }

  return `${filename}\n${dateFormatted}\n${location}`
}

export function formatExtensionBadge(item: ShelfFileItem): string {
  if (item.isDir) return 'DIR'
  if (!item.extension) return 'FILE'
  return item.extension.replace(/^\./, '').toUpperCase()
}
