export interface Env {
  DB: D1Database
  STATS_TOKEN: string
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

const UUID_V4_RE =
  /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i
const VERSION_RE = /^[a-zA-Z0-9._+-]{1,64}$/
const WINDOWS_BUILD_RE = /^[0-9.]{0,32}$/
const COUNTRY_RE = /^[A-Z]{2}$/
const ALLOWED_ARCHES = new Set(['amd64', 'arm64', '386'])
const ALLOWED_CHANNELS = new Set(['stable', 'prerelease', 'testing'])

function utcDateDaysAgo(days: number): string {
  const d = new Date()
  d.setUTCDate(d.getUTCDate() - days)
  return d.toISOString().slice(0, 10)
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

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body, null, 2), {
    status,
    headers: {
      'content-type': 'application/json; charset=utf-8',
      'cache-control': 'no-store'
    }
  })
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

async function handleStats(request: Request, env: Env): Promise<Response> {
  const token = (env.STATS_TOKEN || '').trim()
  if (!token) {
    return jsonResponse({ error: 'STATS_TOKEN is not configured' }, 503)
  }

  const authHeader = request.headers.get('authorization') || ''
  const match = /^Bearer\s+(.+)$/i.exec(authHeader)
  if (!match || !constantTimeEqual(match[1].trim(), token)) {
    return jsonResponse({ error: 'Unauthorized' }, 401)
  }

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
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url)

    if (request.method === 'POST' && url.pathname === '/v1/ping') {
      return handlePing(request as CloudflareRequest, env)
    }
    if (request.method === 'GET' && url.pathname === '/v1/stats') {
      return handleStats(request, env)
    }

    return new Response(null, { status: 404 })
  }
}
