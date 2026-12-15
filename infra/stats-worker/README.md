# Vinta Stats Worker

Optional, zero-cost serverless active-user and version tracking powered by Cloudflare Workers and D1 (SQLite).

## Privacy & Security

The desktop app sends at most one anonymous ping per UTC day (plus once immediately after an app upgrade) containing only:

- `installId`: random local UUID v4 stored in `%APPDATA%/FreeMatrix Studios/Vinta/stats_state.json`
- `appVersion`: current Vinta version string
- `osArch`: `amd64`, `arm64`, or `386`
- `channel`: `stable`, `prerelease`, or `testing`
- `windowsBuild`: Windows build number (for example `26100` or `19045`)

The Worker also reads the 2-letter `country` code from Cloudflare edge metadata (`request.cf.country`). No IP addresses, usernames, request headers, or personal data are logged or stored.

### What stays secret vs. public

- Keep `STATS_TOKEN` strictly inside Cloudflare via `wrangler secret put STATS_TOKEN` (and your password manager). Never commit it or put it in `.env`, GitHub Secrets, or the app binary.
- Keep `wrangler.toml` local. It is gitignored so your D1 `database_id` is not committed.
- `VINTA_STATS_URL` is safe to inject into release binaries via `-ldflags`. The `/v1/ping` endpoint is write-only and `/v1/stats` requires `STATS_TOKEN`.
- Because `/v1/ping` is public, consider adding a Cloudflare WAF rate-limiting rule if you want protection against spam traffic or free-tier write exhaustion.

## Self-Hosting Setup

### 1. Prerequisites

- A free Cloudflare account
- Node.js 20+

### 2. Sign in to Wrangler

From `infra/stats-worker`:

```powershell
npx wrangler login
```

### 3. Create Local Config and D1 Database

Copy the example config (gitignored so your database ID stays local):

```powershell
Copy-Item wrangler.toml.example wrangler.toml
npx wrangler d1 create vinta-stats
```

Paste the printed `database_id` into `infra/stats-worker/wrangler.toml`, replacing `REPLACE_WITH_YOUR_D1_DATABASE_ID`. Make sure `binding` remains `"DB"`.

### 4. Initialize the Schema

```powershell
npx wrangler d1 execute vinta-stats --remote --file=./schema.sql
```

### 5. Set the Admin Read Token

Generate a strong random token:

```powershell
node -e "console.log(require('crypto').randomBytes(32).toString('base64'))"
```

Upload it as an encrypted Cloudflare Worker secret:

```powershell
npx wrangler secret put STATS_TOKEN
```

Save a copy in a password manager; Cloudflare will not display the secret again.

### 6. Deploy the Worker

```powershell
npx wrangler deploy
```

Wrangler prints your Worker URL (no custom domain required):

```text
https://vinta-stats.<your-subdomain>.workers.dev
```

### 7. Connect Releases (GitHub Actions)

In your repository **Settings** -> **Secrets and variables** -> **Actions**, add:

- Name: `VINTA_STATS_URL`
- Value: `https://vinta-stats.<your-subdomain>.workers.dev` (no trailing slash)

Release builds in `.github/workflows/release.yml` automatically bake this URL into the binary via `-ldflags`.

### 8. Local Development Testing (Optional)

Add the URL to a local `.env` (copied from `.env.example`):

```env
VINTA_STATS_URL=https://vinta-stats.<your-subdomain>.workers.dev
```

When `VINTA_STATS_URL` is set, dev builds send pings unless disabled in **Settings -> Updates**.

### 9. Check Stats

Store your token in a temporary shell variable and query `/v1/stats`:

```powershell
$statsUrl = "https://vinta-stats.<your-subdomain>.workers.dev"
$statsToken = Read-Host "STATS_TOKEN"
Invoke-RestMethod -Uri "$statsUrl/v1/stats" -Headers @{ Authorization = "Bearer $statsToken" }
```

Example response:

```json
{
  "date": "2026-12-14",
  "totalInstalls": 42,
  "dau": 18,
  "wau": 31,
  "mau": 42,
  "versions": [
    { "version": "v0.9.0-beta", "count": 35 },
    { "version": "v0.8.5-beta", "count": 7 }
  ],
  "allTimeVersions": [
    { "version": "v0.9.0-beta", "count": 35 },
    { "version": "v0.8.5-beta", "count": 7 }
  ],
  "channels": [
    { "channel": "stable", "count": 34 },
    { "channel": "prerelease", "count": 8 }
  ],
  "windowsBuilds": [
    { "windowsBuild": "26100", "count": 30 },
    { "windowsBuild": "19045", "count": 12 }
  ],
  "countries": [
    { "country": "PH", "count": 20 },
    { "country": "US", "count": 14 }
  ],
  "arches": [
    { "arch": "amd64", "count": 42 }
  ]
}
```

You can also inspect the `installs` table in the Cloudflare Dashboard under **Storage & Databases** -> **D1 SQL Database** -> **vinta-stats**.

## Endpoints

- `POST /v1/ping`: Anonymous daily active-user and version ping (writes to D1 `installs`).
- `GET /v1/stats`: Aggregated usage stats (requires `Authorization: Bearer STATS_TOKEN`).
- `GET /v1/releases`: Edge-cached proxy for GitHub Releases (`s-maxage=300`, optional `GITHUB_TOKEN` secret).
- `GET /v1/releases/:tag`: Edge-cached proxy for a single release tag (`s-maxage=3600`).
- `GET /v1/announcements`: Edge-cached proxy for GitHub Discussions Atom feed (`s-maxage=600`).
- `POST /v1/feedback`: Stores bug reports and feature requests in D1 `feedback` and optional screenshots (PNG/JPEG/WebP, max 2 MB, magic-byte checked) in private R2 `FEEDBACK_MEDIA`.
- `GET /v1/feedback`: Lists recent feedback entries (`?limit=`, `?kind=`, requires `Authorization: Bearer STATS_TOKEN`).
- `GET /v1/feedback/:id/screenshot`: Streams a private feedback screenshot from R2 (requires `Authorization: Bearer STATS_TOKEN`).

### Abuse Protection

- Add a free-tier **Cloudflare WAF Rate Limiting** rule on `/v1/feedback` (and optionally `/v1/ping`) to drop abusive IPs at the edge before invoking the Worker.
- The Worker enforces per-`installId` daily limits (5/day), a global daily safety cap (100/day), duplicate suppression (same kind/title/description within 24h), and image magic-byte checks. No raw IP addresses are stored.

### Optional R2 Setup (Feedback Screenshots)

```powershell
npx wrangler r2 bucket create vinta-feedback-media
```

Uncomment the `[[r2_buckets]]` block in your local `wrangler.toml`, then redeploy. You can add an R2 lifecycle rule in the Cloudflare Dashboard to auto-delete objects under `feedback/` after 90 days.

## Free Tier Limits

- Workers: 100,000 requests/day
- D1: 500 MB per DB, 100,000 rows written/day, 5,000,000 rows read/day, 5 GB total storage
- R2: 10 GB storage/month, 1M writes/month, 10M reads/month, free egress
