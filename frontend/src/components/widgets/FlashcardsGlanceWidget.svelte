<!--
  @component FlashcardsGlanceWidget
  @description Compact Home Bento card displaying due flashcard count and inline quick review.
-->
<script lang="ts">
  import { currentMinuteStore } from '../../stores/clockStore'
  import { getContext, onMount } from 'svelte'
  import { ChevronRight } from 'lucide-svelte'
  import GraduationCap from '~icons/fluent/hat-graduation-20-filled'
  import WidgetFrame from './WidgetFrame.svelte'
  import BentoCard from '../BentoCard.svelte'
  import IconBadge from '../IconBadge.svelte'
  import FlashcardsPage, {
    config as flashcardsConfig
  } from '../../pages/FlashcardsPage.svelte'
  import {
    dueFlashcardsCount,
    flashcardsStore,
    initFlashcardsStore,
    parseClozeSegments,
    reviewFlashcard,
    type ReviewRating
  } from '../../stores/flashcardsStore'
  import {
    pageVisibilityStore,
    tStore,
    type IslandConfig,
    type WidgetSizePreset
  } from '../../store'

  interface Props {
    size?: WidgetSizePreset
    showMenuButton?: boolean
    onreorder?: (sourceId: string, targetId: string) => void
    oncontextmenu?: (e: MouseEvent) => void
  }

  let {
    size = '1x1',
    showMenuButton = false,
    onreorder = undefined,
    oncontextmenu = undefined
  }: Props = $props()

  const navigate =
    getContext<
      (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
    >('navigate')

  let revealed = $state(false)

  onMount(() => {
    void initFlashcardsStore()
  })

  const canOpen = $derived($pageVisibilityStore.flashcards !== false)
  const activeDeck = $derived(
    $flashcardsStore.decks.find(
      (d) => d.id === $flashcardsStore.activeDeckId
    ) ??
      $flashcardsStore.decks[0] ??
      null
  )

  const nextDue = $derived.by(() => {
    const now = $currentMinuteStore
    for (const deck of $flashcardsStore.decks) {
      const card = deck.cards.find((c) => c.dueAt <= now)
      if (card) return { deck, card }
    }
    return null
  })

  function handleQuickRate(e: MouseEvent, rating: ReviewRating) {
    e.stopPropagation()
    if (!nextDue) return
    revealed = false
    reviewFlashcard(nextDue.deck.id, nextDue.card.id, rating)
  }
</script>

<WidgetFrame
  id="flashcards"
  {size}
  {showMenuButton}
  {onreorder}
  {oncontextmenu}
>
  <BentoCard
    variant="bento"
    class="fc-glance-card"
    disabled={!canOpen}
    onclick={() => {
      if (canOpen) navigate(FlashcardsPage, flashcardsConfig, true)
    }}
  >
    <div class="glance-header">
      <div class="glance-title-group">
        <IconBadge icon={GraduationCap} color="surface" size="sm" />
        <span class="glance-title-text">{$tStore('flashcards.title')}</span>
      </div>
      {#if canOpen}
        <ChevronRight size={14} class="glance-nav-chevron" />
      {/if}
    </div>

    {#if nextDue}
      <button
        type="button"
        class="fc-glance-review"
        onclick={(e) => {
          e.stopPropagation()
          revealed = !revealed
        }}
      >
        <span class="fc-glance-prompt">
          {#if nextDue.card.kind === 'cloze'}
            {#each parseClozeSegments(nextDue.card.front) as seg, idx (`gw-${idx}`)}
              {#if seg.isBlank}
                {revealed ? seg.text : '[...]'}
              {:else}
                {seg.text}
              {/if}
            {/each}
          {:else}
            {revealed ? nextDue.card.back : nextDue.card.front}
          {/if}
        </span>
      </button>
      {#if revealed}
        <div class="fc-glance-rate-row">
          <button
            type="button"
            class="fc-glance-rate again"
            onclick={(e) => handleQuickRate(e, 'again')}
          >
            {$tStore('flashcards.rate_again')}
          </button>
          <button
            type="button"
            class="fc-glance-rate good"
            onclick={(e) => handleQuickRate(e, 'good')}
          >
            {$tStore('flashcards.rate_good')}
          </button>
          <button
            type="button"
            class="fc-glance-rate easy"
            onclick={(e) => handleQuickRate(e, 'easy')}
          >
            {$tStore('flashcards.rate_easy')}
          </button>
        </div>
      {/if}
    {:else}
      <div class="fc-glance-body">
        <span class="fc-glance-count">
          {$dueFlashcardsCount > 0
            ? $tStore('flashcards.due_count', { count: $dueFlashcardsCount })
            : $tStore('flashcards.minimal_done')}
        </span>
        {#if activeDeck}
          <span class="fc-glance-deck">{activeDeck.name}</span>
        {/if}
      </div>
    {/if}
  </BentoCard>
</WidgetFrame>

<style src="./styles/FlashcardsGlanceWidget.css"></style>
