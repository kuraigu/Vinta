<!--
  @component ClipboardTab
  @description Clipboard history settings synced with the Clipboard page and
  Screen & Capture auto-copy preference.
-->
<script lang="ts">
  import { getContext } from 'svelte'
  import { Clipboard, Copy, ExternalLink, Trash2 } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import ToggleSwitch from '../../ToggleSwitch.svelte'
  import SettingItem from '../SettingItem.svelte'
  import SettingSectionHeader from '../SettingSectionHeader.svelte'
  import SettingActionButton from '../SettingActionButton.svelte'
  import ClipboardPage, {
    config as clipboardConfig
  } from '../../../pages/ClipboardPage.svelte'
  import {
    clipboardStackStore,
    clipboardAutoCaptureStore,
    setClipboardAutoCapture,
    clearClipboardSnippets
  } from '../../../stores/clipboardStackStore'
  import {
    captureAutoCopyStore,
    pageVisibilityStore,
    tStore,
    type IslandConfig
  } from '../../../store'

  const navigate = getContext<
    (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
  >('navigate')
</script>

<div class="setting-group" data-vinta="clipboard-tab">
  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.clipboard_open_page')}
      description={$tStore('settings.clipboard_open_page_desc')}
      icon={Clipboard}
    >
      <SettingActionButton
        onclick={() => navigate(ClipboardPage, clipboardConfig, true)}
      >
        <ExternalLink size={12} strokeWidth={2.2} />
        <span>{$tStore('common.open')}</span>
      </SettingActionButton>
    </SettingItem>
  </BentoCard>

  <SettingSectionHeader title={$tStore('settings.modules_clipboard')} />

  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.modules_clipboard_auto_label')}
      description={$tStore('settings.modules_clipboard_auto_desc')}
      icon={Clipboard}
      disabled={$pageVisibilityStore.clipboard === false}
    >
      <ToggleSwitch
        checked={$clipboardAutoCaptureStore}
        disabled={$pageVisibilityStore.clipboard === false}
        onchange={(checked) => setClipboardAutoCapture(checked)}
        ariaLabel={$tStore('settings.modules_clipboard_auto_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.modules_capture_autocopy_label')}
      description={$tStore('settings.modules_capture_autocopy_desc')}
      icon={Copy}
      isDefault={$captureAutoCopyStore === captureAutoCopyStore.defaultValue}
      onReset={() => captureAutoCopyStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$captureAutoCopyStore}
        ariaLabel={$tStore('settings.modules_capture_autocopy_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.modules_clipboard_clear_label')}
      description={$tStore('settings.modules_clipboard_clear_desc', {
        count: $clipboardStackStore.length
      })}
      icon={Trash2}
      disabled={$clipboardStackStore.length === 0}
    >
      <SettingActionButton
        variant="danger"
        disabled={$clipboardStackStore.length === 0}
        onclick={clearClipboardSnippets}
      >
        <Trash2 size={12} strokeWidth={2.2} />
        <span>{$tStore('common.clear')}</span>
      </SettingActionButton>
    </SettingItem>
  </BentoCard>
</div>
