<!--
  @component FlashcardsPage
  @description Spaced-repetition micro-study flashcards page with single-row PageHeader and BentoCard study view.
-->
<script module lang="ts">
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 170, h: 36, r: 18 },
    expanded: { w: ISLAND_WIDTH_TIERS.standard, h: 410, r: 28 },
    borderColor: 'var(--vinta-border)',
    glowColor: 'transparent'
  }
</script>

<script lang="ts">
  import { onMount } from 'svelte'
  import {
    GraduationCap,
    Plus,
    Trash2,
    RotateCw,
    CheckCircle2,
    BookOpen,
    MoreVertical,
    FolderPlus,
    Pencil,
    List,
    Search,
    ArrowLeftRight,
    Download,
    Upload,
    X
  } from 'lucide-svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import BentoCard from '../components/BentoCard.svelte'
  import IconBadge from '../components/IconBadge.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import CustomSelect from '../components/CustomSelect.svelte'
  import CustomContextMenu, {
    type ContextMenuItem
  } from '../components/CustomContextMenu.svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import {
    flashcardsStore,
    dueFlashcardsCount,
    initFlashcardsStore,
    setActiveFlashcardDeck,
    createFlashcardDeck,
    renameFlashcardDeck,
    deleteFlashcardDeck,
    addFlashcard,
    updateFlashcard,
    deleteFlashcard,
    reviewFlashcard,
    restoreStarterDeck,
    exportFlashcardDeck,
    importCardsIntoDeck,
    getNextIntervalLabel,
    type ReviewRating,
    type Flashcard
  } from '../stores/flashcardsStore'
  import { tStore } from '../store'

  interface Props {
    expanded?: boolean
  }

  let { expanded = false }: Props = $props()

  let flipped = $state(false)
  let practiceAll = $state(false)
  let reverseCards = $state(false)
  let browseMode = $state(false)
  let browseQuery = $state('')
  let editingCardId = $state<string | null>(null)
  let editCardFront = $state('')
  let editCardBack = $state('')

  let showAddCard = $state(false)
  let showNewDeck = $state(false)
  let showRenameDeck = $state(false)
  let showImportExport = $state(false)

  let newDeckName = $state('')
  let renameDeckValue = $state('')
  let newFront = $state('')
  let newBack = $state('')
  let importText = $state('')
  let importFeedback = $state('')

  let sessionReviewed = $state(0)
  let sessionBaselineTotal = $state(0)

  let menuOpen = $state(false)
  let menuCoords = $state({ x: 0, y: 0 })

  onMount(() => {
    void initFlashcardsStore()
  })

  const activeDeck = $derived(
    $flashcardsStore.decks.find(
      (d) => d.id === $flashcardsStore.activeDeckId
    ) ??
      $flashcardsStore.decks[0] ??
      null
  )

  const deckOptions = $derived(
    $flashcardsStore.decks.map((d) => ({
      value: d.id,
      label: `${d.name} (${d.cards.length})`
    }))
  )

  const dueCards = $derived.by(() => {
    if (!activeDeck) return []
    const now = Date.now()
    return activeDeck.cards.filter((c) => c.dueAt <= now)
  })

  const studyQueue = $derived(
    practiceAll ? (activeDeck?.cards ?? []) : dueCards
  )

  const currentCard = $derived(studyQueue[0] ?? null)

  const filteredBrowseCards = $derived.by(() => {
    if (!activeDeck) return []
    const q = browseQuery.trim().toLowerCase()
    if (!q) return activeDeck.cards
    return activeDeck.cards.filter(
      (c) =>
        c.front.toLowerCase().includes(q) || c.back.toLowerCase().includes(q)
    )
  })

  const sessionTotal = $derived(
    Math.max(sessionBaselineTotal, sessionReviewed + studyQueue.length)
  )
  const sessionProgressRatio = $derived(
    sessionTotal > 0 ? Math.min(1, sessionReviewed / sessionTotal) : 0
  )

  const promptFaceIsBack = $derived(reverseCards ? !flipped : flipped)

  function resetSessionCounters() {
    sessionReviewed = 0
    sessionBaselineTotal = studyQueue.length
  }

  function closeSubPanels() {
    showAddCard = false
    showNewDeck = false
    showRenameDeck = false
    showImportExport = false
    importFeedback = ''
  }

  function handleRate(rating: ReviewRating) {
    if (!activeDeck || !currentCard) return
    if (sessionBaselineTotal === 0) {
      sessionBaselineTotal = studyQueue.length
    }
    sessionReviewed += 1
    flipped = false
    reviewFlashcard(activeDeck.id, currentCard.id, rating)
  }

  function handleCreateDeck() {
    if (!newDeckName.trim()) return
    createFlashcardDeck(newDeckName)
    newDeckName = ''
    showNewDeck = false
    flipped = false
    browseMode = false
    resetSessionCounters()
  }

  function handleRenameDeck() {
    if (!activeDeck || !renameDeckValue.trim()) return
    renameFlashcardDeck(activeDeck.id, renameDeckValue)
    showRenameDeck = false
  }

  function handleAddCard() {
    if (!activeDeck || !newFront.trim() || !newBack.trim()) return
    addFlashcard(activeDeck.id, newFront, newBack)
    newFront = ''
    newBack = ''
    showAddCard = false
    flipped = false
  }

  function startEditBrowseCard(card: Flashcard) {
    editingCardId = card.id
    editCardFront = card.front
    editCardBack = card.back
  }

  function saveEditBrowseCard() {
    if (!activeDeck || !editingCardId) return
    if (!editCardFront.trim() || !editCardBack.trim()) return
    updateFlashcard(activeDeck.id, editingCardId, editCardFront, editCardBack)
    editingCardId = null
  }

  function handleExportDeck(format: 'json' | 'csv') {
    if (!activeDeck) return
    const content = exportFlashcardDeck(activeDeck.id, format)
    if (!content) return
    if (navigator.clipboard?.writeText) {
      void navigator.clipboard.writeText(content).catch(() => {})
    }
    const blob = new Blob([content], {
      type: format === 'json' ? 'application/json' : 'text/csv;charset=utf-8'
    })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    const safeName = activeDeck.name
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/(^-|-$)/g, '')
    link.href = url
    link.download = `${safeName || 'deck'}.${format}`
    link.click()
    URL.revokeObjectURL(url)
    importFeedback = $tStore('flashcards.exported_notice', {
      format: format.toUpperCase()
    })
  }

  function handleImportText() {
    if (!activeDeck || !importText.trim()) return
    const count = importCardsIntoDeck(activeDeck.id, importText)
    if (count > 0) {
      importText = ''
      importFeedback = $tStore('flashcards.imported_notice', { count })
    } else {
      importFeedback = $tStore('flashcards.import_invalid')
    }
  }

  function handleImportFile(e: Event) {
    const input = e.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    if (!file || !activeDeck) return
    const reader = new FileReader()
    reader.onload = () => {
      const text = typeof reader.result === 'string' ? reader.result : ''
      const count = importCardsIntoDeck(activeDeck.id, text)
      importFeedback =
        count > 0
          ? $tStore('flashcards.imported_notice', { count })
          : $tStore('flashcards.import_invalid')
    }
    reader.readAsText(file)
    input.value = ''
  }

  function handleStudyKeydown(e: KeyboardEvent) {
    if (
      !expanded ||
      browseMode ||
      showAddCard ||
      showNewDeck ||
      showRenameDeck ||
      showImportExport ||
      editingCardId ||
      !currentCard
    ) {
      return
    }
    const target = e.target as HTMLElement | null
    if (
      target &&
      (target.tagName === 'INPUT' ||
        target.tagName === 'TEXTAREA' ||
        target.isContentEditable)
    ) {
      return
    }
    if (e.code === 'Space') {
      e.preventDefault()
      flipped = !flipped
      return
    }
    if (!flipped) return
    if (e.key === '1') {
      e.preventDefault()
      handleRate('again')
    } else if (e.key === '2') {
      e.preventDefault()
      handleRate('good')
    } else if (e.key === '3') {
      e.preventDefault()
      handleRate('easy')
    }
  }

  function openDeckMenu(e: MouseEvent) {
    e.stopPropagation()
    const rect = (e.currentTarget as HTMLElement).getBoundingClientRect()
    menuCoords = { x: rect.right, y: rect.bottom + 4 }
    menuOpen = !menuOpen
  }

  function getDeckMenuItems(): ContextMenuItem[] {
    const items: ContextMenuItem[] = [
      {
        label: $tStore('flashcards.new_deck'),
        icon: FolderPlus,
        action: () => {
          closeSubPanels()
          showNewDeck = true
        }
      },
      {
        label: $tStore('flashcards.rename_deck'),
        icon: Pencil,
        action: () => {
          if (!activeDeck) return
          closeSubPanels()
          renameDeckValue = activeDeck.name
          showRenameDeck = true
        }
      },
      {
        label: $tStore('flashcards.import_export'),
        icon: Upload,
        action: () => {
          closeSubPanels()
          showImportExport = true
        }
      },
      {
        label: $tStore('flashcards.restore_starter'),
        icon: RotateCw,
        action: () => {
          restoreStarterDeck()
          flipped = false
          practiceAll = false
          browseMode = false
          resetSessionCounters()
        }
      }
    ]
    if (activeDeck && $flashcardsStore.decks.length > 1) {
      items.push({
        label: $tStore('flashcards.delete_deck'),
        icon: Trash2,
        danger: true,
        action: () => {
          if (activeDeck) deleteFlashcardDeck(activeDeck.id)
          resetSessionCounters()
        }
      })
    }
    return items
  }
