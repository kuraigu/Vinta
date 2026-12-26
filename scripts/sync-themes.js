/**
 * Vinta Theme Token Synchronizer
 *
 * Reads canonical --vinta-* token declarations from
 * frontend/src/themes/presets/dark-gold/style.css and mirrors any missing
 * tokens into secondary presets (nord-frost, paper-dark, colorblind-safe)
 * and templates/theme/style.css.
 *
 * Usage:
 *   node scripts/sync-themes.js [--dry-run]
 */

const fs = require('fs')
const path = require('path')
const { hasFlag, printHelpIfRequested } = require('./lib/lint-utils')

printHelpIfRequested(
  [
    'Usage: node scripts/sync-themes.js [--dry-run] [--help]',
    '',
    'Options:',
    '  --dry-run  Preview changes without writing any files',
    '  --help     Show this help message'
  ].join('\n')
)

const REPO_ROOT = path.resolve(__dirname, '..')
const PRESETS_DIR = path.join(REPO_ROOT, 'frontend', 'src', 'themes', 'presets')
const BASE_THEME = 'dark-gold'
const BASE_CSS_PATH = path.join(PRESETS_DIR, BASE_THEME, 'style.css')
const TEMPLATE_CSS_PATH = path.join(REPO_ROOT, 'templates', 'theme', 'style.css')

function stripComments(css) {
  return css.replace(/\/\*[\s\S]*?\*\//g, '')
}

function extractCanonicalTokens(css) {
  const cleaned = stripComments(css)
  const tokens = []
  const seen = new Set()
  const declRe = /(--vinta-[a-z0-9-]+)\s*:\s*([\s\S]*?);/g
  let match

  while ((match = declRe.exec(cleaned)) !== null) {
    const name = match[1]
    if (seen.has(name)) continue
    seen.add(name)
    const rawValue = match[2].trim()
    tokens.push({ name, value: rawValue })
  }

  return tokens
}

function extractDeclaredTokenSet(css) {
  const cleaned = stripComments(css)
  const declared = new Set()
  const tokenRe = /--vinta-[a-z0-9-]+(?=\s*:)/g
  let match

  while ((match = tokenRe.exec(cleaned)) !== null) {
    declared.add(match[0])
  }

  return declared
}

function findRootClosingBrace(css) {
  const rootMatch = /:root\s*\{/.exec(css)
  if (!rootMatch) return -1

  let depth = 0
  let inComment = false

  for (let i = rootMatch.index; i < css.length; i++) {
    if (!inComment && css[i] === '/' && css[i + 1] === '*') {
      inComment = true
      i++
      continue
    }
    if (inComment && css[i] === '*' && css[i + 1] === '/') {
      inComment = false
      i++
      continue
    }
    if (inComment) continue

    if (css[i] === '{') {
      depth++
    } else if (css[i] === '}') {
      depth--
      if (depth === 0) return i
    }
  }

  return -1
}

function collectTargetFiles() {
  const targets = []

  if (fs.existsSync(PRESETS_DIR)) {
    const dirs = fs
      .readdirSync(PRESETS_DIR, { withFileTypes: true })
      .filter((d) => d.isDirectory() && d.name !== BASE_THEME)
      .map((d) => d.name)
      .sort()

    for (const dir of dirs) {
      const cssPath = path.join(PRESETS_DIR, dir, 'style.css')
      if (fs.existsSync(cssPath)) {
        targets.push(cssPath)
      }
    }
  }

  if (fs.existsSync(TEMPLATE_CSS_PATH)) {
    targets.push(TEMPLATE_CSS_PATH)
  }

  return targets
}

function run() {
  const dryRun = hasFlag('--dry-run')

  if (!fs.existsSync(BASE_CSS_PATH)) {
    console.error(`Error: Canonical base theme not found at: ${BASE_CSS_PATH}`)
    process.exit(1)
  }

  const baseCss = fs.readFileSync(BASE_CSS_PATH, 'utf8')
  const canonicalTokens = extractCanonicalTokens(baseCss)
  const targets = collectTargetFiles()

  const suffix = dryRun ? ' (--dry-run)' : ''
  console.log(
    `\nSyncing ${canonicalTokens.length} canonical theme tokens from [${BASE_THEME}/style.css]${suffix}...\n`
  )

  for (const targetPath of targets) {
    const relPath = path.relative(REPO_ROOT, targetPath).replace(/\\/g, '/')
    const existing = fs.readFileSync(targetPath, 'utf8')
    const declared = extractDeclaredTokenSet(existing)
    const missing = canonicalTokens.filter((t) => !declared.has(t.name))

    if (missing.length === 0) {
      console.log(`• ${relPath}: already up to date`)
      continue
    }

    const closingIdx = findRootClosingBrace(existing)
    if (closingIdx === -1) {
      console.error(`✖ ${relPath}: Could not locate :root { ... } block`)
      process.exitCode = 1
      continue
    }

    const eol = existing.includes('\r\n') ? '\r\n' : '\n'
    const lines = missing.map((t) => `  ${t.name}: ${t.value};`)
    const before = existing.slice(0, closingIdx).replace(/[ \t]*$/, '')
    const needsLeadingNewline = !before.endsWith('\n')
    const insertion =
      (needsLeadingNewline ? eol : '') +
      eol +
      `  /* SYNCED FROM DARK-GOLD */` +
      eol +
      lines.join(eol) +
      eol

    const updated = before + insertion + existing.slice(closingIdx)

    if (!dryRun) {
      fs.writeFileSync(targetPath, updated, 'utf8')
    }

    const verb = dryRun ? 'would sync' : 'synced'
    console.log(`✔ ${relPath}: +${missing.length} token(s) ${verb}`)
  }

  console.log('')
}

run()
