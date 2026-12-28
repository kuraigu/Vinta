<!--
  @component ActionCenterGlance
  @description Minimized glance preview showing active quick-toggle states (Wi-Fi, Bluetooth,
  battery, volume) when the island is collapsed.
-->
<script lang="ts">
  import { getContext } from 'svelte'
  import WifiFilled from '~icons/fluent/wifi-1-20-filled'
  import WifiOffFilled from '~icons/fluent/wifi-off-20-filled'
  import BluetoothFilled from '~icons/fluent/bluetooth-20-filled'
  import BluetoothOffFilled from '~icons/fluent/bluetooth-disabled-20-filled'
  import AirplaneFilled from '~icons/fluent/airplane-20-filled'
  import LeafFilled from '~icons/fluent/leaf-two-20-filled'
  import BatteryFilled from '~icons/fluent/battery-5-20-filled'
  import AlertFilled from '~icons/fluent/alert-20-filled'
  import AlertOffFilled from '~icons/fluent/alert-off-20-filled'
  import FlashFilled from '~icons/fluent/flash-20-filled'
  import ChevronRightFilled from '~icons/fluent/chevron-right-16-filled'
  import ToggleRight from '~icons/fluent/toggle-right-20-filled'
  import {
    wirelessDataStore,
    batteryDataStore,
    dndStore,
    effectiveDndStore,
    effectiveLowSpecStore,
    lowSpecModeStore,
    pageVisibilityStore,
    tStore,
    type WirelessData,
    type BatteryData,
    type IslandConfig
  } from '../../store'
  import ActionCenterPage, {
    config as actionCenterConfig
  } from '../../pages/ActionCenterPage.svelte'
  import {
    SetWifiEnabled,
    SetBluetoothEnabled,
    SetAirplaneMode,
    SetBatterySaver,
    GetWirelessStatus,
    GetBatteryStatus
  } from '../../../bindings/Vinta/backend/app.js'
  import { islandTooltip } from '../../services/islandTooltip'
  import BentoCard from '../BentoCard.svelte'
  import IconBadge from '../IconBadge.svelte'

  const navigate =
    getContext<
      (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
    >('navigate')

  let isActionCenterEnabled = $derived(
    $pageVisibilityStore.actioncenter !== false
  )

  function handleOpenActionCenter() {
    if (!isActionCenterEnabled) return
    if (typeof navigate === 'function') {
      navigate(ActionCenterPage, actionCenterConfig, true)
    }
  }

  let wireless = $derived($wirelessDataStore)
  let battery = $derived($batteryDataStore)

  async function refreshWireless() {
    if (typeof GetWirelessStatus === 'function') {
      try {
        const status = await GetWirelessStatus()
        if (status) {
          wirelessDataStore.set(status as unknown as WirelessData)
        }
      } catch {}
    }
  }

  async function refreshBattery() {
    if (typeof GetBatteryStatus === 'function') {
      try {
        const status = await GetBatteryStatus()
        if (status) {
          batteryDataStore.set(status as unknown as BatteryData)
        }
      } catch {}
    }
  }

  async function handleToggleWifi(e: MouseEvent) {
    e.stopPropagation()
    const next = !wireless.wifiEnabled
    wirelessDataStore.update((w) => ({
      ...w,
      wifiEnabled: next,
      airplaneMode: next ? false : w.airplaneMode,
      wifiConnected: next ? w.wifiConnected : false
    }))
    if (typeof SetWifiEnabled === 'function') {
      try {
        await SetWifiEnabled(next)
        setTimeout(refreshWireless, 600)
      } catch {}
    }
  }

  async function handleToggleBluetooth(e: MouseEvent) {
    e.stopPropagation()
    if (!wireless.hasBluetooth) return
    const next = !wireless.bluetoothEnabled
    wirelessDataStore.update((w) => ({
      ...w,
      bluetoothEnabled: next,
      airplaneMode: next ? false : w.airplaneMode,
      bluetoothConnected: next ? w.bluetoothConnected : false
    }))
    if (typeof SetBluetoothEnabled === 'function') {
      try {
        await SetBluetoothEnabled(next)
        setTimeout(refreshWireless, 600)
      } catch {}
    }
  }

  async function handleToggleAirplane(e: MouseEvent) {
    e.stopPropagation()
    const next = !wireless.airplaneMode
    wirelessDataStore.update((w) => ({
      ...w,
      airplaneMode: next,
      wifiEnabled: next ? false : true,
      bluetoothEnabled: next ? false : w.bluetoothEnabled,
      wifiConnected: next ? false : w.wifiConnected
    }))
    if (typeof SetAirplaneMode === 'function') {
      try {
        await SetAirplaneMode(next)
        setTimeout(refreshWireless, 600)
      } catch {}
    }
  }

  async function handleToggleSaver(e: MouseEvent) {
    e.stopPropagation()
    if (!battery.hasBattery) return
    const next = !battery.batterySaver
    batteryDataStore.update((b) => ({
      ...b,
      batterySaver: next
    }))
    if (typeof SetBatterySaver === 'function') {
      try {
        await SetBatterySaver(next)
        setTimeout(refreshBattery, 600)
      } catch {}
    }
  }

  function handleToggleDnd(e: MouseEvent) {
    e.stopPropagation()
    dndStore.update((v) => !v)
  }

  function handleToggleLowSpec(e: MouseEvent) {
    e.stopPropagation()
    lowSpecModeStore.update((v) => !v)
  }

  let isWifiActive = $derived(wireless.wifiEnabled && !wireless.airplaneMode)
  let isBtActive = $derived(
    wireless.hasBluetooth && wireless.bluetoothEnabled && !wireless.airplaneMode
  )
  let isAirplaneActive = $derived(wireless.airplaneMode)
  let isSaverActive = $derived(battery.hasBattery && battery.batterySaver)

  function computeWifiTooltip(): string {
    if (wireless.airplaneMode) return 'Airplane mode'
    if (!wireless.wifiEnabled) return 'Wi-Fi: Off'
    if (wireless.wifiConnected && wireless.wifiSsid) {
      return wireless.wifiSsid
    }
    return 'Wi-Fi: On'
  }
  let wifiTooltip = $derived.by(computeWifiTooltip)

  function computeBtTooltip(): string {
    if (!wireless.hasBluetooth) return 'Unavailable'
    if (wireless.airplaneMode) return 'Airplane mode'
    if (!wireless.bluetoothEnabled) return 'Bluetooth: Off'
    if (wireless.bluetoothConnected && wireless.bluetoothDeviceName) {
      return wireless.bluetoothDeviceName
    }
    return 'Bluetooth: On'
  }
  let btTooltip = $derived.by(computeBtTooltip)

  function computeAirplaneTooltip(): string {
    return isAirplaneActive ? 'Airplane Mode: On' : 'Airplane Mode: Off'
  }
  let airplaneTooltip = $derived.by(computeAirplaneTooltip)

  function computeSaverTooltip(): string {
    if (!battery.hasBattery) return 'AC Power'
    return isSaverActive
      ? `Saver On (${battery.percentage}%)`
      : `Battery ${battery.percentage}%`
  }
  let saverTooltip = $derived.by(computeSaverTooltip)
</script>

<BentoCard variant="bento" class="action-center-glance-card">
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <div
    class="glance-header"
    class:is-disabled={!isActionCenterEnabled}
    role={isActionCenterEnabled ? 'button' : undefined}
    tabindex={isActionCenterEnabled ? 0 : undefined}
    onclick={isActionCenterEnabled ? handleOpenActionCenter : undefined}
    onkeydown={(e) =>
      isActionCenterEnabled && e.key === 'Enter' && handleOpenActionCenter()}
  >
    <div class="glance-title-group">
      <IconBadge icon={ToggleRight} color="surface" size="sm" />
      <span class="glance-title-text">{$tStore('quick_controls.title')}</span>
    </div>
    {#if isActionCenterEnabled}
      <ChevronRightFilled width={16} height={16} class="glance-nav-chevron" />
    {/if}
  </div>

  <div class="quick-toggle-row">
    <!-- Wi-Fi Toggle -->
    <button
      type="button"
      class="quick-toggle-btn"
      class:active={isWifiActive}
      class:disabled={wireless.airplaneMode}
      onclick={handleToggleWifi}
      use:islandTooltip={wifiTooltip}
      aria-label={$tStore('quick_controls.toggle_wifi')}
    >
      <div class="toggle-icon-wrap">
        {#if isWifiActive}
          <WifiFilled width={20} height={20} />
        {:else}
          <WifiOffFilled width={20} height={20} />
        {/if}
      </div>
      <span class="toggle-label">{$tStore('quick_controls.wifi')}</span>
    </button>

    <!-- Bluetooth Toggle -->
    <button
      type="button"
      class="quick-toggle-btn"
      class:active={isBtActive}
      class:disabled={!wireless.hasBluetooth || wireless.airplaneMode}
      onclick={handleToggleBluetooth}
      use:islandTooltip={btTooltip}
      aria-label={$tStore('quick_controls.toggle_bluetooth')}
    >
      <div class="toggle-icon-wrap">
        {#if isBtActive}
          <BluetoothFilled width={20} height={20} />
        {:else}
          <BluetoothOffFilled width={20} height={20} />
        {/if}
      </div>
      <span class="toggle-label">{$tStore('quick_controls.bluetooth')}</span>
    </button>

    <!-- Airplane Mode Toggle -->
    <button
      type="button"
      class="quick-toggle-btn"
      class:active={isAirplaneActive}
      onclick={handleToggleAirplane}
      use:islandTooltip={airplaneTooltip}
      aria-label={$tStore('quick_controls.toggle_airplane')}
    >
      <div class="toggle-icon-wrap">
        <AirplaneFilled width={20} height={20} />
      </div>
      <span class="toggle-label">{$tStore('quick_controls.airplane')}</span>
    </button>

    <!-- Battery Saver Toggle -->
    <button
      type="button"
      class="quick-toggle-btn"
      class:active={isSaverActive}
      class:disabled={!battery.hasBattery}
      onclick={handleToggleSaver}
      use:islandTooltip={saverTooltip}
      aria-label={$tStore('quick_controls.toggle_saver')}
    >
      <div class="toggle-icon-wrap">
        {#if isSaverActive}
          <LeafFilled width={20} height={20} />
        {:else}
          <BatteryFilled width={20} height={20} />
        {/if}
      </div>
      <span class="toggle-label">{$tStore('quick_controls.saver')}</span>
    </button>

    <!-- Do Not Disturb Toggle -->
    <button
      type="button"
      class="quick-toggle-btn"
      class:active={$effectiveDndStore}
      onclick={handleToggleDnd}
      use:islandTooltip={$tStore('action_center.dnd')}
      aria-label={$tStore('action_center.dnd')}
    >
      <div class="toggle-icon-wrap">
        {#if $effectiveDndStore}
          <AlertOffFilled width={20} height={20} />
        {:else}
          <AlertFilled width={20} height={20} />
        {/if}
      </div>
      <span class="toggle-label">{$tStore('gamemode.badge_dnd')}</span>
    </button>

    <!-- Low Spec Toggle -->
    <button
      type="button"
      class="quick-toggle-btn"
      class:active={$effectiveLowSpecStore}
      onclick={handleToggleLowSpec}
      use:islandTooltip={$tStore('gamemode.badge_low_spec')}
      aria-label={$tStore('gamemode.badge_low_spec')}
    >
      <div class="toggle-icon-wrap">
        <FlashFilled width={20} height={20} />
      </div>
      <span class="toggle-label">{$tStore('gamemode.badge_low_spec')}</span>
    </button>
  </div>
</BentoCard>

<style src="./styles/ActionCenterGlance.css"></style>
