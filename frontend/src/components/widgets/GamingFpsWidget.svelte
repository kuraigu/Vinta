<!--
  @component GamingFpsWidget
  @description Opt-in Home widget showing live Game Mode FPS, 1% Low, and frametime in tabular numerals.
-->
<script lang="ts">
  import { getContext } from 'svelte'
  import { ChevronRight } from 'lucide-svelte'
  import Gauge from '~icons/fluent/top-speed-20-filled'
  import WidgetFrame from './WidgetFrame.svelte'
  import BentoCard from '../BentoCard.svelte'
  import IconBadge from '../IconBadge.svelte'
  import GameModePage, {
    config as gameModeConfig
  } from '../../pages/GameModePage.svelte'
  import { gameModeFpsStore } from '../../stores/gameModeFps'
  import {
    gameModeEnabledStore,
    gamingStateStore,
    pageVisibilityStore,
    tStore,
    type IslandConfig,
    type WidgetSizePreset
  } from '../../store'

  interface Props {
    size?: WidgetSizePreset
    active?: boolean
    showMenuButton?: boolean
    onreorder?: (sourceId: string, targetId: string) => void
    oncontextmenu?: (e: MouseEvent) => void
  }

  let {
    size = '2x1',
    active = true,
    showMenuButton = false,
    onreorder = undefined,
    oncontextmenu = undefined
  }: Props = $props()

  const navigate =
    getContext<
      (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
    >('navigate')

  let isGamingPageEnabled = $derived($pageVisibilityStore.gamemode !== false)
  let isGamingActive = $derived(
    $gameModeEnabledStore && $gamingStateStore.active
  )
  let fpsState = $derived($gameModeFpsStore)
  let hasLiveFps = $derived(
    isGamingActive && fpsState.available && fpsState.fps > 0
  )
  let fpsValue = $derived(hasLiveFps ? Math.round(fpsState.fps) : 0)
  let onePercentLow = $derived(
    hasLiveFps && fpsState.onePercentLow > 0
      ? Math.round(fpsState.onePercentLow)
      : 0
  )
  let frametimeMs = $derived(
    fpsValue > 0 ? `${(1000 / fpsValue).toFixed(1)} ms` : '--'
  )

  function handleCardClick() {
    if (!isGamingPageEnabled || typeof navigate !== 'function') return
    navigate(GameModePage, gameModeConfig, true)
  }
</script>

<WidgetFrame
  id="gamingFps"
  {size}
  {showMenuButton}
  {onreorder}
  {oncontextmenu}
>
  {#if active}
    <BentoCard
      variant="bento"
      class="optin-widget {isGamingPageEnabled ? 'is-clickable' : ''}"
      onclick={isGamingPageEnabled ? handleCardClick : undefined}
    >
      <div class="optin-header">
        <div class="optin-title-group">
          <IconBadge icon={Gauge} color="surface" size="sm" />
          <span class="optin-title">
            {$tStore('widgets.gaming_fps_title')}
          </span>
        </div>

        <div class="optin-header-actions">
          {#if isGamingActive}
            <span class="optin-badge accent">
              {$gamingStateStore.appName || $tStore('gamemode.badge_running')}
            </span>
          {/if}
          {#if isGamingPageEnabled}
            <ChevronRight size={14} class="optin-nav-chevron" />
          {/if}
        </div>
      </div>

      <div class="optin-body">
        {#if !isGamingActive}
          <div class="fps-idle-state">
            <Gauge width={14} height={14} />
            <span>{$tStore('widgets.gaming_fps_idle')}</span>
          </div>
        {:else}
          <div class="fps-metrics-layout">
            <div class="fps-hero-block">
              <span class="fps-hero-value">
                {hasLiveFps ? fpsValue : '--'}
              </span>
              <span class="fps-hero-unit">
                {$tStore('widgets.gaming_fps_unit')}
              </span>
            </div>

            <div class="fps-sub-metrics">
              <div class="fps-sub-item">
                <span class="fps-sub-label">
                  {$tStore('widgets.gaming_fps_low')}
                </span>
                <span class="fps-sub-value">
                  {onePercentLow > 0 ? onePercentLow : '--'}
                </span>
              </div>
              <div class="fps-sub-item">
                <span class="fps-sub-label">
                  {$tStore('widgets.gaming_fps_frametime')}
                </span>
                <span class="fps-sub-value">{frametimeMs}</span>
              </div>
            </div>
          </div>
        {/if}
      </div>
    </BentoCard>
  {/if}
</WidgetFrame>

<style src="./styles/OptInWidgets.css"></style>