</script>

<svelte:window onkeydown={handleStudyKeydown} />

<IslandPage {expanded}>
  {#snippet minimal()}
    <div class="flashcards-minimal">
      <GraduationCap size={14} />
      <span>
        {$dueFlashcardsCount > 0
          ? $tStore('flashcards.minimal_due', { count: $dueFlashcardsCount })
          : $tStore('flashcards.minimal_done')}
      </span>
    </div>
  {/snippet}

  {#snippet expandedContent()}
    <div class="flashcards-page" data-vinta="flashcards-page">
      <PageHeader title={$tStore('flashcards.title')}>
        {#snippet actions()}
          {#if deckOptions.length > 0}
            <div class="fc-deck-select">
              <CustomSelect
                options={deckOptions}
                value={activeDeck?.id ?? ''}
                onChange={(val) => {
                  setActiveFlashcardDeck(val)
                  flipped = false
                  practiceAll = false
                  browseMode = false
                  editingCardId = null
                  closeSubPanels()
                  resetSessionCounters()
                }}
              />
            </div>
          {/if}
          {#if activeDeck}
            <HeaderActionButton
              variant="ghost"
              tooltip={{
                text: $tStore('flashcards.reverse_mode'),
                position: 'bottom'
              }}
              ariaLabel={$tStore('flashcards.reverse_mode')}
              onclick={() => {
                reverseCards = !reverseCards
                flipped = false
              }}
            >
              <ArrowLeftRight size={16} />
            </HeaderActionButton>
            <HeaderActionButton
              variant="ghost"
              tooltip={{
                text: browseMode
                  ? $tStore('flashcards.study_mode')
                  : $tStore('flashcards.browse_cards'),
                position: 'bottom'
              }}
              ariaLabel={browseMode
                ? $tStore('flashcards.study_mode')
                : $tStore('flashcards.browse_cards')}
              onclick={() => {
                closeSubPanels()
                browseMode = !browseMode
                editingCardId = null
              }}
            >
              <List size={16} />
            </HeaderActionButton>
            <HeaderActionButton
              variant="ghost"
              tooltip={{
                text: $tStore('flashcards.add_card'),
                position: 'bottom'
              }}
              ariaLabel={$tStore('flashcards.add_card')}
              onclick={() => {
                const next = !showAddCard
                closeSubPanels()
                showAddCard = next
              }}
            >
              <Plus size={16} />
            </HeaderActionButton>
          {/if}
          <HeaderActionButton
            variant="ghost"
            ariaLabel={$tStore('common.more')}
            onclick={openDeckMenu}
          >
            <MoreVertical size={16} />
          </HeaderActionButton>
        {/snippet}
      </PageHeader>

      <ScrollView class="fc-scroll-area">
        {#if showNewDeck}
          <BentoCard variant="bento" class="fc-form-card">
            <input
              type="text"
              class="fc-input"
              placeholder={$tStore('flashcards.deck_name_placeholder')}
              bind:value={newDeckName}
              onkeydown={(e) => {
                if (e.key === 'Enter') handleCreateDeck()
              }}
            />
            <div class="fc-form-actions">
              <button
                type="button"
                class="fc-btn secondary"
                onclick={() => (showNewDeck = false)}
              >
                {$tStore('common.cancel')}
              </button>
              <button
                type="button"
                class="fc-btn primary"
                disabled={!newDeckName.trim()}
                onclick={handleCreateDeck}
              >
                {$tStore('flashcards.create_deck')}
              </button>
            </div>
          </BentoCard>
        {:else if showRenameDeck && activeDeck}
          <BentoCard variant="bento" class="fc-form-card">
            <input
              type="text"
              class="fc-input"
              placeholder={$tStore('flashcards.deck_name_placeholder')}
              bind:value={renameDeckValue}
              onkeydown={(e) => {
                if (e.key === 'Enter') handleRenameDeck()
              }}
            />
            <div class="fc-form-actions">
              <button
                type="button"
                class="fc-btn secondary"
                onclick={() => (showRenameDeck = false)}
              >
                {$tStore('common.cancel')}
              </button>
              <button
                type="button"
                class="fc-btn primary"
                disabled={!renameDeckValue.trim()}
                onclick={handleRenameDeck}
              >
                {$tStore('common.save')}
              </button>
            </div>
          </BentoCard>
        {:else if showImportExport && activeDeck}
          <BentoCard variant="bento" class="fc-form-card">
            <div class="fc-io-header">
              <span class="fc-side-tag">
                {$tStore('flashcards.import_export')}
              </span>
              <div class="fc-form-actions">
                <button
                  type="button"
                  class="fc-btn secondary"
                  onclick={() => handleExportDeck('json')}
                >
                  <Download size={12} />
                  <span>JSON</span>
                </button>
                <button
                  type="button"
                  class="fc-btn secondary"
                  onclick={() => handleExportDeck('csv')}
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
                  onchange={handleImportFile}
                />
              </label>
              <button
                type="button"
                class="fc-btn secondary"
                onclick={() => (showImportExport = false)}
              >
                {$tStore('common.cancel')}
              </button>
              <button
                type="button"
                class="fc-btn primary"
                disabled={!importText.trim()}
                onclick={handleImportText}
              >
                {$tStore('flashcards.import_btn')}
              </button>
            </div>
          </BentoCard>
        {:else if showAddCard && activeDeck}
          <BentoCard variant="bento" class="fc-form-card">
            <textarea
              class="fc-textarea"
              rows="2"
              placeholder={$tStore('flashcards.front_placeholder')}
              bind:value={newFront}></textarea>
            <textarea
              class="fc-textarea"
              rows="2"
              placeholder={$tStore('flashcards.back_placeholder')}
              bind:value={newBack}></textarea>
            <div class="fc-form-actions">
              <button
                type="button"
                class="fc-btn secondary"
                onclick={() => (showAddCard = false)}
              >
                {$tStore('common.cancel')}
              </button>
              <button
                type="button"
                class="fc-btn primary"
                disabled={!newFront.trim() || !newBack.trim()}
                onclick={handleAddCard}
              >
                {$tStore('common.save')}
              </button>
            </div>
          </BentoCard>
        {:else if browseMode && activeDeck}
          <div class="fc-browse-wrap">
            <div class="fc-search-row">
              <Search size={14} />
              <input
                type="text"
                class="fc-input"
                placeholder={$tStore('flashcards.search_cards')}
                bind:value={browseQuery}
              />
            </div>
            {#if filteredBrowseCards.length === 0}
              <BentoCard variant="bento" class="fc-empty-card">
                <span class="fc-empty-title">
                  {$tStore('flashcards.no_matching_cards')}
                </span>
              </BentoCard>
            {:else}
              <div class="fc-browse-list">
                {#each filteredBrowseCards as card (card.id)}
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
                        <button
                          type="button"
                          class="fc-btn secondary"
                          onclick={() => (editingCardId = null)}
                        >
                          {$tStore('common.cancel')}
                        </button>
                        <button
                          type="button"
                          class="fc-btn primary"
                          disabled={!editCardFront.trim() ||
                            !editCardBack.trim()}
                          onclick={saveEditBrowseCard}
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
                          class="fc-card-delete"
                          use:islandTooltip={{
                            text: $tStore('common.edit'),
                            position: 'left'
                          }}
                          aria-label={$tStore('common.edit')}
                          onclick={() => startEditBrowseCard(card)}
                        >
                          <Pencil size={14} />
                        </button>
                        <button
                          type="button"
                          class="fc-card-delete"
                          use:islandTooltip={{
                            text: $tStore('flashcards.delete_card'),
                            position: 'left'
                          }}
                          aria-label={$tStore('flashcards.delete_card')}
                          onclick={() => {
                            deleteFlashcard(activeDeck.id, card.id)
                          }}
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
        {:else if !activeDeck || activeDeck.cards.length === 0}
          <BentoCard variant="bento" class="fc-empty-card">
            <div class="fc-empty-left">
              <IconBadge icon={BookOpen} color="slate" size="lg" />
              <span class="fc-empty-title">
                {$tStore('flashcards.empty_deck')}
              </span>
            </div>
            <div class="fc-form-actions">
              <button
                type="button"
                class="fc-btn secondary"
                onclick={() => restoreStarterDeck()}
              >
                {$tStore('flashcards.restore_starter')}
              </button>
              <button
                type="button"
                class="fc-btn primary"
                onclick={() => (showAddCard = true)}
              >
                {$tStore('flashcards.add_first_card')}
              </button>
            </div>
          </BentoCard>
        {:else if currentCard}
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
                  class="fc-card-delete"
                  use:islandTooltip={{
                    text: $tStore('flashcards.delete_card'),
                    position: 'left'
                  }}
                  aria-label={$tStore('flashcards.delete_card')}
                  onclick={() => {
                    if (activeDeck && currentCard) {
                      deleteFlashcard(activeDeck.id, currentCard.id)
                      flipped = false
                    }
                  }}
                >
                  <X size={14} />
                </button>
              </div>
            </div>

            <div class="fc-progress-track">
              <div
                class="fc-progress-fill"
                style="transform: scaleX({sessionProgressRatio})"
              ></div>
            </div>

            <button
              type="button"
              class="fc-card-body"
              onclick={() => (flipped = !flipped)}
              aria-label={$tStore('flashcards.flip_card')}
            >
              <p class="fc-face-text">
                {promptFaceIsBack ? currentCard.back : currentCard.front}
              </p>
            </button>

            <div class="fc-card-footer">
              {#if flipped}
                <div class="fc-rate-grid">
                  <button
                    type="button"
                    class="fc-rate-btn again"
                    onclick={() => handleRate('again')}
                  >
                    <kbd class="fc-kbd">1</kbd>
                    <span>{$tStore('flashcards.rate_again')}</span>
                    <span class="fc-interval-hint">
                      {getNextIntervalLabel(currentCard, 'again')}
                    </span>
                  </button>
                  <button
                    type="button"
                    class="fc-rate-btn good"
                    onclick={() => handleRate('good')}
                  >
                    <kbd class="fc-kbd">2</kbd>
                    <span>{$tStore('flashcards.rate_good')}</span>
                    <span class="fc-interval-hint">
                      {getNextIntervalLabel(currentCard, 'good')}
                    </span>
                  </button>
                  <button
                    type="button"
                    class="fc-rate-btn easy"
                    onclick={() => handleRate('easy')}
                  >
                    <kbd class="fc-kbd">3</kbd>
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
                  onclick={() => (flipped = true)}
                >
                  <RotateCw size={12} />
                  <span>{$tStore('flashcards.show_answer')}</span>
                  <kbd class="fc-kbd on-primary">Space</kbd>
                </button>
              {/if}
            </div>
          </BentoCard>
        {:else}
          <BentoCard variant="bento" class="fc-empty-card">
            <div class="fc-empty-left">
              <IconBadge icon={CheckCircle2} color="emerald" size="lg" />
              <span class="fc-empty-title">
                {$tStore('flashcards.all_caught_up')}
              </span>
            </div>
            <div class="fc-form-actions">
              <button
                type="button"
                class="fc-btn secondary"
                onclick={() => {
                  practiceAll = true
                  flipped = false
                  resetSessionCounters()
                }}
              >
                <RotateCw size={12} />
                <span>{$tStore('flashcards.practice_all')}</span>
              </button>
            </div>
          </BentoCard>
        {/if}
      </ScrollView>
    </div>

    {#if menuOpen}
      <CustomContextMenu
        x={menuCoords.x}
        y={menuCoords.y}
        items={getDeckMenuItems()}
        onclose={() => {
          menuOpen = false
        }}
      />
    {/if}
  {/snippet}
</IslandPage>

<style src="./styles/FlashcardsPage.css"></style>
