<script lang="ts" module>
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 10, h: 10, r: 5 },
    expanded: { w: ISLAND_WIDTH_TIERS.standard, h: 400, r: 28 },
    borderColor: 'var(--vinta-border)',
    glowColor: 'transparent'
  }

  let cachedBrightnessSupported: boolean | null = null
  let cachedBrightnessLevel = 75
</script>

<script lang="ts">
  /**
   * @fileoverview Phone-style Action Center with quick-toggle tiles and tactile pill sliders.
   */
  import { onMount } from 'svelte'
  import { Call } from '@wailsio/runtime'
  import WifiFilled from '~icons/fluent/wifi-1-20-filled'
  import WifiOffFilled from '~icons/fluent/wifi-off-20-filled'
  import BluetoothFilled from '~icons/fluent/bluetooth-20-filled'
  import BluetoothOffFilled from '~icons/fluent/bluetooth-disabled-20-filled'
  import AirplaneFilled from '~icons/fluent/airplane-20-filled'
  import BatteryFilled from '~icons/fluent/battery-5-20-filled'
  import LeafFilled from '~icons/fluent/leaf-two-20-filled'
  import PlugFilled from '~icons/fluent/plug-connected-20-filled'
  import FlashFilled from '~icons/fluent/flash-20-filled'
  import AlertFilled from '~icons/fluent/alert-20-filled'
  import AlertOffFilled from '~icons/fluent/alert-off-20-filled'
  import CameraFilled from '~icons/fluent/camera-20-filled'
  import CropFilled from '~icons/fluent/crop-20-filled'
  import VideoFilled from '~icons/fluent/video-20-filled'
  import BrightnessFilled from '~icons/fluent/brightness-high-16-filled'
  import Speaker1Filled from '~icons/fluent/speaker-1-16-filled'
  import Speaker2Filled from '~icons/fluent/speaker-2-16-filled'
  import SpeakerMuteFilled from '~icons/fluent/speaker-mute-16-filled'
  import PageHeader from '../components/PageHeader.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import {
    recordingStateStore,
    toggleScreenRecording,
    triggerFullScreenshot,
    triggerRegionScreenshot
  } from '../stores/captureStore'
  import {
    masterMuteStore,
    masterVolumeStore,
    refreshMasterAudioState,
    setMasterVolume,
    toggleMasterMute
  } from '../stores/audioMixer'
  import {
    batteryDataStore,
    dndStore,
    effectiveDndStore,
    effectiveLowSpecStore,
    lowSpecModeStore,
    tStore,
    wirelessDataStore,
    type BatteryData,
    type WirelessData
  } from '../store'
  import {
    GetBatteryStatus,
    GetWirelessStatus,
    OpenWindowsSettings,
    SetAirplaneMode,
    SetBatterySaver,
    SetBluetoothEnabled,
    SetWifiEnabled
  } from '../../bindings/Vinta/backend/app.js'

  let wireless = $derived($wirelessDataStore)
  let battery = $derived($batteryDataStore)
  let masterVol = $derived($masterVolumeStore)
  let masterMuted = $derived($masterMuteStore)

  let brightnessSupported = $state(cachedBrightnessSupported ?? false)
  let brightnessLevel = $state(cachedBrightnessLevel)
  let brightnessTimer: ReturnType<typeof setTimeout> | null = null

  async function refreshWireless() {
    if (typeof GetWirelessStatus === 'function') {
      try {
        const status = await GetWirelessStatus()
        if (status) {
          wirelessDataStore.set(status as unknown as WirelessData)
        }
      } catch {
        // Ignore status query error
      }
    }
  }

  async function refreshBattery() {
    if (typeof GetBatteryStatus === 'function') {
      try {
        const status = await GetBatteryStatus()
        if (status) {
          batteryDataStore.set(status as unknown as BatteryData)
        }
      } catch {
        // Ignore status query error
      }
    }
  }

  async function refreshBrightness() {
    try {
      const res = (await Call.ByName(
        'Vinta/backend.App.GetDisplayBrightness'
      )) as { supported?: boolean; level?: number } | null
      if (res && res.supported) {
        const nextLevel = Math.max(
          0,
          Math.min(100, Math.round(res.level ?? 0))
        )
        cachedBrightnessSupported = true
        cachedBrightnessLevel = nextLevel
        brightnessSupported = true
        brightnessLevel = nextLevel
      } else {
        cachedBrightnessSupported = false
        brightnessSupported = false
      }
    } catch {
      if (cachedBrightnessSupported === null) {
        cachedBrightnessSupported = false
      }
      brightnessSupported = cachedBrightnessSupported
    }
  }

  onMount(() => {
    void refreshMasterAudioState()
    void refreshBrightness()
    return () => {
      if (brightnessTimer) clearTimeout(brightnessTimer)
    }
  })

  async function toggleWifi() {
    if (wireless.airplaneMode) return
    const next = !wireless.wifiEnabled
    wirelessDataStore.update((w) => ({
      ...w,
      wifiEnabled: next,
      airplaneMode: next ? false : w.airplaneMode,
      wifiConnected: next ? w.wifiConnected : false
    }))
    if (typeof SetWifiEnabled === 'function') {
      await SetWifiEnabled(next).catch(() => {})
      setTimeout(refreshWireless, 600)
    }
  }

  async function toggleBluetooth() {
    if (!wireless.hasBluetooth || wireless.airplaneMode) return
    const next = !wireless.bluetoothEnabled
    wirelessDataStore.update((w) => ({
      ...w,
      bluetoothEnabled: next,
      airplaneMode: next ? false : w.airplaneMode,
      bluetoothConnected: next ? w.bluetoothConnected : false
    }))
    if (typeof SetBluetoothEnabled === 'function') {
      await SetBluetoothEnabled(next).catch(() => {})
      setTimeout(refreshWireless, 600)
    }
  }

  async function toggleAirplaneMode() {
    const next = !wireless.airplaneMode
    wirelessDataStore.update((w) => ({
      ...w,
      airplaneMode: next,
      wifiEnabled: next ? false : true,
      bluetoothEnabled: next ? false : w.bluetoothEnabled,
      wifiConnected: next ? false : w.wifiConnected
    }))
    if (typeof SetAirplaneMode === 'function') {
      await SetAirplaneMode(next).catch(() => {})
      setTimeout(refreshWireless, 600)
    }
  }

  async function toggleBatterySaver() {
    if (!battery.hasBattery) return
    const next = !battery.batterySaver
    batteryDataStore.update((b) => ({
      ...b,
      batterySaver: next
    }))
    if (typeof SetBatterySaver === 'function') {
      await SetBatterySaver(next).catch(() => {})
      setTimeout(refreshBattery, 600)
    }
  }

  function toggleDnd() {
    dndStore.update((v) => !v)
  }

  function toggleLowSpec() {
    lowSpecModeStore.update((v) => !v)
  }

  function openSystemDialog(target: string, e: MouseEvent) {
    e.preventDefault()
    e.stopPropagation()
    if (typeof OpenWindowsSettings === 'function') {
      OpenWindowsSettings(target).catch(() => {})
    }
  }

  function handleBrightnessInput(e: Event) {
    const next = Math.max(
      0,
      Math.min(100, Math.round(Number((e.target as HTMLInputElement).value)))
    )
    brightnessLevel = next
    cachedBrightnessLevel = next
    if (brightnessTimer) clearTimeout(brightnessTimer)
    brightnessTimer = setTimeout(() => {
      void Call.ByName('Vinta/backend.App.SetDisplayBrightness', next).catch(
        () => {}
      )
    }, 200)
  }

  function handleVolumeInput(e: Event) {
    const next = Math.max(
      0,
      Math.min(100, Math.round(Number((e.target as HTMLInputElement).value)))
    )
    void setMasterVolume(next)
  }

  let isWifiActive = $derived(wireless.wifiEnabled && !wireless.airplaneMode)
  let isBtActive = $derived(
    wireless.hasBluetooth && wireless.bluetoothEnabled && !wireless.airplaneMode
  )
  let isSaverActive = $derived(battery.hasBattery && battery.batterySaver)

  let wifiSubtitle = $derived.by(() => {
    if (wireless.airplaneMode) return $tStore('action_center.airplane_mode')
    if (!wireless.wifiEnabled) return $tStore('common.off')
    if (wireless.wifiConnected) {
      return wireless.wifiSsid
        ? `${wireless.wifiSsid} (${wireless.wifiSignal}%)`
        : `${$tStore('common.connected')} (${wireless.wifiSignal}%)`
    }
    return $tStore('action_center.disconnected')
  })

  let btSubtitle = $derived.by(() => {
    if (!wireless.hasBluetooth) return $tStore('action_center.no_bluetooth')
    if (wireless.airplaneMode) return $tStore('action_center.airplane_mode')
    if (!wireless.bluetoothEnabled) return $tStore('common.off')
    if (wireless.bluetoothConnected) {
      const base =
        wireless.bluetoothDeviceName || $tStore('common.connected')
      return wireless.bluetoothBattery !== undefined
        ? `${base} (${wireless.bluetoothBattery}%)`
        : base
    }
    return $tStore('action_center.ready_to_connect')
  })

  let batterySubtitle = $derived.by(() => {
    if (!battery.hasBattery) return $tStore('action_center.desktop_ac')
    if (battery.isCharging) {
      return $tStore('action_center.charging', { percent: battery.percentage })
    }
    if (battery.state === 'full') return $tStore('action_center.fully_charged')
    return `${battery.percentage}%`
  })
