# Privacy Policy

**Effective date:** December 28, 2026  
**Publisher:** FreeMatrix Studios (Vinta)  
**Repository:** https://github.com/kuraigu/Vinta  
**Contact:** Innoh Reloza (@kuraigu) via [GitHub Issues](https://github.com/kuraigu/Vinta/issues) or [GitHub Discussions](https://github.com/kuraigu/Vinta/discussions) or email at innohreloza.1@gmail.com

Vinta is a local-first Windows desktop utility. Core features work offline without an account, and optional online features only send the data required to perform the requested action.

## 1. Local Data Storage

Vinta stores settings, notes, calendar cache, flashcards, habits, sound packs, and backups locally on the device under:

```text
%APPDATA%/FreeMatrix Studios/Vinta
```

Credentials and OAuth tokens (such as Google, GitHub, or optional AI provider keys) are encrypted at rest using Windows DPAPI (`CryptProtectData`), tied to the local Windows user account.

Embedded Web Apps run in isolated WebView2 storage profiles per app so cookies, logins, and site data remain separated from one another and from the rest of Vinta.

## 2. Anonymous Usage Statistics

Official release builds send at most one anonymous usage ping per UTC day (plus one immediately after an upgrade) to the Vinta stats worker (Cloudflare Workers and D1). The ping contains only:

- `installId`: a random UUID v4 generated locally and stored in `%APPDATA%/FreeMatrix Studios/Vinta/stats_state.json`
- `appVersion`: the installed Vinta version string
- `osArch`: processor architecture (`amd64`, `arm64`, or `386`)
- `channel`: release channel (`stable`, `prerelease`, or `testing`)
- `windowsBuild`: Windows build number (for example `26100` or `19045`)

Cloudflare edge metadata provides a 2-letter country code (`request.cf.country`) for aggregate regional counts. IP addresses, usernames, email addresses, request headers, and personal content are not logged or stored.

Usage statistics can be turned off at any time in **Settings -> Updates -> Share Anonymous Usage Stats**. Development builds disable this ping automatically.

## 3. In-App Feedback

When a user voluntarily submits a bug report or feature request through the in-app feedback form, Vinta sends the submitted category, title, description, app version, and an optional screenshot (PNG, JPEG, or WebP, up to 2 MB). Screenshots are stored privately in Cloudflare R2 and can be purged on a retention lifecycle (90 days). Raw IP addresses are not stored.

## 4. Google Sign-In, Google Calendar, and Cloud Sync

Connecting a Google account is optional. Vinta currently supports two RFC 8252 loopback OAuth 2.0 PKCE flows in the system browser:

- **Google Sign-In & Cloud Sync:** requests only `openid`, `email`, and `profile` (non-sensitive scopes) to identify the account (name, email, and avatar) and exchange the ID token with Firebase Authentication for optional Cloud Sync. It does not request Calendar access.
- **Google Calendar Connect:** separately requests `https://www.googleapis.com/auth/calendar.events`, `https://www.googleapis.com/auth/calendar.readonly`, and `email` only when the user explicitly connects Google Calendar, allowing Vinta to view calendars and create, update, or delete events.

Google OAuth tokens are stored locally using Windows DPAPI encryption.

When Firebase Cloud Sync is enabled and triggered by the user, Vinta stores a personal backup document in Cloud Firestore at `users/{uid}/vinta/backup`. That document contains only:

- `settings.json`
- `calendar.json`
- `flashcards.json`
- `habits.json`
- `timer.json`
- `notes/*.vnote` (plain-text sticky notes)
- `appVersion` (app version used to warn before restoring from a newer build)
- `updatedAt` (Unix timestamp)

Users choose which categories are included in Cloud Sync from **Settings -> Account & Sync**.

### Google API Services User Data Policy (Limited Use)

Vinta's use and transfer to any other app of information received from Google APIs adheres to the [Google API Services User Data Policy](https://developers.google.com/terms/api-services-user-data-policy), including the Limited Use requirements.

Specifically:

- Google user data is used only to provide and display user-facing features inside Vinta (account display, Google Calendar viewing/management requested by the user, and user-initiated Cloud Sync backups).
- Google user data is never sold, rented, or used for advertising.
- Google user data is never transferred to data brokers, advertising platforms, or third-party AI training pipelines.
- Humans do not read Google user data except when required for security, legal compliance, or with explicit user permission to troubleshoot a support request.

## 5. Other Optional Third-Party Integrations

When enabled by the user, Vinta connects directly from the device to the configured services:

- **GitHub API & Device OAuth:** displays contribution heatmaps, pull requests, issues, and notifications in the Developer Hub.
- **LRCLIB:** fetches synchronized lyrics for the currently playing media track.
- **iCal Subscriptions:** downloads read-only calendar feeds added by the user.
- **Favicon Fetching:** fetches site icons for pinned Web Apps via `https://www.google.com/s2/favicons`.
- **Optional AI Provider Usage Tracking:** queries Anthropic (`api.anthropic.com`) or OpenAI (`api.openai.com`) usage endpoints when a user configures their own DPAPI-encrypted provider key.
- **GitHub Releases / Discussions:** checks for updates and fetches release announcements (optionally cached through the Vinta stats worker).
- **Local AI Agent Hooks:** listens locally on loopback HTTP for developer tool usage metrics when enabled. These metrics stay on the local device.

## 6. Data Retention and Deletion

- **Local data:** delete `%APPDATA%/FreeMatrix Studios/Vinta` (or uninstall Vinta and remove local app data) to erase all local settings, cached calendars, and encrypted tokens.
- **Google Sign-In and Cloud Sync:** use **Sign Out** or **Disconnect** in Vinta's account/calendar settings to delete local Google and Firebase tokens immediately. Access can also be revoked at any time at https://myaccount.google.com/permissions.
- **Cloud Sync backup deletion:** users can delete their Firestore backup document (`users/{uid}/vinta/backup`) directly at any time using **Delete Cloud Backup** in **Settings -> Account & Sync** (local files are untouched). For manual deletion requests or feedback entry removal, open a private request via [SECURITY.md](SECURITY.md) contact channels or [GitHub Discussions](https://github.com/kuraigu/Vinta/discussions) with the account email, Support ID, or feedback reference.

## 7. Security

Vinta protects stored credentials with Windows DPAPI, transmits network traffic over HTTPS, and publishes SHA-256 checksums (`SHA256SUMS.txt`) alongside GitHub release artifacts. Security issues should be reported privately as described in [SECURITY.md](SECURITY.md).

## 8. Children's Privacy

Vinta is a general-purpose desktop utility and is not directed at children under 13. No personal information is knowingly collected from children.

## 9. Changes to This Policy

Updates to this policy will be committed to this repository with a revised effective date. Significant changes affecting online features or Google OAuth usage will also be highlighted in release notes.
