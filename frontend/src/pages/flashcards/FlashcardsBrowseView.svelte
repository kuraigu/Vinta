<!--
  @component FlashcardsBrowseView
  @description Searchable card browser with tag filter chips, inline rich card editor, and delete actions.
-->
<script lang="ts">
  import { Pencil, Trash2 } from 'lucide-svelte'
  import BentoCard from '../../components/BentoCard.svelte'
  import SearchInput from '../../components/SearchInput.svelte'
  import FlashcardsCardEditor from './FlashcardsCardEditor.svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import { tStore } from '../../store'
  import type { CardKind, Flashcard } from '../../stores/flashcardsStore'

  interface Props {
    browseQuery: string
    selectedTag: string | null
    availableTags: string[]
    filteredCards: Flashcard[]
    editingCardId: string | null
    editCardFront: string
    editCardBack: string
    editCardKind: CardKind
    editCardTags: string[]
    editCardFrontImage: string
    editCardBackImage: string
    onSelectTag: (tag: string | null) => void
    onStartEdit: (card: Flashcard) => void
    onCancelEdit: () => void
    onSaveEdit: () => void
    onDeleteCard: (card: Flashcard) => void
  }

  let {
    browseQuery = $bindable(),
    selectedTag,
    availableTags,
    filteredCards,
    editingCardId,
    editCardFront = $bindable(),
    editCardBack = $bindable(),
    editCardKind = $bindable<CardKind>('basic'),
    editCardTags = $bindable<string[]>([]),
    editCardFrontImage = $bindable(''),
    editCardBackImage = $bindable(''),
    onSelectTag,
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

  {#if availableTags.length > 0}
    <div class="fc-tag-filter-row">
      <button
        type="button"
        class="fc-filter-chip"
        class:is-active={selectedTag === null}
        onclick={() => onSelectTag(null)}
      >
        {$tStore('common.all')}
      </button>
      {#each availableTags as tag (tag)}
        <button
          type="button"
          class="fc-filter-chip"
          class:is-active={selectedTag === tag}
          onclick={() => onSelectTag(selectedTag === tag ? null : tag)}
        >
          {tag}
        </button>
      {/each}
    </div>
  {/if}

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
          <FlashcardsCardEditor
            bind:front={editCardFront}
            bind:back={editCardBack}
            bind:kind={editCardKind}
            bind:tags={editCardTags}
            bind:frontImage={editCardFrontImage}
            bind:backImage={editCardBackImage}
            onSave={onSaveEdit}
            onCancel={onCancelEdit}
          />
        {:else}
          <BentoCard variant="bento" class="fc-browse-row">
            <div class="fc-browse-text">
              <span class="fc-browse-front">{card.front}</span>
              <span class="fc-browse-back">{card.back}</span>
              {#if card.tags && card.tags.length > 0}
                <div class="fc-browse-tags">
                  {#each card.tags as tag (tag)}
                    <span class="fc-mini-tag">{tag}</span>
                  {/each}
                </div>
              {/if}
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
