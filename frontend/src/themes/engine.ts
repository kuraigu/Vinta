/**
 * @fileoverview Theme loading and CSS variable injection engine.
 *
 * Discovers built-in and user-installed themes, checks for missing CSS variables
 * during development, and injects theme styles into the DOM.
 */

import type {
  ThemeCompatibilityReport,
  ThemeFontFace,
  ThemeInfo
} from './types.js'
import darkGoldManifest from './presets/dark-gold/manifest.json'
import darkGoldCss from './presets/dark-gold/style.css?raw'
import nordFrostManifest from './presets/nord-frost/manifest.json'
import nordFrostCss from './presets/nord-frost/style.css?raw'
import colorblindSafeManifest from './presets/colorblind-safe/manifest.json'
import colorblindSafeCss from './presets/colorblind-safe/style.css?raw'
import paperDarkManifest from './presets/paper-dark/manifest.json'
import paperDarkCss from './presets/paper-dark/style.css?raw'

const paperDarkPageModules = import.meta.glob(
  './presets/paper-dark/pages/*.css',
  {
    query: '?raw',
    import: 'default',
    eager: true
  }
) as Record<string, string>

const paperDarkPagesCss = Object.values(paperDarkPageModules).join('\n\n')
import {
  ListThemes as listThemesFromBackend,
  GetThemeCSS as getThemeCssFromBackend,
  ImportThemeDialog,
  OpenThemesFolder
} from '../../bindings/Vinta/backend/themeservice.js'

const STYLE_TAG_ID = 'vinta-active-theme'
export const CURRENT_THEME_TOKEN_REVISION = 1

/**
 * Built-in themes packaged directly with the frontend distribution.
 */
export const BUILTIN_THEMES: ThemeInfo[] = [
  {
    manifest: darkGoldManifest as ThemeInfo['manifest'],
    isBuiltIn: true,
    path: 'frontend/src/themes/presets/dark-gold'
  },
  {
    manifest: nordFrostManifest as ThemeInfo['manifest'],
    isBuiltIn: true,
    path: 'frontend/src/themes/presets/nord-frost'
  },
  {
    manifest: colorblindSafeManifest as ThemeInfo['manifest'],
    isBuiltIn: true,
    path: 'frontend/src/themes/presets/colorblind-safe'
  },
  {
    manifest: paperDarkManifest as ThemeInfo['manifest'],
    isBuiltIn: true,
    path: 'frontend/src/themes/presets/paper-dark'
  }
]

/**
 * Retrieves built-in presets combined with custom themes installed on disk.
 */
export async function listThemes(): Promise<ThemeInfo[]> {
  try {
    const customThemes = await listThemesFromBackend()
    if (Array.isArray(customThemes) && customThemes.length > 0) {
      return [...BUILTIN_THEMES, ...(customThemes as unknown as ThemeInfo[])]
    }
  } catch (err) {
    if (import.meta.env.DEV)
      console.warn('Failed to load custom themes from backend:', err)
  }

  return BUILTIN_THEMES
}

/**
 * Prompts the user with a native file dialog to import a .vintatheme package.
 */
export async function importTheme(): Promise<ThemeInfo | null> {
  return (await ImportThemeDialog()) as unknown as ThemeInfo | null
}

/**
 * Opens the local themes storage directory in Windows Explorer.
 */
export async function openThemesFolder(): Promise<void> {
  await OpenThemesFolder()
}

/**
 * Retrieves the entry CSS stylesheet content for a specific theme ID.
 */
export async function getThemeCss(id: string): Promise<string> {
  if (id === 'dark-gold') {
    return darkGoldCss
  }
  if (id === 'nord-frost') {
    return nordFrostCss
  }
  if (id === 'colorblind-safe') {
    return colorblindSafeCss
  }
  if (id === 'paper-dark') {
    return `${paperDarkCss}\n\n${paperDarkPagesCss}`
  }
  return await getThemeCssFromBackend(id)
}

/**
 * Computes missing tokens and token revision status for a theme against dark-gold/style.css.
 */
export async function getThemeCompatibilityReport(
  themeId: string,
  tokenRevision?: number
): Promise<ThemeCompatibilityReport> {
  if (themeId === 'dark-gold') {
    return {
      missingTokens: [],
      isRevisionBehind: false,
      tokenRevision: CURRENT_THEME_TOKEN_REVISION,
      expectedTokenRevision: CURRENT_THEME_TOKEN_REVISION
    }
  }
  try {
    const css = await getThemeCss(themeId)
    const declared = extractDeclaredTokens(darkGoldCss)
    const implemented = extractDeclaredTokens(css || '')
    const missingTokens = [...declared].filter((t) => !implemented.has(t))
    const isRevisionBehind =
      typeof tokenRevision === 'number' &&
      tokenRevision < CURRENT_THEME_TOKEN_REVISION
    return {
      missingTokens,
      isRevisionBehind,
      tokenRevision,
      expectedTokenRevision: CURRENT_THEME_TOKEN_REVISION
    }
  } catch {
    return {
      missingTokens: [],
      isRevisionBehind: false,
      tokenRevision,
      expectedTokenRevision: CURRENT_THEME_TOKEN_REVISION
    }
  }
}

/**
 * Extracts all declared `--vinta-*` token names from a raw CSS stylesheet.
 *
 * @param css - Raw CSS string to scan for custom property declarations.
 * @returns Unique set of declared `--vinta-*` token names.
 */
