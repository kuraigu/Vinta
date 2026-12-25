# Vinta Design System Guidelines

Reference for styling, theming, layout, and component reuse across Vinta.

## Quick Index

- [1. Component-First Architecture](#1-component-first-architecture)
- [2. Theming & Tokens](#2-theming--tokens)
- [3. Scoping & `data-vinta`](#3-scoping--data-vinta)
- [4. Surfaces, Cards & Real State](#4-surfaces-cards--real-state)
- [5. Typography, Icons & Illustrations](#5-typography-icons--illustrations)
- [6. Interactive Controls & Forms](#6-interactive-controls--forms)
- [7. Satellites & Motion](#7-satellites--motion)
- [8. Code Organization & Stylesheets](#8-code-organization--stylesheets)

---

## 1. Component-First Architecture

Reuse shared primitives before writing custom markup or styles.

### Four-Tier Frontend Hierarchy

- **Primitives (`frontend/src/components/`):** Reusable, token-driven building blocks (`IslandPage`, `BentoCard`, `HeaderActionButton`, `CustomSelect`, `OverlayPage`, `ScrollView`, `SearchInput`). Keep primitives free of page-specific layout rules.
- **Widgets (`frontend/src/components/widgets/`):** Self-contained glance cards for the Home feed (`WeatherWidget`, `MediaGlanceWidget`, `CalendarGlanceWidget`, `SystemStatsWidget`, `ActionCenterWidget`, `AnnouncementWidget`, `NotificationWidget`, `FlashcardsWidget`, `HabitsWidget`). Widgets wrap `<WidgetFrame>` with `data-vinta-widget="<id>"`, `contain: layout style`, and Bento size presets (`1x1`, `2x1`, `2x2`).
- **Workspace Pages (`frontend/src/pages/`):** Persistent base views (`HomePage`, `MediaPage`, `NotesPage`, `CalculatorPage`, `CalendarPage`, `FlashcardsPage`, `HabitsPage`, `DevHubPage`, `FileShelfPage`, `PerformancePage`, `SettingsPage`). Pages with minimal and expanded views use `<IslandPage {expanded}>` (`minimal` and `expandedContent` snippets) so expanded DOM stays pre-warmed across transitions.
- **Overlay Pages (`frontend/src/pages/overlays/`):** Top-level views (`NotificationsOverlayPage`, `AppsOverlayPage`, `FeedbackOverlayPage`) mounted inside `<OverlayPage>` above the active workspace. Closed overlays leave zero DOM nodes or listeners behind. Open overlays use solid elevated surfaces (`--vinta-bg-opaque` / `--vinta-surface-elevated`) instead of stacking a second `backdrop-filter: blur()` pass. Re-clicking the active dock trigger closes the overlay, and compact workspaces expand to at least `440px × 380px` while open before restoring exact dimensions on close or `Escape`. New apps in `AppsOverlayPage.svelte` require a matching `.app-tile.app-<id> .tile-icon-box` gradient rule in `AppsOverlayPage.css`.

### Where to Look

Check `frontend/src/components/` first:

- **Cards and Containers:** `IslandPage.svelte`, `BentoCard.svelte`, `BentoGrid.svelte`, `BentoItem.svelte`.
- **Navigation and Actions:** `HeaderActionButton.svelte` (`ghost` 32x32 circular, `pill`, and `hero` tiers), `BackButton.svelte`, `DockButton.svelte`, `RefreshButton.svelte`. Keep `ghost`, `pill`, and icon buttons unfilled (`transparent`) by default and filled on hover (`:hover:not(:disabled)`), reserving filled accent backgrounds for `hero` primary CTAs.
- **Page Headers:** Use `PageHeader.svelte` (`min-height: 32px`, `margin-bottom: 8px`) inside `ScrollView` on scrollable pages so headers scroll with content instead of sticking, with top clearance via `--vinta-dock-clearance` (`46px`).
- **Form Controls:** `CustomSelect.svelte`, `CustomDatePicker.svelte`, `CustomTimePicker.svelte`, `SearchInput.svelte`.
- **Settings Primitives:** `frontend/src/components/settings/` for items, action buttons, sliders, and banners.
- **Drawers, Overlays, and Modals:** `OverlayPage.svelte`, `DrawerPanel.svelte`, `EditorModal.svelte`, `CustomContextMenu.svelte`.
- **Scrolling and Layout:** `ScrollView.svelte`, `SidebarLayout.svelte`.
- **Badges and Indicators:** `frontend/src/components/patterns/`, `ActionCapsule.svelte`, `DotIndicator.svelte`.

### Adding New Components, Widgets, Pages & Overlays

Create a new component only when existing primitives cannot satisfy the requirement. Use the built-in generator (`task new:component`, `task new:widget`, `task new:page`, or `task new:overlay`) so files and stylesheets land in the right folders.

- **Variant Over Duplication:** Add a variant prop to an existing component instead of duplicating structure.
- **Strict Tokenization:** Use `--vinta-*` CSS variables for backgrounds, borders, text, and active states.
- **No Hardcoded Theme Colors:** Never hardcode hex, rgb, or hsl values for core UI surfaces.
- **Subfolder Splitting:** Keep the entrypoint at the root (`frontend/src/components/<Name>.svelte` or `frontend/src/pages/<Name>Page.svelte`) and move subcomponents into a dedicated subfolder (e.g., `frontend/src/components/calendar/`, `frontend/src/pages/notes/`).

---

## 2. Theming & Tokens

Vinta uses CSS Cascade Layers (`vinta.base`, `vinta.components`, `vinta.theme`) and `.vintatheme` packages.

### Token Catalog & Declarations

- **Canonical Base Theme:** `frontend/src/themes/presets/dark-gold/style.css` is the single source of truth for all `--vinta-*` CSS custom properties, mirroring `frontend/src/locales/en.json` for strings.
- **Adding Tokens:** Define new `--vinta-*` tokens in `frontend/src/themes/presets/dark-gold/style.css` first, then mirror matching values in secondary presets (`frontend/src/themes/presets/*/style.css`) and `templates/theme/style.css`.
- **Validation:** `task check:themes` (`scripts.bat check-themes`) validates every `var(--vinta-*)` reference across `frontend/src/` against `dark-gold/style.css` and audits secondary themes for missing tokens.

### Cascade Layer Hierarchy

1. `@layer vinta.base`: Canonical base theme (`frontend/src/themes/presets/dark-gold/style.css`) and local fonts (`Inter`, `Poppins`).
2. `@layer vinta.components`: Scoped component styles compiled via Svelte `<style src="...">`.
3. `@layer vinta.theme`: Active runtime theme overrides injected into `<style id="vinta-active-theme">`.

### Theme Manifest (`manifest.json`)

Every theme directory or `.vintatheme` bundle requires a root `manifest.json` matching `schemas/vintatheme.schema.json`:

- `schemaVersion` (integer): Manifest schema version (defaults to `1`).
- `id` (string): Unique identifier (lowercase alphanumeric, hyphens, underscores).
- `name` & `author` (string): Display name and creator handle.
- `version` (string): Semantic version (e.g., `1.0.0`).
- `entry` (string): Stylesheet path (defaults to `style.css`).
- `accentColor` (string, optional): Hex color for theme picker indicators.
- `mode` (string): Classification (`dark`, `light`, `oled`, `custom`).

Place theme media assets in `frontend/src/assets/themes/` or reference local user paths. Never commit copyrighted media.

---

## 3. Scoping & `data-vinta`

Scope theme overrides at the page or widget root.

### Page Containers Manage `data-vinta`

- Every top-level page in `frontend/src/pages/` must declare a root `data-vinta="<page-id>"` attribute (e.g., `data-vinta="home-page"`, `data-vinta="settings-page"`, `data-vinta="calendar-page"`).
- Major top-level widget roots (`main-island`, `media-widget`, `notification`) also carry a `data-vinta` attribute.

### Components and Widgets

- `data-vinta` is optional on child components and widgets in `frontend/src/components/`. Standalone widgets (`media-widget`, `calendar`, `notification`) or components needing dedicated theme hooks may declare a root `data-vinta="<id>"`.
- Target page-specific overrides through the page container rather than adding `data-vinta` to child elements:
  ```css
  [data-vinta="calendar-page"] .tray-add-btn {
    background: var(--vinta-accent-primary);
  }
  ```

---

## 4. Surfaces, Cards & Real State

### Bento Cards

Use `BentoCard.svelte` instead of custom card backgrounds or shadows:

- **Dashboard Widgets:** `<BentoCard variant="bento">` for standard card radii, translucent fill, contrast border, and hover elevation.
- **Settings Rows:** `<BentoCard variant="setting">` for horizontal key-value controls.
- **Announcement Banners:** `<BentoCard variant="announcement" color="blue|amber|emerald|danger|primary">` for status cards, weather warnings, or update alerts.
- **Grid Layouts:** Wrap collections in `<BentoGrid>` with `<BentoItem>` for responsive columns and gaps.

### Real-State Copy & Chrome

- Bind badges, pills, and status dots strictly to real live state (such as active sessions, unread counts, or live timers). Never add static `"NEW"` / `"LIVE"` / `"PRO"` tags, decorative eyebrow labels, or decorative colored edge stripes.
- Keep section headings and card titles concise (5 words or fewer) without filler copy or em-dashes.

### Translucency & The Opaque Desktop Rule

- **Island Interiors:** Use `backdrop-filter: blur(16px)` inside the main island (disabled automatically when `html[data-low-spec="true"]`).
- **Desktop Satellites Must Be Solid:** Windows WebView2 cannot blur native windows behind a transparent webview. Keep `--vinta-dock-popover-bg` and peripheral satellite backgrounds 100% opaque.

---

## 5. Typography, Icons & Illustrations

### Typography

- Use `var(--vinta-font-family)` (`Inter` + system sans-serif) for body text with explicit weights (`500`, `600`, `700`, `800`).
- Use `var(--vinta-font-header)` (`Poppins`, `700`, `text-transform: uppercase`, `letter-spacing: 0.04em`) for `PageHeader`, `OverlayPage`, and `NotesBoardView` headers.
- Prevent dynamic text overflow with `text-overflow: ellipsis`, `overflow: hidden`, and `white-space: nowrap`, plus `min-inline-size: 0` on flex ancestors.
- Supply `title={text}` only on non-interactive truncated text spans (never on interactive buttons or triggers).

### Iconography

- **Two-Tier Icon System:**
  - **Microsoft Fluent UI (`~icons/fluent/*-{16,20,24}-filled` / `regular` via `unplugin-icons` + `@iconify-json/fluent`):** Use for focal, badge, dock, and active/selected surfaces (`Dock`, `IconBadge`, `SettingsSidebar`, `AppsOverlayPage` tiles, onboarding cards, spotlight, active toggle states, media transport, empty states). Compiled to static SVGs at build time. Always match the optical grid `1:1` to rendered size (`*-16-*` at `16px`, `*-20-*` at `20px`, `*-24-*` at `24px`) so edges stay pixel-aligned on `100%` DPI displays.
  - **Lucide (`lucide-svelte`):** Use for utility and outline icons (default buttons, chevrons, close, search, inline row actions, form adornments, and technical icons missing from Fluent).
  - **Consistency:** Keep one library within a single visual group (sidebar, dock, toolbar, or card header) unless the primary set lacks an equivalent.
  - **Banned Icons:** Never use `Sparkle` or `Sparkles`; pick domain-specific icons instead.
- **Icon Scale:** Use even pixel sizes `>= 12px` (`12`, `14`, `16`, `18`, `20`, `24`), preferring `16`, `20`, and `24` for `1:1` Fluent optical alignment. Exempt micro-SVGs explicitly with `<!-- vinta-ignore icon-size -->`.
- **Accessibility & Contrast:** Mark decorative icons with `aria-hidden="true"` inside labeled controls, give icon-only buttons an `aria-label` (and `use:islandTooltip` when helpful), and keep icon contrast at least `3:1` against backgrounds.
- **Custom & Brand SVGs:** Consolidate reusable custom icons and brand marks in `frontend/src/components/icons/` (`BrandLogo.svelte`, `FlagIcon.svelte`) using `currentColor` where single-tone so they inherit theme colors. Keep data visualizations and progress rings inline in their owning component.
- **Native App Icons:** Resolve system and application icons dynamically via `frontend/src/services/iconService.ts`.

### Illustrations

- Place non-interactive vectors in `frontend/src/illustrations/<category>/` with clean `viewBox` coordinates and soft gradients suited to dark surfaces.
- Support `hero` and `compact` variants when an illustration appears in both expanded cards and minimal views.

---

## 6. Interactive Controls & Forms

### Tooltips

Never use native HTML `title` attributes on interactive buttons or icon triggers.

- Use `use:islandTooltip` from `frontend/src/services/islandTooltip.ts` or `<CustomTooltip>` from `frontend/src/components/CustomTooltip.svelte`.
- **No Redundant Tooltips:** Never attach a tooltip to a control that already displays a visible text label (such as `"Start"`, `"Pause"`, `"Add Event"`, `"Focus"`) or an unambiguous symbol (`0`–`9`, `+`, `-`, `=`).
- **Icon-Only & Truncated Content Only:** Reserve tooltips for icon-only actions or truncated labels where extra context helps.
- **Keep Tooltips Concise:** Use 1 to 3 word action labels (e.g., `"Clear all"`, `"Do Not Disturb"`, `"Back"`), never full sentences.

### Custom Form Controls

Native HTML `<select>`, `<input type="date">`, and `<input type="time">` popups break window transparency and theme styling. Never use them.

- Use `CustomSelect.svelte`, `CustomDatePicker.svelte`, `CustomTimePicker.svelte`, `CustomContextMenu.svelte`, and `SearchInput.svelte`.
- Use `use:portal` and bounds helpers (`getUiScale`, `getIslandOrViewportBounds`, `clampToBounds`) from `frontend/src/utils/portal.ts` for popovers, selects, and menus that must escape clipped containers while respecting `--vinta-ui-scale`.
- Standard interactive controls use a `32px` height (`min-block-size: 32px`).

---

## 7. Satellites & Motion

### Adaptive Island Motion

- Animate only compositor-safe properties (`transform`, `opacity`) with `cubic-bezier(0.22, 1, 0.36, 1)`. Never use `transition: all` or animate layout/paint properties (`width`, `height`, `background`, `border-color`, `box-shadow`, `color`, `filter`) outside explicitly documented outer island container morphs (`/* vinta-ignore: transition */`).
- Multiply CSS and Svelte transition durations by `--vinta-anim-scale` (`animScaleStore`) so transitions scale down to `0` in Low Spec Mode, and respect `@media (prefers-reduced-motion: reduce)` or `@media (prefers-reduced-motion: no-preference)`.
- Never apply `animation-duration: 0.01ms` globally (which causes infinite animations to spin rapidly); disable decorative loops explicitly and ensure elements always settle in their final visible state.

### Recommended Kinetics Guide

These are suggested defaults rather than strict lint rules. Prefer them where practical so interactions feel consistent across Vinta using theme tokens (`--vinta-duration-*`, `--vinta-ease-*`, `--vinta-btn-*-transform`, `--vinta-panel-enter-transform`) and `frontend/src/styles/motion.css`:

| UI Element | Suggested Kinetic | Notes |
| --- | --- | --- |
| Primary / pill / card buttons | Hover lift/scale (`<= 2px`) + spring `:active` press | `.vinta-interactive` keeps controls anchored under the cursor |
| Ghost / pill / sidebar / menu / deck chips | Compositor-only `::before` fill sweep (`scaleX` or radial `scale`) + `opacity` | `.vinta-fill-hover`; avoid animating `width` or `background` |
| Top Dock icon strip | Subtle downward `:has()` neighbor wave | `translateY(2px) scale(1.14)` hovered, `translateY(1px) scale(1.05)` neighbors; exclude `.dock-split-group` |
| Toggles (`ToggleSwitch`) | Spring thumb slide + slight `:active` squash (`scale(0.88)`) | Driven by `--vinta-ease-spring` |
| Tab / panel / drawer / modal entry | Fade + small transform slide/scale | `.vinta-panel-enter` keyed on active tab when switching views |
| Counters, streaks, daily goals | One-shot pop on value increment | `.fx-num-pop` |
| Milestone / completion moments | One-shot CSS-only radial burst | `.vinta-burst`; unmount after completion for 0% idle CPU |
| Single focal hero status / active alert | Subtle CSS text glow / reveal | `.fx-ember`, `.fx-pulse-glow`, `.fx-text-reveal`; avoid on lists or dense text |

All suggestions should collapse cleanly under `@media (prefers-reduced-motion: reduce)` and `html[data-low-spec='true']`.

### Floating Satellites

Satellites are floating toolbars and docks outside the main island.

- **Hierarchy:** Keep satellites visually secondary with a `10px` to `12px` gap from the island.
- **Surface:** Use `var(--vinta-dock-popover-bg)` with no border and no drop shadow.
- **Multi-Rect Hit-Testing:** Wrap floating UI in `<SatelliteHost>` to sync hit-test geometry (`SetHitRects`) with the Go backend so clicks pass through transparent gaps.
- **Screen Margins:** Island positioning clamps movement so satellites stay within monitor bounds.

---

## 8. Code Organization & Stylesheets

### Svelte Stylesheet Linking

- **Use `<style src="...">`:** Link external stylesheets with `<style src="./styles/<Name>.css"></style>`. Never use JS `import './styles.css'` inside `<script>`, which leaks rules globally.
- **File Placement:** Page stylesheets live in `frontend/src/pages/styles/<PageName>.css`; component stylesheets live in `frontend/src/components/styles/<ComponentName>.css`.

### Stylesheet Hygiene

- Avoid global `*` resets that override web components or cascade layers; scope rules to component classes.
- Use `:is()` or `:where()` instead of duplicating selector blocks, and scope hover states with `:hover:not(:disabled)` so disabled controls never show hover fills.
- Prefer logical properties (`min-inline-size`, `min-block-size`, `margin-inline-end`) where direction-agnostic spacing helps, and keep physical properties where layout direction is fixed.
- Consolidate identical styles into shared components or variants rather than duplicating CSS across pages.
