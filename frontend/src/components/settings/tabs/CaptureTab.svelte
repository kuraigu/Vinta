<!--
  @component CaptureTab
  @description Screen Capture & Recording settings: screenshot save folder, auto-copy/save,
  preview shelf duration, and recording defaults.
-->
<script lang="ts">
  import { getContext } from 'svelte'
  import {
    Camera,
    Clock,
    Copy,
    ExternalLink,
    FolderOpen,
    MicOff,
    Save,
    Video
  } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import SegmentedControl from '../../SegmentedControl.svelte'
  import ToggleSwitch from '../../ToggleSwitch.svelte'
  import SettingItem from '../SettingItem.svelte'
  import SettingSectionHeader from '../SettingSectionHeader.svelte'
  import SettingActionButton from '../SettingActionButton.svelte'
  import CapturePage, {
    config as captureConfig
  } from '../../../pages/CapturePage.svelte'
  import { chooseCaptureSaveFolder } from '../../../stores/captureStore'
  import {
    captureAutoCopyStore,
    captureAutoSaveStore,
    capturePreviewSecondsStore,
    captureRecordingMuteDefaultStore,
    captureRecordingShowPillStore,
    captureSaveDirStore,
    tStore,
    type IslandConfig
  } from '../../../store'

  const navigate = getContext<
    (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
  >('navigate')
</script>

<div class="setting-group">
  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.capture_open_page')}
      description={$tStore('settings.capture_open_page_desc')}
      icon={Camera}
    >
      <SettingActionButton
        onclick={() => navigate(CapturePage, captureConfig, true)}
      >
        <ExternalLink size={12} strokeWidth={2.2} />
        <span>{$tStore('common.open')}</span>
      </SettingActionButton>
    </SettingItem>
  </BentoCard>

  <SettingSectionHeader title={$tStore('settings.capture_section_screenshots')} />

  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.capture_save_dir_label')}
      description={$captureSaveDirStore || $tStore('settings.capture_save_dir_default')}
      icon={FolderOpen}
      isDefault={$captureSaveDirStore === captureSaveDirStore.defaultValue}
      onReset={() => captureSaveDirStore.reset()}
    >
      <SettingActionButton onclick={() => void chooseCaptureSaveFolder()}>
        <FolderOpen size={12} strokeWidth={2.2} />
        <span>{$tStore('settings.capture_choose_folder')}</span>
      </SettingActionButton>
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
      label={$tStore('settings.modules_capture_autosave_label')}
      description={$tStore('settings.modules_capture_autosave_desc')}
      icon={Save}
      isDefault={$captureAutoSaveStore === captureAutoSaveStore.defaultValue}
      onReset={() => captureAutoSaveStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$captureAutoSaveStore}
        ariaLabel={$tStore('settings.modules_capture_autosave_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.modules_capture_duration_label')}
      description={$tStore('settings.modules_capture_duration_desc')}
      icon={Clock}
      flexCol={true}
      isDefault={$capturePreviewSecondsStore ===
        capturePreviewSecondsStore.defaultValue}
      onReset={() => capturePreviewSecondsStore.reset()}
    >
      <SegmentedControl
        fullWidth={true}
        options={[
          { label: '5s', value: '5' },
          { label: '8s', value: '8' },
          { label: '12s', value: '12' }
        ]}
        value={String($capturePreviewSecondsStore)}
        onchange={(val) => ($capturePreviewSecondsStore = Number(val))}
      />
    </SettingItem>
  </BentoCard>

  <SettingSectionHeader title={$tStore('settings.capture_section_recording')} />

  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.capture_rec_mute_default_label')}
      description={$tStore('settings.capture_rec_mute_default_desc')}
      icon={MicOff}
      isDefault={$captureRecordingMuteDefaultStore ===
        captureRecordingMuteDefaultStore.defaultValue}
      onReset={() => captureRecordingMuteDefaultStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$captureRecordingMuteDefaultStore}
        ariaLabel={$tStore('settings.capture_rec_mute_default_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.capture_rec_show_pill_label')}
      description={$tStore('settings.capture_rec_show_pill_desc')}
      icon={Video}
      isDefault={$captureRecordingShowPillStore ===
        captureRecordingShowPillStore.defaultValue}
      onReset={() => captureRecordingShowPillStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$captureRecordingShowPillStore}
        ariaLabel={$tStore('settings.capture_rec_show_pill_label')}
      />
    </SettingItem>
  </BentoCard>
</div>
