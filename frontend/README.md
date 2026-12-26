# Vinta Frontend

The frontend is a single-page desktop interface built with Svelte 5, TypeScript, and Vite. It communicates with the Go backend through Wails v3 generated bindings.

## Directory Structure

```
frontend/
├── src/
│   ├── App.svelte          # Root island orchestrator and drag gesture handler
│   ├── components/         # Reusable widgets and subcomponents
│   │   ├── settings/       # Settings tabs and bento cards
│   │   ├── timer/          # Stopwatch, countdown, focus, and alarm views
│   │   ├── notes/          # Notes editor, list drawer, and formatting bar
│   │   └── styles/         # Extracted stylesheets for complex components
│   ├── pages/              # Top-level island views (Home, Media, Calendar, Flashcards, Habits, DevHub, etc.)
│   │   ├── overlays/       # Overlay views (Apps/Launcher, Notifications, Feedback)
│   │   └── styles/         # Extracted stylesheets for pages
│   ├── devtest/            # DevTest window, fixtures, and preview harness gated behind __VINTA_DEVTEST__
│   ├── lib/                # Event bus (events.ts) and shared frontend helpers
│   ├── stores/             # Svelte reactive state stores (settings, calendar, companion, dev integrations)
│   ├── services/           # Window bounds, gestures, i18n, tooltips, and weather services
│   ├── locales/            # Base en.json and community translation JSON catalogs
│   ├── illustrations/      # Volumetric vector artwork for weather, mascot, and onboarding diagrams
│   ├── themes/             # Theme engine and presets (dark-gold canonical base, nord-frost, paper-dark, colorblind-safe)
│   └── utils/              # Gesture math, portal bounds, date formatting, and application helpers
├── bindings/               # Generated Wails v3 Go to TypeScript bindings
└── index.html              # HTML shell configured for transparent webviews
```

## Development Guidelines

### 1. Svelte 5 Runes

All components use Svelte 5 runes (`$state`, `$derived`, `$props`, `$effect`):

- When declaring `$effect` runes, attach a dedicated named function to the rune for clarity and readability.
- Keep derived derivations concise and scoped to component needs.

### 2. Design System & CSS Variables

- Strict compliance with `docs/DESIGN.md` is mandatory.
- Use standard `--vinta-*` semantic CSS variables (such as `var(--vinta-accent-primary)` and `var(--vinta-item-bg)`).
- Layer hierarchy uses CSS Cascade Layers (`@layer vinta.base, vinta.components, vinta.theme;`).
- Use Fluent UI (`~icons/fluent/*-{16,20,24}-filled` via `unplugin-icons`, matched 1:1 to `16px`/`20px`/`24px`) for `Dock`, `IconBadge`, focal, and active/selected surfaces, and `lucide-svelte` for utility/outline icons and missing technical glyphs. Keep one library per visual group and never use `Sparkle` or `Sparkles`.

### 3. Stylesheet Organization

- Scoped styling via `<style src="...">` is required when components or pages exceed concise inline lengths.
- Never use script-level CSS imports (`import './styles.css'`) for component styles, as this breaks Svelte compile-time scoping.

### 4. Custom Form Controls

Native browser `<select>`, `<input type="date">`, and `<input type="time">` elements must not be used. Use `CustomSelect`, `CustomDatePicker`, and `CustomTimePicker` to ensure visual harmony with themes and avoid operating system popups.
