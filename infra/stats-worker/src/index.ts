export interface Env {
  DB: D1Database
  FEEDBACK_MEDIA?: R2Bucket
  STATS_TOKEN: string
  GITHUB_TOKEN?: string
  GITHUB_REPO?: string
  DISCORD_FEEDBACK_WEBHOOK_URL?: string
}

interface PingPayload {
  installId?: unknown
  appVersion?: unknown
  osArch?: unknown
  channel?: unknown
  windowsBuild?: unknown
}

type CloudflareRequest = Request & {
  cf?: {
    country?: string
  }
}

interface ParsedFeedback {
  kind: 'bug' | 'feature' | 'contact'
  category: string
  title: string
  description: string
  extra: string
  diagnosticsJson: string
  appVersion: string
  installId: string
  screenshot?: {
    bytes: ArrayBuffer
    contentType: string
    ext: string
  }
}

const DEFAULT_GITHUB_REPO = 'kuraigu/Vinta'
const UUID_V4_RE =
  /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i
const VERSION_RE = /^[a-zA-Z0-9._+-]{1,64}$/
const TAG_RE = /^[a-zA-Z0-9._+-]{1,64}$/
const WINDOWS_BUILD_RE = /^[0-9.]{0,32}$/
const COUNTRY_RE = /^[A-Z]{2}$/
const CATEGORY_RE = /^[a-z0-9_-]{1,32}$/i
const ALLOWED_ARCHES = new Set(['amd64', 'arm64', '386'])
const ALLOWED_CHANNELS = new Set(['stable', 'prerelease', 'testing'])
const ALLOWED_FEEDBACK_KINDS = new Set(['bug', 'feature', 'contact'])
const ALLOWED_FEEDBACK_STATUSES = new Set([
  'new',
  'triaged',
  'issue_opened',
  'closed'
])

const MAX_TITLE_LEN = 160
const MAX_BODY_LEN = 4000
const MAX_EXTRA_LEN = 4000
const MAX_DIAGNOSTICS_LEN = 8192
const MAX_SCREENSHOT_BYTES = 2 * 1024 * 1024
const DAILY_IP_FEEDBACK_LIMIT = 15
const DAILY_INSTALL_FEEDBACK_LIMIT = 5
const DAILY_GLOBAL_FEEDBACK_LIMIT = 100

async function sha256Hex(value: string): Promise<string> {
  const bytes = new TextEncoder().encode(value)
  const digest = await crypto.subtle.digest('SHA-256', bytes)
  return Array.from(new Uint8Array(digest))
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('')
}

function utcDateDaysAgo(days: number): string {
  const d = new Date()
  d.setUTCDate(d.getUTCDate() - days)
  return d.toISOString().slice(0, 10)
}

function getRepo(env: Env): string {
  const raw = (env.GITHUB_REPO || DEFAULT_GITHUB_REPO).trim()
  if (/^[a-zA-Z0-9_.-]+\/[a-zA-Z0-9_.-]+$/.test(raw)) {
    return raw
  }
  return DEFAULT_GITHUB_REPO
}

function constantTimeEqual(a: string, b: string): boolean {
  const enc = new TextEncoder()
  const ab = enc.encode(a)
  const bb = enc.encode(b)
  if (ab.length !== bb.length) {
    return false
  }
  let diff = 0
  for (let i = 0; i < ab.length; i++) {
    diff |= ab[i] ^ bb[i]
  }
  return diff === 0
}

function authorizeAdmin(request: Request, env: Env): Response | null {
  const token = (env.STATS_TOKEN || '').trim()
  if (!token) {
    return jsonResponse({ error: 'STATS_TOKEN is not configured' }, 503)
  }

  const authHeader = request.headers.get('authorization') || ''
  const match = /^Bearer\s+(.+)$/i.exec(authHeader)
  if (!match || !constantTimeEqual(match[1].trim(), token)) {
    return jsonResponse({ error: 'Unauthorized' }, 401)
  }
  return null
}

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body, null, 2), {
    status,
    headers: {
      'content-type': 'application/json; charset=utf-8',
      'cache-control': 'no-store'
    }
  })
}

