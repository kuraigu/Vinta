<!--
  @component NotificationsTab
  @description Toast notification preferences. Toggles the floating satellite notification
  pill, configures auto-dismiss durations, and allows testing notification chimes.
-->
<script lang="ts">
  import {
    Bell,
    BellOff,
    Volume2,
    BellRing,
    Trash2,
    AlarmClock,
    Play,
    TimerReset,
    Orbit,
    Shield,
    EyeOff
  } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import SegmentedControl from '../../SegmentedControl.svelte'
  import ToggleSwitch from '../../ToggleSwitch.svelte'
  import SettingItem from '../SettingItem.svelte'
  import SettingSectionHeader from '../SettingSectionHeader.svelte'
  import SettingSlider from '../SettingSlider.svelte'
  import SettingActionButton from '../SettingActionButton.svelte'
  import CustomSelect from '../../CustomSelect.svelte'
  import {
    dndStore,
    followWindowsDndStore,
    notifSoundStore,
    notifVolumeStore,
    notifAutoWakeStore,
    notifSatelliteEnabledStore,
    notifMinimalStyleStore,
    privacyModeStore,
    autoPrivacyModeStore,
    alarmSoundPresetStore,
    alarmVolumeStore,
    alarmSnoozeMinutesStore,
    alarmMaxRingSecondsStore,
    mutedNotifAppsStore,
    mutedNotifAppMetaStore,
    notifData,
    tStore
  } from '../../../store'
  import {
    nativeIconsStore,
    requestNativeAppIcon,
    parseAumid
  } from '../../../services/iconService'
  import {
    previewAlarmSound,
    type AlarmSoundPreset
  } from '../../../services/audioService'

  function resolveMutedAppInfo(appKey: string) {
    const meta = $mutedNotifAppMetaStore[appKey]
    const rawInput = meta?.appName || meta?.aumid || appKey
    const parsed = parseAumid(rawInput)
    const searchApp = (parsed.processName || meta?.appName || '').trim()
    const searchAumid = (meta?.aumid || appKey).trim()
    const iconKey = `${searchApp.toLowerCase()}|${searchAumid.toLowerCase()}`
    const displayName = meta?.name || parsed.displayName || appKey
    return { displayName, searchApp, searchAumid, iconKey }
  }

  $effect(function syncMutedAppIcons() {
    for (const key of $mutedNotifAppsStore) {
      const { searchApp, searchAumid, iconKey } = resolveMutedAppInfo(key)
      if ((searchApp || searchAumid) && !$nativeIconsStore[iconKey]) {
        requestNativeAppIcon(searchApp, searchAumid)
      }
    }
  })

  function unmuteApp(key: string) {
    mutedNotifAppsStore.update((prev) => prev.filter((item) => item !== key))
    mutedNotifAppMetaStore.update((prev) => {
      if (!(key in prev)) return prev
      const next = { ...prev }
      delete next[key]
      return next
    })
  }

  function unmuteAllApps() {
    mutedNotifAppsStore.set([])
    mutedNotifAppMetaStore.set({})
  }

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

  $effect(function syncSnoozeMinutes() {
    const parsed = parseInt(snoozeString, 10)
    if (!isNaN(parsed) && parsed !== $alarmSnoozeMinutesStore) {
      $alarmSnoozeMinutesStore = parsed
    }
  })

  $effect(function syncAutoStopSeconds() {
    const parsed = parseInt(autoStopString, 10)
    if (!isNaN(parsed) && parsed !== $alarmMaxRingSecondsStore) {
      $alarmMaxRingSecondsStore = parsed
    }
  })

  function clearAllNotifications() {
    notifData.set([])
  }

  function handleAuditionAlarmSound() {
    previewAlarmSound($alarmSoundPresetStore, $alarmVolumeStore)
  }
</script>

