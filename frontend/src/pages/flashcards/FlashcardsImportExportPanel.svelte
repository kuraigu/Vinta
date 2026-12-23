<!--
  @component FlashcardsImportExportPanel
  @description Deck JSON/CSV import and export card panel.
-->
<script lang="ts">
  import { Download, Upload } from 'lucide-svelte'
  import BentoCard from '../../components/BentoCard.svelte'
  import { tStore } from '../../store'

  interface Props {
    importText: string
    importFeedback: string
    onExport: (format: 'json' | 'csv') => void
    onImportFile: (e: Event) => void
    onImportText: () => void
    onCancel: () => void
  }

  let {
    importText = $bindable(),
    importFeedback,
    onExport,
    onImportFile,
    onImportText,
    onCancel
  }: Props = $props()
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
  <textarea
    class="fc-textarea"
    rows="3"
    placeholder={$tStore('flashcards.import_placeholder')}
    bind:value={importText}></textarea>
  {#if importFeedback}
    <span class="fc-io-feedback">{importFeedback}</span>
  {/if}
  <div class="fc-form-actions">
    <label class="fc-btn secondary fc-file-label">
      <Upload size={12} />
      <span>{$tStore('flashcards.import_file')}</span>
      <input
        type="file"
        accept=".json,.csv,.txt"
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
      disabled={!importText.trim()}
      onclick={onImportText}
    >
      {$tStore('flashcards.import_btn')}
    </button>
  </div>
</BentoCard>

<style src="../styles/flashcards/FlashcardsImportExportPanel.css"></style>