function detectImageType(
  buf: ArrayBuffer
): { contentType: string; ext: string } | null {
  const bytes = new Uint8Array(buf)
  if (bytes.length < 12) return null

  if (
    bytes[0] === 0x89 &&
    bytes[1] === 0x50 &&
    bytes[2] === 0x4e &&
    bytes[3] === 0x47 &&
    bytes[4] === 0x0d &&
    bytes[5] === 0x0a &&
    bytes[6] === 0x1a &&
    bytes[7] === 0x0a
  ) {
    return { contentType: 'image/png', ext: 'png' }
  }

  if (bytes[0] === 0xff && bytes[1] === 0xd8 && bytes[2] === 0xff) {
    return { contentType: 'image/jpeg', ext: 'jpg' }
  }

  if (
    bytes[0] === 0x52 &&
    bytes[1] === 0x49 &&
    bytes[2] === 0x46 &&
    bytes[3] === 0x46 &&
    bytes[8] === 0x57 &&
    bytes[9] === 0x45 &&
    bytes[10] === 0x42 &&
    bytes[11] === 0x50
  ) {
    return { contentType: 'image/webp', ext: 'webp' }
  }

  return null
}

async function fetchEdgeCached(
  cacheKeyUrl: string,
  ttlSeconds: number,
  upstreamFn: () => Promise<Response>,
  ctx: ExecutionContext
): Promise<Response> {
  const cache = caches.default
  const cacheKey = new Request(cacheKeyUrl, { method: 'GET' })
  const hit = await cache.match(cacheKey)
  if (hit) {
    return hit
  }

  const upstream = await upstreamFn()
  if (!upstream.ok) {
    return new Response(await upstream.text(), {
      status: upstream.status,
      headers: {
        'content-type':
          upstream.headers.get('content-type') || 'text/plain; charset=utf-8',
        'cache-control': 'no-store'
      }
    })
  }

  const body = await upstream.arrayBuffer()
  const contentType =
    upstream.headers.get('content-type') || 'application/octet-stream'
  const response = new Response(body, {
    status: 200,
    headers: {
      'content-type': contentType,
      'cache-control': `public, max-age=${ttlSeconds}, s-maxage=${ttlSeconds}`
    }
  })

  ctx.waitUntil(cache.put(cacheKey, response.clone()))
  return response
}

function githubHeaders(env: Env, accept: string): Record<string, string> {
  const headers: Record<string, string> = {
    'User-Agent': 'Vinta-Edge-Relay/1.0',
    Accept: accept
  }
  const token = (env.GITHUB_TOKEN || '').trim()
  if (token) {
    headers.Authorization = `Bearer ${token}`
  }
  return headers
}

async function handleReleases(
  request: Request,
  env: Env,
  ctx: ExecutionContext
): Promise<Response> {
  const repo = getRepo(env)
  const upstreamUrl = `https://api.github.com/repos/${repo}/releases?per_page=30`
  return fetchEdgeCached(
    request.url,
    300,
    () =>
      fetch(upstreamUrl, {
        headers: githubHeaders(env, 'application/vnd.github+json')
      }),
    ctx
  )
}

async function handleReleaseByTag(
  request: Request,
  env: Env,
  ctx: ExecutionContext,
  rawTag: string
): Promise<Response> {
  let decodedTag = ''
  try {
    decodedTag = decodeURIComponent(rawTag).trim()
  } catch {
    return jsonResponse({ error: 'Invalid release tag' }, 400)
  }
  const tag = decodedTag
  if (!TAG_RE.test(tag)) {
    return jsonResponse({ error: 'Invalid release tag' }, 400)
  }
  const repo = getRepo(env)
  const upstreamUrl = `https://api.github.com/repos/${repo}/releases/tags/${encodeURIComponent(tag)}`
  return fetchEdgeCached(
    request.url,
    3600,
    () =>
      fetch(upstreamUrl, {
        headers: githubHeaders(env, 'application/vnd.github+json')
      }),
    ctx
  )
}

