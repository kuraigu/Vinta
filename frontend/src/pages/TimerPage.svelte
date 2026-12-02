<!--
  @fileoverview Multi-function time management suite.

  Combines an interval countdown timer, millisecond-precision stopwatch with lap logging,
  Pomodoro focus sprint cycles, and scheduled audio reminder alarms.
-->
<svelte:options />

<script module lang="ts">
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 320, h: 42, r: 16 },
    expanded: { w: ISLAND_WIDTH_TIERS.standard, h: 405, r: 28 },
    borderColor: 'var(--vinta-island-border-idle)',
    glowColor: 'var(--vinta-island-glow-idle)'
  }
</script>

<script lang="ts">
  import { onMount } from 'svelte'
  import { Events } from '$lib/events'
  import {
    Hourglass,
    Clock,
    Flame,
    Bell,
    Play,
    Pause,
    RotateCcw,
    SlidersHorizontal,
    Plus,
    X
  } from 'lucide-svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import TimerMinimalView from './timer/TimerMinimalView.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import DotPattern from '../components/patterns/DotPattern.svelte'
  import HorizontalTabSelection, {
    type TabItem
  } from '../components/HorizontalTabSelection.svelte'
  import CountdownTab from '../components/timer/CountdownTab.svelte'
  import StopwatchTab from '../components/timer/StopwatchTab.svelte'
  import FocusTab from '../components/timer/FocusTab.svelte'
  import AlarmsTab from '../components/timer/AlarmsTab.svelte'
  import CustomTimerDrawer from '../components/timer/CustomTimerDrawer.svelte'
  import FocusSettingsDrawer from '../components/timer/FocusSettingsDrawer.svelte'
  import AlarmEditorDrawer from '../components/timer/AlarmEditorDrawer.svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import {
    timerAppStore,
    timeFormatStore,
    tStore,
    setActiveTimerTab,
    toggleCountdown,
    resetCountdown,
    setCountdownDuration,
    toggleStopwatch,
    resetStopwatch,
    toggleFocus,
    resetFocus,
    addAlarm,
    updateAlarm,
    dismissRingingAlarm,
    snoozeRingingAlarm,
    type TimerAppTab,
    type AlarmItem,
    type AlarmRepeat
  } from '../store'

  let { expanded = false }: { expanded?: boolean } = $props()

  let isSettingsOpen = $state(false)
  let isCustomDrawerOpen = $state(false)
  let isNewAlarmOpen = $state(false)
  let editingAlarmId = $state<string | null>(null)
  let defaultCreateTime = $state('16:00')

  Events.On('devtest-open-new-alarm', (ev: any) => {
    const payload = ev?.data?.[0] ?? ev?.data ?? ev
    openCreateAlarm(payload?.time || '16:00')
  })

  /**
   * Checks whether user settings or locale use 24-hour time formatting.
   *
   * @returns True if 24-hour clock is active.
   */
  function computeIs24H(): boolean {
    return $timeFormatStore === '24h'
  }
  let is24H = $derived.by(computeIs24H)

  import {
    formatDigitalTime,
    formatStopwatchDigits,
    formatAlarmDisplayTime,
    formatTriggeredTime,
    formatAlarmRepeatBadge as formatAlarmRepeat
  } from './timer/timerFormatters'

  function formatAlarmRepeatBadge(alarm: AlarmItem): string {
    return formatAlarmRepeat(alarm, $tStore)
  }

  function computeActiveMinimalMode() {
    const s = $timerAppStore
    if (s.timer.isRunning) return 'timer'
    if (s.stopwatch.isRunning) return 'stopwatch'
    if (s.focus.isRunning) return 'focus'
    return s.activeTab === 'alarms' ? 'timer' : s.activeTab
  }
  let activeMinimalMode = $derived.by(computeActiveMinimalMode)

  function computeMinimalModeLabel() {
    if (activeMinimalMode === 'timer') return $tStore('timer.countdown_tab')
    if (activeMinimalMode === 'stopwatch') return $tStore('timer.stopwatch_tab')
    if ($timerAppStore.focus.phase === 'focus')
      return $tStore('timer.focus_tab')
    if ($timerAppStore.focus.phase === 'shortBreak')
      return $tStore('timer.break')
    return $tStore('timer.rest')
  }
  let minimalModeLabel = $derived.by(computeMinimalModeLabel)

  function computeMinimalDigits() {
    const s = $timerAppStore
    if (activeMinimalMode === 'timer') {
      return formatDigitalTime(s.timer.remainingSeconds)
    }
    if (activeMinimalMode === 'stopwatch') {
      const sw = formatStopwatchDigits(s.stopwatch.elapsedMs)
      return `${sw.main}${sw.frac}`
    }
    return formatDigitalTime(s.focus.timeRemaining)
  }
  let minimalTimeDigits = $derived.by(computeMinimalDigits)

  function computeIsMinimalActiveRunning() {
    const s = $timerAppStore
    if (activeMinimalMode === 'timer') return s.timer.isRunning
    if (activeMinimalMode === 'stopwatch') return s.stopwatch.isRunning
    return s.focus.isRunning
  }
  let isMinimalActiveRunning = $derived.by(computeIsMinimalActiveRunning)

  /**
   * Toggles active countdown, stopwatch, or focus timer depending on active mode in minimal pill.
   */
  function handleMinimalToggle(): void {
    if (activeMinimalMode === 'timer') {
      toggleCountdown()
    } else if (activeMinimalMode === 'stopwatch') {
      toggleStopwatch()
    } else {
      toggleFocus()
    }
  }

  /**
   * Resets active countdown, stopwatch, or focus timer depending on active mode in minimal pill.
   */
  function handleMinimalReset(): void {
    if (activeMinimalMode === 'timer') {
      resetCountdown()
    } else if (activeMinimalMode === 'stopwatch') {
      resetStopwatch()
    } else {
      resetFocus()
    }
  }

  /**
   * Switches the active timer tab (countdown, stopwatch, focus, alarms).
   *
   * @param tab - Target tab identifier.
   */
  function handleTabSelect(tab: TimerAppTab): void {
    setActiveTimerTab(tab)
  }

  let timerTabs: TabItem<TimerAppTab>[] = $derived([
    {
      id: 'timer',
      label: $tStore('timer.countdown_tab'),
      icon: Hourglass
    },
    {
      id: 'stopwatch',
      label: $tStore('timer.stopwatch_tab'),
      icon: Clock
    },
    {
      id: 'focus',
      label: $tStore('timer.focus_tab'),
      icon: Flame
    },
    {
      id: 'alarms',
      label: $tStore('timer.alarms_tab'),
      icon: Bell
    }
  ])

  let editingAlarm = $derived(
    editingAlarmId
      ? $timerAppStore.alarms.find((a) => a.id === editingAlarmId)
      : null
  )

  /**
   * Opens the new alarm creation modal drawer.
   */
  function openCreateAlarm(initialTime?: string): void {
    editingAlarmId = null
    if (initialTime) {
      defaultCreateTime = initialTime
    }
    isNewAlarmOpen = true
  }

  /**
   * Opens the alarm editor modal populated with existing alarm properties.
   *
   * @param alarm - Alarm item record to edit.
   */
  function startEditAlarm(alarm: AlarmItem): void {
    editingAlarmId = alarm.id
    isNewAlarmOpen = true
  }

  /**
   * Closes active alarm modal drawer without saving changes.
   */
  function cancelAlarmForm(): void {
    editingAlarmId = null
    isNewAlarmOpen = false
  }

  /**
   * Commits created or modified alarm properties to the alarms store.
   *
   * @param payload - Alarm time, label, repeat schedule, and days array.
   */
  function handleSaveAlarm(payload: {
    time: string
    label: string
    repeat: AlarmRepeat
    days: number[]
  }): void {
    if (editingAlarmId) {
      updateAlarm(editingAlarmId, payload)
      editingAlarmId = null
    } else {
      addAlarm(payload.time, payload.label, payload.repeat, payload.days)
    }
    isNewAlarmOpen = false
  }

  /**
   * Applies a custom countdown duration from the custom timer drawer.
   *
   * @param totalSecs - Chosen duration in seconds.
   */
  function handleApplyCustomDuration(totalSecs: number): void {
    setCountdownDuration(totalSecs)
    isCustomDrawerOpen = false
  }

  function handleMinimizeEffect(): void {
    if (!expanded) {
      isSettingsOpen = false
      isCustomDrawerOpen = false
      isNewAlarmOpen = false
      editingAlarmId = null
    }
  }
  $effect(handleMinimizeEffect)

  /**
   * Handles Spacebar shortcut to toggle Play/Pause on the active timer/stopwatch/focus tab.
   *
   * @param e - Window keyboard event.
   */
  function handleTimerWindowKeyDown(e: KeyboardEvent): void {
    if (!expanded || isCustomDrawerOpen || isSettingsOpen || isNewAlarmOpen) {
      return
    }
    const target = e.target as HTMLElement | null
    if (
      target &&
      (target.tagName === 'INPUT' ||
        target.tagName === 'TEXTAREA' ||
        target.isContentEditable)
    ) {
      return
    }
    if (e.code === 'Space') {
      const tab = $timerAppStore.activeTab
      if (tab === 'timer') {
        e.preventDefault()
        toggleCountdown()
      } else if (tab === 'stopwatch') {
        e.preventDefault()
        toggleStopwatch()
      } else if (tab === 'focus') {
        e.preventDefault()
        toggleFocus()
      }
    }
  }