</script>

<div data-vinta="action-center-page" class="action-center-page">
  <ScrollView class="action-scroll">
    <PageHeader title={$tStore('action_center.title')} />

    <div class="cc-tiles-grid">
      <!-- Wi-Fi -->
      <button
        type="button"
        class="cc-tile"
        class:is-active={isWifiActive}
        disabled={wireless.airplaneMode}
        onclick={toggleWifi}
        oncontextmenu={(e) => openSystemDialog('ms-settings:network-wifi', e)}
        use:islandTooltip={{
          text: $tStore('action_center.open_network'),
          position: 'top'
        }}
      >
        <div class="cc-tile-icon">
          {#if isWifiActive}
            <WifiFilled width={20} height={20} />
          {:else}
            <WifiOffFilled width={20} height={20} />
          {/if}
        </div>
        <div class="cc-tile-copy">
          <span class="cc-tile-title">{$tStore('action_center.wifi')}</span>
          <span class="cc-tile-sub">{wifiSubtitle}</span>
        </div>
      </button>

      <!-- Bluetooth -->
      <button
        type="button"
        class="cc-tile"
        class:is-active={isBtActive}
        disabled={!wireless.hasBluetooth || wireless.airplaneMode}
        onclick={toggleBluetooth}
        oncontextmenu={(e) => openSystemDialog('ms-settings:bluetooth', e)}
        use:islandTooltip={{
          text: $tStore('action_center.open_bluetooth'),
          position: 'top'
        }}
      >
        <div class="cc-tile-icon">
          {#if isBtActive}
            <BluetoothFilled width={20} height={20} />
          {:else}
            <BluetoothOffFilled width={20} height={20} />
          {/if}
        </div>
        <div class="cc-tile-copy">
          <span class="cc-tile-title">{$tStore('action_center.bluetooth')}</span>
          <span class="cc-tile-sub">{btSubtitle}</span>
        </div>
      </button>

      <!-- Airplane Mode -->
      <button
        type="button"
        class="cc-tile"
        class:is-active={wireless.airplaneMode}
        onclick={toggleAirplaneMode}
        oncontextmenu={(e) =>
          openSystemDialog('ms-settings:network-airplanemode', e)}
        use:islandTooltip={{
          text: $tStore('action_center.open_airplane'),
          position: 'top'
        }}
      >
        <div class="cc-tile-icon">
          <AirplaneFilled width={20} height={20} />
        </div>
        <div class="cc-tile-copy">
          <span class="cc-tile-title">
            {$tStore('action_center.airplane_mode')}
          </span>
          <span class="cc-tile-sub">
            {wireless.airplaneMode
              ? $tStore('action_center.radios_disabled')
              : $tStore('common.off')}
          </span>
        </div>
      </button>

      <!-- Battery Saver -->
      <button
        type="button"
        class="cc-tile"
        class:is-active={isSaverActive}
        disabled={!battery.hasBattery}
        onclick={toggleBatterySaver}
        oncontextmenu={(e) => openSystemDialog('ms-settings:powersleep', e)}
        use:islandTooltip={{
          text: $tStore('action_center.open_power'),
          position: 'top'
        }}
      >
        <div class="cc-tile-icon">
          {#if !battery.hasBattery}
            <PlugFilled width={20} height={20} />
          {:else if battery.isCharging}
            <FlashFilled width={20} height={20} />
          {:else if battery.batterySaver}
            <LeafFilled width={20} height={20} />
          {:else}
            <BatteryFilled width={20} height={20} />
          {/if}
        </div>
        <div class="cc-tile-copy">
          <span class="cc-tile-title">
            {$tStore('action_center.battery_saver')}
          </span>
          <span class="cc-tile-sub">{batterySubtitle}</span>
        </div>
      </button>

      <!-- Do Not Disturb -->
      <button
        type="button"
        class="cc-tile"
        class:is-active={$effectiveDndStore}
        aria-pressed={$effectiveDndStore}
        onclick={toggleDnd}
      >
        <div class="cc-tile-icon">
          {#if $effectiveDndStore}
            <AlertOffFilled width={20} height={20} />
          {:else}
            <AlertFilled width={20} height={20} />
          {/if}
        </div>
        <div class="cc-tile-copy">
          <span class="cc-tile-title">{$tStore('action_center.dnd')}</span>
          <span class="cc-tile-sub">
            {$effectiveDndStore ? $tStore('common.on') : $tStore('common.off')}
          </span>
        </div>
      </button>

      <!-- Low Spec Mode -->
      <button
        type="button"
        class="cc-tile"
        class:is-active={$effectiveLowSpecStore}
        aria-pressed={$effectiveLowSpecStore}
        onclick={toggleLowSpec}
      >
        <div class="cc-tile-icon">
          <FlashFilled width={20} height={20} />
        </div>
        <div class="cc-tile-copy">
          <span class="cc-tile-title">{$tStore('gamemode.badge_low_spec')}</span>
          <span class="cc-tile-sub">
            {$effectiveLowSpecStore
              ? $tStore('common.on')
              : $tStore('common.off')}
          </span>
        </div>
      </button>

      <!-- Fullscreen Snip -->
      <button
        type="button"
        class="cc-tile"
        onclick={() => void triggerFullScreenshot()}
        use:islandTooltip={{
          text: $tStore('capture.full_snip_desc'),
          position: 'top'
        }}
      >
        <div class="cc-tile-icon">
          <CameraFilled width={20} height={20} />
        </div>
        <div class="cc-tile-copy">
          <span class="cc-tile-title">{$tStore('capture.full_snip')}</span>
          <span class="cc-tile-sub">{$tStore('capture.monitor_sub')}</span>
        </div>
      </button>

      <!-- Region Snip -->
      <button
        type="button"
        class="cc-tile"
        onclick={() => void triggerRegionScreenshot()}
        use:islandTooltip={{
          text: $tStore('capture.region_snip_desc'),
          position: 'top'
        }}
      >
        <div class="cc-tile-icon">
          <CropFilled width={20} height={20} />
        </div>
        <div class="cc-tile-copy">
          <span class="cc-tile-title">{$tStore('capture.region_snip')}</span>
          <span class="cc-tile-sub">{$tStore('capture.area_sub')}</span>
        </div>
      </button>

      <!-- Screen Recording Indicator -->
      <button
        type="button"
        class="cc-tile"
        class:is-active={$recordingStateStore.active}
        aria-pressed={$recordingStateStore.active}
        onclick={() => void toggleScreenRecording()}
      >
        <div class="cc-tile-icon">
          <VideoFilled width={20} height={20} />
        </div>
        <div class="cc-tile-copy">
          <span class="cc-tile-title">{$tStore('capture.record')}</span>
          <span class="cc-tile-sub">
            {$recordingStateStore.active
              ? $tStore('capture.recording')
              : $tStore('common.off')}
          </span>
        </div>
      </button>
    </div>

    <div class="cc-sliders">
      {#if brightnessSupported}
        <div class="cc-pill-slider">
          <div class="cc-slider-icon" aria-hidden="true">
            <BrightnessFilled width={16} height={16} />
          </div>
          <div class="cc-slider-track">
            <div
              class="cc-slider-fill"
              style="transform: scaleX({brightnessLevel / 100});"
            ></div>
            <input
              type="range"
              min="0"
              max="100"
              step="1"
              value={brightnessLevel}
              aria-label={$tStore('action_center.brightness')}
              class="cc-slider-input"
              oninput={handleBrightnessInput}
            />
          </div>
          <span class="cc-slider-pct">{brightnessLevel}%</span>
        </div>
      {/if}

      <div class="cc-pill-slider">
        <button
          type="button"
          class="cc-slider-icon-btn"
          class:is-muted={masterMuted}
          aria-label={$tStore('action_center.volume')}
          onclick={() => void toggleMasterMute()}
        >
          {#if masterMuted || masterVol === 0}
            <SpeakerMuteFilled width={16} height={16} />
          {:else if masterVol < 50}
            <Speaker1Filled width={16} height={16} />
          {:else}
            <Speaker2Filled width={16} height={16} />
          {/if}
        </button>
        <div class="cc-slider-track">
          <div
            class="cc-slider-fill"
            class:is-muted={masterMuted}
            style="transform: scaleX({masterMuted ? 0 : masterVol / 100});"
          ></div>
          <input
            type="range"
            min="0"
            max="100"
            step="1"
            value={masterMuted ? 0 : masterVol}
            aria-label={$tStore('action_center.volume')}
            class="cc-slider-input"
            oninput={handleVolumeInput}
          />
        </div>
        <span class="cc-slider-pct">{masterMuted ? 0 : masterVol}%</span>
      </div>
    </div>
  </ScrollView>
</div>

<style src="./styles/ActionCenterPage.css"></style>