async function handleAnnouncements(
  request: Request,
  env: Env,
  ctx: ExecutionContext
): Promise<Response> {
  const repo = getRepo(env)
  const urls = [
    `https://github.com/${repo}/discussions/categories/announcements.atom`,
    `https://github.com/${repo}/discussions.atom`
  ]

  return fetchEdgeCached(
    request.url,
    600,
    async () => {
      let lastResp = new Response('Announcements unavailable', { status: 502 })
      for (const target of urls) {
        const resp = await fetch(target, {
          headers: { 'User-Agent': 'Vinta-Edge-Relay/1.0' }
        })
        if (resp.ok) {
          return resp
        }
        lastResp = resp
      }
      return lastResp
    },
    ctx
  )
}

async function handlePing(
  request: CloudflareRequest,
  env: Env
): Promise<Response> {
  let payload: PingPayload
  try {
    payload = (await request.json()) as PingPayload
  } catch {
    return new Response(null, { status: 400 })
  }

  const installId =
    typeof payload.installId === 'string' ? payload.installId.trim() : ''
  const appVersion =
    typeof payload.appVersion === 'string' ? payload.appVersion.trim() : ''
  const osArch =
    typeof payload.osArch === 'string' ? payload.osArch.trim().toLowerCase() : ''
  const channel =
    typeof payload.channel === 'string' && payload.channel.trim() !== ''
      ? payload.channel.trim().toLowerCase()
      : 'stable'
  const windowsBuild =
    typeof payload.windowsBuild === 'string' ? payload.windowsBuild.trim() : ''

  if (
    !UUID_V4_RE.test(installId) ||
    !VERSION_RE.test(appVersion) ||
    !ALLOWED_ARCHES.has(osArch) ||
    !ALLOWED_CHANNELS.has(channel) ||
    !WINDOWS_BUILD_RE.test(windowsBuild)
  ) {
    return new Response(null, { status: 400 })
  }

  const rawCountry = (request.cf?.country || '').toUpperCase()
  const country = COUNTRY_RE.test(rawCountry) ? rawCountry : ''
  const today = utcDateDaysAgo(0)

  await env.DB.prepare(
    `INSERT INTO installs (id, version, arch, channel, windows_build, country, first_seen, last_seen)
     VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?7)
     ON CONFLICT(id) DO UPDATE SET
       version = excluded.version,
       arch = excluded.arch,
       channel = excluded.channel,
       windows_build = excluded.windows_build,
       country = excluded.country,
       last_seen = excluded.last_seen`
  )
    .bind(installId, appVersion, osArch, channel, windowsBuild, country, today)
    .run()

  return new Response(null, { status: 204 })
}

