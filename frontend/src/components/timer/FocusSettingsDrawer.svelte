<!--
  @component FocusSettingsDrawer
  @description Slide-over drawer for customizing Pomodoro focus session intervals
  (focus duration, short break duration, long break duration, and target cycles).
-->
<script lang="ts">
  import { Minus, Plus } from 'lucide-svelte'
  import DrawerPanel from '../DrawerPanel.svelte'
  import ScrollView from '../ScrollView.svelte'
  import ToggleSwitch from '../ToggleSwitch.svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import { timerAppStore, tStore, updateFocusSettings } from '../../store'

  interface Props {
    isOpen: boolean
    onClose: () => void
  }

  let { isOpen, onClose }: Props = $props()
</script>

{#if isOpen}
  <DrawerPanel
    title="Pomodoro Settings"
    variant="overlay"
    closeTooltip="Close settings"
    {onClose}
  >
    <ScrollView class="drawer-content" enableSwipe={false}>
      <div class="focus-presets-row">
        <button
          type="button"
          class="focus-preset-chip"
          class:active={$timerAppStore.focus.settings.focusDuration === 25 &&
            $timerAppStore.focus.settings.shortBreakDuration === 5}
          onclick={() =>
            updateFocusSettings({
              focusDuration: 25,
              shortBreakDuration: 5
            })}
          use:islandTooltip={'25m focus / 5m break'}
        >
          {$tStore('timer.preset_pomodoro')}
        </button>
        <button
          type="button"
          class="focus-preset-chip"
          class:active={$timerAppStore.focus.settings.focusDuration === 45 &&
            $timerAppStore.focus.settings.shortBreakDuration === 15}
          onclick={() =>
            updateFocusSettings({
              focusDuration: 45,
              shortBreakDuration: 15
            })}
          use:islandTooltip={'45m focus / 15m break'}
        >
          45 / 15m
        </button>
        <button
          type="button"
          class="focus-preset-chip"
          class:active={$timerAppStore.focus.settings.focusDuration === 50 &&
            $timerAppStore.focus.settings.shortBreakDuration === 10}
          onclick={() =>
            updateFocusSettings({
              focusDuration: 50,
              shortBreakDuration: 10
            })}
          use:islandTooltip={'50m focus / 10m break'}
        >
          50 / 10m
        </button>
      </div>

      <div class="drawer-row">
        <span class="drawer-row-label">Pomodoro Length</span>
        <div class="drawer-stepper">
          <button
            type="button"
            class="stepper-btn"
            aria-label="Decrease pomodoro length"
            onclick={() =>
              updateFocusSettings({
                focusDuration: Math.max(
                  1,
                  $timerAppStore.focus.settings.focusDuration - 5
                )
              })}
          >
            <Minus size={14} />
          </button>
          <span class="stepper-value">
            {$timerAppStore.focus.settings.focusDuration}m
          </span>
          <button
            type="button"
            class="stepper-btn"
            aria-label="Increase pomodoro length"
            onclick={() =>
              updateFocusSettings({
                focusDuration: Math.min(
                  90,
                  $timerAppStore.focus.settings.focusDuration + 5
                )
              })}
          >
            <Plus size={14} />
          </button>
        </div>
      </div>

      <div class="drawer-row">
        <span class="drawer-row-label">Short Break</span>
        <div class="drawer-stepper">
          <button
            type="button"
            class="stepper-btn"
            aria-label="Decrease short break"
            onclick={() =>
              updateFocusSettings({
                shortBreakDuration: Math.max(
                  1,
                  $timerAppStore.focus.settings.shortBreakDuration - 1
                )
              })}
          >
            <Minus size={14} />
          </button>
          <span class="stepper-value">
            {$timerAppStore.focus.settings.shortBreakDuration}m
          </span>
          <button
            type="button"
            class="stepper-btn"
            aria-label="Increase short break"
            onclick={() =>
              updateFocusSettings({
                shortBreakDuration: Math.min(
                  30,
                  $timerAppStore.focus.settings.shortBreakDuration + 1
                )
              })}
          >
            <Plus size={14} />
          </button>
        </div>
      </div>

      <div class="drawer-row">
        <span class="drawer-row-label">Long Break</span>
        <div class="drawer-stepper">
          <button
            type="button"
            class="stepper-btn"
            aria-label="Decrease long break"
            onclick={() =>
              updateFocusSettings({
                longBreakDuration: Math.max(
                  1,
                  $timerAppStore.focus.settings.longBreakDuration - 5
                )
              })}
          >
            <Minus size={14} />
          </button>
          <span class="stepper-value">
            {$timerAppStore.focus.settings.longBreakDuration}m
          </span>
          <button
            type="button"
            class="stepper-btn"
            aria-label="Increase long break"
            onclick={() =>
              updateFocusSettings({
                longBreakDuration: Math.min(
                  60,
                  $timerAppStore.focus.settings.longBreakDuration + 5
                )
              })}
          >
            <Plus size={14} />
          </button>
        </div>
      </div>

      <div class="drawer-row">
        <span class="drawer-row-label">Long Break Cycle</span>
        <div class="drawer-stepper">
          <button
            type="button"
            class="stepper-btn"
            aria-label="Decrease long break cycle"
            onclick={() =>
              updateFocusSettings({
                longBreakInterval: Math.max(
                  2,
                  $timerAppStore.focus.settings.longBreakInterval - 1
                )
              })}
          >
            <Minus size={14} />
          </button>
          <span class="stepper-value">
            {$timerAppStore.focus.settings.longBreakInterval}
          </span>
          <button
            type="button"
            class="stepper-btn"
            aria-label="Increase long break cycle"
            onclick={() =>
              updateFocusSettings({
                longBreakInterval: Math.min(
                  10,
                  $timerAppStore.focus.settings.longBreakInterval + 1
                )
              })}
          >
            <Plus size={14} />
          </button>
        </div>
      </div>

      <div class="drawer-row">
        <span class="drawer-row-label">Sound Chimes</span>
        <ToggleSwitch
          checked={$timerAppStore.focus.settings.soundEnabled}
          ariaLabel="Sound Chimes"
          onchange={(checked) => updateFocusSettings({ soundEnabled: checked })}
        />
      </div>

      <div class="drawer-row">
        <span class="drawer-row-label">Auto-start Breaks</span>
        <ToggleSwitch
          checked={$timerAppStore.focus.settings.autoStartBreaks}
          ariaLabel="Auto-start Breaks"
          onchange={(checked) =>
            updateFocusSettings({ autoStartBreaks: checked })}
        />
      </div>

      <div class="drawer-row">
        <span class="drawer-row-label">Auto-start Pomodoro</span>
        <ToggleSwitch
          checked={$timerAppStore.focus.settings.autoStartFocus}
          ariaLabel="Auto-start Pomodoro"
          onchange={(checked) =>
            updateFocusSettings({ autoStartFocus: checked })}
        />
      </div>
    </ScrollView>
  </DrawerPanel>
{/if}