</script>

<svelte:window onkeydown={handleTimerWindowKeyDown} />

<div
  data-vinta="timer-page"
  class="timer-page"
  class:minimal-mode={!expanded}
  class:expanded-mode={expanded}
>
  <IslandPage {expanded}>
    {#snippet minimal()}
      <TimerMinimalView
        {is24H}
        {activeMinimalMode}
        {minimalModeLabel}
        {minimalTimeDigits}
        {isMinimalActiveRunning}
        onMinimalToggle={handleMinimalToggle}
        onMinimalReset={handleMinimalReset}
      />
    {/snippet}

    {#snippet expandedContent()}
      <div class="timer-expanded">
        <DotPattern
          variant="corner-tr"
          class="expanded-dots-bg {$timerAppStore.activeTab === 'timer'
            ? 'mode-timer'
            : $timerAppStore.activeTab === 'stopwatch'
              ? 'mode-stopwatch'
              : $timerAppStore.activeTab === 'focus' &&
                  $timerAppStore.focus.phase === 'focus'
                ? 'mode-focus'
                : $timerAppStore.activeTab === 'focus'
                  ? 'mode-break'
                  : ''}"
        />

        <PageHeader>
          {#snippet center()}
            <HorizontalTabSelection
              tabs={timerTabs}
              value={$timerAppStore.activeTab}
              onchange={handleTabSelect}
              ariaLabel={$tStore('timer.title')}
            />
          {/snippet}

          {#snippet actions()}
            {#if $timerAppStore.activeTab === 'focus'}
              <button
                class="header-tool-btn"
                class:active={isSettingsOpen}
                onclick={() => {
                  isSettingsOpen = !isSettingsOpen
                }}
                use:islandTooltip={'Pomodoro settings'}
                aria-label="Pomodoro settings"
              >
                <SlidersHorizontal size={14} />
              </button>
            {:else if $timerAppStore.activeTab === 'alarms'}
              <button
                class="header-tool-btn"
                data-action="create-alarm"
                class:active={isNewAlarmOpen}
                onclick={() => {
                  if (isNewAlarmOpen) {
                    cancelAlarmForm()
                  } else {
                    openCreateAlarm()
                  }
                }}
                use:islandTooltip={$tStore('timer.new_alarm')}
                aria-label={$tStore('timer.new_alarm')}
              >
                <Plus size={16} />
              </button>
            {:else}
              <div class="header-spacer" aria-hidden="true"></div>
            {/if}
          {/snippet}
        </PageHeader>

        {#if $timerAppStore.ringingAlarm}
          <div class="expanded-ringing-banner">
            <div class="ringing-banner-glow" aria-hidden="true"></div>
            <div class="ringing-banner-left">
              <div class="banner-bell-badge">
                <Bell size={16} class="bell-shake" />
              </div>
              <div class="banner-info-group">
                <div class="banner-title-row">
                  <span class="banner-alarm-title">
                    {$timerAppStore.ringingAlarm.label || 'Alarm Reminder'}
                  </span>
                  <span class="banner-alarm-time">
                    {formatAlarmDisplayTime(
                      $timerAppStore.ringingAlarm.time,
                      is24H
                    )}
                  </span>
                </div>
                <span class="banner-alarm-meta">
                  Scheduled for {formatAlarmDisplayTime(
                    $timerAppStore.ringingAlarm.time,
                    is24H
                  )} (Triggered at {formatTriggeredTime(
                    $timerAppStore.ringingAlarm.triggeredAt,
                    is24H
                  )}) • {formatAlarmRepeatBadge(
                    $timerAppStore.ringingAlarm as unknown as AlarmItem
                  )}
                </span>
              </div>
            </div>

            <div class="banner-actions">
              <button
                class="banner-action-btn snooze"
                onclick={() => snoozeRingingAlarm()}
              >
                <Clock size={12} />
                <span>{$tStore('timer.snooze')}</span>
              </button>
              <button
                class="banner-action-btn stop"
                onclick={dismissRingingAlarm}
              >
                <X size={12} />
                <span>{$tStore('timer.dismiss')}</span>
              </button>
            </div>
          </div>
        {/if}

        {#key $timerAppStore.activeTab}
          <div class="timer-tab-transition">
            {#if $timerAppStore.activeTab === 'timer'}
              <CountdownTab onOpenCustom={() => (isCustomDrawerOpen = true)} />
            {:else if $timerAppStore.activeTab === 'stopwatch'}
              <StopwatchTab />
            {:else if $timerAppStore.activeTab === 'focus'}
              <FocusTab />
            {:else if $timerAppStore.activeTab === 'alarms'}
              <AlarmsTab
                {is24H}
                onStartEdit={startEditAlarm}
                onOpenCreate={openCreateAlarm}
              />
            {/if}
          </div>
        {/key}

        <CustomTimerDrawer
          isOpen={isCustomDrawerOpen}
          initialTotalSeconds={$timerAppStore.timer.totalDurationSeconds}
          onClose={() => (isCustomDrawerOpen = false)}
          onApply={handleApplyCustomDuration}
        />

        <FocusSettingsDrawer
          isOpen={isSettingsOpen}
          onClose={() => (isSettingsOpen = false)}
        />

        <AlarmEditorDrawer
          isOpen={isNewAlarmOpen}
          isEditing={Boolean(editingAlarmId)}
          initialTime={editingAlarm?.time || defaultCreateTime || '16:00'}
          initialLabel={editingAlarm?.label || ''}
          initialRepeat={editingAlarm?.repeat || 'once'}
          initialDays={editingAlarm?.days || [1, 2, 3, 4, 5]}
          onSave={handleSaveAlarm}
          onCancel={cancelAlarmForm}
        />
      </div>
    {/snippet}
  </IslandPage>
</div>

<style src="./styles/TimerPage.css"></style>
