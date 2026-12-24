<!--
  @component FlashcardsImportExportPanel
  @description Deck JSON/CSV/Markdown/bulk import and export panel with target deck picker and live preview.
-->
<script lang="ts">
  import { Download, Upload } from 'lucide-svelte'
  import BentoCard from '../../components/BentoCard.svelte'
  import CustomSelect from '../../components/CustomSelect.svelte'
  import {
    parseImportText,
    type FlashcardDeck
  } from '../../stores/flashcardsStore'
  import { tStore } from '../../store'

  interface Props {
    decks: FlashcardDeck[]
    targetDeckId: string
    importText: string
    importFeedback: string
    onExport: (format: 'json' | 'csv') => void
    onImportFile: (e: Event) => void
    onImportText: () => void
    onCancel: () => void
  }

  let {
    decks,
    targetDeckId = $bindable(),
    importText = $bindable(),
    importFeedback,
    onExport,
    onImportFile,
    onImportText,
    onCancel
  }: Props = $props()

  const deckOptions = $derived(
    decks.map((d) => ({ value: d.id, label: d.name }))
  )

  const previewCards = $derived(parseImportText(importText))
</script>

<BentoCard variant="bento" class="fc-form-card">
  <div class="fc-io-header">
    <span class="fc-side-tag">
      {$tStore('flashcards.import_export')}
    </span>
    <div class="fc-form-actions">
      <button
        type="button"
        class="fc-btn secondary"
        onclick={() => onExport('json')}
      >
        <Download size={12} />
        <span>JSON</span>
      </button>
      <button
        type="button"
        class="fc-btn secondary"
        onclick={() => onExport('csv')}
      >
        <Download size={12} />
        <span>CSV</span>
      </button>
    </div>
  </div>

  {#if deckOptions.length > 0}
    <div class="fc-io-deck-row">
      <span class="fc-io-label">{$tStore('flashcards.target_deck')}</span>
      <CustomSelect options={deckOptions} bind:value={targetDeckId} />
    </div>
  {/if}

  <textarea
    class="fc-textarea"
    rows="4"
    placeholder={$tStore('flashcards.import_placeholder')}
    bind:value={importText}></textarea>

  {#if previewCards.length > 0}
    <div class="fc-io-preview">
      <span class="fc-io-preview-count">
        {$tStore('flashcards.import_preview_count', {
          count: previewCards.length
        })}
      </span>
      {#each previewCards.slice(0, 3) as card, idx (`prev-${idx}`)}
        <div class="fc-io-preview-row">
          <span class="fc-io-prev-front">{card.front}</span>
          <span class="fc-io-prev-back">{card.back}</span>
        </div>
      {/each}
    </div>
  {/if}

  {#if importFeedback}
    <span class="fc-io-feedback">{importFeedback}</span>
  {/if}

  <div class="fc-form-actions">
    <label class="fc-btn secondary fc-file-label">
      <Upload size={12} />
      <span>{$tStore('flashcards.import_file')}</span>
      <input
        type="file"
        accept=".json,.csv,.txt,.md"
        class="fc-hidden-file"
        onchange={onImportFile}
      />
    </label>
    <button type="button" class="fc-btn secondary" onclick={onCancel}>
      {$tStore('common.cancel')}
    </button>
    <button
      type="button"
      class="fc-btn primary"
      disabled={previewCards.length === 0}
      onclick={onImportText}
    >
      {$tStore('flashcards.import_btn')}
    </button>
  </div>
</BentoCard>

<style src="../styles/flashcards/FlashcardsImportExportPanel.css"></style>
