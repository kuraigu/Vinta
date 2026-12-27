<!--
  @component QuickScratchpadWidget
  @description Opt-in Home widget with an auto-saved inline scratchpad persisted in localStorage.
-->
<script lang="ts">
  import { onDestroy } from 'svelte'
  import { Check, Copy, Trash2 } from 'lucide-svelte'
  import NotebookPen from '~icons/fluent/note-edit-20-filled'
  import { CopyShelfTextToClipboard } from '../../../bindings/Vinta/backend/app'
  import WidgetFrame from './WidgetFrame.svelte'
  import BentoCard from '../BentoCard.svelte'
  import IconBadge from '../IconBadge.svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import { tStore, type WidgetSizePreset } from '../../store'

  const STORAGE_KEY = 'vinta_home_scratchpad_v1'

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

  function loadScratchpad(): string {
    if (typeof localStorage === 'undefined') return ''
    try {
      return localStorage.getItem(STORAGE_KEY) ?? ''
    } catch {
      return ''
    }
  }

  let text = $state<string>(loadScratchpad())
  let copied = $state(false)
  let saveTimer: ReturnType<typeof setTimeout> | null = null
  let copiedTimer: ReturnType<typeof setTimeout> | null = null

  function persistText(value: string) {
    if (typeof localStorage === 'undefined') return
    try {
      localStorage.setItem(STORAGE_KEY, value)
    } catch {
      // Ignore storage quota errors
    }
  }

  function scheduleSave(value: string) {
    if (saveTimer) clearTimeout(saveTimer)
    saveTimer = setTimeout(() => {
      persistText(value)
      saveTimer = null
    }, 200)
  }

  onDestroy(() => {
    if (saveTimer) {
      clearTimeout(saveTimer)
      saveTimer = null
      persistText(text)
    }
    if (copiedTimer) {
      clearTimeout(copiedTimer)
      copiedTimer = null
    }
  })

  function handleInput() {
    scheduleSave(text)
  }

  function handleBlur() {
    if (saveTimer) {
      clearTimeout(saveTimer)
      saveTimer = null
    }
    persistText(text)
  }

  async function handleCopy() {
    if (!text.trim()) return
    let ok = false
    try {
      await CopyShelfTextToClipboard(text)
      ok = true
    } catch {
      try {
        await navigator.clipboard?.writeText(text)
        ok = true
      } catch {
        // Ignore clipboard errors
      }
    }
    if (!ok) return
    copied = true
    if (copiedTimer) clearTimeout(copiedTimer)
    copiedTimer = setTimeout(() => {
      copied = false
      copiedTimer = null
    }, 1500)
  }

  function handleClear() {
    text = ''
    if (saveTimer) {
      clearTimeout(saveTimer)
      saveTimer = null
    }
    persistText('')
  }
</script>

<WidgetFrame
  id="quickScratchpad"
  {size}
  {showMenuButton}
  {onreorder}
  {oncontextmenu}
>
  {#if active}
    <BentoCard variant="bento" class="optin-widget">
      <div class="optin-header">
        <div class="optin-title-group">
          <IconBadge icon={NotebookPen} color="surface" size="sm" />
          <span class="optin-title">
            {$tStore('widgets.scratchpad_title')}
          </span>
        </div>

        <div class="optin-header-actions no-swipe no-drag">
          <button
            type="button"
            class="optin-icon-btn"
            class:is-success={copied}
            disabled={!text.trim()}
            aria-label={copied
              ? $tStore('common.copied')
              : $tStore('common.copy')}
            use:islandTooltip={{
              text: copied ? $tStore('common.copied') : $tStore('common.copy')
            }}
            onclick={handleCopy}
          >
            {#if copied}
              <Check size={14} />
            {:else}
              <Copy size={14} />
            {/if}
          </button>

          <button
            type="button"
            class="optin-icon-btn"
            disabled={!text}
            aria-label={$tStore('widgets.scratchpad_clear')}
            use:islandTooltip={{ text: $tStore('widgets.scratchpad_clear') }}
            onclick={handleClear}
          >
            <Trash2 size={14} />
          </button>
        </div>
      </div>

      <div class="optin-body">
        <textarea
          class="scratchpad-textarea no-swipe no-drag"
          bind:value={text}
          placeholder={$tStore('widgets.scratchpad_placeholder')}
          aria-label={$tStore('widgets.scratchpad_title')}
          oninput={handleInput}
          onblur={handleBlur}
        ></textarea>
      </div>
    </BentoCard>
  {/if}
</WidgetFrame>

<style src="./styles/OptInWidgets.css"></style>
