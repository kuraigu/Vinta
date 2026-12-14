<!--
  @component AlarmsTab
  @description Alarm sound preset, volume, snooze duration, and auto-stop preferences.
-->
<script lang="ts">
  import { AlarmClock, Play, TimerReset, Volume2 } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import CustomSelect from '../../CustomSelect.svelte'
  import SettingItem from '../SettingItem.svelte'
  import SettingSlider from '../SettingSlider.svelte'
  import {
    alarmSoundPresetStore,
    alarmVolumeStore,
    alarmSnoozeMinutesStore,
    alarmMaxRingSecondsStore,
    tStore
  } from '../../../store'
  import {
    previewAlarmSound,
    type AlarmSoundPreset
  } from '../../../services/audioService'

  const alarmSoundOptions: { value: AlarmSoundPreset; label: string }[] =
    $derived([
      { value: 'chime', label: $tStore('settings.notif_sound_chime') },
      { value: 'radar', label: $tStore('settings.notif_sound_radar') },
      { value: 'digital', label: $tStore('settings.notif_sound_digital') },
      { value: 'marimba', label: $tStore('settings.notif_sound_marimba') }
    ])

  const snoozeOptions = $derived([
    { value: '5', label: $tStore('settings.notif_snooze_mins', { count: 5 }) },
    {
      value: '10',
      label: $tStore('settings.notif_snooze_mins', { count: 10 })
    },
    {
      value: '15',
      label: $tStore('settings.notif_snooze_mins', { count: 15 })
    }
  ])

  const autoStopOptions = $derived([
    {
      value: '15',
      label: $tStore('settings.notif_autostop_secs', { count: 15 })
    },
    {
      value: '30',
      label: $tStore('settings.notif_autostop_secs', { count: 30 })
    },
    {
      value: '60',
      label: $tStore('settings.notif_autostop_min_one')
    },
    {
      value: '120',
      label: $tStore('settings.notif_snooze_mins', { count: 2 })
    },
    {
      value: '300',
      label: $tStore('settings.notif_snooze_mins', { count: 5 })
    }
  ])

  let snoozeString = $state(String($alarmSnoozeMinutesStore))
  let autoStopString = $state(String($alarmMaxRingSecondsStore))

  function syncSnooze() {
    const parsed = parseInt(snoozeString, 10)
    if (!Number.isNaN(parsed) && parsed !== $alarmSnoozeMinutesStore) {
      $alarmSnoozeMinutesStore = parsed
    }
  }
  $effect(syncSnooze)

  function syncAutoStop() {
    const parsed = parseInt(autoStopString, 10)
    if (!Number.isNaN(parsed) && parsed !== $alarmMaxRingSecondsStore) {
      $alarmMaxRingSecondsStore = parsed
    }
  }
  $effect(syncAutoStop)

  function handleAuditionAlarmSound() {
    previewAlarmSound($alarmSoundPresetStore, $alarmVolumeStore)
  }
</script>

<div class="setting-group">
  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.notif_alarm_sound_label')}
      description={$tStore('settings.notif_alarm_sound_desc')}
      icon={AlarmClock}
      flexCol={true}
      isDefault={$alarmSoundPresetStore === alarmSoundPresetStore.defaultValue}
      onReset={() => alarmSoundPresetStore.reset()}
    >
      <div class="sound-select-row">
        <div class="sound-select-box">
          <CustomSelect
            options={alarmSoundOptions}
            bind:value={$alarmSoundPresetStore}
            placeholder={$tStore('settings.notif_alarm_sound_label')}
            fullWidth={true}
          />
        </div>
        <button
          type="button"
          class="sound-preview-btn"
          onclick={handleAuditionAlarmSound}
          aria-label={$tStore('settings.notif_alarm_preview_aria')}
        >
          <Play size={12} />
          <span>{$tStore('settings.notif_alarm_test')}</span>
        </button>
      </div>
    </SettingItem>

    <SettingItem
      label={$tStore('settings.notif_alarm_volume_label')}
      description={$tStore('settings.notif_alarm_volume_desc')}
      icon={Volume2}
      flexCol={true}
      isDefault={Math.round($alarmVolumeStore * 100) ===
        Math.round(alarmVolumeStore.defaultValue * 100)}
      onReset={() => alarmVolumeStore.reset()}
    >
      <SettingSlider
        min={10}
        max={100}
        step={5}
        unit="%"
        defaultValue={Math.round(alarmVolumeStore.defaultValue * 100)}
        value={Math.round($alarmVolumeStore * 100)}
        onchange={(val) => ($alarmVolumeStore = val / 100)}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.notif_snooze_label')}
      description={$tStore('settings.notif_snooze_desc')}
      icon={TimerReset}
      isDefault={$alarmSnoozeMinutesStore ===
        alarmSnoozeMinutesStore.defaultValue}
      onReset={() => {
        alarmSnoozeMinutesStore.reset()
        snoozeString = String(alarmSnoozeMinutesStore.defaultValue)
      }}
    >
      <div class="snooze-select-box">
        <CustomSelect
          options={snoozeOptions}
          bind:value={snoozeString}
          placeholder={$tStore('settings.notif_snooze_label')}
        />
      </div>
    </SettingItem>

    <SettingItem
      label={$tStore('settings.notif_autostop_label')}
      description={$tStore('settings.notif_autostop_desc')}
      icon={AlarmClock}
      isDefault={$alarmMaxRingSecondsStore ===
        alarmMaxRingSecondsStore.defaultValue}
      onReset={() => {
        alarmMaxRingSecondsStore.reset()
        autoStopString = String(alarmMaxRingSecondsStore.defaultValue)
      }}
    >
      <div class="snooze-select-box">
        <CustomSelect
          options={autoStopOptions}
          bind:value={autoStopString}
          placeholder={$tStore('settings.notif_autostop_label')}
        />
      </div>
    </SettingItem>
  </BentoCard>
</div>

<style src="../../styles/settings/NotificationsTab.css"></style>
