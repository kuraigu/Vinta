# Vinta

<p align="center">
  <strong>Lightweight, open-source Adaptive Dynamic Island desktop utility for Windows 10 and Windows 11.</strong>
</p>

<p align="center">
  <a href="https://github.com/kuraigu/Vinta/releases/latest"><img src="https://img.shields.io/github/v/release/kuraigu/Vinta?include_prereleases&style=flat&label=Release" alt="Latest Vinta Release" /></a>
  <a href="https://github.com/kuraigu/Vinta/releases/latest"><img src="https://img.shields.io/badge/Windows-10%20%7C%2011%20(x64)-0078D4?style=flat&logo=windows" alt="Windows 10 and 11 64-bit Support" /></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat&logo=go" alt="Built with Go 1.26+" /></a>
  <a href="https://wails.io/"><img src="https://img.shields.io/badge/Wails-v3-E64A19?style=flat&logo=wails" alt="Built with Wails v3" /></a>
  <a href="https://svelte.dev/"><img src="https://img.shields.io/badge/Svelte-5-FF3E00?style=flat&logo=svelte" alt="Built with Svelte 5" /></a>
  <a href="https://www.typescriptlang.org/"><img src="https://img.shields.io/badge/TypeScript-5-3178C6?style=flat&logo=typescript" alt="Built with TypeScript 5" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-yellow.svg" alt="MIT License" /></a>
  <a href="CONTRIBUTING.md"><img src="https://img.shields.io/badge/PRs-welcome-brightgreen.svg" alt="Pull Requests Welcome" /></a>
  <a href="https://ko-fi.com/dippedinsoju"><img src="https://img.shields.io/badge/Ko--fi-Support%20on%20Ko--fi-FF5E5B?style=flat&logo=kofi&logoColor=white" alt="Support on Ko-fi" /></a>
</p>

<p align="center">
  <img src="./docs/images/Vinta%20Banner.svg" alt="Vinta Adaptive Dynamic Island logo and banner for Windows" width="500" />
</p>

Vinta sits at the top edge of your Windows desktop as a compact, non-intrusive Adaptive Island. It brings media playback with synced lyrics, floating satellites, embedded Web Apps, Game Mode, notifications, quick notes, calendar agendas, file staging, and developer telemetry into one fast utility built with Go, Wails v3, Svelte 5, and Win32/WebView2.

---

## Download

Download the latest Windows 10/11 (64-bit) installer:

<p align="center">
  <a href="https://github.com/kuraigu/Vinta/releases/latest/download/Vinta-Setup-x64.exe"><img src="./docs/images/DownloadLatest.svg" alt="Download the latest Vinta Windows installer" /></a>
</p>

<p align="center">
  <a href="https://ko-fi.com/dippedinsoju"><img src="./docs/images/SupportOnKofi.svg" alt="Support on Ko-fi to help fund Vinta and code-signing" /></a>
</p>

> [!NOTE]
> Vinta is not yet code-signed, so Windows SmartScreen may show a warning when running the installer. Select **More info** > **Run anyway** to continue, or verify the binary against `SHA256SUMS.txt` on the release page.

### Install with WinGet

_WinGet package submission is currently under review:_

```powershell
winget install FreeMatrixStudios.Vinta
```

