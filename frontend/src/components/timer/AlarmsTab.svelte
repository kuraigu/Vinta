<!--
  @component AlarmsTab
  @description Scheduled alarms manager. Lists active and inactive alarms with toggle switches,
  repeat day indicators, and buttons to create or edit alarms.
-->
<script lang="ts">
  import { Bell, Pencil, Trash2 } from 'lucide-svelte'
  import ScrollView from '../ScrollView.svelte'
  import EmptyState from '../EmptyState.svelte'
  import ToggleSwitch from '../ToggleSwitch.svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import {
    timerAppStore,
    toggleAlarm,
    deleteAlarm,
    tStore,
    type AlarmItem
  } from '../../store'

  interface Props {
    is24H: boolean
    onStartEdit: (alarm: AlarmItem) => void
    onOpenCreate: () => void
  }

  let { is24H, onStartEdit, onOpenCreate }: Props = $props()

  const DAY_SHORT_KEYS = [
    'timer.day_sun_short',
    'timer.day_mon_short',
    'timer.day_tue_short',
    'timer.day_wed_short',
    'timer.day_thu_short',
    'timer.day_fri_short',
    'timer.day_sat_short'
  ] as const

  function formatAlarmDisplayTime(timeStr: string, use24H: boolean): string {
    if (!timeStr) return ''
    const [hStr, mStr] = timeStr.split(':')
    const h24 = parseInt(hStr, 10) || 0
    const m = (mStr || '00').padStart(2, '0')

    if (use24H) {
      return `${h24.toString().padStart(2, '0')}:${m}`
    }

    const h12 = h24 % 12 || 12
    const ampm = h24 >= 12 ? 'PM' : 'AM'
    return `${h12}:${m} ${ampm}`
  }
</script>

<div class="tab-panel alarms-panel">
  <div class="alarms-list-container">
    {#if $timerAppStore.alarms.length === 0}
      <EmptyState
        icon={Bell}
        title={$tStore('timer.no_alarms_title')}
        description={$tStore('timer.no_alarms_desc')}
        actionLabel={$tStore('timer.add_alarm')}
        onAction={onOpenCreate}
      />
    {:else}
      <ScrollView class="alarms-scroll-view">
        {#each $timerAppStore.alarms as alarm (alarm.id)}
          <div class="alarm-item-card" class:disabled={!alarm.enabled}>
            <button
              type="button"
              class="alarm-item-info"
              onclick={() => onStartEdit(alarm)}
              use:islandTooltip={$tStore('timer.edit_alarm')}
            >
              <div class="alarm-time-row">
                <span class="alarm-item-time">
                  {formatAlarmDisplayTime(alarm.time, is24H)}
                </span>
                {#if alarm.repeat === 'once'}
                  <span class="alarm-repeat-badge">
                    {$tStore('timer.once')}
                  </span>
                {:else if alarm.repeat === 'daily'}
                  <span class="alarm-repeat-badge">
                    {$tStore('timer.every_day')}
                  </span>
                {:else if alarm.repeat === 'weekdays'}
                  <div class="alarm-days-circles">
                    {#each [1, 2, 3, 4, 5] as d (d)}
                      <span class="alarm-day-circle">
                        {$tStore(DAY_SHORT_KEYS[d])}
                      </span>
                    {/each}
                  </div>
                {:else if alarm.repeat === 'custom' && alarm.days && alarm.days.length > 0}
                  <div class="alarm-days-circles">
                    {#each [...alarm.days].sort((a, b) => a - b) as d (d)}
                      <span class="alarm-day-circle">
                        {$tStore(DAY_SHORT_KEYS[d])}
                      </span>
                    {/each}
                  </div>
                {:else}
                  <span class="alarm-repeat-badge">
                    {$tStore('timer.custom')}
                  </span>
                {/if}
              </div>
              <span class="alarm-item-label">
                {alarm.label || $tStore('timer.alarm_default_label')}
              </span>
            </button>

            <div class="alarm-item-actions">
              <button
                type="button"
                class="alarm-action-btn"
                onclick={() => onStartEdit(alarm)}
                use:islandTooltip={$tStore('timer.edit_alarm')}
                aria-label={$tStore('timer.edit_alarm')}
              >
                <Pencil size={14} />
              </button>

              <ToggleSwitch
                checked={alarm.enabled}
                ariaLabel={alarm.label || $tStore('timer.alarm_default_label')}
                onchange={() => toggleAlarm(alarm.id)}
              />

              <button
                type="button"
                class="alarm-delete-btn"
                onclick={() => deleteAlarm(alarm.id)}
                use:islandTooltip={$tStore('common.delete')}
                aria-label={$tStore('common.delete')}
              >
                <Trash2 size={14} />
              </button>
            </div>
          </div>
        {/each}
      </ScrollView>
    {/if}
  </div>
</div>

<style src="../styles/timer/AlarmsTab.css"></style>
