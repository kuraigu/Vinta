<script lang="ts">
  import { Bell, Clock, Pause, Play, RotateCcw, X } from 'lucide-svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import {
    dismissRingingAlarm,
    snoozeRingingAlarm,
    timerAppStore
  } from '../../stores/timerApp'
  import { formatAlarmDisplayTime } from './timerFormatters'

  interface Props {
    is24H: boolean
    activeMinimalMode: 'focus' | 'timer' | 'stopwatch'
    minimalModeLabel: string
    minimalTimeDigits: string
    isMinimalActiveRunning: boolean
    onMinimalToggle: () => void
    onMinimalReset: () => void
  }

  let {
    is24H,
    activeMinimalMode,
    minimalModeLabel,
    minimalTimeDigits,
    isMinimalActiveRunning,
    onMinimalToggle,
    onMinimalReset
  }: Props = $props()
</script>

{#if $timerAppStore.ringingAlarm}
  <div class="timer-minimal ringing-capsule">
    <div class="minimal-ringing-pulse" aria-hidden="true"></div>

    <div class="minimal-ringing-info">
      <div class="ringing-bell-badge">
        <Bell size={14} class="bell-shake" />
      </div>
      <div class="ringing-text-col">
        <span class="ringing-alarm-name">
          {$timerAppStore.ringingAlarm.label || 'Alarm Reminder'}
        </span>
        <span class="ringing-alarm-digits">
          {formatAlarmDisplayTime($timerAppStore.ringingAlarm.time, is24H)}
        </span>
      </div>
    </div>

    <div class="minimal-actions">
      <button
        class="mini-btn ringing-snooze-btn"
        onclick={(e: MouseEvent) => {
          e.stopPropagation()
          snoozeRingingAlarm()
        }}
        use:islandTooltip={'Snooze alarm'}
        aria-label="Snooze alarm"
      >
        <Clock size={12} />
      </button>
      <button
        class="mini-btn primary ringing-dismiss-btn"
        onclick={(e: MouseEvent) => {
          e.stopPropagation()
          dismissRingingAlarm()
        }}
        use:islandTooltip={'Dismiss alarm'}
        aria-label="Dismiss alarm"
      >
        <X size={14} />
      </button>
    </div>
  </div>
{:else}
  <div class="timer-minimal">
    <div class="minimal-info-trigger">
      <span class="minimal-mode-label">{minimalModeLabel}</span>

      <div class="minimal-center-group">
        <span class="minimal-digits">{minimalTimeDigits}</span>

        {#if activeMinimalMode === 'focus'}
          <div class="minimal-cycle-dots">
            {#each Array($timerAppStore.focus.settings.longBreakInterval) as _, idx (idx)}
              <span
                class="cycle-dot"
                class:active={idx < $timerAppStore.focus.currentCycle}
              ></span>
            {/each}
          </div>
        {/if}
      </div>
    </div>

    <div class="minimal-actions">
      <button
        class="mini-btn primary"
        class:phase-focus={activeMinimalMode === 'focus' &&
          $timerAppStore.focus.phase === 'focus'}
        class:phase-break={activeMinimalMode === 'focus' &&
          $timerAppStore.focus.phase !== 'focus'}
        class:phase-stopwatch={activeMinimalMode === 'stopwatch'}
        onclick={(e: MouseEvent) => {
          e.stopPropagation()
          onMinimalToggle()
        }}
      >
        {#if isMinimalActiveRunning}
          <Pause size={14} />
        {:else}
          <Play size={14} />
        {/if}
      </button>

      <button
        class="mini-btn"
        onclick={(e: MouseEvent) => {
          e.stopPropagation()
          onMinimalReset()
        }}
      >
        <RotateCcw size={12} />
      </button>
    </div>
  </div>
{/if}

<style src="../styles/timer/TimerMinimalView.css"></style>
