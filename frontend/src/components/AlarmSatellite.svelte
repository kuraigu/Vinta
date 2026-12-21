<!--
  @component AlarmSatellite
  @description Floating alarm ringing satellite anchored below the expanded island
  so ringing alarms do not take over the workspace while the user works.
-->
<script lang="ts">
  import { Bell, Clock, X } from 'lucide-svelte'
  import SatelliteHost from './SatelliteHost.svelte'
  import DiamondPattern from './patterns/DiamondPattern.svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import { satellitesStore } from '../stores/satellites'
  import {
    dismissRingingAlarm,
    snoozeRingingAlarm,
    timerAppStore
  } from '../stores/timerApp'
  import {
    gameModeEnabledStore,
    gameModeSuppressTimersStore,
    gamingStateStore,
    tStore,
    timeFormatStore
  } from '../store'
  import { formatAlarmDisplayTime } from '../pages/timer/timerFormatters'

  interface Props {
    active?: boolean
    onmouseenter?: () => void
    onmouseleave?: () => void
  }

  let { active = true, onmouseenter, onmouseleave }: Props = $props()

  const alarm = $derived($timerAppStore.ringingAlarm)
  const is24H = $derived($timeFormatStore === '24h')
  const isSuppressedByGameMode = $derived(
    $gameModeEnabledStore &&
      $gamingStateStore.active &&
      $gameModeSuppressTimersStore
  )
  const isVisible = $derived(active && Boolean(alarm) && !isSuppressedByGameMode)

  const bottomOffsetY = $derived.by(() => {
    let offset = 0
    const captureSat = $satellitesStore['capture-preview']
    if (captureSat?.active && captureSat.anchor === 'bottom') {
      offset += captureSat.height + 10
    }
    const omniSat = $satellitesStore['omni-search']
    if (omniSat?.active && omniSat.anchor === 'bottom') {
      offset += omniSat.height + 10
    }
    return offset
  })
</script>

<SatelliteHost
  id="alarm-ringing"
  anchor="bottom"
  width={320}
  height={46}
  radius={16}
  gap={10}
  offsetY={bottomOffsetY}
  border={false}
  active={isVisible}
  {onmouseenter}
  {onmouseleave}
>
  {#if alarm}
    <div
      class="alarm-satellite-shell"
      role="alertdialog"
      aria-label={alarm.label || $tStore('timer.alarm_default_label')}
    >
      <DiamondPattern
        align="full"
        size="default"
        rows={5}
        cols={16}
        class="alarm-sat-diamond-bg"
      />
      <div class="alarm-sat-pulse" aria-hidden="true"></div>

      <div class="alarm-satellite-left">
        <div class="alarm-satellite-bell" aria-hidden="true">
          <Bell size={14} class="bell-shake" />
        </div>
        <div class="alarm-satellite-info">
          <span class="alarm-satellite-title">
            {alarm.label || $tStore('timer.alarm_default_label')}
          </span>
          <span class="alarm-satellite-time">
            {formatAlarmDisplayTime(alarm.time, is24H)}
          </span>
        </div>
      </div>

      <div class="alarm-satellite-actions">
        <button
          type="button"
          class="alarm-satellite-btn snooze"
          use:islandTooltip={$tStore('timer.snooze')}
          aria-label={$tStore('timer.snooze')}
          onclick={(e) => {
            e.stopPropagation()
            snoozeRingingAlarm()
          }}
        >
          <Clock size={14} />
        </button>
        <button
          type="button"
          class="alarm-satellite-btn stop"
          use:islandTooltip={$tStore('timer.dismiss')}
          aria-label={$tStore('timer.dismiss')}
          onclick={(e) => {
            e.stopPropagation()
            dismissRingingAlarm()
          }}
        >
          <X size={14} />
        </button>
      </div>
    </div>
  {/if}
</SatelliteHost>

<style src="./styles/AlarmSatellite.css"></style>
