<!--
  @component FocusSettingsDrawer
  @description Slide-over drawer for customizing Pomodoro focus session intervals
  (focus duration, short break duration, long break duration, and target cycles).
-->
<script lang="ts">
  import Minus from '~icons/fluent/subtract-16-filled'
  import Plus from '~icons/fluent/add-16-filled'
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
    title={$tStore('timer.pomodoro_settings')}
    variant="overlay"
    closeTooltip={$tStore('common.close')}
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
          use:islandTooltip={{
            text: $tStore('timer.preset_tooltip', { focus: 25, break: 5 })
          }}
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
          use:islandTooltip={{
            text: $tStore('timer.preset_tooltip', { focus: 45, break: 15 })
          }}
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
          use:islandTooltip={{
            text: $tStore('timer.preset_tooltip', { focus: 50, break: 10 })
          }}
        >
          50 / 10m
        </button>
      </div>

      <div class="drawer-row">
        <span class="drawer-row-label">
          {$tStore('timer.pomodoro_length')}
        </span>
        <div class="drawer-stepper">
          <button
            type="button"
            class="stepper-btn"
            aria-label={`${$tStore('common.decrease')} ${$tStore('timer.pomodoro_length')}`}
            onclick={() =>
              updateFocusSettings({
                focusDuration: Math.max(
                  1,
                  $timerAppStore.focus.settings.focusDuration - 5
                )
              })}
          >
            <Minus width={16} height={16} aria-hidden="true" />
          </button>
          <span class="stepper-value">
            {$timerAppStore.focus.settings.focusDuration}m
          </span>
          <button
            type="button"
            class="stepper-btn"
            aria-label={`${$tStore('common.increase')} ${$tStore('timer.pomodoro_length')}`}
            onclick={() =>
              updateFocusSettings({
                focusDuration: Math.min(
                  90,
                  $timerAppStore.focus.settings.focusDuration + 5
                )
              })}
          >
            <Plus width={16} height={16} aria-hidden="true" />
          </button>
        </div>
      </div>

      <div class="drawer-row">
        <span class="drawer-row-label">{$tStore('timer.short_break')}</span>
        <div class="drawer-stepper">
          <button
            type="button"
            class="stepper-btn"
            aria-label={`${$tStore('common.decrease')} ${$tStore('timer.short_break')}`}
            onclick={() =>
              updateFocusSettings({
                shortBreakDuration: Math.max(
                  1,
                  $timerAppStore.focus.settings.shortBreakDuration - 1
                )
              })}
          >
            <Minus width={16} height={16} aria-hidden="true" />
          </button>
          <span class="stepper-value">
            {$timerAppStore.focus.settings.shortBreakDuration}m
          </span>
          <button
            type="button"
            class="stepper-btn"
            aria-label={`${$tStore('common.increase')} ${$tStore('timer.short_break')}`}
            onclick={() =>
              updateFocusSettings({
                shortBreakDuration: Math.min(
                  30,
                  $timerAppStore.focus.settings.shortBreakDuration + 1
                )
              })}
          >
            <Plus width={16} height={16} aria-hidden="true" />
          </button>
        </div>
      </div>

      <div class="drawer-row">
        <span class="drawer-row-label">{$tStore('timer.long_break')}</span>
        <div class="drawer-stepper">
          <button
            type="button"
            class="stepper-btn"
            aria-label={`${$tStore('common.decrease')} ${$tStore('timer.long_break')}`}
            onclick={() =>
              updateFocusSettings({
                longBreakDuration: Math.max(
                  1,
                  $timerAppStore.focus.settings.longBreakDuration - 5
                )
              })}
          >
            <Minus width={16} height={16} aria-hidden="true" />
          </button>
          <span class="stepper-value">
            {$timerAppStore.focus.settings.longBreakDuration}m
          </span>
          <button
            type="button"
            class="stepper-btn"
            aria-label={`${$tStore('common.increase')} ${$tStore('timer.long_break')}`}
            onclick={() =>
              updateFocusSettings({
                longBreakDuration: Math.min(
                  60,
                  $timerAppStore.focus.settings.longBreakDuration + 5
                )
              })}
          >
            <Plus width={16} height={16} aria-hidden="true" />
          </button>
        </div>
      </div>

      <div class="drawer-row">
        <span class="drawer-row-label">
          {$tStore('timer.long_break_cycle')}
        </span>
        <div class="drawer-stepper">
          <button
            type="button"
            class="stepper-btn"
            aria-label={`${$tStore('common.decrease')} ${$tStore('timer.long_break_cycle')}`}
            onclick={() =>
              updateFocusSettings({
                longBreakInterval: Math.max(
                  2,
                  $timerAppStore.focus.settings.longBreakInterval - 1
                )
              })}
          >
            <Minus width={16} height={16} aria-hidden="true" />
          </button>
          <span class="stepper-value">
            {$timerAppStore.focus.settings.longBreakInterval}
          </span>
          <button
            type="button"
            class="stepper-btn"
            aria-label={`${$tStore('common.increase')} ${$tStore('timer.long_break_cycle')}`}
            onclick={() =>
              updateFocusSettings({
                longBreakInterval: Math.min(
                  10,
                  $timerAppStore.focus.settings.longBreakInterval + 1
                )
              })}
          >
            <Plus width={16} height={16} aria-hidden="true" />
          </button>
        </div>
      </div>

      <div class="drawer-row">
        <span class="drawer-row-label">{$tStore('timer.sound_chimes')}</span>
        <ToggleSwitch
          checked={$timerAppStore.focus.settings.soundEnabled}
          ariaLabel={$tStore('timer.sound_chimes')}
          onchange={(checked) => updateFocusSettings({ soundEnabled: checked })}
        />
      </div>

      <div class="drawer-row">
        <span class="drawer-row-label">
          {$tStore('timer.auto_start_breaks')}
        </span>
        <ToggleSwitch
          checked={$timerAppStore.focus.settings.autoStartBreaks}
          ariaLabel={$tStore('timer.auto_start_breaks')}
          onchange={(checked) =>
            updateFocusSettings({ autoStartBreaks: checked })}
        />
      </div>

      <div class="drawer-row">
        <span class="drawer-row-label">
          {$tStore('timer.auto_start_pomodoro')}
        </span>
        <ToggleSwitch
          checked={$timerAppStore.focus.settings.autoStartFocus}
          ariaLabel={$tStore('timer.auto_start_pomodoro')}
          onchange={(checked) =>
            updateFocusSettings({ autoStartFocus: checked })}
        />
      </div>
    </ScrollView>
  </DrawerPanel>
{/if}
