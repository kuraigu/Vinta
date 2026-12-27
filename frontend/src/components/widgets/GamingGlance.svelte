<!--
  @component GamingGlance
  @description Compact Home gaming card showing active game status, live FPS when available,
  CPU/RAM/GPU usage rings, and quick Game Mode access.
-->
<script lang="ts">
  import { getContext } from 'svelte'
  import { ChevronRight, Gauge, Zap } from 'lucide-svelte'
  import Activity from '~icons/fluent/pulse-20-filled'
  import {
    systemTelemetryStore,
    subscribeToTelemetry
  } from '../../stores/systemTelemetry'
  import { islandTooltip } from '../../services/islandTooltip'
  import BentoCard from '../BentoCard.svelte'
  import IconBadge from '../IconBadge.svelte'
  import GameModePage, {
    config as gameModeConfig
  } from '../../pages/GameModePage.svelte'
  import { gameModeFpsStore } from '../../stores/gameModeFps'
  import {
    effectiveLowSpecStore,
    gameModeEnabledStore,
    gamingStateStore,
    pageVisibilityStore,
    tStore,
    type IslandConfig
  } from '../../store'

  const navigate =
    getContext<
      (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
    >('navigate')

  interface Props {
    expanded?: boolean
  }

  let { expanded = false }: Props = $props()

  let telemetry = $derived($systemTelemetryStore)

  $effect(function manageTelemetrySubscription() {
    if (!expanded) return
    const unsubscribe = subscribeToTelemetry()
    return () => {
      unsubscribe()
    }
  })

  let isGamingPageEnabled = $derived($pageVisibilityStore.gamemode !== false)
  let isGamingActive = $derived(
    $gameModeEnabledStore && $gamingStateStore.active
  )
  let liveFps = $derived(
    $gameModeFpsStore.available && $gameModeFpsStore.fps > 0
      ? Math.round($gameModeFpsStore.fps)
      : 0
  )

  function handleCardClick() {
    if (!isGamingPageEnabled) return
    if (typeof navigate === 'function') {
      navigate(GameModePage, gameModeConfig, true)
    }
  }

  const radius = 22
  const circumference = 2 * Math.PI * radius

  let cpuPctRounded = $derived(
    Math.max(0, Math.min(100, Math.round(telemetry.cpuPercent)))
  )
  let ramPctRounded = $derived(
    Math.max(0, Math.min(100, Math.round(telemetry.ramPercent)))
  )
  let gpuPctRounded = $derived(
    Math.max(0, Math.min(100, Math.round(telemetry.gpuPercent)))
  )

  let cpuOffset = $derived(
    circumference - (cpuPctRounded / 100) * circumference
  )
  let ramOffset = $derived(
    circumference - (ramPctRounded / 100) * circumference
  )
  let gpuOffset = $derived(
    circumference - (gpuPctRounded / 100) * circumference
  )

  function getLoadTone(pct: number): 'normal' | 'elevated' | 'high' {
    if (pct >= 85) return 'high'
    if (pct >= 70) return 'elevated'
    return 'normal'
  }
</script>

{#if expanded}
  <BentoCard
    variant="bento"
    class="gaming-glance-card {isGamingPageEnabled ? '' : 'is-disabled'}"
    onclick={isGamingPageEnabled ? handleCardClick : undefined}
  >
    <div class="gaming-glance-header">
      <div class="gaming-glance-title-group">
        <IconBadge icon={Activity} color="surface" size="sm" />
        <span class="gaming-glance-title">
          {isGamingActive && $gamingStateStore.appName
            ? $gamingStateStore.appName
            : $tStore('widgets.system_stats_title')}
        </span>
      </div>
      <div class="gaming-glance-actions">
        {#if isGamingActive && liveFps > 0}
          <span
            class="gaming-fps-badge"
            use:islandTooltip={`${liveFps} FPS`}
          >
            <Gauge size={12} />
            <span>{liveFps}</span>
          </span>
        {:else if isGamingActive}
          <span class="gaming-state-badge">
            <span>{$tStore('gamemode.badge_running')}</span>
          </span>
        {:else if $effectiveLowSpecStore}
          <span
            class="gaming-state-badge low-spec"
            use:islandTooltip={$tStore('gamemode.low_spec_active')}
          >
            <Zap size={12} />
          </span>
        {/if}
        {#if isGamingPageEnabled}
          <ChevronRight size={14} class="glance-nav-chevron" />
        {/if}
      </div>
    </div>

    <div class="gaming-rings-row">
      <div
        class="stat-item"
        use:islandTooltip={{ text: `CPU: ${cpuPctRounded}%` }}
      >
        <div class="ring-container">
          <svg class="ring" width="56" height="56" viewBox="0 0 56 56">
            <circle class="ring-bg" cx="28" cy="28" r={radius} />
            <circle
              class="ring-progress tone-{getLoadTone(cpuPctRounded)}"
              cx="28"
              cy="28"
              r={radius}
              style="stroke-dasharray: {circumference}; stroke-dashoffset: {cpuOffset};"
            />
          </svg>
          <div class="ring-label">
            <span class="value">{cpuPctRounded}%</span>
          </div>
        </div>
        <span class="label">CPU</span>
      </div>

      <div
        class="stat-item"
        use:islandTooltip={{
          text: `RAM: ${telemetry.ramUsedMB} MB / ${telemetry.ramTotalMB} MB (${ramPctRounded}%)`
        }}
      >
        <div class="ring-container">
          <svg class="ring" width="56" height="56" viewBox="0 0 56 56">
            <circle class="ring-bg" cx="28" cy="28" r={radius} />
            <circle
              class="ring-progress tone-{getLoadTone(ramPctRounded)}"
              cx="28"
              cy="28"
              r={radius}
              style="stroke-dasharray: {circumference}; stroke-dashoffset: {ramOffset};"
            />
          </svg>
          <div class="ring-label">
            <span class="value">{ramPctRounded}%</span>
          </div>
        </div>
        <span class="label">RAM</span>
      </div>

      <div
        class="stat-item"
        use:islandTooltip={{ text: `GPU: ${gpuPctRounded}%` }}
      >
        <div class="ring-container">
          <svg class="ring" width="56" height="56" viewBox="0 0 56 56">
            <circle class="ring-bg" cx="28" cy="28" r={radius} />
            <circle
              class="ring-progress tone-{getLoadTone(gpuPctRounded)}"
              cx="28"
              cy="28"
              r={radius}
              style="stroke-dasharray: {circumference}; stroke-dashoffset: {gpuOffset};"
            />
          </svg>
          <div class="ring-label">
            <span class="value">{gpuPctRounded}%</span>
          </div>
        </div>
        <span class="label">GPU</span>
      </div>
    </div>
  </BentoCard>
{/if}

<style src="./styles/GamingGlance.css"></style>
