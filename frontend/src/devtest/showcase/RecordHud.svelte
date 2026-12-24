<!--
  @component RecordHud
  @description Compact promo recording controls inside Showcase Studio:
  Clean Record Mode, storyboard scene jumps, selector health check, and chapter marker JSON export.
-->
<script lang="ts">
  import { Events } from '$lib/events'
  import {
    debugBoundsOverlay,
    debugClassInspector
  } from '../../stores/debugFlags'
  import { suppressExternalNotifications } from '../../stores/system'
  import { devPinnedStore, simulatedClockStore } from '../../store'
  import { SHOWCASE_STORYBOARD, type ShowcaseScene } from './storyboard'

  interface ChapterMarker {
    order: number
    id: string
    title: string
    timestampMs: number
    timecode: string
  }

  let cleanRecordMode = $state(false)
  let activeSceneId = $state<string | null>(null)
  let isMarkingSession = $state(false)
  let sessionStartMs = $state(0)
  let markers = $state<ChapterMarker[]>([])
  let copiedMarkers = $state(false)
  let healthSummary = $state<string | null>(null)

  function formatTimecode(ms: number): string {
    const totalSec = Math.max(0, Math.floor(ms / 1000))
    const min = Math.floor(totalSec / 60)
    const sec = totalSec % 60
    return `${String(min).padStart(2, '0')}:${String(sec).padStart(2, '0')}`
  }

  function toggleCleanRecordMode() {
    cleanRecordMode = !cleanRecordMode
    if (cleanRecordMode) {
      debugBoundsOverlay.set(false)
      debugClassInspector.set(false)
      suppressExternalNotifications.set(true)
      Events.Emit('devtest-suppress-notifications', { suppress: true })
      simulatedClockStore.set(new Date(2026, 0, 1, 10, 9, 0))
      devPinnedStore.set(true)
    } else {
      suppressExternalNotifications.set(false)
      Events.Emit('devtest-suppress-notifications', { suppress: false })
      simulatedClockStore.set(null)
    }
  }

  function jumpToScene(scene: ShowcaseScene) {
    activeSceneId = scene.id
    devPinnedStore.set(true)
    Events.Emit('devtest-navigate', {
      mode: scene.targetPage,
      expand: scene.expand
    })
    if (scene.id === 'omni-search') {
      setTimeout(() => Events.Emit('vinta:toggle-omni-search'), 200)
    }
    if (isMarkingSession) {
      const elapsed = Date.now() - sessionStartMs
      markers = [
        ...markers,
        {
          order: scene.order,
          id: scene.id,
          title: scene.title,
          timestampMs: elapsed,
          timecode: formatTimecode(elapsed)
        }
      ]
    }
  }

  function toggleMarkerSession() {
    if (isMarkingSession) {
      isMarkingSession = false
    } else {
      sessionStartMs = Date.now()
      markers = []
      isMarkingSession = true
    }
  }

  async function copyMarkersJson() {
    try {
      await navigator.clipboard.writeText(JSON.stringify(markers, null, 2))
      copiedMarkers = true
      setTimeout(() => {
        copiedMarkers = false
      }, 1500)
    } catch {
      // Ignore clipboard write errors in restricted contexts
    }
  }

  function runSelectorHealthCheck() {
    let checked = 0
    const missing: string[] = []
    for (const scene of SHOWCASE_STORYBOARD) {
      if (!scene.selectors) continue
      for (const selector of scene.selectors) {
        checked++
        try {
          const el = document.querySelector(selector)
          if (!el) missing.push(`${scene.id}: ${selector}`)
        } catch {
          missing.push(`${scene.id}: invalid ${selector}`)
        }
      }
    }
    if (missing.length === 0) {
      healthSummary = `OK: ${checked}/${checked} selectors found in current window`
    } else {
      healthSummary = `Note: ${missing.length} selector(s) only present in main island view (${checked} checked)`
    }
  }
</script>

