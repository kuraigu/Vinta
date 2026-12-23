<!--
  @component FlashcardsDeckBar
  @description Horizontal scrollable deck pill strip with all-decks picker toggle.
-->
<script lang="ts">
  import { ChevronDown } from 'lucide-svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import { tStore } from '../../store'
  import type { FlashcardDeck } from '../../stores/flashcardsStore'

  interface Props {
    decks: FlashcardDeck[]
    activeDeckId: string | null
    showDeckPicker: boolean
    onSelectDeck: (deckId: string) => void
    onToggleDeckPicker: () => void
  }

  let {
    decks,
    activeDeckId,
    showDeckPicker,
    onSelectDeck,
    onToggleDeckPicker
  }: Props = $props()

  let deckBarEl = $state<HTMLDivElement | null>(null)
  let deckPillEls = $state<Record<string, HTMLButtonElement | null>>({})

  function scrollActiveDeckIntoView() {
    if (!activeDeckId) return
    const el = deckPillEls[activeDeckId]
    if (el) {
      el.scrollIntoView({
        behavior: 'smooth',
        inline: 'nearest',
        block: 'nearest'
      })
    }
  }

  $effect(scrollActiveDeckIntoView)

  function handleDeckBarWheel(e: WheelEvent) {
    if (!deckBarEl) return
    if (Math.abs(e.deltaY) > Math.abs(e.deltaX)) {
      deckBarEl.scrollLeft += e.deltaY
      e.preventDefault()
    }
  }
</script>

{#if decks.length > 0}
  <div class="fc-deck-bar-row">
    <div
      bind:this={deckBarEl}
      class="fc-deck-bar"
      role="tablist"
      aria-label={$tStore('flashcards.title')}
      onwheel={handleDeckBarWheel}
    >
      {#each decks as deck (deck.id)}
        {@const isSelected = activeDeckId === deck.id}
        {@const dueInDeck = deck.cards.filter(
          (c) => c.dueAt <= Date.now()
        ).length}
        <button
          bind:this={deckPillEls[deck.id]}
          type="button"
          role="tab"
          aria-selected={isSelected}
          class="fc-deck-pill"
          class:is-active={isSelected}
          onclick={() => onSelectDeck(deck.id)}
        >
          <span class="fc-deck-pill-name">{deck.name}</span>
          <span class="fc-deck-pill-count">
            {dueInDeck > 0 ? dueInDeck : deck.cards.length}
          </span>
        </button>
      {/each}
    </div>
    {#if decks.length > 3}
      <button
        type="button"
        class="fc-deck-all-btn"
        class:is-active={showDeckPicker}
        use:islandTooltip={{
          text: $tStore('flashcards.all_decks'),
          position: 'bottom'
        }}
        aria-label={$tStore('flashcards.all_decks')}
        onclick={onToggleDeckPicker}
      >
        <span>{decks.length}</span>
        <ChevronDown size={12} />
      </button>
    {/if}
  </div>
{/if}

<style src="../styles/flashcards/FlashcardsDeckBar.css"></style>
