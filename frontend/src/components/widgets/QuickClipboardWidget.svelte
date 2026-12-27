<!--
  @component QuickClipboardWidget
  @description Opt-in Home widget showing recent clipboard snippets with 1-click re-copy.
-->
<script lang="ts">
  import { getContext, onDestroy } from 'svelte'
  import { Check, ChevronRight, Copy, Image } from 'lucide-svelte'
  import Clipboard from '~icons/fluent/clipboard-20-filled'
  import {
    CopyClipboardImage,
    CopyClipboardImageFile,
    CopyShelfTextToClipboard
  } from '../../../bindings/Vinta/backend/app'
  import WidgetFrame from './WidgetFrame.svelte'
  import BentoCard from '../BentoCard.svelte'
  import IconBadge from '../IconBadge.svelte'
  import EmptyState from '../EmptyState.svelte'
  import ClipboardPage, {
    config as clipboardConfig
  } from '../../pages/ClipboardPage.svelte'
  import {
    clipboardStackStore,
    type ClipboardSnippet
  } from '../../stores/clipboardStackStore'
  import { islandTooltip } from '../../services/islandTooltip'
  import {
    pageVisibilityStore,
    tStore,
    type IslandConfig,
    type WidgetSizePreset
  } from '../../store'

  interface Props {
    size?: WidgetSizePreset
    active?: boolean
    showMenuButton?: boolean
    onreorder?: (sourceId: string, targetId: string) => void
    oncontextmenu?: (e: MouseEvent) => void
  }

  let {
    size = '2x1',
    active = true,
    showMenuButton = false,
    onreorder = undefined,
    oncontextmenu = undefined
  }: Props = $props()

  const navigate =
    getContext<
      (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
    >('navigate')

  let copiedId = $state<string | null>(null)
  let copiedTimer: ReturnType<typeof setTimeout> | null = null

  let maxItems = $derived(
    size === '1x1' ? 2 : size === '1x2' || size === '2x2' ? 5 : 3
  )
  let visibleItems = $derived($clipboardStackStore.slice(0, maxItems))
  let canOpenPage = $derived($pageVisibilityStore.clipboard !== false)

  onDestroy(() => {
    if (copiedTimer) {
      clearTimeout(copiedTimer)
      copiedTimer = null
    }
  })

  function markCopied(id: string) {
    copiedId = id
    if (copiedTimer) clearTimeout(copiedTimer)
    copiedTimer = setTimeout(() => {
      copiedId = null
      copiedTimer = null
    }, 1500)
  }

  async function handleCopy(item: ClipboardSnippet) {
    if (item.kind === 'image' && (item.imagePath || item.imageData)) {
      try {
        if (item.imagePath && typeof CopyClipboardImageFile === 'function') {
          await CopyClipboardImageFile(item.imagePath)
        } else if (item.imageData && typeof CopyClipboardImage === 'function') {
          await CopyClipboardImage(item.imageData)
        }
        markCopied(item.id)
      } catch {
        // Ignore clipboard write errors
      }
      return
    }

    try {
      await CopyShelfTextToClipboard(item.text)
      markCopied(item.id)
    } catch {
      try {
        await navigator.clipboard?.writeText(item.text)
        markCopied(item.id)
      } catch {
        // Ignore clipboard write errors
      }
    }
  }

  function handleOpenClipboard() {
    if (!canOpenPage || typeof navigate !== 'function') return
    navigate(ClipboardPage, clipboardConfig, true)
  }

  function formatSnippetPreview(item: ClipboardSnippet): string {
    if (item.label?.trim()) return item.label.trim()
    return item.text.replace(/\s+/g, ' ').trim()
  }
</script>

<WidgetFrame
  id="quickClipboard"
  {size}
  {showMenuButton}
  {onreorder}
  {oncontextmenu}
>
  {#if active}
    <BentoCard variant="bento" class="optin-widget">
      <div class="optin-header">
        <button
          type="button"
          class="optin-title-btn"
          disabled={!canOpenPage}
          onclick={handleOpenClipboard}
        >
          <IconBadge icon={Clipboard} color="surface" size="sm" />
          <span class="optin-title">
            {$tStore('widgets.quick_clipboard_title')}
          </span>
          {#if canOpenPage}
            <ChevronRight size={14} class="optin-nav-chevron" />
          {/if}
        </button>
      </div>

      <div class="optin-body">
        {#if visibleItems.length === 0}
          <div class="optin-empty-wrap">
            <EmptyState
              seamless={true}
              icon={Clipboard}
              title={$tStore('widgets.quick_clipboard_empty')}
            />
          </div>
        {:else}
          <div class="optin-list no-swipe no-drag">
            {#each visibleItems as item (item.id)}
              <button
                type="button"
                class="optin-list-row"
                class:is-copied={copiedId === item.id}
                use:islandTooltip={{ text: $tStore('common.copy') }}
                onclick={() => handleCopy(item)}
              >
                <span class="optin-row-icon">
                  {#if item.kind === 'image'}
                    <Image size={12} />
                  {:else}
                    <Copy size={12} />
                  {/if}
                </span>
                <span class="optin-row-text">{formatSnippetPreview(item)}</span>
                {#if copiedId === item.id}
                  <span class="optin-row-copied-label">
                    <Check size={12} />
                    <span>{$tStore('widgets.quick_clipboard_copied')}</span>
                  </span>
                {/if}
              </button>
            {/each}
          </div>
        {/if}
      </div>
    </BentoCard>
  {/if}
</WidgetFrame>

<style src="./styles/OptInWidgets.css"></style>
