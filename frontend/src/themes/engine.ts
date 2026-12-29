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
import {
  ListThemes as listThemesFromBackend,
  GetThemeCSS as getThemeCssFromBackend,
  ImportThemeDialog,
  OpenThemesFolder
} from '../../bindings/Vinta/backend/themeservice.js'

const STYLE_TAG_ID = 'vinta-active-theme'
export const CURRENT_THEME_TOKEN_REVISION = 1

const builtinManifestModules = import.meta.glob<ThemeInfo['manifest']>(
  './presets/*/manifest.json',
  { eager: true, import: 'default' }
)

const builtinStyleModules = import.meta.glob<string>(
  ['./presets/*/style.css', '!./presets/dark-gold/style.css'],
  { query: '?raw', import: 'default' }
)

const builtinPageModules = import.meta.glob<string>(
  './presets/*/pages/*.css',
  { query: '?raw', import: 'default' }
)

const builtinStyleLoaders = new Map<string, () => Promise<string>>()
const builtinPageLoaders = new Map<string, Array<() => Promise<string>>>()
const builtinCssCache = new Map<string, string>([['dark-gold', darkGoldCss]])

for (const [filePath, loader] of Object.entries(builtinStyleModules)) {
  const match = filePath.match(/^\.\/presets\/([^/]+)\/style\.css$/)
  if (match) {
    builtinStyleLoaders.set(match[1], loader)
  }
}

for (const [filePath, loader] of Object.entries(builtinPageModules)) {
  const match = filePath.match(/^\.\/presets\/([^/]+)\/pages\/[^/]+\.css$/)
  if (!match) continue
  const list = builtinPageLoaders.get(match[1]) ?? []
  list.push(loader)
  builtinPageLoaders.set(match[1], list)
}

const BUILTIN_ORDER = ['dark-gold', 'nord-frost', 'colorblind-safe', 'paper-dark']

/**
 * Built-in themes packaged directly with the frontend distribution.
 */
export const BUILTIN_THEMES: ThemeInfo[] = Object.entries(
  builtinManifestModules
)
  .map(([filePath, manifest]) => {
    const match = filePath.match(/^\.\/presets\/([^/]+)\/manifest\.json$/)
    const folder = match ? match[1] : manifest.id
    return {
      manifest,
      isBuiltIn: true,
      path: `frontend/src/themes/presets/${folder}`
    }
  })
  .sort((a, b) => {
    const ai = BUILTIN_ORDER.indexOf(a.manifest.id)
    const bi = BUILTIN_ORDER.indexOf(b.manifest.id)
    if (ai !== -1 || bi !== -1) {
      return (ai === -1 ? Number.MAX_SAFE_INTEGER : ai) - (bi === -1 ? Number.MAX_SAFE_INTEGER : bi)
    }
    return a.manifest.name.localeCompare(b.manifest.name)
  })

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
  const cached = builtinCssCache.get(id)
  if (cached !== undefined) {
    return cached
  }

  const styleLoader = builtinStyleLoaders.get(id)
  if (styleLoader) {
    const baseCss = await styleLoader()
    const pageLoaders = builtinPageLoaders.get(id) ?? []
    const pagesCss =
      pageLoaders.length > 0
        ? (await Promise.all(pageLoaders.map((load) => load()))).join('\n\n')
        : ''
    const combined = pagesCss ? `${baseCss}\n\n${pagesCss}` : baseCss
    builtinCssCache.set(id, combined)
    return combined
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

function sanitizeThemeCss(rawCss: string): string {
  // Strip @import rules and external http(s) url() references, and clamp brace depth
  // so custom CSS cannot break out of `@layer vinta.theme { ... }`.
  const css = rawCss
    .replace(/@import\b[^;]*;?/gi, '')
    .replace(/url\(\s*['"]?https?:\/\/[^)]*\)/gi, 'none')
  let depth = 0
  let out = ''
  for (let i = 0; i < css.length; i++) {
    const ch = css[i]
    if (ch === '{') {
      depth++
      out += ch
    } else if (ch === '}') {
      if (depth > 0) {
        depth--
        out += ch
      }
    } else {
      out += ch
    }
  }
  while (depth > 0) {
    out += '}'
    depth--
  }
  return out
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

  try {
    const rawCss = await getThemeCss(normalizedId)
    if (rawCss) {
      auditThemeTokensInDev(normalizedId, rawCss)
      styleTag.textContent = `@layer vinta.theme {\n${sanitizeThemeCss(rawCss)}\n}`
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
