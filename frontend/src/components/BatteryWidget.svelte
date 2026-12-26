<!--
  @component BatteryWidget
  @description Minimal vertical battery icon with proportional bottom-to-top fill,
  state styling, and percentage details exposed via tooltip and aria-label.
-->
<script lang="ts">
  import { Zap, Plug, Leaf } from 'lucide-svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import { batteryDataStore } from '../store'

  let battery = $derived($batteryDataStore)

  let clampedPercentage = $derived(
    battery.hasBattery
      ? Math.round(Math.max(0, Math.min(100, battery.percentage)))
      : 0
  )

  let fillRatio = $derived(clampedPercentage / 100)

  let isCharging = $derived(
    battery.hasBattery &&
      (battery.isCharging || battery.state === 'charging')
  )
  let isCritical = $derived(
    battery.hasBattery && !isCharging && clampedPercentage <= 10
  )
  let isLow = $derived(
    battery.hasBattery &&
      !isCharging &&
      clampedPercentage > 10 &&
      clampedPercentage <= 20
  )
  let isSaver = $derived(
    battery.hasBattery && !isCharging && battery.batterySaver
  )

  function formatRemainingTime(seconds: number): string {
    if (seconds <= 0 || seconds >= 86400) return ''
    const hrs = Math.floor(seconds / 3600)
    const mins = Math.floor((seconds % 3600) / 60)
    if (hrs > 0) {
      return `${hrs}h ${mins}m remaining`
    }
    return `${mins}m remaining`
  }

  let remainingTimeStr = $derived(formatRemainingTime(battery.lifeTimeSeconds))

  function getStateLabel(b: typeof battery): string {
    if (!b.hasBattery && b.state === 'desktop') return 'Desktop AC Power'
    if (b.state === 'full') return 'Fully Charged'
    if (b.isCharging || b.state === 'charging') return 'Charging'
    if (b.percentage <= 10) return 'Critical Battery'
    if (b.percentage <= 20) return 'Low Battery'
    if (b.batterySaver) return 'Battery Saver Active'
    return 'On Battery'
  }

  let stateLabel = $derived(getStateLabel(battery))

  let tooltipLabel = $derived(
    !battery.hasBattery
      ? stateLabel
      : `${stateLabel} - ${clampedPercentage}%${remainingTimeStr ? ` (${remainingTimeStr})` : ''}`
  )
</script>

<div
  class="battery-widget-minimal"
  class:charging={isCharging}
  class:saver={isSaver}
  class:low={isLow}
  class:critical={isCritical}
  role="status"
  aria-label={tooltipLabel}
  use:islandTooltip={tooltipLabel}
>
  {#if !battery.hasBattery}
    <Plug size={12} strokeWidth={2.4} class="battery-plug-icon" aria-hidden="true" />
  {:else}
    <span class="battery-vertical-shell" aria-hidden="true">
      <span class="battery-cap"></span>
      <span class="battery-body">
        <span class="battery-fill-track">
          <span
            class="battery-fill"
            style="transform: scaleY({fillRatio});"
          ></span>
        </span>
        {#if isCharging}
          <span class="battery-glyph">
            <!-- vinta-ignore icon-size -->
            <Zap size={7.5} strokeWidth={2.2} fill="currentColor" />
          </span>
        {:else if isSaver}
          <span class="battery-glyph">
            <!-- vinta-ignore icon-size -->
            <Leaf size={7} strokeWidth={2.2} fill="currentColor" />
          </span>
        {/if}
      </span>
    </span>
  {/if}
</div>

<style src="./styles/BatteryWidget.css"></style>