<div class="setting-group">
  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.notif_dnd_label')}
      icon={Bell}
      isDefault={$dndStore === dndStore.defaultValue}
      onReset={() => dndStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$dndStore}
        ariaLabel={$tStore('settings.notif_dnd_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.notif_follow_windows_dnd_label')}
      description={$tStore('settings.notif_follow_windows_dnd_desc')}
      icon={BellOff}
      isDefault={$followWindowsDndStore === followWindowsDndStore.defaultValue}
      onReset={() => followWindowsDndStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$followWindowsDndStore}
        ariaLabel={$tStore('settings.notif_follow_windows_dnd_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.notif_sound_label')}
      icon={BellRing}
      isDefault={$notifSoundStore === notifSoundStore.defaultValue}
      onReset={() => notifSoundStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$notifSoundStore}
        ariaLabel={$tStore('settings.notif_sound_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.notif_volume_label')}
      description={$tStore('settings.notif_volume_desc')}
      icon={Volume2}
      flexCol={true}
      isDefault={Math.round($notifVolumeStore * 100) ===
        Math.round(notifVolumeStore.defaultValue * 100)}
      onReset={() => notifVolumeStore.reset()}
    >
      <SettingSlider
        min={0}
        max={100}
        step={5}
        unit="%"
        defaultValue={Math.round(notifVolumeStore.defaultValue * 100)}
        value={Math.round($notifVolumeStore * 100)}
        onchange={(val) => ($notifVolumeStore = val / 100)}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.notif_autowake_label')}
      icon={Bell}
      isDefault={$notifAutoWakeStore === notifAutoWakeStore.defaultValue}
      onReset={() => notifAutoWakeStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$notifAutoWakeStore}
        ariaLabel={$tStore('settings.notif_autowake_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.notif_satellite_label')}
      description={$tStore('settings.notif_satellite_desc')}
      icon={Orbit}
      isDefault={$notifSatelliteEnabledStore ===
        notifSatelliteEnabledStore.defaultValue}
      onReset={() => notifSatelliteEnabledStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$notifSatelliteEnabledStore}
        ariaLabel={$tStore('settings.notif_satellite_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.notif_minimal_style_label')}
      description={$tStore('settings.notif_minimal_style_desc')}
      icon={EyeOff}
      flexCol={true}
      isDefault={$notifMinimalStyleStore ===
        notifMinimalStyleStore.defaultValue}
      onReset={() => notifMinimalStyleStore.reset()}
    >
      <SegmentedControl
        fullWidth={true}
        options={[
          { value: 'banner', label: $tStore('settings.notif_minimal_banner') },
          {
            value: 'icon_only',
            label: $tStore('settings.notif_minimal_icon_only')
          }
        ]}
        bind:value={$notifMinimalStyleStore}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.notif_privacy_mode_label')}
      description={$tStore('settings.notif_privacy_mode_desc')}
      icon={Shield}
      isDefault={$privacyModeStore === privacyModeStore.defaultValue}
      onReset={() => privacyModeStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$privacyModeStore}
        ariaLabel={$tStore('settings.notif_privacy_mode_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.notif_auto_privacy_label')}
      description={$tStore('settings.notif_auto_privacy_desc')}
      icon={Shield}
      isDefault={$autoPrivacyModeStore === autoPrivacyModeStore.defaultValue}
      onReset={() => autoPrivacyModeStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$autoPrivacyModeStore}
        ariaLabel={$tStore('settings.notif_auto_privacy_label')}
      />
    </SettingItem>
  </BentoCard>

  <SettingSectionHeader title={$tStore('settings.notif_alarms_section')} />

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

  <SettingItem
    label={$tStore('settings.notif_clear_label')}
    description={$tStore('settings.notif_clear_desc', {
      count: $notifData?.length || 0
    })}
    icon={Trash2}
    flexCol={true}
  >
    <SettingActionButton
      variant="danger"
      fullWidth={true}
      onclick={clearAllNotifications}
    >
      {$tStore('settings.notif_clear_label')}
    </SettingActionButton>
  </SettingItem>

  <SettingSectionHeader title={$tStore('settings.notif_muted_section')}>
    {#snippet actions()}
      {#if $mutedNotifAppsStore.length > 1}
        <button
          type="button"
          class="muted-unmute-all-btn"
          onclick={unmuteAllApps}
        >
          {$tStore('settings.notif_unmute_all')}
        </button>
      {/if}
    {/snippet}
  </SettingSectionHeader>

  <BentoCard variant="group">
    {#if $mutedNotifAppsStore.length === 0}
      <div class="muted-apps-empty">
        <BellOff size={14} aria-hidden="true" />
        <span>{$tStore('settings.notif_muted_empty')}</span>
      </div>
    {:else}
      {#each $mutedNotifAppsStore as appKey (appKey)}
        {@const info = resolveMutedAppInfo(appKey)}
        {@const appIcon = $nativeIconsStore[info.iconKey]}
        {#if appIcon}
          <SettingItem label={info.displayName}>
            {#snippet iconSlot()}
              <img src={appIcon} alt="" class="muted-app-icon" />
            {/snippet}
            <button
              type="button"
              class="muted-unmute-btn"
              onclick={() => unmuteApp(appKey)}
            >
              <Bell size={14} aria-hidden="true" />
              <span>{$tStore('settings.notif_unmute_btn')}</span>
            </button>
          </SettingItem>
        {:else}
          <SettingItem label={info.displayName} icon={BellOff}>
            <button
              type="button"
              class="muted-unmute-btn"
              onclick={() => unmuteApp(appKey)}
            >
              <Bell size={14} aria-hidden="true" />
              <span>{$tStore('settings.notif_unmute_btn')}</span>
            </button>
          </SettingItem>
        {/if}
      {/each}
    {/if}
  </BentoCard>
</div>

<style src="../../styles/settings/NotificationsTab.css"></style>
