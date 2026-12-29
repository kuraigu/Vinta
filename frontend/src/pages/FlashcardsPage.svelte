<!--
  @component FlashcardsPage
  @description Spaced-repetition flashcards page with Study/Browse/Stats tabs, daily goals, typing mode, cloze, tags, images, and bulk import.
-->
<script module lang="ts">
  import { currentDateKeyStore, currentMinuteStore } from '../stores/clockStore'
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 170, h: 36, r: 18 },
    expanded: { w: ISLAND_WIDTH_TIERS.standard, h: 460, r: 28 },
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
    MoreVertical,
    FolderPlus,
    Pencil,
    List,
    ArrowLeftRight,
    Upload,
    RotateCw,
    BarChart3,
    BookOpen
  } from 'lucide-svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import BentoCard from '../components/BentoCard.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import SearchInput from '../components/SearchInput.svelte'
  import HorizontalTabSelection, {
    type TabItem
  } from '../components/HorizontalTabSelection.svelte'
  import CustomContextMenu, {
    type ContextMenuItem
  } from '../components/CustomContextMenu.svelte'
  import FlashcardsDeckBar from './flashcards/FlashcardsDeckBar.svelte'
  import FlashcardsStudyView from './flashcards/FlashcardsStudyView.svelte'
  import FlashcardsBrowseView from './flashcards/FlashcardsBrowseView.svelte'
  import FlashcardsCardEditor from './flashcards/FlashcardsCardEditor.svelte'
  import FlashcardsImportExportPanel from './flashcards/FlashcardsImportExportPanel.svelte'
  import FlashcardsStatsView from './flashcards/FlashcardsStatsView.svelte'
  import {
    flashcardsStore,
    dueFlashcardsCount,
    computeFlashcardStats,
    initFlashcardsStore,
    setActiveFlashcardDeck,
    setDailyGoal,
    createFlashcardDeck,
    renameFlashcardDeck,
    deleteFlashcardDeck,
    addFlashcard,
    updateFlashcard,
    deleteFlashcard,
    restoreFlashcard,
    reviewFlashcard,
    restoreStarterDeck,
    exportFlashcardDeck,
    importCardsIntoDeck,
    type CardKind,
    type ReviewRating,
    type Flashcard
  } from '../stores/flashcardsStore'
  import { showUndoToast } from '../stores/undoToastStore'
  import { tStore } from '../store'

  interface Props {
    expanded?: boolean
  }

  let { expanded = false }: Props = $props()

  let activeTab = $state<'study' | 'browse' | 'stats'>('study')
  let flipped = $state(false)
  let practiceAll = $state(false)
  let reverseCards = $state(false)
  let typingMode = $state(false)

  let browseQuery = $state('')
  let selectedTag = $state<string | null>(null)
  let editingCardId = $state<string | null>(null)
  let editCardFront = $state('')
  let editCardBack = $state('')
  let editCardKind = $state<CardKind>('basic')
  let editCardTags = $state<string[]>([])
  let editCardFrontImage = $state('')
  let editCardBackImage = $state('')

  let showAddCard = $state(false)
  let showNewDeck = $state(false)
  let showRenameDeck = $state(false)
  let showImportExport = $state(false)
  let showDeckPicker = $state(false)
  let deckSearchQuery = $state('')

  let newDeckName = $state('')
  let renameDeckValue = $state('')
  let newFront = $state('')
  let newBack = $state('')
  let newKind = $state<CardKind>('basic')
  let newTags = $state<string[]>([])
  let newFrontImage = $state('')
  let newBackImage = $state('')

  let importTargetDeckId = $state('')
  let importText = $state('')
  let importFeedback = $state('')

  let sessionReviewed = $state(0)
  let sessionBaselineTotal = $state(0)
  let sessionRatings = $state<Record<ReviewRating, number>>({
    again: 0,
    good: 0,
    easy: 0
  })
  let sessionStartedAt = $state(Date.now())

  let pointerStart = { x: 0, y: 0, active: false }
  let suppressNextFlip = false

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

  const reviewedToday = $derived.by(() => {
    void $currentDateKeyStore
    return computeFlashcardStats($flashcardsStore).reviewedToday
  })

  const pageTabs = $derived<TabItem<'study' | 'browse' | 'stats'>[]>([
    { id: 'study', label: $tStore('flashcards.study_mode'), icon: BookOpen },
    { id: 'browse', label: $tStore('flashcards.browse_cards'), icon: List },
    { id: 'stats', label: $tStore('flashcards.tab_stats'), icon: BarChart3 }
  ])

  const dueCards = $derived.by(() => {
    if (!activeDeck) return []
    const now = $currentMinuteStore
    return activeDeck.cards.filter((c) => c.dueAt <= now)
  })

  const studyQueue = $derived(
    practiceAll ? (activeDeck?.cards ?? []) : dueCards
  )

  const currentCard = $derived(studyQueue[0] ?? null)

  const availableTags = $derived.by(() => {
    if (!activeDeck) return []
    const seen: Record<string, true> = {}
    for (const c of activeDeck.cards) {
      for (const t of c.tags ?? []) seen[t] = true
    }
    return Object.keys(seen).sort()
  })

  const filteredBrowseCards = $derived.by(() => {
    if (!activeDeck) return []
    const q = browseQuery.trim().toLowerCase()
    return activeDeck.cards.filter((c) => {
      if (selectedTag && !(c.tags ?? []).includes(selectedTag)) return false
      if (!q) return true
      const tagMatch = (c.tags ?? []).some((t) => t.toLowerCase().includes(q))
      return (
        c.front.toLowerCase().includes(q) ||
        c.back.toLowerCase().includes(q) ||
        tagMatch
      )
    })
  })

  const sessionTotal = $derived(
    Math.max(sessionBaselineTotal, sessionReviewed + studyQueue.length)
  )

  const promptFaceIsBack = $derived(reverseCards ? !flipped : flipped)

  function resetSessionCounters() {
    sessionReviewed = 0
    sessionBaselineTotal = studyQueue.length
    sessionRatings = { again: 0, good: 0, easy: 0 }
    sessionStartedAt = Date.now()
  }

  const filteredDecks = $derived.by(() => {
    const q = deckSearchQuery.trim().toLowerCase()
    if (!q) return $flashcardsStore.decks
    return $flashcardsStore.decks.filter((d) =>
      d.name.toLowerCase().includes(q)
    )
  })

  function selectDeck(deckId: string) {
    setActiveFlashcardDeck(deckId)
    flipped = false
    practiceAll = false
    selectedTag = null
    editingCardId = null
    showDeckPicker = false
    closeSubPanels()
    resetSessionCounters()
  }

  function closeSubPanels() {
    showAddCard = false
    showNewDeck = false
    showRenameDeck = false
    showImportExport = false
    showDeckPicker = false
    importFeedback = ''
  }

  function handleRate(rating: ReviewRating) {
    if (!activeDeck || !currentCard) return
    if (sessionBaselineTotal === 0) {
      sessionBaselineTotal = studyQueue.length
    }
    sessionReviewed += 1
    sessionRatings = {
      ...sessionRatings,
      [rating]: sessionRatings[rating] + 1
    }
    flipped = false
    reviewFlashcard(activeDeck.id, currentCard.id, rating)
  }

  function handleCardPointerDown(e: PointerEvent) {
    const target = e.target as HTMLElement | null
    if (target?.closest('button, kbd, input')) return
    pointerStart = { x: e.clientX, y: e.clientY, active: true }
  }

  function handleCardPointerUp(e: PointerEvent) {
    if (!pointerStart.active) return
    pointerStart.active = false
    const dx = e.clientX - pointerStart.x
    const dy = e.clientY - pointerStart.y
    const absX = Math.abs(dx)
    const absY = Math.abs(dy)
    if (absX >= 55 && absX > absY) {
      suppressNextFlip = true
      handleRate(dx > 0 ? 'good' : 'again')
    } else if (dy <= -55 && absY > absX) {
      suppressNextFlip = true
      handleRate('easy')
    }
  }

  function handleCreateDeck() {
    if (!newDeckName.trim()) return
    createFlashcardDeck(newDeckName)
    newDeckName = ''
    showNewDeck = false
    flipped = false
    activeTab = 'study'
    resetSessionCounters()
  }

  function handleRenameDeck() {
    if (!activeDeck || !renameDeckValue.trim()) return
    renameFlashcardDeck(activeDeck.id, renameDeckValue)
    showRenameDeck = false
  }

  function handleAddCard() {
    if (!activeDeck || !newFront.trim()) return
    if (newKind === 'basic' && !newBack.trim()) return
    addFlashcard(activeDeck.id, newFront, newBack, {
      kind: newKind,
      tags: newTags,
      frontImage: newFrontImage || undefined,
      backImage: newBackImage || undefined
    })
    newFront = ''
    newBack = ''
    newKind = 'basic'
    newTags = []
    newFrontImage = ''
    newBackImage = ''
    showAddCard = false
    flipped = false
  }

  function startEditBrowseCard(card: Flashcard) {
    editingCardId = card.id
    editCardFront = card.front
    editCardBack = card.back
    editCardKind = card.kind === 'cloze' ? 'cloze' : 'basic'
    editCardTags = [...(card.tags ?? [])]
    editCardFrontImage = card.frontImage || ''
    editCardBackImage = card.backImage || ''
  }

  function saveEditBrowseCard() {
    if (!activeDeck || !editingCardId || !editCardFront.trim()) return
    if (editCardKind === 'basic' && !editCardBack.trim()) return
    updateFlashcard(
      activeDeck.id,
      editingCardId,
      editCardFront,
      editCardKind === 'cloze' ? editCardBack.trim() || editCardFront : editCardBack,
      {
        kind: editCardKind,
        tags: editCardTags,
        frontImage: editCardFrontImage,
        backImage: editCardBackImage
      }
    )
    editingCardId = null
  }

  function handleDeleteCard(card: Flashcard) {
    if (!activeDeck) return
    const deckId = activeDeck.id
    const idx = activeDeck.cards.findIndex((c) => c.id === card.id)
    deleteFlashcard(deckId, card.id)
    flipped = false
    showUndoToast($tStore('flashcards.deleted_card_undo'), () => {
      restoreFlashcard(deckId, card, idx)
    })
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
    const targetId = importTargetDeckId || activeDeck?.id
    if (!targetId || !importText.trim()) return
    const count = importCardsIntoDeck(targetId, importText)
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
    const targetId = importTargetDeckId || activeDeck?.id
    if (!file || !targetId) return
    const reader = new FileReader()
    reader.onload = () => {
      const text = typeof reader.result === 'string' ? reader.result : ''
      const count = importCardsIntoDeck(targetId, text)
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
      activeTab !== 'study' ||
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
          importTargetDeckId = activeDeck?.id || ''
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
          activeTab = 'study'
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
          {#if activeDeck}
            {#if activeTab === 'study'}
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
            {/if}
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

      <div class="fc-tabs-row no-swipe no-drag">
        <HorizontalTabSelection
          tabs={pageTabs}
          bind:value={activeTab}
          ariaLabel={$tStore('flashcards.title')}
        />
      </div>

      <FlashcardsDeckBar
        decks={$flashcardsStore.decks}
        activeDeckId={activeDeck?.id ?? null}
        {showDeckPicker}
        onSelectDeck={selectDeck}
        onToggleDeckPicker={() => {
          const next = !showDeckPicker
          closeSubPanels()
          showDeckPicker = next
          deckSearchQuery = ''
        }}
      />

      <ScrollView class="fc-scroll-area">
        {#if showDeckPicker}
          <div class="fc-browse-wrap">
            <SearchInput
              bind:value={deckSearchQuery}
              placeholder={$tStore('flashcards.search_decks')}
              variant="rounded"
              size="sm"
              enableShortcut={false}
            />
            <div class="fc-browse-list">
              {#each filteredDecks as deck (deck.id)}
                {@const isSelected = activeDeck?.id === deck.id}
                {@const dueInDeck = deck.cards.filter(
                  (c) => c.dueAt <= Date.now()
                ).length}
                <button
                  type="button"
                  class="fc-deck-list-row"
                  class:is-active={isSelected}
                  onclick={() => selectDeck(deck.id)}
                >
                  <span class="fc-deck-list-name">{deck.name}</span>
                  <span class="fc-deck-pill-count">
                    {dueInDeck > 0
                      ? $tStore('flashcards.due_count', { count: dueInDeck })
                      : deck.cards.length}
                  </span>
                </button>
              {/each}
            </div>
          </div>
        {:else if showNewDeck}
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
          <FlashcardsImportExportPanel
            decks={$flashcardsStore.decks}
            bind:targetDeckId={importTargetDeckId}
            bind:importText
            {importFeedback}
            onExport={handleExportDeck}
            onImportFile={handleImportFile}
            onImportText={handleImportText}
            onCancel={() => (showImportExport = false)}
          />
        {:else if showAddCard && activeDeck}
          <FlashcardsCardEditor
            bind:front={newFront}
            bind:back={newBack}
            bind:kind={newKind}
            bind:tags={newTags}
            bind:frontImage={newFrontImage}
            bind:backImage={newBackImage}
            onSave={handleAddCard}
            onCancel={() => (showAddCard = false)}
          />
        {:else if activeTab === 'stats'}
          <FlashcardsStatsView state={$flashcardsStore} />
        {:else if activeTab === 'browse' && activeDeck}
          <FlashcardsBrowseView
            bind:browseQuery
            {selectedTag}
            {availableTags}
            filteredCards={filteredBrowseCards}
            {editingCardId}
            bind:editCardFront
            bind:editCardBack
            bind:editCardKind
            bind:editCardTags
            bind:editCardFrontImage
            bind:editCardBackImage
            onSelectTag={(tag) => {
              selectedTag = tag
            }}
            onStartEdit={startEditBrowseCard}
            onCancelEdit={() => (editingCardId = null)}
            onSaveEdit={saveEditBrowseCard}
            onDeleteCard={handleDeleteCard}
          />
        {:else}
          <FlashcardsStudyView
            hasDeck={Boolean(activeDeck)}
            hasCards={Boolean(activeDeck && activeDeck.cards.length > 0)}
            {currentCard}
            {flipped}
            {reverseCards}
            {promptFaceIsBack}
            {typingMode}
            dailyGoal={$flashcardsStore.dailyGoal}
            {reviewedToday}
            {sessionReviewed}
            {sessionTotal}
            {sessionRatings}
            {sessionStartedAt}
            onToggleTypingMode={() => {
              typingMode = !typingMode
            }}
            onUpdateDailyGoal={(g) => setDailyGoal(g)}
            onToggleFlip={() => {
              if (suppressNextFlip) {
                suppressNextFlip = false
                return
              }
              flipped = !flipped
            }}
            onShowAnswer={() => (flipped = true)}
            onRate={handleRate}
            onDeleteCard={handleDeleteCard}
            onRestoreStarter={() => restoreStarterDeck()}
            onAddFirstCard={() => (showAddCard = true)}
            onPracticeAll={() => {
              practiceAll = true
              flipped = false
              resetSessionCounters()
            }}
            onPointerDown={handleCardPointerDown}
            onPointerUp={handleCardPointerUp}
          />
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