async function parseFeedbackRequest(
  request: Request
): Promise<ParsedFeedback | { error: string; status: number }> {
  const contentType = (request.headers.get('content-type') || '').toLowerCase()
  let rawKind = ''
  let rawCategory = 'general'
  let rawTitle = ''
  let rawDescription = ''
  let rawExtra = ''
  let rawDiagnostics = ''
  let rawAppVersion = ''
  let rawInstallId = ''
  let screenshot: ParsedFeedback['screenshot']

  if (contentType.includes('multipart/form-data')) {
    let form: FormData
    try {
      form = await request.formData()
    } catch {
      return { error: 'Invalid multipart payload', status: 400 }
    }
    rawKind = String(form.get('kind') ?? '')
    rawCategory = String(form.get('category') ?? 'general')
    rawTitle = String(form.get('title') ?? '')
    rawDescription = String(form.get('describe') ?? form.get('description') ?? '')
    rawExtra = String(form.get('extra') ?? '')
    rawDiagnostics = String(form.get('diagnostics') ?? '')
    rawAppVersion = String(form.get('appVersion') ?? '')
    rawInstallId = String(form.get('installId') ?? '')

    const file = form.get('screenshot')
    if (file instanceof File && file.size > 0) {
      if (file.size > MAX_SCREENSHOT_BYTES) {
        return { error: 'Screenshot exceeds 2 MB limit', status: 413 }
      }
      const bytes = await file.arrayBuffer()
      const detected = detectImageType(bytes)
      if (!detected) {
        return {
          error: 'Unsupported image format (PNG, JPEG, or WebP only)',
          status: 400
        }
      }
      screenshot = {
        bytes,
        contentType: detected.contentType,
        ext: detected.ext
      }
    }
  } else {
    let body: Record<string, unknown>
    try {
      body = (await request.json()) as Record<string, unknown>
    } catch {
      return { error: 'Invalid JSON payload', status: 400 }
    }
    rawKind = typeof body.kind === 'string' ? body.kind : ''
    rawCategory = typeof body.category === 'string' ? body.category : 'general'
    rawTitle = typeof body.title === 'string' ? body.title : ''
    rawDescription =
      typeof body.describe === 'string'
        ? body.describe
        : typeof body.description === 'string'
          ? body.description
          : ''
    rawExtra = typeof body.extra === 'string' ? body.extra : ''
    rawAppVersion = typeof body.appVersion === 'string' ? body.appVersion : ''
    rawInstallId = typeof body.installId === 'string' ? body.installId : ''
    if (typeof body.diagnostics === 'string') {
      rawDiagnostics = body.diagnostics
    } else if (body.diagnostics && typeof body.diagnostics === 'object') {
      rawDiagnostics = JSON.stringify(body.diagnostics)
    }
  }

  const kind = rawKind.trim().toLowerCase()
  const category = rawCategory.trim().toLowerCase() || 'general'
  const title = rawTitle.trim()
  const description = rawDescription.trim()
  const extra = rawExtra.trim()
  const diagnosticsJson = rawDiagnostics.trim()
  const appVersion = rawAppVersion.trim()
  const installId = rawInstallId.trim()

  if (!ALLOWED_FEEDBACK_KINDS.has(kind)) {
    return { error: 'Invalid feedback kind', status: 400 }
  }
  if (!CATEGORY_RE.test(category)) {
    return { error: 'Invalid category', status: 400 }
  }
  if (title.length < 3 || title.length > MAX_TITLE_LEN) {
    return { error: 'Title must be between 3 and 160 characters', status: 400 }
  }
  if (description.length < 3 || description.length > MAX_BODY_LEN) {
    return {
      error: 'Description must be between 3 and 4000 characters',
      status: 400
    }
  }
  if (extra.length > MAX_EXTRA_LEN) {
    return { error: 'Extra details exceed 4000 characters', status: 400 }
  }
  if (diagnosticsJson.length > MAX_DIAGNOSTICS_LEN) {
    return { error: 'Diagnostics payload is too large', status: 400 }
  }
  if (appVersion && !VERSION_RE.test(appVersion)) {
    return { error: 'Invalid appVersion', status: 400 }
  }
  if (installId && !UUID_V4_RE.test(installId)) {
    return { error: 'Invalid installId', status: 400 }
  }

  return {
    kind: kind as 'bug' | 'feature' | 'contact',
    category,
    title,
    description,
    extra,
    diagnosticsJson,
    appVersion,
    installId,
    screenshot
  }
}

async function checkAndIncrementRateLimit(
  env: Env,
  bucketKey: string,
  day: string,
  limit: number
): Promise<boolean> {
  const row = await env.DB.prepare(
    `SELECT count FROM feedback_rate_limits WHERE bucket_key = ?1`
  )
    .bind(bucketKey)
    .first<{ count: number }>()

  if ((row?.count ?? 0) >= limit) {
    return false
  }

  await env.DB.prepare(
    `INSERT INTO feedback_rate_limits (bucket_key, day, count)
     VALUES (?1, ?2, 1)
     ON CONFLICT(bucket_key) DO UPDATE SET count = count + 1`
  )
    .bind(bucketKey, day)
    .run()

  return true
}

function formatIssueTitlePrefix(kind: ParsedFeedback['kind']): string {
  if (kind === 'bug') return '[Bug] [Reported via Feedback]'
  if (kind === 'feature') return '[Enhancement] [Reported via Feedback]'
  return '[Reported via Feedback]'
}

function formatDiagnosticsMarkdown(rawJson: string): string {
  const trimmed = (rawJson || '').trim()
  if (!trimmed) return ''
  try {
    const parsed = JSON.parse(trimmed) as Record<string, unknown>
    const lines: string[] = []
    for (const [key, val] of Object.entries(parsed)) {
      if (val !== null && val !== undefined && String(val).trim() !== '') {
        lines.push(`- **${key}:** ${String(val).trim()}`)
      }
    }
    return lines.join('\n')
  } catch {
    return trimmed
  }
}

