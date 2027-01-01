<script lang="ts">
  import { currentMinuteStore } from '../../stores/clockStore'
  import { getContext, type Component } from 'svelte'
  import Bell from '~icons/fluent/alert-16-filled'
  import BookOpen from '~icons/fluent/book-open-16-filled'
  import Clock from '~icons/fluent/clock-16-filled'
  import Pause from '~icons/fluent/pause-16-filled'
  import Play from '~icons/fluent/play-16-filled'
  import RotateCcw from '~icons/fluent/arrow-counterclockwise-16-filled'
  import Volume2 from '~icons/fluent/speaker-2-16-filled'
  import VolumeX from '~icons/fluent/speaker-off-16-filled'
  import X from '~icons/fluent/dismiss-16-filled'
  import { islandTooltip } from '../../services/islandTooltip'
  import { tStore, type IslandConfig } from '../../store'
  import {
    dismissRingingAlarm,
    snoozeRingingAlarm,
    timerAppStore
  } from '../../stores/timerApp'
  import {
    dueFlashcardsCount,
    flashcardsStore
  } from '../../stores/flashcardsStore'
  import {
    soundscapeStore,
    toggleSoundscape
  } from '../../services/soundscapeService'
  import { navigateToPageById } from '../../controllers/pageLoader'
  import DiamondPattern from '../../components/patterns/DiamondPattern.svelte'
  import { formatAlarmDisplayTime } from './timerFormatters'

  const navigate = getContext<
    | ((page: Component, config: IslandConfig, expand?: boolean) => void)
    | undefined
  >('navigate')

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

  const focusDeckDueCount = $derived.by(() => {
    const selectedId =
      $timerAppStore.focus.settings.focusDeckId ?? $flashcardsStore.focusDeckId
    if (!selectedId) return $dueFlashcardsCount
    const deck = $flashcardsStore.decks.find((d) => d.id === selectedId)
    if (!deck) return $dueFlashcardsCount
    const now = $currentMinuteStore
    return deck.cards.filter((c) => c.dueAt <= now).length
  })
</script>

{#if $timerAppStore.ringingAlarm}
  <div class="timer-minimal ringing-capsule">
    <DiamondPattern
      align="full"
      size="default"
      rows={5}
      cols={16}
      class="minimal-diamond-bg"
    />
    <div class="minimal-ringing-pulse" aria-hidden="true"></div>

    <div class="minimal-ringing-info">
      <div class="ringing-bell-badge">
        <Bell width={16} height={16} class="bell-shake" aria-hidden="true" />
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
        use:islandTooltip={$tStore('timer.snooze_alarm')}
        aria-label={$tStore('timer.snooze_alarm')}
      >
        <Clock width={16} height={16} aria-hidden="true" />
      </button>
      <button
        class="mini-btn primary ringing-dismiss-btn"
        onclick={(e: MouseEvent) => {
          e.stopPropagation()
          dismissRingingAlarm()
        }}
        use:islandTooltip={$tStore('timer.dismiss_alarm')}
        aria-label={$tStore('timer.dismiss_alarm')}
      >
        <X width={16} height={16} aria-hidden="true" />
      </button>
    </div>
  </div>
{:else}
  <div class="timer-minimal">
    <DiamondPattern
      align="full"
      size="default"
      rows={5}
      cols={16}
      class="minimal-diamond-bg"
    />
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
      {#if activeMinimalMode === 'focus' && focusDeckDueCount > 0}
        <button
          type="button"
          class="mini-review-pill"
          aria-label={$tStore('timer.review_due_cards', {
            count: focusDeckDueCount
          })}
          use:islandTooltip={$tStore('timer.review_due_cards', {
            count: focusDeckDueCount
          })}
          onclick={(e: MouseEvent) => {
            e.stopPropagation()
            if (navigate) {
              navigateToPageById('flashcards', navigate, true)
            }
          }}
        >
          <BookOpen width={16} height={16} aria-hidden="true" />
          <span>{focusDeckDueCount}</span>
        </button>
      {/if}

      {#if activeMinimalMode === 'focus' && $timerAppStore.focus.phase === 'focus'}
        <button
          type="button"
          class="mini-btn"
          class:is-active={$soundscapeStore.isPlaying}
          aria-label={$tStore('timer.toggle_ambience')}
          use:islandTooltip={$tStore('timer.toggle_ambience')}
          onclick={(e: MouseEvent) => {
            e.stopPropagation()
            toggleSoundscape()
          }}
        >
          {#if $soundscapeStore.isPlaying}
            <Volume2 width={16} height={16} aria-hidden="true" />
          {:else}
            <VolumeX width={16} height={16} aria-hidden="true" />
          {/if}
        </button>
      {/if}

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
          <Pause width={16} height={16} aria-hidden="true" />
        {:else}
          <Play width={16} height={16} aria-hidden="true" />
        {/if}
      </button>

      <button
        class="mini-btn"
        onclick={(e: MouseEvent) => {
          e.stopPropagation()
          onMinimalReset()
        }}
      >
        <RotateCcw width={16} height={16} aria-hidden="true" />
      </button>
    </div>
  </div>
{/if}

<style src="../styles/timer/TimerMinimalView.css"></style>
