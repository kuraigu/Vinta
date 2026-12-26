<script lang="ts" module>
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 148, h: 36, r: 16 },
    expanded: { w: ISLAND_WIDTH_TIERS.standard, h: 380, r: 28 },
    borderColor: 'var(--vinta-border)',
    glowColor: 'transparent'
  }
</script>

<script lang="ts">
  /**
   * @fileoverview Built-in color picker with Win32 9x9 pixel-loupe screen eyedropper,
   * 2D saturation/value canvas, rainbow hue bar, HEX/RGB/HSL copy bar, and recent swatches.
   */

  import { onDestroy } from 'svelte'
  import { Check, Copy, Pipette, Trash2 } from 'lucide-svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import { beginScreenPick, endScreenPick, tStore } from '../store'
  import { PickScreenColor } from '../../bindings/Vinta/backend/app'

  let { expanded = false }: { expanded?: boolean } = $props()

  const RECENT_COLORS_KEY = 'vinta_recent_colors'
  const MAX_RECENT_COLORS = 10

  function loadRecentColors(): string[] {
    if (typeof localStorage === 'undefined') return []
    try {
      const raw = localStorage.getItem(RECENT_COLORS_KEY)
      if (!raw) return []
      const parsed = JSON.parse(raw)
      if (!Array.isArray(parsed)) return []
      return parsed
        .filter(
          (item): item is string =>
            typeof item === 'string' && /^#[0-9A-F]{6}$/i.test(item)
        )
        .map((c) => c.toUpperCase())
        .slice(0, MAX_RECENT_COLORS)
    } catch {
      return []
    }
  }

  function persistRecentColors(colors: string[]): void {
    if (typeof localStorage === 'undefined') return
    try {
      localStorage.setItem(RECENT_COLORS_KEY, JSON.stringify(colors))
    } catch {
      // Ignore storage errors
    }
  }

  function hsvToRgb(h: number, s: number, v: number): [number, number, number] {
    const sn = s / 100
    const vn = v / 100
    const c = vn * sn
    const x = c * (1 - Math.abs(((h / 60) % 2) - 1))
    const m = vn - c
    let r = 0
    let g = 0
    let b = 0
    if (h < 60) [r, g, b] = [c, x, 0]
    else if (h < 120) [r, g, b] = [x, c, 0]
    else if (h < 180) [r, g, b] = [0, c, x]
    else if (h < 240) [r, g, b] = [0, x, c]
    else if (h < 300) [r, g, b] = [x, 0, c]
    else [r, g, b] = [c, 0, x]
    return [
      Math.round((r + m) * 255),
      Math.round((g + m) * 255),
      Math.round((b + m) * 255)
    ]
  }

  function rgbToHsv(r: number, g: number, b: number): [number, number, number] {
    const rn = r / 255
    const gn = g / 255
    const bn = b / 255
    const max = Math.max(rn, gn, bn)
    const min = Math.min(rn, gn, bn)
    const d = max - min
    let h = 0
    if (d !== 0) {
      switch (max) {
        case rn:
          h = ((gn - bn) / d + (gn < bn ? 6 : 0)) * 60
          break
        case gn:
          h = ((bn - rn) / d + 2) * 60
          break
        default:
          h = ((rn - gn) / d + 4) * 60
          break
      }
    }
    const s = max === 0 ? 0 : (d / max) * 100
    const v = max * 100
    return [Math.round(h) % 360, Math.round(s), Math.round(v)]
  }

  function rgbToHsl(r: number, g: number, b: number): [number, number, number] {
    const rn = r / 255
    const gn = g / 255
    const bn = b / 255
    const max = Math.max(rn, gn, bn)
    const min = Math.min(rn, gn, bn)
    const d = max - min
    const l = (max + min) / 2
    let h = 0
    let s = 0
    if (d !== 0) {
      s = d / (1 - Math.abs(2 * l - 1))
      switch (max) {
        case rn:
          h = ((gn - bn) / d + (gn < bn ? 6 : 0)) * 60
          break
        case gn:
          h = ((bn - rn) / d + 2) * 60
          break
        default:
          h = ((rn - gn) / d + 4) * 60
          break
      }
    }
    return [Math.round(h) % 360, Math.round(s * 100), Math.round(l * 100)]
  }

  function rgbToHex(r: number, g: number, b: number): string {
    const toHex = (n: number) =>
      Math.max(0, Math.min(255, Math.round(n)))
        .toString(16)
        .padStart(2, '0')
    return `#${toHex(r)}${toHex(g)}${toHex(b)}`.toUpperCase()
  }

  function parseHex(input: string): [number, number, number] | null {
    const cleaned = input.trim().replace(/^#/, '')
    if (!/^[0-9a-fA-F]{6}$/.test(cleaned)) return null
    return [
      parseInt(cleaned.slice(0, 2), 16),
      parseInt(cleaned.slice(2, 4), 16),
      parseInt(cleaned.slice(4, 6), 16)
    ]
  }

  let hue = $state(25)
  let satV = $state(75)
  let valV = $state(100)
  let hexInput = $state('#FF8F40')
  let activeFormat = $state<'hex' | 'rgb' | 'hsl'>('hex')
  let recentColors = $state<string[]>(loadRecentColors())
  let isPicking = $state(false)
  let pickedFlash = $state(false)
  let eyedropperConfirmed = $state(false)
  let copied = $state(false)
  let copyTimer: ReturnType<typeof setTimeout> | null = null
  let pickedTimer: ReturnType<typeof setTimeout> | null = null
  let eyedropperTimer: ReturnType<typeof setTimeout> | null = null
  let releasePinTimer: ReturnType<typeof setTimeout> | null = null

  let svPadEl: HTMLDivElement | undefined = $state()
  let hueBarEl: HTMLDivElement | undefined = $state()
  let draggingSv = $state(false)
  let draggingHue = $state(false)

  let rgb = $derived(hsvToRgb(hue, satV, valV))
  let hsl = $derived(rgbToHsl(rgb[0], rgb[1], rgb[2]))
  let hexValue = $derived(rgbToHex(rgb[0], rgb[1], rgb[2]))
  let rgbValue = $derived(`rgb(${rgb[0]}, ${rgb[1]}, ${rgb[2]})`)
  let hslValue = $derived(`hsl(${hsl[0]}, ${hsl[1]}%, ${hsl[2]}%)`)
  let pureHueHex = $derived(rgbToHex(...hsvToRgb(hue, 100, 100)))

  let activeFormatValue = $derived(
    activeFormat === 'hex'
      ? hexValue
      : activeFormat === 'rgb'
        ? rgbValue
        : hslValue
  )

  function syncHexInputEffect() {
    hexInput = hexValue
  }
  $effect(syncHexInputEffect)

  onDestroy(() => {
    if (copyTimer) {
      clearTimeout(copyTimer)
      copyTimer = null
    }
    if (pickedTimer) {
      clearTimeout(pickedTimer)
      pickedTimer = null
    }
    if (eyedropperTimer) {
      clearTimeout(eyedropperTimer)
      eyedropperTimer = null
    }
    if (releasePinTimer) {
      clearTimeout(releasePinTimer)
      releasePinTimer = null
    }
    if (isPicking) {
      endScreenPick()
    }
  })

  function triggerPickedFeedback(fromEyedropper = false) {
    pickedFlash = false
    if (pickedTimer) clearTimeout(pickedTimer)
    requestAnimationFrame(() => {
      pickedFlash = true
      pickedTimer = setTimeout(() => {
        pickedFlash = false
      }, 450)
    })

    if (fromEyedropper) {
      eyedropperConfirmed = true
      if (eyedropperTimer) clearTimeout(eyedropperTimer)
      eyedropperTimer = setTimeout(() => {
        eyedropperConfirmed = false
      }, 1100)
    }
  }

  function recordRecentColor(hex: string) {
    const normalized = hex.toUpperCase()
    const next = [
      normalized,
      ...recentColors.filter((c) => c !== normalized)
    ].slice(0, MAX_RECENT_COLORS)
    recentColors = next
    persistRecentColors(next)
  }

  function applyHexColor(hex: string, record = false, fromEyedropper = false) {
    const parsed = parseHex(hex)
    if (!parsed) {
      hexInput = hexValue
      return
    }
    const [h, s, v] = rgbToHsv(parsed[0], parsed[1], parsed[2])
    hue = h
    satV = s
    valV = v
    if (record) {
      recordRecentColor(rgbToHex(parsed[0], parsed[1], parsed[2]))
    }
    triggerPickedFeedback(fromEyedropper)
  }

  function updateSvFromPointer(clientX: number, clientY: number) {
    if (!svPadEl) return
    const rect = svPadEl.getBoundingClientRect()
    if (rect.width <= 0 || rect.height <= 0) return
    const xRatio = Math.max(0, Math.min(1, (clientX - rect.left) / rect.width))
    const yRatio = Math.max(0, Math.min(1, (clientY - rect.top) / rect.height))
    satV = Math.round(xRatio * 100)
    valV = Math.round((1 - yRatio) * 100)
  }

  function handleSvPointerDown(e: PointerEvent) {
    e.preventDefault()
    draggingSv = true
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
    updateSvFromPointer(e.clientX, e.clientY)
  }

  function handleSvPointerMove(e: PointerEvent) {
    if (!draggingSv) return
    updateSvFromPointer(e.clientX, e.clientY)
  }

  function handleSvPointerUp() {
    draggingSv = false
  }

  function updateHueFromPointer(clientX: number) {
    if (!hueBarEl) return
    const rect = hueBarEl.getBoundingClientRect()
    if (rect.width <= 0) return
    const xRatio = Math.max(0, Math.min(1, (clientX - rect.left) / rect.width))
    hue = Math.round(xRatio * 359)
  }

  function handleHuePointerDown(e: PointerEvent) {
    e.preventDefault()
    draggingHue = true
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
    updateHueFromPointer(e.clientX)
  }

  function handleHuePointerMove(e: PointerEvent) {
    if (!draggingHue) return
    updateHueFromPointer(e.clientX)
  }

  function handleHuePointerUp() {
    draggingHue = false
  }

  function handleHexKeyDown(e: KeyboardEvent) {
    if (e.key === 'Enter') {
      applyHexColor(hexInput, true)
    }
  }

  async function handleCopyActive() {
    try {
      await navigator.clipboard?.writeText(activeFormatValue)
      recordRecentColor(hexValue)
      copied = true
      if (copyTimer) clearTimeout(copyTimer)
      copyTimer = setTimeout(() => {
        copied = false
      }, 1400)
    } catch {
      // Ignore clipboard write errors
    }
  }

  async function handlePickFromScreen() {
    if (isPicking || typeof PickScreenColor !== 'function') return
    isPicking = true
    if (releasePinTimer) {
      clearTimeout(releasePinTimer)
      releasePinTimer = null
    }
    beginScreenPick()
    try {
      const picked = await PickScreenColor()
      if (picked) {
        applyHexColor(picked, true, true)
      }
    } catch {
      // Ignore picker errors or cancellation
    } finally {
      isPicking = false
      releasePinTimer = setTimeout(() => {
        releasePinTimer = null
        endScreenPick()
      }, 220)
    }
  }

  function handleClearRecent() {
    recentColors = []
    persistRecentColors([])
  }
</script>

<div data-vinta="color-picker-page" style="width: 100%; height: 100%;">
  <IslandPage {expanded}>
    {#snippet minimal()}
      <div class="colorpicker-minimal">
        <span
          class="minimal-swatch"
          style:background-color={hexValue}
          aria-hidden="true"
        ></span>
        <span class="minimal-hex">{hexValue}</span>
      </div>
    {/snippet}

    {#snippet expandedContent()}
      <div class="colorpicker-expanded">
        <PageHeader title={$tStore('colorpicker.title')}>
          {#snippet actions()}
            <HeaderActionButton
              variant="pill"
              onclick={() => void handlePickFromScreen()}
              disabled={isPicking}
              tooltip={$tStore('colorpicker.pick_screen')}
              ariaLabel={$tStore('colorpicker.pick_screen')}
            >
              {#if eyedropperConfirmed}
                <Check size={14} />
              {:else}
                <Pipette size={14} />
              {/if}
              <span>
                {isPicking
                  ? $tStore('colorpicker.picking')
                  : $tStore('colorpicker.pick_screen')}
              </span>
            </HeaderActionButton>
          {/snippet}
        </PageHeader>

        <!-- 2D Saturation / Value Canvas -->
        <div
          bind:this={svPadEl}
          class="sv-canvas no-swipe"
          style:background-color={pureHueHex}
          role="slider"
          tabindex="0"
          aria-label={$tStore('colorpicker.color_canvas_aria')}
          aria-valuenow={satV}
          onpointerdown={handleSvPointerDown}
          onpointermove={handleSvPointerMove}
          onpointerup={handleSvPointerUp}
        >
          <div class="sv-white-grad"></div>
          <div class="sv-black-grad"></div>
          <span
            class="sv-thumb"
            style:left="{satV}%"
            style:top="{100 - valV}%"
            style:background-color={hexValue}
          ></span>
        </div>

        <!-- Live Swatch + Hue Spectrum Bar -->
        <div class="hue-row">
          <div
            class="live-swatch"
            class:is-picked={pickedFlash}
            style:background-color={hexValue}
            aria-hidden="true"
          ></div>

          <div
            bind:this={hueBarEl}
            class="hue-spectrum-bar no-swipe"
            role="slider"
            tabindex="0"
            aria-label={$tStore('colorpicker.hue')}
            aria-valuemin={0}
            aria-valuemax={359}
            aria-valuenow={hue}
            onpointerdown={handleHuePointerDown}
            onpointermove={handleHuePointerMove}
            onpointerup={handleHuePointerUp}
          >
            <span
              class="hue-thumb"
              style:left="{(hue / 359) * 100}%"
              style:background-color={pureHueHex}
            ></span>
          </div>
        </div>

        <!-- Format Switcher + Full Value + Copy -->
        <div class="value-bar" class:is-picked={pickedFlash}>
          <div class="format-switcher" role="tablist">
            <button
              type="button"
              role="tab"
              aria-selected={activeFormat === 'hex'}
              class="format-pill"
              class:is-active={activeFormat === 'hex'}
              onclick={() => (activeFormat = 'hex')}
            >
              HEX
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={activeFormat === 'rgb'}
              class="format-pill"
              class:is-active={activeFormat === 'rgb'}
              onclick={() => (activeFormat = 'rgb')}
            >
              RGB
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={activeFormat === 'hsl'}
              class="format-pill"
              class:is-active={activeFormat === 'hsl'}
              onclick={() => (activeFormat = 'hsl')}
            >
              HSL
            </button>
          </div>

          {#if activeFormat === 'hex'}
            <input
              type="text"
              class="value-input"
              maxlength="7"
              bind:value={hexInput}
              onblur={() => applyHexColor(hexInput, true)}
              onkeydown={handleHexKeyDown}
              aria-label="HEX"
            />
          {:else}
            <span class="value-display">{activeFormatValue}</span>
          {/if}

          <button
            type="button"
            class="copy-btn"
            class:is-copied={copied}
            onclick={() => void handleCopyActive()}
            aria-label={$tStore('common.copy')}
            use:islandTooltip={$tStore('common.copy')}
          >
            {#if copied}
              <Check size={14} />
            {:else}
              <Copy size={14} />
            {/if}
          </button>
        </div>

        <!-- Recent Colors (single row, no overflow) -->
        <div class="recent-section">
          <div class="recent-header">
            <span class="recent-title">
              {$tStore('colorpicker.recent_colors')}
            </span>
            {#if recentColors.length > 0}
              <button
                type="button"
                class="recent-clear-btn"
                onclick={handleClearRecent}
                aria-label={$tStore('common.clear')}
              >
                <Trash2 size={12} />
                <span>{$tStore('common.clear')}</span>
              </button>
            {/if}
          </div>

          {#if recentColors.length > 0}
            <div class="recent-swatches">
              {#each recentColors as color (color)}
                <button
                  type="button"
                  class="recent-swatch-btn"
                  class:is-active={color === hexValue}
                  style:background-color={color}
                  onclick={() => applyHexColor(color)}
                  aria-label={color}
                  use:islandTooltip={color}
                ></button>
              {/each}
            </div>
          {:else}
            <span class="recent-empty">
              {$tStore('colorpicker.recent_empty')}
            </span>
          {/if}
        </div>
      </div>
    {/snippet}
  </IslandPage>
</div>

<style src="./styles/ColorPickerPage.css"></style>
