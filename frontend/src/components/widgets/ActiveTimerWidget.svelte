<!--
  @component ActiveTimerWidget
  @description Opt-in Home widget for live countdown control, quick presets, and next alarm badge.
-->
<script lang="ts">
  import { currentMinuteStore } from '../../stores/clockStore'
  import { getContext } from 'svelte'
  import {
    Bell,
    ChevronRight,
    Pause,
    Play,
    RotateCcw
  } from 'lucide-svelte'
  import Hourglass from '~icons/fluent/timer-20-filled'
  import WidgetFrame from './WidgetFrame.svelte'
  import BentoCard from '../BentoCard.svelte'
  import IconBadge from '../IconBadge.svelte'
  import TimerPage, {
    config as timerConfig
  } from '../../pages/TimerPage.svelte'
  import { formatDigitalTime } from '../../pages/timer/timerFormatters'
  import {
    formatTimeBySetting,
    resetCountdown,
    setCountdownDuration,
    startCountdown,
    timerAppStore,
    toggleCountdown,
    type AlarmItem
  } from '../../stores/timerApp'
  import { islandTooltip } from '../../services/islandTooltip'
  import {
    pageVisibilityStore,
    timeFormatStore,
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

  const PRESETS = [
    { label: '5m', seconds: 300 },
    { label: '15m', seconds: 900 },
    { label: '25m', seconds: 1500 }
  ] as const

  let timerState = $derived($timerAppStore.timer)
  let is24H = $derived($timeFormatStore === '24h')
  let canOpenPage = $derived($pageVisibilityStore.timer !== false)

  let formattedDigits = $derived(
    formatDigitalTime(timerState.remainingSeconds)
  )
  let isIdle = $derived(
    !timerState.isRunning &&
      (timerState.remainingSeconds === 0 ||
        timerState.remainingSeconds === timerState.totalDurationSeconds)
  )

  function computeNextEnabledAlarm(alarms: AlarmItem[], nowMs: number): AlarmItem | null {
    const enabled = alarms.filter((a) => a.enabled && a.time)
    if (enabled.length === 0) return null
    const now = new Date(nowMs)
    const nowMins = now.getHours() * 60 + now.getMinutes()
    let best: AlarmItem | null = null
    let bestDelta = Infinity

    for (const alarm of enabled) {
      const [hStr, mStr] = alarm.time.split(':')
      const h = parseInt(hStr, 10)
      const m = parseInt(mStr, 10)
      if (Number.isNaN(h) || Number.isNaN(m)) continue
      const mins = h * 60 + m
      let delta = mins - nowMins
      if (delta <= 0) delta += 24 * 60
      if (delta < bestDelta) {
        bestDelta = delta
        best = alarm
      }
    }
    return best
  }

  let nextAlarm = $derived(computeNextEnabledAlarm($timerAppStore.alarms, $currentMinuteStore))
  let nextAlarmFormatted = $derived(
    nextAlarm ? formatTimeBySetting(nextAlarm.time, is24H) : ''
  )
  let nextAlarmLabel = $derived.by(() => {
    if (!nextAlarmFormatted) return ''
    const raw = $tStore('widgets.active_timer_next_alarm', {
      time: nextAlarmFormatted
    })
    return raw.includes(nextAlarmFormatted)
      ? raw
      : `${raw} ${nextAlarmFormatted}`
  })

  function handlePresetClick(seconds: number) {
    setCountdownDuration(seconds)
    startCountdown()
  }

  function handleOpenTimer() {
    if (!canOpenPage || typeof navigate !== 'function') return
    navigate(TimerPage, timerConfig, true)
  }
</script>

<WidgetFrame
  id="activeTimer"
  {size}
  {showMenuButton}
  {onreorder}
  {oncontextmenu}
>
  {#if active}
    <BentoCard variant="bento" class="optin-widget">
      <div class="optin-header">
        <button
          type="button"
          class="optin-title-btn"
          disabled={!canOpenPage}
          onclick={handleOpenTimer}
        >
          <IconBadge icon={Hourglass} color="surface" size="sm" />
          <span class="optin-title">
            {$tStore('widgets.active_timer_title')}
          </span>
          {#if canOpenPage}
            <ChevronRight size={14} class="optin-nav-chevron" />
          {/if}
        </button>

        {#if nextAlarm}
          <span
            class="optin-badge accent"
            use:islandTooltip={{ text: nextAlarmLabel }}
          >
            <Bell size={12} />
            <span>{nextAlarmFormatted}</span>
          </span>
        {/if}
      </div>

      <div class="optin-body">
        <div class="timer-widget-main">
          <div class="timer-digits-group">
            <span class="timer-digits" class:is-running={timerState.isRunning}>
              {formattedDigits}
            </span>
            {#if isIdle}
              <span class="timer-idle-label">
                {$tStore('widgets.active_timer_idle')}
              </span>
            {/if}
          </div>

          <div class="timer-controls no-swipe no-drag">
            <button
              type="button"
              class="timer-primary-btn"
              aria-label={timerState.isRunning
                ? $tStore('common.pause')
                : $tStore('common.resume')}
              use:islandTooltip={{
                text: timerState.isRunning
                  ? $tStore('common.pause')
                  : $tStore('common.resume')
              }}
              onclick={() => toggleCountdown()}
            >
              {#if timerState.isRunning}
                <Pause size={14} />
              {:else}
                <Play size={14} />
              {/if}
            </button>
            <button
              type="button"
              class="optin-icon-btn"
              aria-label={$tStore('common.reset')}
              use:islandTooltip={{ text: $tStore('common.reset') }}
              onclick={() => resetCountdown()}
            >
              <RotateCcw size={14} />
            </button>
          </div>
        </div>

        <div class="timer-presets-row no-swipe no-drag">
          {#each PRESETS as preset (preset.seconds)}
            <button
              type="button"
              class="timer-preset-chip"
              class:is-selected={timerState.totalDurationSeconds ===
                preset.seconds}
              onclick={() => handlePresetClick(preset.seconds)}
            >
              {preset.label}
            </button>
          {/each}
        </div>
      </div>
    </BentoCard>
  {/if}
</WidgetFrame>

<style src="./styles/OptInWidgets.css"></style>
