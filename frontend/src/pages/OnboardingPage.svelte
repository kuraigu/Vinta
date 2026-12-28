<!--
  @fileoverview First-run interactive setup and onboarding wizard.

  Guides new users through Vinta's top-edge overlay model, live window positioning,
  expand/collapse/hide states & control satellite, behaviors, shortcuts & compatibility,
  and appearance/startup preferences using SidebarLayout, BentoCard, SettingItem, and
  SegmentedControl primitives.
-->
<script module lang="ts">
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 320, h: 36, r: 18 },
    expanded: {
      w: ISLAND_WIDTH_TIERS.wide,
      h: 495,
      r: 30,
      minH: 440,
      maxH: 520
    },
    borderColor: 'var(--vinta-border)',
    glowColor: 'transparent'
  }

  const ONBOARDING_STEP_STORAGE_KEY = 'vinta_onboarding_step'
  let savedStepIndex = (() => {
    try {
      const raw = localStorage.getItem(ONBOARDING_STEP_STORAGE_KEY)
      const parsed = raw ? parseInt(raw, 10) : 0
      return Number.isFinite(parsed) && parsed >= 0 ? parsed : 0
    } catch {
      return 0
    }
  })()
</script>

<script lang="ts">
  import { flushSync, getContext, onMount } from 'svelte'
  import { ChevronLeft, ChevronRight } from 'lucide-svelte'
  import Hand from '~icons/fluent/hand-wave-16-filled'
  import Move from '~icons/fluent/cursor-hover-16-filled'
  import Minimize2 from '~icons/fluent/arrow-minimize-16-filled'
  import Keyboard from '~icons/fluent/keyboard-16-filled'
  import Palette from '~icons/fluent/color-16-filled'
  import SlidersHorizontal from '~icons/fluent/options-16-filled'
  import Cloud from '~icons/fluent/cloud-16-filled'
  import CheckCircle2 from '~icons/fluent/checkmark-circle-16-filled'
  import { Events } from '$lib/events'
  import {
    hasCompletedOnboardingStore,
    hiddenPillPositionStore,
    hiddenPillOffsetXStore,
    displayLayoutStore,
    uiScaleStore,
    monitorUiScalesStore,
    getMonitorScaleKey,
    getMonitorBasePhysicalScale,
    getMaxScaleForMonitor,
    animScaleStore,
    syncSettingsToDisk,
    tStore,
    type HiddenPillPosition
  } from '../store'
  import { initDevIntegrations } from '../stores/devIntegrationsStore'
  import { computeAllowedOffsets } from '../services/islandGestures'
  import WelcomeStep from './onboarding/WelcomeStep.svelte'
  import PositionStep from './onboarding/PositionStep.svelte'
  import StatesStep from './onboarding/StatesStep.svelte'
  import BehaviorStep from './onboarding/BehaviorStep.svelte'
  import ShortcutsStep from './onboarding/ShortcutsStep.svelte'
  import AccountsStep from './onboarding/AccountsStep.svelte'
  import PersonalizeStep from './onboarding/PersonalizeStep.svelte'
  import SummaryStep from './onboarding/SummaryStep.svelte'
  import HomePage, { config as homeConfig } from './HomePage.svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import Clock from '../components/Clock.svelte'
  import SidebarLayout, {
    type SidebarNavItem
  } from '../components/SidebarLayout.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import VintaMascot, {
    type MascotPose
  } from '../illustrations/mascot/VintaMascot.svelte'

  let { expanded = true }: { expanded?: boolean } = $props()

  const navigate =
    getContext<
      (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
    >('navigate')

  let currentStep = $state(savedStepIndex)

  function syncSavedStepIndex() {
    savedStepIndex = currentStep
    try {
      localStorage.setItem(ONBOARDING_STEP_STORAGE_KEY, String(currentStep))
    } catch {}
  }
  $effect(syncSavedStepIndex)

  const steps: {
    id: string
    navKey: string
    titleKey: string
    pose: MascotPose
    badgeColor: 'blue' | 'cyan' | 'purple' | 'emerald' | 'amber' | 'rose'
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    icon: any
  }[] = [
    {
      id: 'welcome',
      navKey: 'onboarding.nav_welcome',
      titleKey: 'onboarding.step_welcome_title',
      pose: 'welcome',
      badgeColor: 'blue',
      icon: Hand
    },
    {
      id: 'position',
      navKey: 'onboarding.nav_position',
      titleKey: 'onboarding.step_position_title',
      pose: 'position',
      badgeColor: 'cyan',
      icon: Move
    },
    {
      id: 'states',
      navKey: 'onboarding.nav_states',
      titleKey: 'onboarding.step_states_title',
      pose: 'settings',
      badgeColor: 'purple',
      icon: Minimize2
    },
    {
      id: 'behaviors',
      navKey: 'onboarding.nav_behaviors',
      titleKey: 'onboarding.step_behaviors_title',
      pose: 'theme',
      badgeColor: 'emerald',
      icon: SlidersHorizontal
    },
    {
      id: 'shortcuts',
      navKey: 'onboarding.nav_shortcuts',
      titleKey: 'onboarding.step_shortcuts_title',
      pose: 'settings',
      badgeColor: 'amber',
      icon: Keyboard
    },
    {
      id: 'accounts',
      navKey: 'onboarding.nav_accounts',
      titleKey: 'onboarding.step_accounts_title',
      pose: 'welcome',
      badgeColor: 'blue',
      icon: Cloud
    },
    {
      id: 'personalize',
      navKey: 'onboarding.nav_personalize',
      titleKey: 'onboarding.step_personalize_title',
      pose: 'celebrate',
      badgeColor: 'rose',
      icon: Palette
    },
    {
      id: 'summary',
      navKey: 'onboarding.nav_summary',
      titleKey: 'onboarding.step_summary_title',
      pose: 'celebrate',
      badgeColor: 'emerald',
      icon: CheckCircle2
    }
  ]

  onMount(() => {
    void initDevIntegrations()
  })

  let stepData = $derived(steps[currentStep] || steps[0])

  let sidebarItems: SidebarNavItem[] = $derived(
    steps.map((s) => ({
      id: s.id,
      label: $tStore(s.navKey),
      icon: s.icon,
      badge: s.badgeColor
    }))
  )

  let navDirection = $state<'forward' | 'backward'>('forward')

  /**
   * Transitions to the target onboarding step with directional View Transitions when supported.
   */
  function navigateToStep(nextIdx: number) {
    if (nextIdx === currentStep || nextIdx < 0 || nextIdx >= steps.length) {
      return
    }
    const direction: 'forward' | 'backward' =
      nextIdx > currentStep ? 'forward' : 'backward'
    navDirection = direction

    const prefersReducedMotion =
      typeof window !== 'undefined' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches

    const startViewTransition =
      typeof document !== 'undefined'
        ? (
            document as Document & {
              startViewTransition?: (options: {
                update: () => void
                types?: string[]
              }) => unknown
            }
          ).startViewTransition
        : undefined

    if (
      typeof startViewTransition === 'function' &&
      !prefersReducedMotion &&
      $animScaleStore > 0
    ) {
      startViewTransition.call(document, {
        update: () => {
          flushSync(() => {
            currentStep = nextIdx
          })
        },
        types: [direction]
      })
      return
    }

    currentStep = nextIdx
  }

  function handleSelectStepId(id: string) {
    const idx = steps.findIndex((s) => s.id === id)
    if (idx !== -1) navigateToStep(idx)
  }

  let positionGeometry = $derived.by(() => {
    const layout = $displayLayoutStore
    const mon = layout?.currentMonitor || {
      id: 1,
      name: 'Primary Display',
      left: 0,
      top: 0,
      width: 1920,
      height: 1080,
      workLeft: 0,
      workTop: 0,
      workWidth: 1920,
      workHeight: 1080,
      isPrimary: true,
      isPortrait: false,
      dpiScale: 1.0
    }
    const dpr =
      typeof window !== 'undefined' && window.devicePixelRatio > 0
        ? window.devicePixelRatio
        : 1.0
    const monKey = getMonitorScaleKey(mon)
    const perMonitor = $monitorUiScalesStore?.[monKey]
    const customScale =
      typeof perMonitor === 'number' && perMonitor >= 1.0
        ? perMonitor
        : mon.isPrimary
          ? $uiScaleStore || 1.0
          : 1.0
    const maxScale = getMaxScaleForMonitor(mon.width, mon.height, mon.dpiScale)
    const clampedCustom = Math.max(1.0, Math.min(maxScale, customScale))
    const basePhysical = getMonitorBasePhysicalScale(
      mon.width,
      mon.height,
      mon.dpiScale
    )
    const scale = clampedCustom * (basePhysical / dpr)
    const baseCenter =
      (layout?.virtualLeft ?? 0) + (layout?.primaryCenter ?? 960)
    const rightFootprint = 44 * scale
    const range = computeAllowedOffsets(
      config.expanded.w * scale,
      mon,
      baseCenter,
      0,
      rightFootprint,
      dpr
    )
    const centerOffset = Math.max(
      range.min,
      Math.min(
        range.max,
        Math.round((mon.left + mon.width / 2 - baseCenter) / dpr)
      )
    )
    const live = $hiddenPillOffsetXStore
    let ratio = 0
    if (live <= centerOffset) {
      const span = centerOffset - range.min
      ratio = span > 0 ? -((centerOffset - live) / span) : 0
    } else {
      const span = range.max - centerOffset
      ratio = span > 0 ? (live - centerOffset) / span : 0
    }
    const expected =
      $hiddenPillPositionStore === 'top-left'
        ? range.min
        : $hiddenPillPositionStore === 'top-right'
          ? range.max
          : centerOffset
    const isCustom = Math.abs(live - expected) > 24

    return {
      ratio: Math.max(-1, Math.min(1, ratio)),
      isCustom
    }
  })

  function handleSelectAlignment(align: HiddenPillPosition) {
    $hiddenPillPositionStore = align
    Events.Emit('vinta:apply-alignment', { alignment: align, animate: true })
  }

  function handleSelectMonitor(monIdStr: string) {
    Events.Emit('vinta:switch-monitor', {
      monitorId: monIdStr,
      alignment: $hiddenPillPositionStore
    })
  }

  /**
   * Completes the onboarding wizard, persists status, and returns to HomePage.
   */
  function handleComplete() {
    savedStepIndex = 0
    hasCompletedOnboardingStore.set(true)
    try {
      localStorage.removeItem(ONBOARDING_STEP_STORAGE_KEY)
      localStorage.setItem(
        'vinta_has_completed_onboarding',
        JSON.stringify(true)
      )
    } catch {}
    syncSettingsToDisk(true)
    if (typeof navigate === 'function') {
      navigate(HomePage, homeConfig, false)
    }
  }

  /**
   * Advances to next step or completes on the final slide.
   */
  function handleNext() {
    if (currentStep < steps.length - 1) {
      navigateToStep(currentStep + 1)
    } else {
      handleComplete()
    }
  }

  /**
   * Navigates back to the preceding step.
   */
  function handlePrev() {
    if (currentStep > 0) {
      navigateToStep(currentStep - 1)
    }
  }

  /**
   * Handles keyboard navigation when expanded and focus is not inside a control.
   */
  function handleWindowKeyDown(e: KeyboardEvent) {
    if (!expanded) return
    const target = e.target as HTMLElement | null
    const tag = target?.tagName?.toLowerCase()
    if (tag === 'input' || tag === 'textarea') {
      if (e.key === 'Enter') {
        e.preventDefault()
        handleNext()
      }
      return
    }
    if (
      e.key === 'Enter' &&
      target?.closest('button, [role="button"], [role="tab"], [role="radio"]')
    ) {
      return
    }
    if (e.key === 'ArrowRight' || e.key === 'Enter') {
      e.preventDefault()
      handleNext()
    } else if (e.key === 'ArrowLeft' && currentStep > 0) {
      e.preventDefault()
      handlePrev()
    }
  }
</script>

<svelte:window onkeydown={handleWindowKeyDown} />

<IslandPage {expanded}>
  {#snippet minimal()}
    <div class="onboarding-compact-pill">
      <Clock expanded={false} />
      <span class="compact-pill-divider" aria-hidden="true"></span>
      <span class="compact-pill-text">
        {$tStore('onboarding.compact_pill_resume', {
          step: currentStep + 1,
          total: steps.length
        })}
      </span>
    </div>
  {/snippet}

  {#snippet expandedContent()}
    <SidebarLayout
      dataVinta="onboarding-page"
      noDockClearance={true}
      sidebarWidth="168px"
      items={sidebarItems}
      activeId={stepData.id}
      onSelect={handleSelectStepId}
    >
      {#snippet sidebarFooter()}
        <div class="sidebar-mascot-dock">
          <div class="sidebar-mascot-frame">
            <VintaMascot pose={stepData.pose} />
          </div>
        </div>
      {/snippet}

      {#snippet content()}
        <section class="onboarding-main-pane">
          <header class="pane-header">
            <div class="pane-header-top">
              <h1 class="pane-title">{$tStore(stepData.titleKey)}</h1>
            </div>
          </header>

          <div class="pane-body">
            <ScrollView class="onboarding-scroll">
              {#key currentStep}
                <div
                  class="onboarding-step-transition"
                  data-direction={navDirection}
                >
                  {#if currentStep === 0}
                    <WelcomeStep />
                  {:else if currentStep === 1}
                    <PositionStep
                      isCustomPosition={positionGeometry.isCustom}
                      onSelectAlignment={handleSelectAlignment}
                      onSelectMonitor={handleSelectMonitor}
                    />
                  {:else if currentStep === 2}
                    <StatesStep />
                  {:else if currentStep === 3}
                    <BehaviorStep />
                  {:else if currentStep === 4}
                    <ShortcutsStep />
                  {:else if currentStep === 5}
                    <AccountsStep />
                  {:else if currentStep === 6}
                    <PersonalizeStep />
                  {:else if currentStep === 7}
                    <SummaryStep />
                  {/if}
                </div>
              {/key}
            </ScrollView>
          </div>

          <footer class="pane-footer">
            <button
              type="button"
              class="onboarding-skip-link"
              onclick={handleComplete}
            >
              {$tStore('common.skip')}
            </button>

            <div class="pane-footer-actions">
              {#if currentStep < steps.length - 1}
                <button
                  type="button"
                  class="onboarding-skip-link"
                  onclick={handleNext}
                >
                  {$tStore('onboarding.skip_step')}
                </button>
              {/if}

              {#if currentStep > 0}
                <button
                  type="button"
                  class="onboarding-nav-btn secondary"
                  onclick={handlePrev}
                >
                  <ChevronLeft size={14} strokeWidth={2.2} />
                  <span>{$tStore('common.back')}</span>
                </button>
              {/if}

              <button
                type="button"
                class="onboarding-nav-btn primary"
                onclick={handleNext}
              >
                <span>
                  {currentStep === steps.length - 1
                    ? $tStore('onboarding.btn_get_started')
                    : $tStore('common.continue')}
                </span>
                {#if currentStep < steps.length - 1}
                  <ChevronRight size={14} strokeWidth={2.2} />
                {/if}
              </button>
            </div>
          </footer>
        </section>
      {/snippet}
    </SidebarLayout>
  {/snippet}
</IslandPage>

<style src="./styles/OnboardingPage.css"></style>
