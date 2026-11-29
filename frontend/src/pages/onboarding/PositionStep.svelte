<script lang="ts">
  import { Hand, Monitor, Move } from 'lucide-svelte'
  import {
    displayLayoutStore,
    hiddenPillPositionStore,
    tStore,
    type HiddenPillPosition
  } from '../../store'
  import BentoCard from '../../components/BentoCard.svelte'
  import OnboardingDiagrams from '../../illustrations/onboarding/OnboardingDiagrams.svelte'
  import SegmentedControl from '../../components/SegmentedControl.svelte'
  import SettingItem from '../../components/settings/SettingItem.svelte'

  interface Props {
    isCustomPosition: boolean
    onSelectAlignment: (align: HiddenPillPosition) => void
    onSelectMonitor: (monIdStr: string) => void
  }

  let { isCustomPosition, onSelectAlignment, onSelectMonitor }: Props = $props()
</script>

<OnboardingDiagrams mode="position" />

<BentoCard variant="group">
  <SettingItem
    icon={Move}
    badgeColor="cyan"
    label={$tStore('onboarding.resting_alignment')}
    description={$tStore('onboarding.resting_alignment_desc')}
    flexCol={true}
    isDefault={!isCustomPosition}
    onReset={() => onSelectAlignment($hiddenPillPositionStore)}
  >
    <SegmentedControl
      size="sm"
      fullWidth={true}
      options={[
        {
          value: 'top-left',
          label: $tStore('onboarding.align_left')
        },
        {
          value: 'center',
          label: $tStore('onboarding.align_center')
        },
        {
          value: 'top-right',
          label: $tStore('onboarding.align_right')
        }
      ]}
      value={$hiddenPillPositionStore}
      onchange={(val) => onSelectAlignment(val as HiddenPillPosition)}
    />
  </SettingItem>

  {#if $displayLayoutStore.monitors && $displayLayoutStore.monitors.length > 1}
    <SettingItem
      icon={Monitor}
      badgeColor="blue"
      label={$tStore('settings.active_display_label')}
      flexCol={true}
    >
      <SegmentedControl
        size="sm"
        fullWidth={true}
        options={$displayLayoutStore.monitors.map((mon) => ({
          value: String(mon.id),
          label:
            mon.name ||
            $tStore('settings.display_fallback_name', {
              id: mon.id
            })
        }))}
        value={String($displayLayoutStore.currentMonitor?.id ?? '')}
        onchange={onSelectMonitor}
      />
    </SettingItem>
  {/if}

  <SettingItem
    icon={Hand}
    badgeColor="amber"
    label={$tStore('onboarding.position_drag_title')}
    description={$tStore('onboarding.position_drag_desc')}
  />
</BentoCard>