function extractDeclaredTokens(css: string): Set<string> {
  const matches = css.match(/--vinta-[a-z0-9-]+(?=\s*:)/g) ?? []
  return new Set(matches)
}

/**
 * Logs a development-only console warning if a theme stylesheet omits tokens declared
 * in the canonical base theme (`presets/dark-gold/style.css`).
 *
 * @param themeId - Active theme identifier.
 * @param themeCss - Raw CSS content of the active theme.
 */
function auditThemeTokensInDev(themeId: string, themeCss: string): void {
  if (!import.meta.env.DEV || themeId === 'dark-gold') {
    return
  }
  const declared = extractDeclaredTokens(darkGoldCss)
  const implemented = extractDeclaredTokens(themeCss)
  const missing = [...declared].filter((token) => !implemented.has(token))
  if (missing.length > 0 && import.meta.env.DEV) {
    console.warn(
      `[Vinta Theme Audit] Theme "${themeId}" is missing ${missing.length} token(s) declared in dark-gold/style.css (using dark-gold base fallback):`,
      missing
    )
  }
}

/**
 * Busts cache on any linked stylesheets in the document head and re-applies the active theme CSS.
 *
 * @param themeId - Active theme identifier to re-inject.
 */
export async function refreshStylesheetsAndTheme(
  themeId: string
): Promise<void> {
  if (typeof document !== 'undefined') {
    const links = document.querySelectorAll<HTMLLinkElement>(
      'link[rel="stylesheet"]'
    )
    const bust = Date.now().toString()
    links.forEach((link) => {
      try {
        const url = new URL(link.href, window.location.origin)
        url.searchParams.set('t', bust)
        link.href = url.toString()
      } catch {
        // Ignore invalid stylesheet URLs
      }
    })
  }
  await applyThemeToDOM(themeId)
}

const activeThemeFontFaces: FontFace[] = []

function clearActiveThemeFonts(): void {
  if (typeof document === 'undefined' || activeThemeFontFaces.length === 0) {
    return
  }
  for (const face of activeThemeFontFaces) {
    document.fonts.delete(face)
  }
  activeThemeFontFaces.length = 0
}

/**
 * Loads optional FontFace entries declared by a theme manifest and tracks them
 * so they can be removed when switching to another theme.
 */
export async function loadThemeFonts(fonts?: ThemeFontFace[]): Promise<void> {
  if (typeof document === 'undefined') {
    return
  }
  clearActiveThemeFonts()
  if (!fonts || fonts.length === 0) {
    return
  }
  for (const font of fonts) {
    if (!font.family || !font.file) continue
    if (font.file.includes('..') || /^[a-z]+:/i.test(font.file)) continue
    try {
      const descriptors: FontFaceDescriptors = {}
      if (font.weight) descriptors.weight = font.weight
      if (font.style) descriptors.style = font.style
      const face = new FontFace(font.family, `url("${font.file}")`, descriptors)
      const loaded = await face.load()
      document.fonts.add(loaded)
      activeThemeFontFaces.push(loaded)
    } catch (err) {
      if (import.meta.env.DEV) {
        console.warn(`Failed to load theme font "${font.family}":`, err)
      }
    }
  }
}

/**
 * Applies a theme to the current DOM document by injecting CSS into the vinta.theme cascade layer.
 */
export async function applyThemeToDOM(themeId: string): Promise<void> {
  if (typeof document === 'undefined') {
    return
  }

  clearActiveThemeFonts()

  let styleTag = document.getElementById(
    STYLE_TAG_ID
  ) as HTMLStyleElement | null
  if (!styleTag) {
    styleTag = document.createElement('style')
    styleTag.id = STYLE_TAG_ID
    document.head.appendChild(styleTag)
  }

  const normalizedId = themeId || 'dark-gold'
  document.documentElement.dataset.theme = normalizedId

  if (normalizedId === 'dark-gold') {
    styleTag.textContent = `@layer vinta.theme {\n${darkGoldCss}\n}`
    return
  }

  if (normalizedId === 'nord-frost') {
    auditThemeTokensInDev(normalizedId, nordFrostCss)
    styleTag.textContent = `@layer vinta.theme {\n${nordFrostCss}\n}`
    return
  }

  if (normalizedId === 'colorblind-safe') {
    auditThemeTokensInDev(normalizedId, colorblindSafeCss)
    styleTag.textContent = `@layer vinta.theme {\n${colorblindSafeCss}\n}`
    return
  }

  if (normalizedId === 'paper-dark') {
    const combinedCss = `${paperDarkCss}\n\n${paperDarkPagesCss}`
    auditThemeTokensInDev(normalizedId, combinedCss)
    styleTag.textContent = `@layer vinta.theme {\n${combinedCss}\n}`
    return
  }

  try {
    const rawCss = await getThemeCss(normalizedId)
    if (rawCss) {
      auditThemeTokensInDev(normalizedId, rawCss)
      styleTag.textContent = `@layer vinta.theme {\n${rawCss}\n}`
    } else {
      styleTag.textContent = `@layer vinta.theme {\n${darkGoldCss}\n}`
      document.documentElement.dataset.theme = 'dark-gold'
    }
  } catch (err) {
    if (import.meta.env.DEV)
      console.warn(
        `Failed to load theme "${normalizedId}", falling back to dark-gold:`,
        err
      )
    styleTag.textContent = `@layer vinta.theme {\n${darkGoldCss}\n}`
    document.documentElement.dataset.theme = 'dark-gold'
  }
}
