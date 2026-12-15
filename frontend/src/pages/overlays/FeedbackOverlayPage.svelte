<!--
  @fileoverview Overlay page for submitting Bug Reports, Feature Requests, and Contact messages
  either directly to Vinta's relay database or via a pre-filled GitHub issue.
-->
<script lang="ts">
  import { onMount } from 'svelte'
  import {
    AlertTriangle,
    ArrowUpRight,
    Bug,
    CheckCircle2,
    ImagePlus,
    Info,
    Lightbulb,
    Mail,
    Monitor,
    RotateCcw,
    Send
  } from 'lucide-svelte'
  import OverlayPage from '../../components/OverlayPage.svelte'
  import BentoCard from '../../components/BentoCard.svelte'
  import HorizontalTabSelection, {
    type TabItem
  } from '../../components/HorizontalTabSelection.svelte'
  import CustomSelect, {
    type SelectOption
  } from '../../components/CustomSelect.svelte'
  import SettingActionButton from '../../components/settings/SettingActionButton.svelte'
  import {
    getSystemDiagnostics,
    hasFeedbackRelay,
    reportFeedback,
    requestFeature,
    submitFeedbackDirect,
    type SystemDiagnostics
  } from '../../services/feedbackService'
  import {
    clearFeedbackDraft,
    feedbackDraftsStore,
    feedbackOverlayKindStore,
    tStore,
    type FeedbackDraft,
    type FeedbackOverlayKind
  } from '../../store'

  interface Props {
    onClose: () => void
  }

  let { onClose }: Props = $props()

  let diagnostics = $state<SystemDiagnostics | null>(null)
  let relayAvailable = $state(false)
  let destination = $state<'direct' | 'github'>('github')
  let isSubmitting = $state(false)
  let submitStatus = $state<{
    kind: 'success' | 'warning' | 'error'
    message: string
    isRateLimited?: boolean
  } | null>(null)

  let activeKind = $derived<FeedbackOverlayKind>($feedbackOverlayKindStore)
  let isContactTab = $derived(activeKind === 'contact')
  let isDirectMode = $derived(
    relayAvailable && (isContactTab || destination === 'direct')
  )

  let activeDraft = $derived(
    $feedbackDraftsStore[activeKind] ?? {
      title: '',
      describe: '',
      extra: ''
    }
  )

  let destinationOptions = $derived<SelectOption[]>([
    {
      value: 'direct',
      label: $tStore('about.feedback_destination_direct')
    },
    {
      value: 'github',
      label: $tStore('about.feedback_destination_github')
    }
  ])

  function updateDraftField(field: keyof FeedbackDraft, value: string): void {
    const kind = $feedbackOverlayKindStore
    feedbackDraftsStore.update((drafts) => ({
      ...drafts,
      [kind]: {
        ...drafts[kind],
        [field]: value
      }
    }))
  }

  function hasRepeatedBlock(raw: string): boolean {
    const trimmed = raw.trim()
    if (trimmed.length < 8) return false

    const lines = trimmed
      .split(/\r?\n/)
      .map((l) => l.trim().toLowerCase().replace(/\s+/g, ' '))
      .filter((l) => l.length >= 4)

    if (lines.length >= 2) {
      for (let i = 1; i < lines.length; i++) {
        if (lines[i] === lines[i - 1]) return true
      }
      if (lines.length % 2 === 0) {
        const half = lines.length / 2
        if (lines.slice(0, half).join('\n') === lines.slice(half).join('\n')) {
          return true
        }
      }
    }

    const normalized = trimmed.toLowerCase().replace(/\s+/g, ' ')
    const mid = Math.floor(normalized.length / 2)
    if (
      normalized.length % 2 === 1 &&
      normalized[mid] === ' ' &&
      normalized.slice(0, mid) === normalized.slice(mid + 1)
    ) {
      return true
    }
    if (
      normalized.length % 2 === 0 &&
      normalized.slice(0, mid) === normalized.slice(mid)
    ) {
      return true
    }
    return false
  }

  let hasDuplicateContent = $derived.by(() => {
    const norm = (s: string) => s.trim().toLowerCase().replace(/\s+/g, ' ')
    const t = norm(activeDraft.title)
    const d = norm(activeDraft.describe)
    const e = norm(activeDraft.extra)

    if (
      (t.length >= 3 && d.length >= 3 && t === d) ||
      (d.length >= 3 && e.length >= 3 && d === e) ||
      (t.length >= 3 && e.length >= 3 && t === e)
    ) {
      return true
    }

    return (
      hasRepeatedBlock(activeDraft.title) ||
      hasRepeatedBlock(activeDraft.describe) ||
      hasRepeatedBlock(activeDraft.extra)
    )
  })

  let hasAnyContent = $derived(
    activeDraft.title.trim().length > 0 ||
      activeDraft.describe.trim().length > 0 ||
      activeDraft.extra.trim().length > 0
  )

  let headerTabs = $derived<TabItem[]>([
    { id: 'bug', label: $tStore('about.feedback_type_bug'), icon: Bug },
    {
      id: 'feature',
      label: $tStore('about.feedback_type_feature'),
      icon: Lightbulb
    },
    ...(relayAvailable
      ? [
          {
            id: 'contact',
            label: $tStore('about.feedback_type_contact'),
            icon: Mail
          }
        ]
      : [])
  ])

  let overlayTitle = $derived.by(() => {
    if (activeKind === 'bug') return $tStore('about.feedback_bug_title')
    if (activeKind === 'feature') return $tStore('about.feedback_feature_title')
    return $tStore('about.feedback_contact_title')
  })

  let titleLabel = $derived(
    isContactTab
      ? $tStore('about.feedback_subject_label')
      : $tStore('about.feedback_title_label')
  )

  let titlePlaceholder = $derived.by(() => {
    if (activeKind === 'bug') {
      return $tStore('about.feedback_title_bug_placeholder')
    }
    if (activeKind === 'feature') {
      return $tStore('about.feedback_title_feature_placeholder')
    }
    return $tStore('about.feedback_subject_contact_placeholder')
  })

  let describeLabel = $derived.by(() => {
    if (activeKind === 'bug') return $tStore('about.feedback_describe_bug')
    if (activeKind === 'feature') {
      return $tStore('about.feedback_describe_feature')
    }
    return $tStore('about.feedback_message_contact')
  })

  let describePlaceholder = $derived.by(() => {
    if (activeKind === 'bug') {
      return $tStore('about.feedback_describe_bug_placeholder')
    }
    if (activeKind === 'feature') {
      return $tStore('about.feedback_describe_feature_placeholder')
    }
    return $tStore('about.feedback_message_contact_placeholder')
  })

  let extraLabel = $derived.by(() => {
    if (activeKind === 'bug') return $tStore('about.feedback_reproduce')
    if (activeKind === 'feature') return $tStore('about.feedback_use_case')
    return $tStore('about.feedback_contact_info')
  })

  let extraPlaceholder = $derived.by(() => {
    if (activeKind === 'bug') {
      return $tStore('about.feedback_reproduce_placeholder')
    }
    if (activeKind === 'feature') {
      return $tStore('about.feedback_use_case_placeholder')
    }
    return $tStore('about.feedback_contact_info_placeholder')
  })

  let canSubmit = $derived(
    activeDraft.title.trim().length > 0 &&
      activeDraft.describe.trim().length > 0 &&
      !hasDuplicateContent
  )

  function handleDestinationChange(val: string): void {
    destination = val === 'direct' ? 'direct' : 'github'
    if (submitStatus?.kind !== 'success') {
      submitStatus = null
    }
  }

  function handleSwitchToGithub(): void {
    if (isContactTab) {
      $feedbackOverlayKindStore = 'bug'
    }
    destination = 'github'
    submitStatus = null
  }

  function handleClear(): void {
    submitStatus = null
    clearFeedbackDraft($feedbackOverlayKindStore)
  }

  async function handleSubmit(): Promise<void> {
    if (!canSubmit || isSubmitting) return

    const kind = $feedbackOverlayKindStore
    const { title, describe, extra } = activeDraft

    if (!isDirectMode) {
      if (kind === 'bug') {
        reportFeedback(title, describe, extra).catch(() => {})
      } else if (kind === 'feature') {
        requestFeature(title, describe, extra).catch(() => {})
      }
      return
    }

    isSubmitting = true
    submitStatus = null
    try {
      await submitFeedbackDirect(kind, title, describe, extra)
      submitStatus = {
        kind: 'success',
        message: $tStore('about.feedback_sent_success')
      }
      clearFeedbackDraft(kind)
    } catch (err) {
      const raw = err instanceof Error ? err.message : String(err || '')
      const lower = raw.toLowerCase()
      const isRateLimited =
        lower.includes('limit') ||
        lower.includes('too many') ||
        lower.includes('429')
      if (isRateLimited) {
        submitStatus = {
          kind: 'warning',
          message: $tStore('about.feedback_rate_limited_notice'),
          isRateLimited: true
        }
      } else {
        submitStatus = {
          kind: 'error',
          message: raw || $tStore('about.feedback_send_failed')
        }
      }
    } finally {
      isSubmitting = false
    }
  }

  onMount(() => {
    getSystemDiagnostics()
      .then((d) => {
        diagnostics = d
      })
      .catch(() => {})
    hasFeedbackRelay()
      .then((available) => {
        relayAvailable = available
        if (available) {
          destination = 'direct'
        } else if ($feedbackOverlayKindStore === 'contact') {
          $feedbackOverlayKindStore = 'bug'
        }
      })
      .catch(() => {})
  })