function buildFeedbackIssueDraftUrl(
  repo: string,
  feedbackId: number,
  parsed: ParsedFeedback
): string {
  const prefix = formatIssueTitlePrefix(parsed.kind)
  const rawTitle = parsed.title.trim()
  const title = `${prefix} ${rawTitle}`.slice(0, 200)
  const labels =
    parsed.kind === 'bug'
      ? 'bug,feedback'
      : parsed.kind === 'feature'
        ? 'enhancement,feedback'
        : 'feedback'

  const desc = parsed.description.trim()
  const extra = parsed.extra.trim()
  const sections: string[] = []

  if (parsed.kind === 'bug') {
    sections.push(`### Describe the bug\n\n${desc}`)
    if (extra) {
      sections.push(`### To Reproduce\n\n${extra}`)
    }
    const diag = formatDiagnosticsMarkdown(parsed.diagnosticsJson)
    if (diag) {
      sections.push(`### Desktop (optional)\n\n${diag}`)
    }
  } else if (parsed.kind === 'feature') {
    sections.push(`### Describe the feature\n\n${desc}`)
    if (extra) {
      sections.push(`### Why it would be useful\n\n${extra}`)
    }
  } else {
    sections.push(`### Message\n\n${desc}`)
    if (extra) {
      sections.push(`### Extra\n\n${extra}`)
    }
  }

  const meta = [`Feedback ID: #${feedbackId}`]
  if (parsed.appVersion) {
    meta.push(`App Version: ${parsed.appVersion}`)
  }
  sections.push(meta.join('\n'))

  // Keep markdown link comfortably within Discord's 1024-char field value limit.
  const base = `https://github.com/${repo}/issues/new?`
  let body = sections.join('\n\n')
  let candidate = `${base}${new URLSearchParams({ labels, title, body }).toString()}`
  if (candidate.length > 980) {
    const suffix = `\n\n(Truncated. Check D1 #${feedbackId} for full text.)`
    let limit = Math.min(body.length, 400)
    while (limit >= 0) {
      const nextBody = limit > 0 ? `${body.slice(0, limit)}...${suffix}` : suffix.trim()
      candidate = `${base}${new URLSearchParams({ labels, title, body: nextBody }).toString()}`
      if (candidate.length <= 980 || limit === 0) {
        break
      }
      limit = Math.max(0, limit - Math.max(20, Math.ceil((candidate.length - 960) / 3)))
    }
  }
  return candidate
}

async function notifyDiscordFeedback(
  env: Env,
  feedbackId: number,
  parsed: ParsedFeedback,
  hasScreenshot: boolean
): Promise<void> {
  const webhookUrl = (env.DISCORD_FEEDBACK_WEBHOOK_URL || '').trim()
  if (
    !webhookUrl ||
    (!webhookUrl.startsWith('https://discord.com/api/webhooks/') &&
      !webhookUrl.startsWith('https://discordapp.com/api/webhooks/'))
  ) {
    return
  }

  const issueUrl = buildFeedbackIssueDraftUrl(getRepo(env), feedbackId, parsed)
  const prefix = formatIssueTitlePrefix(parsed.kind)
  const safeTitle = `${prefix} ${parsed.title.trim()}`.slice(0, 200)
  const safeDesc = parsed.description.trim().slice(0, 1500)
  const safeExtra = parsed.extra.trim().slice(0, 950)
  const embedColor =
    parsed.kind === 'bug'
      ? 0xe05d44
      : parsed.kind === 'feature'
        ? 0x3b82f6
        : 0x9ca3af

  const fields: Array<{ name: string; value: string; inline?: boolean }> = []
  if (safeExtra) {
    fields.push({
      name:
        parsed.kind === 'bug'
          ? 'To Reproduce'
          : parsed.kind === 'feature'
            ? 'Why it would be useful'
            : 'Extra',
      value: safeExtra,
      inline: false
    })
  }
  fields.push(
    { name: 'Kind', value: parsed.kind, inline: true },
    { name: 'Category', value: parsed.category, inline: true },
    {
      name: 'Version',
      value: parsed.appVersion || 'unknown',
      inline: true
    },
    {
      name: 'Screenshot',
      value: hasScreenshot ? 'Yes (stored privately in R2)' : 'No',
      inline: true
    },
    {
      name: 'GitHub Issue',
      value: `[Draft Issue](${issueUrl})`,
      inline: false
    }
  )

  const payload = {
    allowed_mentions: { parse: [] },
    embeds: [
      {
        title: `#${feedbackId} ${safeTitle}`,
        description: safeDesc || '(No description provided)',
        color: embedColor,
        fields
      }
    ]
  }

  try {
    const res = await fetch(webhookUrl, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify(payload)
    })
    if (!res.ok) {
      const errText = await res.text().catch(() => '')
      console.error(
        `Discord feedback webhook failed: ${res.status} ${errText.slice(0, 200)}`
      )
    }
  } catch (err) {
    console.error('Discord feedback webhook error:', err)
  }
}

