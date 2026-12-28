<!--
  @component SettingItem
  @description Standard settings row layout. Displays a shared IconBadge squircle,
  title label, and description subtitle alongside a right-aligned control slot.
-->
<script lang="ts">
  import {
    getContext,
    tick,
    type Component,
    type Snippet,
    type ComponentType
  } from 'svelte'
  import { RotateCcw } from 'lucide-svelte'
  import BentoCard from '../BentoCard.svelte'
  import IconBadge, { type IconBadgeColor } from '../IconBadge.svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import { effectiveLowSpecStore, tStore } from '../../store'

  interface Props {
    label: string
    description?: string
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    icon?: ComponentType<any> | Component<any>
    iconSlot?: Snippet
    badgeColor?: IconBadgeColor
    flexCol?: boolean
    badge?: string
    disabled?: boolean
    isDefault?: boolean
    onReset?: () => void
    children?: Snippet
    nested?: Snippet
  }

  let {
    label,
    description,
    icon: IconComponent,
    iconSlot,
    badgeColor = 'surface',
    flexCol = false,
    badge,
    disabled = false,
    isDefault = true,
    onReset,
    children,
    nested
  }: Props = $props()

  const getSearchQuery = getContext<(() => string) | undefined>(
    'settingsSearchQuery'
  )
  const getHighlightTarget = getContext<
    (() => { label: string; nonce: number } | null) | undefined
  >('settingsHighlightTarget')

  let itemEl = $state<HTMLElement | null>(null)
  let isSearchHighlighted = $state(false)
  let lastHighlightNonce = 0

  $effect(function scrollToHighlightedSetting() {
    const target = getHighlightTarget?.()
    if (!target || target.nonce === lastHighlightNonce) return
    if (target.label.trim().toLowerCase() !== label.trim().toLowerCase()) return
    lastHighlightNonce = target.nonce
    isSearchHighlighted = true
    let timer: ReturnType<typeof setTimeout> | null = null
    void tick().then(() => {
      itemEl?.scrollIntoView({
        behavior: $effectiveLowSpecStore ? 'auto' : 'smooth',
        block: 'center'
      })
    })
    timer = setTimeout(() => {
      isSearchHighlighted = false
    }, 1500)
    return () => {
      if (timer) clearTimeout(timer)
    }
  })

  let matchesSearch = $derived.by(() => {
    const q = getSearchQuery?.().trim().toLowerCase() || ''
    if (!q) return true
    return (
      label.toLowerCase().includes(q) ||
      (description || '').toLowerCase().includes(q)
    )
  })
</script>

{#if matchesSearch}
  {#snippet cardContent()}
    <div
      bind:this={itemEl}
      class="setting-highlight-anchor"
      class:is-search-highlighted={isSearchHighlighted}
      onanimationend={() => (isSearchHighlighted = false)}
    >
    <BentoCard variant="setting" {flexCol} {disabled}>
      <div class="setting-label-group">
        {#if iconSlot}
          <div class="setting-icon-wrap">
            <span class="setting-brand-badge">
              {@render iconSlot()}
            </span>
          </div>
        {:else if IconComponent}
          <div class="setting-icon-wrap">
            <IconBadge icon={IconComponent} color={badgeColor} size="md" />
          </div>
        {/if}
        <div class="setting-text-col">
          <div class="setting-label">
            <span>{label}</span>
            {#if badge}
              <span class="setting-badge">{badge}</span>
            {/if}
            {#if onReset && !isDefault && !disabled}
              <button
                type="button"
                class="setting-reset-btn"
                onclick={(e) => {
                  e.stopPropagation()
                  onReset()
                }}
                use:islandTooltip={$tStore('common.reset')}
                aria-label={$tStore('common.reset')}
              >
                <RotateCcw size={12} strokeWidth={2.2} />
              </button>
            {/if}
          </div>
          {#if description}
            <span class="setting-description">{description}</span>
          {/if}
        </div>
      </div>

      {#if children}
        <div class="setting-control">
          {@render children()}
        </div>
      {/if}
    </BentoCard>
    </div>
  {/snippet}

  {#if nested}
    <div class="setting-item-wrap">
      {@render cardContent()}
      <div class="setting-nested-group">
        {@render nested()}
      </div>
    </div>
  {:else}
    {@render cardContent()}
  {/if}
{/if}

<style src="../styles/settings/SettingItem.css"></style>
