<!--
  @component FlashcardsStudyView
  @description Study card surface with daily goal bar, typing answer mode, cloze rendering, images, and session summary.
-->
<script lang="ts">
  import { BookOpen, CheckCircle2, Keyboard, RotateCw, X } from 'lucide-svelte'
  import BentoCard from '../../components/BentoCard.svelte'
  import IconBadge from '../../components/IconBadge.svelte'
  import { GetFlashcardImageDataURL } from '../../../bindings/Vinta/backend/app.js'
  import { islandTooltip } from '../../services/islandTooltip'
  import { tStore } from '../../store'
  import {
    checkTypedAnswer,
    extractClozeAnswers,
    getNextIntervalLabel,
    parseClozeSegments,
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
    typingMode: boolean
    dailyGoal: number
    reviewedToday: number
    sessionReviewed: number
    sessionTotal: number
    sessionRatings: Record<ReviewRating, number>
    sessionStartedAt: number
    onToggleTypingMode: () => void
    onUpdateDailyGoal: (goal: number) => void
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
    typingMode,
    dailyGoal,
    reviewedToday,
    sessionReviewed,
    sessionTotal,
    sessionRatings,
    sessionStartedAt,
    onToggleTypingMode,
    onUpdateDailyGoal,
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

  let typedAnswer = $state('')
  let checkedResult = $state<boolean | null>(null)
  let editingGoal = $state(false)
  let goalDraft = $state(String(20))
  let faceImageUrl = $state('')

  const isCloze = $derived(currentCard?.kind === 'cloze')
  const expectedAnswer = $derived.by(() => {
    if (!currentCard) return ''
    if (currentCard.kind === 'cloze') {
      return extractClozeAnswers(currentCard.front).join(', ')
    }
    return promptFaceIsBack ? currentCard.front : currentCard.back
  })

  const activeImageName = $derived.by(() => {
    if (!currentCard) return ''
    return promptFaceIsBack
      ? currentCard.backImage || ''
      : currentCard.frontImage || ''
  })

  function loadFaceImage() {
    const imgName = activeImageName
    if (!imgName || typeof GetFlashcardImageDataURL !== 'function') {
      faceImageUrl = ''
      return
    }
    void GetFlashcardImageDataURL(imgName)
      .then((url) => {
        faceImageUrl = url || ''
      })
      .catch(() => {
        faceImageUrl = ''
      })
  }

  $effect(loadFaceImage)

  function resetTypingOnCardChange() {
    void currentCard?.id
    typedAnswer = ''
    checkedResult = null
  }

  $effect(resetTypingOnCardChange)

  function handleCheckTyped() {
    if (!currentCard) return
    checkedResult = checkTypedAnswer(typedAnswer, expectedAnswer)
    onShowAnswer()
  }

  const goalPct = $derived(
    Math.min(100, Math.round((reviewedToday / Math.max(1, dailyGoal)) * 100))
  )

  const elapsedMinutes = $derived(
    Math.max(1, Math.round((Date.now() - sessionStartedAt) / 60000))
  )
</script>

<div class="fc-goal-row">
  <div class="fc-goal-info">
    <span class="fc-goal-label">
      {$tStore('flashcards.daily_goal')}: {reviewedToday}/{dailyGoal}
    </span>
    <div class="fc-goal-track">
      <div class="fc-goal-fill" style:width="{goalPct}%"></div>
    </div>
  </div>
  {#if editingGoal}
    <input
      type="number"
      min="1"
      max="500"
      class="fc-goal-input"
      bind:value={goalDraft}
      onkeydown={(e) => {
        if (e.key === 'Enter') {
          onUpdateDailyGoal(Number(goalDraft) || dailyGoal)
          editingGoal = false
        }
        if (e.key === 'Escape') editingGoal = false
      }}
      onblur={() => {
        onUpdateDailyGoal(Number(goalDraft) || dailyGoal)
        editingGoal = false
      }}
    />
  {:else}
    <button
      type="button"
      class="fc-goal-edit-btn"
      onclick={() => {
        goalDraft = String(dailyGoal)
        editingGoal = true
      }}
    >
      {$tStore('common.edit')}
    </button>
  {/if}
  <button
    type="button"
    class="fc-row-action-btn"
    class:is-active={typingMode}
    use:islandTooltip={{
      text: $tStore('flashcards.typing_mode'),
      position: 'left'
    }}
    aria-label={$tStore('flashcards.typing_mode')}
    onclick={onToggleTypingMode}
  >
    <Keyboard size={14} />
  </button>
</div>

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
            {isCloze
              ? $tStore('flashcards.kind_cloze')
              : promptFaceIsBack
                ? $tStore('flashcards.back')
                : $tStore('flashcards.front')}
          </span>
          {#if reverseCards && !isCloze}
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
        {#if faceImageUrl}
          <img src={faceImageUrl} alt="" class="fc-face-image" />
        {/if}

        {#if isCloze}
          <p class="fc-face-text fc-face-text-lg">
            {#each parseClozeSegments(currentCard.front) as seg, idx (`cz-${idx}`)}
              {#if seg.isBlank}
                {#if flipped}
                  <span class="fc-cloze-reveal">{seg.text}</span>
                {:else}
                  <span class="fc-cloze-blank">[...]</span>
                {/if}
              {:else}
                {seg.text}
              {/if}
            {/each}
          </p>
        {:else}
          <p class="fc-face-text fc-face-text-lg">
            {promptFaceIsBack ? currentCard.back : currentCard.front}
          </p>
        {/if}
      </button>

      {#if typingMode && !flipped}
        <div class="fc-typing-row">
          <input
            type="text"
            class="fc-input"
            placeholder={$tStore('flashcards.type_answer_placeholder')}
            bind:value={typedAnswer}
            onkeydown={(e) => {
              if (e.key === 'Enter') {
                e.preventDefault()
                handleCheckTyped()
              }
            }}
          />
          <button
            type="button"
            class="fc-btn primary"
            onclick={handleCheckTyped}
          >
            {$tStore('flashcards.check_answer')}
          </button>
        </div>
      {/if}

      {#if typingMode && flipped && checkedResult !== null}
        <div
          class="fc-type-feedback"
          class:is-correct={checkedResult}
          class:is-wrong={!checkedResult}
        >
          {checkedResult
            ? $tStore('flashcards.answer_correct')
            : $tStore('flashcards.answer_incorrect', { answer: expectedAnswer })}
        </div>
      {/if}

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
        {:else if !typingMode}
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
  <BentoCard variant="bento" class="fc-empty-card fc-summary-card">
    <div class="fc-empty-left">
      <IconBadge icon={CheckCircle2} color="emerald" size="lg" />
      <div class="fc-summary-copy">
        <span class="fc-empty-title">
          {$tStore('flashcards.all_caught_up')}
        </span>
        {#if sessionReviewed > 0}
          <span class="fc-summary-stats">
            {sessionReviewed} reviewed · {elapsedMinutes}m ·
            {sessionRatings.again} / {sessionRatings.good} / {sessionRatings.easy}
          </span>
        {/if}
      </div>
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