async function handleSubmitFeedback(
  request: Request,
  env: Env,
  ctx: ExecutionContext
): Promise<Response> {
  const parsed = await parseFeedbackRequest(request)
  if ('error' in parsed) {
    return jsonResponse({ error: parsed.error }, parsed.status)
  }

  if (parsed.screenshot && !env.FEEDBACK_MEDIA) {
    return jsonResponse(
      { error: 'Screenshot storage is not configured on this relay' },
      503
    )
  }

  const today = utcDateDaysAgo(0)
  const yesterday = utcDateDaysAgo(1)

  const clientIp = (request.headers.get('CF-Connecting-IP') || '').trim()
  if (clientIp) {
    const ipHash = (await sha256Hex(`${clientIp}:${today}`)).slice(0, 24)
    const ipAllowed = await checkAndIncrementRateLimit(
      env,
      `ip:${ipHash}:${today}`,
      today,
      DAILY_IP_FEEDBACK_LIMIT
    )
    if (!ipAllowed) {
      return jsonResponse(
        { error: 'Too many submissions today. Please try again tomorrow.' },
        429
      )
    }
  }

  if (parsed.installId) {
    const installAllowed = await checkAndIncrementRateLimit(
      env,
      `install:${parsed.installId}:${today}`,
      today,
      DAILY_INSTALL_FEEDBACK_LIMIT
    )
    if (!installAllowed) {
      return jsonResponse(
        { error: 'Too many submissions today. Please try again tomorrow.' },
        429
      )
    }
  }

  const dupSince = new Date(Date.now() - 24 * 60 * 60 * 1000).toISOString()
  const duplicate = await env.DB.prepare(
    `SELECT id FROM feedback
     WHERE kind = ?1 AND title = ?2 AND description = ?3 AND created_at >= ?4
     LIMIT 1`
  )
    .bind(parsed.kind, parsed.title, parsed.description, dupSince)
    .first<{ id: number }>()
  if (duplicate) {
    return jsonResponse(
      { error: 'Duplicate feedback already received recently.' },
      409
    )
  }

  const globalAllowed = await checkAndIncrementRateLimit(
    env,
    `global:${today}`,
    today,
    DAILY_GLOBAL_FEEDBACK_LIMIT
  )
  if (!globalAllowed) {
    return jsonResponse(
      { error: 'Daily feedback limit reached. Please try again tomorrow.' },
      429
    )
  }

  let screenshotKey = ''
  if (parsed.screenshot && env.FEEDBACK_MEDIA) {
    screenshotKey = `feedback/${today}/${crypto.randomUUID()}.${parsed.screenshot.ext}`
    await env.FEEDBACK_MEDIA.put(screenshotKey, parsed.screenshot.bytes, {
      httpMetadata: { contentType: parsed.screenshot.contentType }
    })
  }

  const nowIso = new Date().toISOString()
  const insertResult = await env.DB.prepare(
    `INSERT INTO feedback (kind, category, title, description, extra, diagnostics_json, screenshot_key, app_version, status, created_at)
     VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, 'new', ?9)`
  )
    .bind(
      parsed.kind,
      parsed.category,
      parsed.title,
      parsed.description,
      parsed.extra,
      parsed.diagnosticsJson,
      screenshotKey,
      parsed.appVersion,
      nowIso
    )
    .run()

  const feedbackId = Number(insertResult.meta?.last_row_id || 0)
  if (env.DISCORD_FEEDBACK_WEBHOOK_URL) {
    ctx.waitUntil(
      notifyDiscordFeedback(env, feedbackId, parsed, Boolean(screenshotKey))
    )
  }

  ctx.waitUntil(
    env.DB.prepare(`DELETE FROM feedback_rate_limits WHERE day < ?1`)
      .bind(yesterday)
      .run()
  )

  return jsonResponse({ ok: true, id: feedbackId }, 201)
}

