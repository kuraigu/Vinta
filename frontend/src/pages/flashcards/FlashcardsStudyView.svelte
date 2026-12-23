<!--
  @component FlashcardsStudyView
  @description Study card surface with flip/swipe gestures, rating buttons, and empty/done states.
-->
<script lang="ts">
  import { BookOpen, CheckCircle2, RotateCw, X } from 'lucide-svelte'
  import BentoCard from '../../components/BentoCard.svelte'
  import IconBadge from '../../components/IconBadge.svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import { tStore } from '../../store'
  import {
    getNextIntervalLabel,
    type Flashcard,
    type ReviewRating
  } from '../../stores/flashcardsStore'

  interface Props {
    hasDeck: boolean
    hasCards: boolean
    currentCard: Flashcard | null
    flipped: boolean
    reverseCards: boolean
    promptFaceIsBack: boolean
    sessionReviewed: number
    sessionTotal: number
    onToggleFlip: () => void
    onShowAnswer: () => void
    onRate: (rating: ReviewRating) => void
    onDeleteCard: (card: Flashcard) => void
    onRestoreStarter: () => void
    onAddFirstCard: () => void
    onPracticeAll: () => void
    onPointerDown: (e: PointerEvent) => void
    onPointerUp: (e: PointerEvent) => void
  }

  let {
    hasDeck,
    hasCards,
    currentCard,
    flipped,
    reverseCards,
    promptFaceIsBack,
    sessionReviewed,
    sessionTotal,
    onToggleFlip,
    onShowAnswer,
    onRate,
    onDeleteCard,
    onRestoreStarter,
    onAddFirstCard,
    onPracticeAll,
    onPointerDown,
    onPointerUp
  }: Props = $props()
</script>

{#if !hasDeck || !hasCards}
  <BentoCard variant="bento" class="fc-empty-card">
    <div class="fc-empty-left">
      <IconBadge icon={BookOpen} color="slate" size="lg" />
      <span class="fc-empty-title">
        {$tStore('flashcards.empty_deck')}
      </span>
    </div>
    <div class="fc-form-actions">
      <button type="button" class="fc-btn secondary" onclick={onRestoreStarter}>
        {$tStore('flashcards.restore_starter')}
      </button>
      <button type="button" class="fc-btn primary" onclick={onAddFirstCard}>
        {$tStore('flashcards.add_first_card')}
      </button>
    </div>
  </BentoCard>
{:else if currentCard}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class="fc-study-wrap"
    onpointerdown={onPointerDown}
    onpointerup={onPointerUp}
  >
    <BentoCard variant="bento" class="fc-study-card">
      <div class="fc-card-meta">
        <div class="fc-meta-left">
          <span class="fc-side-tag" class:is-answer={flipped}>
            {promptFaceIsBack
              ? $tStore('flashcards.back')
              : $tStore('flashcards.front')}
          </span>
          {#if reverseCards}
            <span class="fc-reverse-badge">
              {$tStore('flashcards.reversed_tag')}
            </span>
          {/if}
        </div>
        <div class="fc-meta-right">
          <span class="fc-queue-count">
            {sessionReviewed} / {sessionTotal}
          </span>
          <button
            type="button"
            class="fc-row-action-btn danger"
            use:islandTooltip={{
              text: $tStore('flashcards.delete_card'),
              position: 'left'
            }}
            aria-label={$tStore('flashcards.delete_card')}
            onclick={() => onDeleteCard(currentCard)}
          >
            <X size={14} />
          </button>
        </div>
      </div>

      <button
        type="button"
        class="fc-card-body fc-card-body-centered"
        onclick={onToggleFlip}
        aria-label={$tStore('flashcards.flip_card')}
      >
        <p class="fc-face-text fc-face-text-lg">
          {promptFaceIsBack ? currentCard.back : currentCard.front}
        </p>
      </button>

      <div class="fc-card-footer">
        {#if flipped}
          <div class="fc-rate-grid">
            <button
              type="button"
              class="fc-rate-btn again"
              onclick={() => onRate('again')}
            >
              <span>{$tStore('flashcards.rate_again')}</span>
              <span class="fc-interval-hint">
                {getNextIntervalLabel(currentCard, 'again')}
              </span>
            </button>
            <button
              type="button"
              class="fc-rate-btn good"
              onclick={() => onRate('good')}
            >
              <span>{$tStore('flashcards.rate_good')}</span>
              <span class="fc-interval-hint">
                {getNextIntervalLabel(currentCard, 'good')}
              </span>
            </button>
            <button
              type="button"
              class="fc-rate-btn easy"
              onclick={() => onRate('easy')}
            >
              <span>{$tStore('flashcards.rate_easy')}</span>
              <span class="fc-interval-hint">
                {getNextIntervalLabel(currentCard, 'easy')}
              </span>
            </button>
          </div>
        {:else}
          <button
            type="button"
            class="fc-btn primary fc-show-btn"
            onclick={onShowAnswer}
          >
            <span>{$tStore('flashcards.show_answer')}</span>
          </button>
        {/if}
      </div>
    </BentoCard>
  </div>
{:else}
  <BentoCard variant="bento" class="fc-empty-card">
    <div class="fc-empty-left">
      <IconBadge icon={CheckCircle2} color="emerald" size="lg" />
      <span class="fc-empty-title">
        {$tStore('flashcards.all_caught_up')}
      </span>
    </div>
    <div class="fc-form-actions">
      <button type="button" class="fc-btn secondary" onclick={onPracticeAll}>
        <RotateCw size={12} />
        <span>{$tStore('flashcards.practice_all')}</span>
      </button>
    </div>
  </BentoCard>
{/if}

<style src="../styles/flashcards/FlashcardsStudyView.css"></style>