<div class="record-hud">
  <div class="hud-header">
    <span class="hud-title">Storyboard & Record Mode</span>
    <div class="hud-actions">
      <button
        type="button"
        class="hud-btn"
        class:active={cleanRecordMode}
        onclick={toggleCleanRecordMode}
      >
        {cleanRecordMode ? 'Clean Mode: ON' : 'Clean Record Mode'}
      </button>
      <button
        type="button"
        class="hud-btn"
        class:recording={isMarkingSession}
        onclick={toggleMarkerSession}
      >
        {isMarkingSession ? 'Stop Markers' : 'Start Markers'}
      </button>
    </div>
  </div>

  <div class="hud-meta-row">
    <button type="button" class="hud-link-btn" onclick={runSelectorHealthCheck}>
      Check Selectors
    </button>
    {#if markers.length > 0}
      <button type="button" class="hud-link-btn" onclick={copyMarkersJson}>
        {copiedMarkers ? 'Copied JSON!' : `Copy ${markers.length} Markers JSON`}
      </button>
    {/if}
  </div>

  {#if healthSummary}
    <p class="hud-note">{healthSummary}</p>
  {/if}

  <div class="scene-grid">
    {#each SHOWCASE_STORYBOARD as scene (scene.id)}
      <button
        type="button"
        class="scene-chip"
        class:is-new={scene.isNewFeature}
        class:is-active={activeSceneId === scene.id}
        onclick={() => jumpToScene(scene)}
      >
        <span class="scene-num">{scene.order}</span>
        <span class="scene-label">{scene.title}</span>
      </button>
    {/each}
  </div>
</div>

<style>
  .record-hud {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 10px;
    border-radius: 10px;
    background: rgba(255, 255, 255, 0.04);
    border: 1px solid rgba(255, 255, 255, 0.08);
    margin-bottom: 10px;
  }

  .hud-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    flex-wrap: wrap;
  }

  .hud-title {
    font-size: 11px;
    font-weight: 600;
    color: rgba(255, 255, 255, 0.9);
  }

  .hud-actions {
    display: flex;
    gap: 6px;
  }

  .hud-btn {
    height: 24px;
    padding: 0 8px;
    border-radius: 6px;
    border: 1px solid rgba(255, 255, 255, 0.14);
    background: rgba(255, 255, 255, 0.06);
    color: rgba(255, 255, 255, 0.9);
    font-size: 11px;
    font-weight: 500;
    cursor: pointer;
    white-space: nowrap;
  }

  .hud-btn.active {
    background: rgba(226, 160, 63, 0.25);
    border-color: rgba(226, 160, 63, 0.7);
    color: #ffd58a;
  }

  .hud-btn.recording {
    background: rgba(239, 68, 68, 0.25);
    border-color: rgba(239, 68, 68, 0.7);
    color: #fca5a5;
  }

  .hud-meta-row {
    display: flex;
    gap: 10px;
    align-items: center;
  }

  .hud-link-btn {
    padding: 0;
    border: none;
    background: none;
    color: rgba(226, 160, 63, 0.9);
    font-size: 11px;
    cursor: pointer;
    text-decoration: underline;
  }

  .hud-note {
    margin: 0;
    font-size: 10px;
    color: rgba(255, 255, 255, 0.65);
  }

  .scene-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 4px;
  }

  .scene-chip {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 4px 6px;
    border-radius: 6px;
    border: 1px solid rgba(255, 255, 255, 0.08);
    background: rgba(255, 255, 255, 0.03);
    color: rgba(255, 255, 255, 0.85);
    font-size: 11px;
    text-align: left;
    cursor: pointer;
    min-inline-size: 0;
  }

  .scene-chip.is-new {
    border-color: rgba(226, 160, 63, 0.35);
  }

  .scene-chip.is-active {
    background: rgba(226, 160, 63, 0.2);
    border-color: rgba(226, 160, 63, 0.75);
  }

  .scene-num {
    font-size: 10px;
    font-weight: 600;
    opacity: 0.6;
    flex-shrink: 0;
  }

  .scene-label {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
</style>
