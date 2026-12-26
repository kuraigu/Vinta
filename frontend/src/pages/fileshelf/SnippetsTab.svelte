<!--
  @component SnippetsTab
  @description Clipboard snippet quick-stack composer and list inside FileShelfPage.
-->
<script lang="ts">
  import { onDestroy } from 'svelte'
  import {
    Plus,
    ClipboardPaste,
    Clipboard,
    Check,
    Copy,
    X
  } from 'lucide-svelte'
  import { CopyShelfTextToClipboard } from '../../../bindings/Vinta/backend/app'
  import EmptyState from '../../components/EmptyState.svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import { t, tStore } from '../../store'
  import {
    clipboardStackStore,
    addClipboardSnippet,
    removeClipboardSnippet
  } from '../../stores/clipboardStackStore'

  interface Props {
    onSaveFromClipboard: () => Promise<void>
    onCopyFeedback: (msg: string) => void
  }

  let { onSaveFromClipboard, onCopyFeedback }: Props = $props()

  let snippetDraft = $state('')
  let copiedSnippetId = $state<string | null>(null)
  let copyFeedbackTimer: ReturnType<typeof setTimeout> | null = null

  onDestroy(() => {
    if (copyFeedbackTimer) {
      clearTimeout(copyFeedbackTimer)
      copyFeedbackTimer = null
    }
  })

  function setSnippetCopyFeedback(message: string, snippetId: string | null) {
    copiedSnippetId = snippetId
    onCopyFeedback(message)
    if (copyFeedbackTimer) clearTimeout(copyFeedbackTimer)
    copyFeedbackTimer = setTimeout(() => {
      copiedSnippetId = null
      onCopyFeedback('')
      copyFeedbackTimer = null
    }, 1800)
  }

  function handleAddSnippetDraft() {
    if (!snippetDraft.trim()) return
    addClipboardSnippet(snippetDraft)
    snippetDraft = ''
  }

  async function handleCopySnippet(id: string, text: string) {
    try {
      await CopyShelfTextToClipboard(text)
      setSnippetCopyFeedback(t('common.copied'), id)
    } catch {
      try {
        await navigator.clipboard.writeText(text)
        setSnippetCopyFeedback(t('common.copied'), id)
      } catch {
        setSnippetCopyFeedback(t('fileshelf.copy_failed_status'), null)
      }
    }
  }
</script>

<div class="snippets-stack-container no-swipe no-drag">
  <div class="snippet-composer-row">
    <input
      type="text"
      class="snippet-draft-input"
      bind:value={snippetDraft}
      placeholder={$tStore('fileshelf.snippet_placeholder')}
      onkeydown={(e) => {
        if (e.key === 'Enter') {
          e.preventDefault()
          handleAddSnippetDraft()
        }
      }}
    />
    <button
      type="button"
      class="snippet-action-btn"
      onclick={handleAddSnippetDraft}
      aria-label={$tStore('fileshelf.add_snippet')}
      use:islandTooltip={$tStore('fileshelf.add_snippet')}
    >
      <Plus size={14} />
    </button>
    <button
      type="button"
      class="snippet-action-btn"
      onclick={() => void onSaveFromClipboard()}
      aria-label={$tStore('fileshelf.save_clipboard')}
      use:islandTooltip={$tStore('fileshelf.save_clipboard')}
    >
      <ClipboardPaste size={14} />
    </button>
  </div>

  {#if $clipboardStackStore.length === 0}
    <EmptyState
      seamless={true}
      icon={Clipboard}
      title={$tStore('fileshelf.snippets_empty')}
      actionLabel={$tStore('fileshelf.save_clipboard')}
      onAction={() => void onSaveFromClipboard()}
    />
  {:else}
    <div class="snippets-list" role="list">
      {#each $clipboardStackStore as snippet (snippet.id)}
        {@const isCopied = copiedSnippetId === snippet.id}
        <div class="snippet-row-card" role="listitem">
          <span
            class="snippet-preview-text"
            use:islandTooltip={snippet.text}
          >
            {snippet.text}
          </span>
          <button
            type="button"
            class="snippet-action-btn"
            class:is-copied={isCopied}
            onclick={() => void handleCopySnippet(snippet.id, snippet.text)}
            aria-label={$tStore('fileshelf.copy_snippet')}
            use:islandTooltip={isCopied
              ? $tStore('common.copied')
              : $tStore('fileshelf.copy_snippet')}
          >
            {#if isCopied}
              <Check size={14} />
            {:else}
              <Copy size={14} />
            {/if}
          </button>
          <button
            type="button"
            class="snippet-action-btn danger-btn"
            onclick={() => removeClipboardSnippet(snippet.id)}
            aria-label={$tStore('common.delete')}
            use:islandTooltip={$tStore('common.delete')}
          >
            <X size={14} />
          </button>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style src="../styles/fileshelf/SnippetsTab.css"></style>