</script>

<OverlayPage title={overlayTitle} dataVinta="feedback-overlay" {onClose}>
  {#snippet headerLeft()}
    <HorizontalTabSelection
      tabs={headerTabs}
      bind:value={$feedbackOverlayKindStore}
      colorVariant="subtle"
      ariaLabel={$tStore('about.report_issue')}
    />
  {/snippet}

  <div class="feedback-overlay-shell">
    <div class="feedback-overlay-body">
      <BentoCard variant="bento" class="feedback-form-card">
        <div class="feedback-fields">
          <label class="feedback-field">
            <span class="feedback-label">
              {titleLabel}
              <span class="feedback-required" aria-hidden="true">*</span>
            </span>
            <input
              type="text"
              class="feedback-input"
              value={activeDraft.title}
              oninput={(e) => updateDraftField('title', e.currentTarget.value)}
              placeholder={titlePlaceholder}
            />
          </label>

          <label class="feedback-field is-grow">
            <span class="feedback-label">
              {describeLabel}
              <span class="feedback-required" aria-hidden="true">*</span>
            </span>
            <textarea
              class="feedback-textarea is-grow"
              value={activeDraft.describe}
              oninput={(e) =>
                updateDraftField('describe', e.currentTarget.value)}
              placeholder={describePlaceholder}
            ></textarea>
          </label>

          <label class="feedback-field">
            <span class="feedback-label">{extraLabel}</span>
            {#if isContactTab}
              <input
                type="text"
                class="feedback-input"
                value={activeDraft.extra}
                oninput={(e) =>
                  updateDraftField('extra', e.currentTarget.value)}
                placeholder={extraPlaceholder}
              />
            {:else}
              <textarea
                rows="2"
                class="feedback-textarea is-compact"
                value={activeDraft.extra}
                oninput={(e) =>
                  updateDraftField('extra', e.currentTarget.value)}
                placeholder={extraPlaceholder}
              ></textarea>
            {/if}
          </label>
        </div>

        {#if hasDuplicateContent}
          <div class="feedback-notice is-danger" role="alert">
            <AlertTriangle size={14} />
            <span>{$tStore('about.feedback_duplicate_warning')}</span>
          </div>
        {/if}

        {#if submitStatus}
          <div
            class="feedback-notice"
            class:is-success={submitStatus.kind === 'success'}
            class:is-warning={submitStatus.kind === 'warning'}
            class:is-danger={submitStatus.kind === 'error'}
            role={submitStatus.kind === 'success' ? 'status' : 'alert'}
          >
            {#if submitStatus.kind === 'success'}
              <CheckCircle2 size={14} />
            {:else if submitStatus.kind === 'warning'}
              <Info size={14} />
            {:else}
              <AlertTriangle size={14} />
            {/if}
            <div class="feedback-notice-body">
              <span>{submitStatus.message}</span>
              {#if submitStatus.isRateLimited && !isContactTab}
                <button
                  type="button"
                  class="feedback-inline-link"
                  onclick={handleSwitchToGithub}
                >
                  <span>{$tStore('about.feedback_switch_github')}</span>
                  <ArrowUpRight size={14} />
                </button>
              {/if}
            </div>
          </div>
        {/if}

        <div class="feedback-meta-row">
          {#if isDirectMode}
            <div class="feedback-hint">
              <Info size={14} />
              <span>{$tStore('about.feedback_direct_note')}</span>
            </div>
          {:else}
            <div class="feedback-hint">
              <ImagePlus size={14} />
              <span>{$tStore('about.feedback_attachments_hint')}</span>
            </div>
          {/if}

          {#if activeKind === 'bug'}
            <div class="feedback-hint">
              <Monitor size={14} />
              <span>
                {$tStore('about.feedback_desktop_auto')}
                {#if diagnostics}
                  <span class="feedback-diagnostics-meta">
                    v{diagnostics.appVersion} · {diagnostics.osName} ({diagnostics.windowsBuild})
                  </span>
                {/if}
              </span>
            </div>
          {/if}
        </div>
      </BentoCard>

      <div class="feedback-inline-actions">
        <button
          type="button"
          class="feedback-clear-link"
          disabled={!hasAnyContent || isSubmitting}
          onclick={handleClear}
        >
          <RotateCcw size={14} />
          <span>{$tStore('about.feedback_clear')}</span>
        </button>

        <div class="feedback-submit-group">
          {#if relayAvailable && !isContactTab}
            <div class="feedback-destination-select">
              <CustomSelect
                options={destinationOptions}
                bind:value={destination}
                direction="up"
                onChange={handleDestinationChange}
              />
            </div>
          {/if}

          <span class="feedback-submit-wrap">
            <SettingActionButton
              disabled={!canSubmit || isSubmitting}
              onclick={handleSubmit}
            >
              {#if isDirectMode}
                <Send size={14} />
                <span>
                  {isSubmitting
                    ? $tStore('about.feedback_sending')
                    : $tStore('about.feedback_send_direct')}
                </span>
              {:else}
                <span>{$tStore('about.feedback_open_github')}</span>
                <ArrowUpRight size={14} />
              {/if}
            </SettingActionButton>
          </span>
        </div>
      </div>
    </div>
  </div>
</OverlayPage>

<style src="../styles/FeedbackOverlayPage.css"></style>
