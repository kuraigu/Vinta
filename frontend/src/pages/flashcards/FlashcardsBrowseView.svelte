<!--
  @component FlashcardsBrowseView
  @description Searchable card browser with inline edit and delete actions.
-->
<script lang="ts">
  import { Pencil, Trash2 } from 'lucide-svelte'
  import BentoCard from '../../components/BentoCard.svelte'
  import SearchInput from '../../components/SearchInput.svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import { tStore } from '../../store'
  import type { Flashcard } from '../../stores/flashcardsStore'

  interface Props {
    browseQuery: string
    filteredCards: Flashcard[]
    editingCardId: string | null
    editCardFront: string
    editCardBack: string
    onStartEdit: (card: Flashcard) => void
    onCancelEdit: () => void
    onSaveEdit: () => void
    onDeleteCard: (card: Flashcard) => void
  }

  let {
    browseQuery = $bindable(),
    filteredCards,
    editingCardId,
    editCardFront = $bindable(),
    editCardBack = $bindable(),
    onStartEdit,
    onCancelEdit,
    onSaveEdit,
    onDeleteCard
  }: Props = $props()
</script>

<div class="fc-browse-wrap">
  <SearchInput
    bind:value={browseQuery}
    placeholder={$tStore('flashcards.search_cards')}
    variant="rounded"
    size="sm"
    enableShortcut={false}
  />
  {#if filteredCards.length === 0}
    <BentoCard variant="bento" class="fc-empty-card">
      <span class="fc-empty-title">
        {$tStore('flashcards.no_matching_cards')}
      </span>
    </BentoCard>
  {:else}
    <div class="fc-browse-list">
      {#each filteredCards as card (card.id)}
        {#if editingCardId === card.id}
          <BentoCard variant="bento" class="fc-form-card">
            <textarea
              class="fc-textarea"
              rows="2"
              bind:value={editCardFront}></textarea>
            <textarea
              class="fc-textarea"
              rows="2"
              bind:value={editCardBack}></textarea>
            <div class="fc-form-actions">
              <button type="button" class="fc-btn secondary" onclick={onCancelEdit}>
                {$tStore('common.cancel')}
              </button>
              <button
                type="button"
                class="fc-btn primary"
                disabled={!editCardFront.trim() || !editCardBack.trim()}
                onclick={onSaveEdit}
              >
                {$tStore('common.save')}
              </button>
            </div>
          </BentoCard>
        {:else}
          <BentoCard variant="bento" class="fc-browse-row">
            <div class="fc-browse-text">
              <span class="fc-browse-front">{card.front}</span>
              <span class="fc-browse-back">{card.back}</span>
            </div>
            <div class="fc-browse-actions">
              <button
                type="button"
                class="fc-row-action-btn"
                use:islandTooltip={{
                  text: $tStore('common.edit'),
                  position: 'left'
                }}
                aria-label={$tStore('common.edit')}
                onclick={() => onStartEdit(card)}
              >
                <Pencil size={14} />
              </button>
              <button
                type="button"
                class="fc-row-action-btn danger"
                use:islandTooltip={{
                  text: $tStore('flashcards.delete_card'),
                  position: 'left'
                }}
                aria-label={$tStore('flashcards.delete_card')}
                onclick={() => onDeleteCard(card)}
              >
                <Trash2 size={14} />
              </button>
            </div>
          </BentoCard>
        {/if}
      {/each}
    </div>
  {/if}
</div>

<style src="../styles/flashcards/FlashcardsBrowseView.css"></style>
