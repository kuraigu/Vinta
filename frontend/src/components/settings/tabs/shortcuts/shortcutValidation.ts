/**
 * @fileoverview Reserved shortcut collision tables and accelerator normalization helpers.
 */

export const SYSTEM_RESERVED_SHORTCUTS: Record<string, string> = {
  'SUPER+L': 'Lock Computer',
  'CTRL+ALT+DELETE': 'Windows Security',
  'SUPER+D': 'Show Desktop',
  'ALT+TAB': 'Task Switcher',
  'ALT+F4': 'Close Application',
  'CTRL+SHIFT+ESCAPE': 'Task Manager',
  'SUPER+TAB': 'Task View',
  'SUPER+X': 'Windows Power Menu',
  'SUPER+E': 'File Explorer',
  'SUPER+R': 'Run Dialog',
  'CTRL+C': 'Copy',
  'CTRL+V': 'Paste',
  'CTRL+X': 'Cut',
  'CTRL+Z': 'Undo',
  'CTRL+Y': 'Redo',
  'CTRL+A': 'Select All'
}

export const COMMON_APP_COLLISIONS: Record<string, string> = {
  'CTRL+SHIFT+N': 'Chrome/Edge Incognito & Explorer New Folder',
  'CTRL+SHIFT+V': 'Paste Plain Text in browsers, Slack, & editors',
  'CTRL+SHIFT+D': 'Bookmark All Tabs in Chrome & Edge',
  'CTRL+SHIFT+T': 'Reopen Closed Tab in browsers',
  'CTRL+SHIFT+W': 'Close Window in browsers',
  'CTRL+SHIFT+I': 'Developer Tools in browsers',
  'CTRL+SHIFT+J': 'Console / Downloads in Chrome',
  'CTRL+SHIFT+P': 'Command Palette in VS Code & browsers',
  'CTRL+SHIFT+F': 'Global Search in VS Code & editors',
  'CTRL+SHIFT+B': 'Toggle Bookmarks Bar in Chrome',
  'CTRL+SHIFT+O': 'Bookmark Manager in Chrome',
  'CTRL+SHIFT+DELETE': 'Clear Browsing Data in browsers'
}

export function normalizeAccelerator(accel: string): string {
  const parts = accel
    .split('+')
    .map((p) => p.trim().toUpperCase())
    .filter(Boolean)
  if (parts.length === 0) return ''
  const key = parts[parts.length - 1]
  const mods = new Set(parts.slice(0, -1))
  const ordered: string[] = []
  if (mods.has('CTRL') || mods.has('CONTROL')) ordered.push('CTRL')
  if (mods.has('ALT')) ordered.push('ALT')
  if (mods.has('SHIFT')) ordered.push('SHIFT')
  if (mods.has('SUPER') || mods.has('META') || mods.has('WIN')) {
    ordered.push('SUPER')
  }
  ordered.push(key)
  return ordered.join('+')
}