Browse previous versions, release notes, portable builds, and SHA-256 checksums on **[GitHub Releases](https://github.com/kuraigu/Vinta/releases)**.

---

## Screenshots & Preview

<p align="center">
  <img src="./docs/images/PromoBanner1.png" alt="Vinta Dynamic Island docked at the top edge and undocked floating capsule states on Windows 11" width="100%" />
</p>

<p align="center">
  <img src="./docs/images/PromoBanner2.png" alt="Vinta compact minimal pill views showing clock, weather, active media, and timer status" width="720" />
</p>

<p align="center">
  <img src="./docs/images/PromoBanner3.png" alt="Vinta expanded Home dashboard with Bento widgets, weather, system stats, and media controls" width="720" />
</p>

<table>
  <tr>
    <td width="50%">
      <img src="./docs/images/PromoBanner4.png" alt="Vinta Apps Launcher, Settings panel, and grouped Windows notification center" width="100%" />
    </td>
    <td width="50%">
      <img src="./docs/images/PromoBanner5.png" alt="Vinta Quick Notes editor, scientific Calculator, and Calendar agenda views" width="100%" />
    </td>
  </tr>
  <tr>
    <td width="50%">
      <img src="./docs/images/PromoBanner6.png" alt="Vinta Developer Hub with GitHub contribution heatmap and live AI agent usage hooks" width="100%" />
    </td>
    <td width="50%">
      <img src="./docs/images/PromoBanner7.png" alt="Vinta Media Player with synced lyrics and embedded Web Apps running inside the island" width="100%" />
    </td>
  </tr>
</table>

---

## Features

### Dynamic Island UI, Widgets & Split View

- Docks cleanly to the top edge of any monitor with horizontal inertia, scroll/swipe compact mode switching, edge auto-hide, and undockable floating capsule mode.
- **Customizable Home Widgets**: inline widget picker with multi-widget support and opt-in widgets alongside Split View with saved split groups on the dock.
- Built with native Win32 hit-testing and hardware-accelerated compositing so it stays out of the way without stealing focus.

### Media Controls, Synced Lyrics & Audio

- Automatically surfaces when media plays via Windows SMTC, with playback controls, source switching, and seek preview.
- **Synced Lyrics** powered by LRCLIB with line and word-level highlighting in both minimal pill and expanded drawer views.
- Built-in **Audio Mixer** for per-app volume, output/input device switching, mic monitor, ambient soundscapes, camera check, and a **Mechanical Keyboard Sound Simulator** with custom sound packs.

### Floating Satellites

- **Controls Satellite**: quick pin, collapse, hide, and quit buttons tucked beside the island.
- **Notification Satellite**: grouped Windows toast alerts with app filtering, Privacy Mode, and Follow Windows Do Not Disturb.
- **Omni-Search Satellite**: global hotkey launcher (`Alt+Shift+P`) for apps, settings, quick commands, math evaluation, and web search.

### Embedded Web Apps

- Pin websites (including YouTube as a starter app) inside a dedicated WebView2 child surface attached directly to Vinta's window.
- Per-app isolated storage profiles, zoom controls, multi-tab switching, and optional automatic suspension when hidden.

### Game Mode & Low Spec Mode

- **Game Mode** automatically detects running games to toggle Low Spec Mode and Do Not Disturb, with per-game profiles, an optional Mouse Optimizer, and live FPS, CPU, RAM, and GPU graphs.
- **Low Spec Mode** reduces blur and background animation overhead for older PCs, laptops, and gaming sessions.

### Productivity, Calendar & Developer Hub

- **File Shelf, Clipboard Snippets & Color Picker**: stage files from different folders to drag out, copy, hash (SHA-256), or bundle into a ZIP, plus a built-in Color Picker with a magnified screen eyedropper.
- **Quick Notes, Flashcards, Daily Habits, Calculator & Timer**: Markdown/rich-text notes, spaced-repetition flashcards, break reminders, scientific calculator, countdowns, Pomodoro, and alarms.
- **Calendar**: agenda views, public holidays, iCal subscriptions, meeting links, and optional Google Calendar sync (with optional Firebase Cloud Sync backup).
- **Developer Hub**: GitHub contribution heatmap, PRs, issues, notifications, local HTTP AI agent usage hooks (Claude Code, Codex, Antigravity, Cursor), and optional DPAPI-encrypted provider key tracking.

> [!NOTE]
> **PC Gaming Note:** Vinta works best with **Fullscreen** and **Borderless** window modes rather than **Exclusive Fullscreen**. On multi-monitor setups, if a game blocks overlays on one display, Vinta can automatically relocate to a free monitor.

---

## Origin & Vision

The name **Vinta** comes from the traditional outrigger boats (_vinta_) of Mindanao, Philippines, known for their colorful sails gliding across open water. Vinta brings that same light, fluid motion to the Windows desktop: useful when you need it, invisible when you do not.

---

## Repository Structure

- [backend/](backend/README.md): Go backend services, Wails v3 integration, Win32 window management, WebView2 hosting, and native C++/WinRT bridge.
- [frontend/](frontend/README.md): Svelte 5 application, runes state management, UI components, themes, and locales.
- [build/](build/README.md): Windows packaging assets, icon templates, and application manifest resources.
- [docs/](docs/README.md): Design system guidelines, contributor records, and project documentation.
- [scripts/](scripts/README.md): Build automation scripts, environment setup, and development task helpers.
- [llms.txt](llms.txt): Compact Markdown index for AI search crawlers and coding agents.

---

## Documentation & Community

- [FAQ & Troubleshooting](docs/FAQ.md): Common installation, privacy, gaming, and data-location questions.
- [Privacy Policy](PRIVACY.md): Local storage, anonymous usage stats, Google Sign-In, and Cloud Sync data handling.
- [Terms of Service](TERMS.md): Usage terms for Vinta and its optional online services.
- [Contributing Guide](CONTRIBUTING.md): Code contribution workflow, testing, and issue reporting.
- [Translation Guide](docs/TRANSLATIONS.md): Adding and testing localized strings.
- [Design Principles](docs/DESIGN.md): UI component primitives, styling rules, and design tokens.
- [Contributors Hall of Fame](docs/CONTRIBUTORS.md): Credits for developers, designers, and community contributors.
- [Security Policy](SECURITY.md): Responsible vulnerability reporting.
- [Code of Conduct](CODE_OF_CONDUCT.md): Community collaboration standards.
- [Support & Help](SUPPORT.md): Help links, discussions, and FAQ.

---

## Development Setup

Prerequisites: **Go 1.26+**, **Node.js 20+**, **Wails v3 CLI (`wails3`)**, **CMake**, and **MSVC C++ Build Tools**.

```powershell
# 1. Clone repository
git clone https://github.com/kuraigu/Vinta.git
cd Vinta

# 2. First-time setup (installs Taskfile, dependencies, and configures native build)
.\scripts.bat setup

# Optional: copy .env.example to .env to configure local Google/GitHub OAuth or Firebase keys

# 3. Daily development with Taskfile (recommended)
task dev      # Run live-reloading development server with DevTest panel
task run      # Compile and launch release binary
task lint     # Check formatting, Go linting, and TypeScript checks
task build    # Build production executable to build/bin/Vinta.exe

task help     # Check all commands
```

> [!TIP]
> Daily development tasks run through **[Taskfile](https://taskfile.dev)** (`task dev`, `task run`, `task lint`, `task doctor`). Use `.\scripts.bat` primarily for first-time setup or as a fallback. See [CONTRIBUTING.md](CONTRIBUTING.md) for details.

---

## License

Vinta is open-source software licensed under the [MIT License](LICENSE).
