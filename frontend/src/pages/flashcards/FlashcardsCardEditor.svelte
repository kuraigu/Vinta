<!--
  @component FlashcardsCardEditor
  @description Add/edit flashcard form supporting Basic and Cloze cards, tag chips, and front/back images via picker or paste.
-->
<script lang="ts">
  import { ImagePlus, X } from 'lucide-svelte'
  import BentoCard from '../../components/BentoCard.svelte'
  import SegmentedControl from '../../components/SegmentedControl.svelte'
  import {
    GetFlashcardImageDataURL,
    PickFlashcardImage,
    SaveFlashcardImage
  } from '../../../bindings/Vinta/backend/app.js'
  import { normalizeTags, type CardKind } from '../../stores/flashcardsStore'
  import { tStore } from '../../store'

  interface Props {
    front: string
    back: string
    kind: CardKind
    tags: string[]
    frontImage?: string
    backImage?: string
    onSave: () => void
    onCancel: () => void
  }

  let {
    front = $bindable(''),
    back = $bindable(''),
    kind = $bindable<CardKind>('basic'),
    tags = $bindable<string[]>([]),
    frontImage = $bindable<string>(''),
    backImage = $bindable<string>(''),
    onSave,
    onCancel
  }: Props = $props()

  let tagDraft = $state('')
  let frontPreview = $state('')
  let backPreview = $state('')

  const kindOptions = $derived([
    { value: 'basic', label: $tStore('flashcards.kind_basic') },
    { value: 'cloze', label: $tStore('flashcards.kind_cloze') }
  ])

  function loadPreviews() {
    if (frontImage && typeof GetFlashcardImageDataURL === 'function') {
      void GetFlashcardImageDataURL(frontImage)
        .then((url) => {
          frontPreview = url || ''
        })
        .catch(() => {
          frontPreview = ''
        })
    } else {
      frontPreview = ''
    }

    if (backImage && typeof GetFlashcardImageDataURL === 'function') {
      void GetFlashcardImageDataURL(backImage)
        .then((url) => {
          backPreview = url || ''
        })
        .catch(() => {
          backPreview = ''
        })
    } else {
      backPreview = ''
    }
  }

  $effect(loadPreviews)

  function commitTagDraft() {
    const incoming = normalizeTags(tagDraft)
    if (incoming.length > 0) {
      tags = normalizeTags([...tags, ...incoming])
    }
    tagDraft = ''
  }

  function removeTag(tag: string) {
    tags = tags.filter((t) => t !== tag)
  }

  async function pickImage(side: 'front' | 'back') {
    if (typeof PickFlashcardImage !== 'function') return
    try {
      const filename = await PickFlashcardImage()
      if (!filename) return
      if (side === 'front') frontImage = filename
      else backImage = filename
    } catch {
      // Ignore cancelled or invalid image pick
    }
  }

  function handlePasteImage(e: ClipboardEvent, side: 'front' | 'back') {
    const items = e.clipboardData?.items
    if (!items || typeof SaveFlashcardImage !== 'function') return
    for (const item of items) {
      if (!item.type.startsWith('image/')) continue
      const file = item.getAsFile()
      if (!file) continue
      e.preventDefault()
      const ext =
        file.type === 'image/jpeg'
          ? '.jpg'
          : file.type === 'image/webp'
            ? '.webp'
            : file.type === 'image/gif'
              ? '.gif'
              : '.png'
      const reader = new FileReader()
      reader.onload = () => {
        const result = typeof reader.result === 'string' ? reader.result : ''
        if (!result) return
        void SaveFlashcardImage(result, ext)
          .then((filename) => {
            if (!filename) return
            if (side === 'front') frontImage = filename
            else backImage = filename
          })
          .catch(() => {})
      }
      reader.readAsDataURL(file)
      return
    }
  }

  const canSave = $derived(
    kind === 'cloze'
      ? front.trim().length > 0
      : front.trim().length > 0 && back.trim().length > 0
  )
</script>

<BentoCard variant="bento" class="fc-form-card">
  <SegmentedControl
    options={kindOptions}
    bind:value={kind}
    size="sm"
    fullWidth={true}
  />

  {#if kind === 'cloze'}
    <span class="fc-editor-hint">{$tStore('flashcards.cloze_hint')}</span>
  {/if}

  <div class="fc-face-editor">
    <textarea
      class="fc-textarea"
      rows="2"
      placeholder={kind === 'cloze'
        ? $tStore('flashcards.cloze_placeholder')
        : $tStore('flashcards.front_placeholder')}
      bind:value={front}
      onpaste={(e) => handlePasteImage(e, 'front')}
    ></textarea>
    <div class="fc-img-row">
      <button
        type="button"
        class="fc-btn secondary"
        onclick={() => void pickImage('front')}
      >
        <ImagePlus size={12} />
        <span>{$tStore('flashcards.attach_image')}</span>
      </button>
      {#if frontImage}
        <div class="fc-img-thumb-wrap">
          {#if frontPreview}
            <img src={frontPreview} alt="" class="fc-img-thumb" />
          {/if}
          <button
            type="button"
            class="fc-img-clear"
            aria-label={$tStore('common.delete')}
            onclick={() => {
              frontImage = ''
            }}
          >
            <X size={12} />
          </button>
        </div>
      {/if}
    </div>
  </div>

  {#if kind === 'basic'}
    <div class="fc-face-editor">
      <textarea
        class="fc-textarea"
        rows="2"
        placeholder={$tStore('flashcards.back_placeholder')}
        bind:value={back}
        onpaste={(e) => handlePasteImage(e, 'back')}
      ></textarea>
      <div class="fc-img-row">
        <button
          type="button"
          class="fc-btn secondary"
          onclick={() => void pickImage('back')}
        >
          <ImagePlus size={12} />
          <span>{$tStore('flashcards.attach_image')}</span>
        </button>
        {#if backImage}
          <div class="fc-img-thumb-wrap">
            {#if backPreview}
              <img src={backPreview} alt="" class="fc-img-thumb" />
            {/if}
            <button
              type="button"
              class="fc-img-clear"
              aria-label={$tStore('common.delete')}
              onclick={() => {
                backImage = ''
              }}
            >
              <X size={12} />
            </button>
          </div>
        {/if}
      </div>
    </div>
  {/if}

  <div class="fc-tags-editor">
    <input
      type="text"
      class="fc-input"
      placeholder={$tStore('flashcards.tags_placeholder')}
      bind:value={tagDraft}
      onkeydown={(e) => {
        if (e.key === 'Enter' || e.key === ',') {
          e.preventDefault()
          commitTagDraft()
        }
      }}
      onblur={commitTagDraft}
    />
    {#if tags.length > 0}
      <div class="fc-tag-chips">
        {#each tags as tag (tag)}
          <span class="fc-tag-chip">
            <span>{tag}</span>
            <button
              type="button"
              class="fc-tag-remove"
              aria-label={$tStore('common.delete')}
              onclick={() => removeTag(tag)}
            >
              <X size={12} />
            </button>
          </span>
        {/each}
      </div>
    {/if}
  </div>

  <div class="fc-form-actions">
    <button type="button" class="fc-btn secondary" onclick={onCancel}>
      {$tStore('common.cancel')}
    </button>
    <button
      type="button"
      class="fc-btn primary"
      disabled={!canSave}
      onclick={() => {
        commitTagDraft()
        onSave()
      }}
    >
      {$tStore('common.save')}
    </button>
  </div>
</BentoCard>

<style src="../styles/flashcards/FlashcardsCardEditor.css"></style>