async function handleListFeedback(
  request: Request,
  env: Env
): Promise<Response> {
  const authError = authorizeAdmin(request, env)
  if (authError) return authError

  const url = new URL(request.url)
  const rawLimit = Number(url.searchParams.get('limit') || '50')
  const limit = Number.isFinite(rawLimit)
    ? Math.max(1, Math.min(100, Math.floor(rawLimit)))
    : 50
  const kind = (url.searchParams.get('kind') || '').trim().toLowerCase()
  const status = (url.searchParams.get('status') || '').trim().toLowerCase()

  const whereParts: string[] = []
  const bindings: unknown[] = []
  if (kind && ALLOWED_FEEDBACK_KINDS.has(kind)) {
    whereParts.push(`kind = ?${bindings.length + 1}`)
    bindings.push(kind)
  }
  if (status && ALLOWED_FEEDBACK_STATUSES.has(status)) {
    whereParts.push(`status = ?${bindings.length + 1}`)
    bindings.push(status)
  }
  const whereClause =
    whereParts.length > 0 ? `WHERE ${whereParts.join(' AND ')}` : ''
  bindings.push(limit)

  const rows = await env.DB.prepare(
    `SELECT id, kind, category, title, description, extra, diagnostics_json AS diagnosticsJson,
            screenshot_key AS screenshotKey, app_version AS appVersion,
            status, github_issue_number AS githubIssueNumber, created_at AS createdAt
     FROM feedback
     ${whereClause}
     ORDER BY id DESC
     LIMIT ?${bindings.length}`
  )
    .bind(...bindings)
    .all()

  return jsonResponse({ items: rows.results ?? [] })
}

async function handleGetFeedbackScreenshot(
  request: Request,
  env: Env,
  rawId: string
): Promise<Response> {
  const authError = authorizeAdmin(request, env)
  if (authError) return authError

  if (!env.FEEDBACK_MEDIA) {
    return jsonResponse({ error: 'R2 storage is not configured' }, 503)
  }

  const id = Number(rawId)
  if (!Number.isInteger(id) || id <= 0) {
    return jsonResponse({ error: 'Invalid feedback id' }, 400)
  }

  const row = await env.DB.prepare(
    `SELECT screenshot_key AS screenshotKey FROM feedback WHERE id = ?1`
  )
    .bind(id)
    .first<{ screenshotKey: string }>()

  if (!row || !row.screenshotKey) {
    return jsonResponse({ error: 'Screenshot not found' }, 404)
  }

  const object = await env.FEEDBACK_MEDIA.get(row.screenshotKey)
  if (!object) {
    return jsonResponse({ error: 'Screenshot object missing' }, 404)
  }

  return new Response(object.body, {
    status: 200,
    headers: {
      'content-type':
        object.httpMetadata?.contentType || 'application/octet-stream',
      'cache-control': 'private, max-age=3600'
    }
  })
}

