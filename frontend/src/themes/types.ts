/**
 * @fileoverview Type definitions for theme packages.
 *
 * Defines the JSON schema for `.vintatheme` manifest files (name, author, entry CSS).
 */

/**
 * ThemeFontFace describes an optional font file bundled with a theme package.
 */
export interface ThemeFontFace {
  family: string
  file: string
  weight?: string
  style?: 'normal' | 'italic' | 'oblique'
}

/**
 * VintaThemeManifest represents the schema definition of a .vintatheme manifest.json.
 */
export interface VintaThemeManifest {
  schemaVersion: number
  id: string
  name: string
  author: string
  version: string
  description?: string
  entry: string
  extraStyles?: string[]
  fonts?: ThemeFontFace[]
  preview?: string
  accentColor?: string
  mode?: 'dark' | 'light' | 'oled' | 'custom'
  tokenRevision?: number
  minAppVersion?: string
  meta?: Record<string, unknown>
}

export interface ThemeCompatibilityReport {
  missingTokens: string[]
  isRevisionBehind: boolean
  tokenRevision?: number
  expectedTokenRevision: number
}

/**
 * ThemeInfo encapsulates manifest data and filesystem origin for frontend consumers.
 */
export interface ThemeInfo {
  manifest: VintaThemeManifest
  isBuiltIn: boolean
  path: string
}