async function handleStats(request: Request, env: Env): Promise<Response> {
  const authError = authorizeAdmin(request, env)
  if (authError) return authError

  const today = utcDateDaysAgo(0)
  const wauSince = utcDateDaysAgo(6)
  const mauSince = utcDateDaysAgo(29)

  const summary = await env.DB.prepare(
    `SELECT
       COUNT(*) AS totalInstalls,
       COALESCE(SUM(CASE WHEN last_seen = ?1 THEN 1 ELSE 0 END), 0) AS dau,
       COALESCE(SUM(CASE WHEN last_seen >= ?2 THEN 1 ELSE 0 END), 0) AS wau,
       COALESCE(SUM(CASE WHEN last_seen >= ?3 THEN 1 ELSE 0 END), 0) AS mau
     FROM installs`
  )
    .bind(today, wauSince, mauSince)
    .first<{
      totalInstalls: number
      dau: number
      wau: number
      mau: number
    }>()

  const activeVersions = await env.DB.prepare(
    `SELECT version, COUNT(*) AS count
     FROM installs
     WHERE last_seen >= ?1
     GROUP BY version
     ORDER BY count DESC`
  )
    .bind(mauSince)
    .all<{ version: string; count: number }>()

  const allTimeVersions = await env.DB.prepare(
    `SELECT version, COUNT(*) AS count
     FROM installs
     GROUP BY version
     ORDER BY count DESC`
  ).all<{ version: string; count: number }>()

  const channels = await env.DB.prepare(
    `SELECT channel, COUNT(*) AS count
     FROM installs
     WHERE last_seen >= ?1
     GROUP BY channel
     ORDER BY count DESC`
  )
    .bind(mauSince)
    .all<{ channel: string; count: number }>()

  const windowsBuilds = await env.DB.prepare(
    `SELECT windows_build AS windowsBuild, COUNT(*) AS count
     FROM installs
     WHERE last_seen >= ?1 AND windows_build != ''
     GROUP BY windows_build
     ORDER BY count DESC`
  )
    .bind(mauSince)
    .all<{ windowsBuild: string; count: number }>()

  const countries = await env.DB.prepare(
    `SELECT country, COUNT(*) AS count
     FROM installs
     WHERE last_seen >= ?1 AND country != ''
     GROUP BY country
     ORDER BY count DESC`
  )
    .bind(mauSince)
    .all<{ country: string; count: number }>()

  const arches = await env.DB.prepare(
    `SELECT arch, COUNT(*) AS count
     FROM installs
     WHERE last_seen >= ?1
     GROUP BY arch
     ORDER BY count DESC`
  )
    .bind(mauSince)
    .all<{ arch: string; count: number }>()

  return jsonResponse({
    date: today,
    totalInstalls: summary?.totalInstalls ?? 0,
    dau: summary?.dau ?? 0,
    wau: summary?.wau ?? 0,
    mau: summary?.mau ?? 0,
    versions: activeVersions.results ?? [],
    allTimeVersions: allTimeVersions.results ?? [],
    channels: channels.results ?? [],
    windowsBuilds: windowsBuilds.results ?? [],
    countries: countries.results ?? [],
    arches: arches.results ?? []
  })
}

export default {
  async fetch(
    request: Request,
    env: Env,
    ctx: ExecutionContext
  ): Promise<Response> {
    const url = new URL(request.url)

    if (request.method === 'POST' && url.pathname === '/v1/ping') {
      return handlePing(request as CloudflareRequest, env)
    }
    if (request.method === 'GET' && url.pathname === '/v1/stats') {
      return handleStats(request, env)
    }
    if (request.method === 'GET' && url.pathname === '/v1/releases') {
      return handleReleases(request, env, ctx)
    }
    if (
      request.method === 'GET' &&
      url.pathname.startsWith('/v1/releases/')
    ) {
      const tag = url.pathname.slice('/v1/releases/'.length)
      return handleReleaseByTag(request, env, ctx, tag)
    }
    if (request.method === 'GET' && url.pathname === '/v1/announcements') {
      return handleAnnouncements(request, env, ctx)
    }
    if (request.method === 'POST' && url.pathname === '/v1/feedback') {
      return handleSubmitFeedback(request, env, ctx)
    }
    if (request.method === 'GET' && url.pathname === '/v1/feedback') {
      return handleListFeedback(request, env)
    }
    const screenshotMatch = /^\/v1\/feedback\/(\d+)\/screenshot$/.exec(
      url.pathname
    )
    if (request.method === 'GET' && screenshotMatch) {
      return handleGetFeedbackScreenshot(request, env, screenshotMatch[1])
    }

    return new Response(null, { status: 404 })
  }
}
