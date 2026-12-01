<!--
  @component WebAppModal
  @description Slide-up DrawerPanel form for adding or editing a user-added Web App,
  contained inside the island with post-interaction validation and accessible error announcements.
-->
<script lang="ts">
  import { AlertCircle, Info } from 'lucide-svelte'
  import BentoCard from '../../../components/BentoCard.svelte'
  import DrawerPanel from '../../../components/DrawerPanel.svelte'
  import { tStore, type WebAppItem } from '../../../store'

  interface Props {
    isOpen: boolean
    editingApp?: WebAppItem | null
    onClose: () => void
    onSave: (data: { name: string; url: string }) => void
  }

  let { isOpen, editingApp = null, onClose, onSave }: Props = $props()

  let urlInputEl = $state<HTMLInputElement | null>(null)
  let urlValue = $state('')
  let nameValue = $state('')
  let urlError = $state('')
  let liveAnnouncement = $state('')
  let announceTimer: ReturnType<typeof setTimeout> | null = null

  function normalizeAndValidateUrl(raw: string): string | null {
    const trimmed = raw.trim()
    if (!trimmed) return null
    const candidate = trimmed.includes('://') ? trimmed : `https://${trimmed}`
    try {
      const parsed = new URL(candidate)
      if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
        return null
      }
      if (!parsed.hostname || !parsed.hostname.includes('.')) {
        return null
      }
      return parsed.toString()
    } catch {
      return null
    }
  }

  function inferAppName(normalizedUrl: string): string {
    try {
      const host = new URL(normalizedUrl).hostname.replace(/^www\./i, '')
      const label = host.split('.')[0] || host
      return label.charAt(0).toUpperCase() + label.slice(1)
    } catch {
      return 'Web App'
    }
  }

  function scheduleAnnouncement(message: string) {
    if (announceTimer) clearTimeout(announceTimer)
    liveAnnouncement = ''
    announceTimer = setTimeout(() => {
      liveAnnouncement = message
    }, 150)
  }

  function validateUrlField(announce = false): string | null {
    const normalized = normalizeAndValidateUrl(urlValue)
    if (!normalized) {
      const msg = $tStore('apps.web_url_error')
      urlInputEl?.setCustomValidity(msg)
      urlError = msg
      if (announce) scheduleAnnouncement(msg)
      return null
    }
    urlInputEl?.setCustomValidity('')
    urlError = ''
    liveAnnouncement = ''
    return normalized
  }

  $effect(function syncFormOnOpen() {
    if (isOpen) {
      urlValue = editingApp?.url ?? ''
      nameValue = editingApp?.name ?? ''
      urlError = ''
      liveAnnouncement = ''
      urlInputEl?.setCustomValidity('')
      requestAnimationFrame(() => {
        urlInputEl?.focus()
      })
    } else if (announceTimer) {
      clearTimeout(announceTimer)
      announceTimer = null
    }
  })

  function handleUrlBlur() {
    if (!urlValue.trim()) return
    validateUrlField(true)
  }

  function handleUrlInput() {
    if (urlError) {
      validateUrlField(false)
    } else {
      urlInputEl?.setCustomValidity('')
    }
  }

  function handleSubmit(e: SubmitEvent) {
    e.preventDefault()
    const normalized = validateUrlField(false)
    if (!normalized) {
      urlInputEl?.focus()
      return
    }
    const finalName = nameValue.trim() || inferAppName(normalized)
    onSave({ name: finalName, url: normalized })
  }

  function handleKeyDown(e: KeyboardEvent) {
    if (isOpen && e.key === 'Escape') {
      e.stopPropagation()
      onClose()
    }
  }
</script>

<svelte:window onkeydown={handleKeyDown} />

{#if isOpen}
  <DrawerPanel
    variant="overlay"
    title={editingApp
      ? $tStore('apps.edit_web_app')
      : $tStore('apps.add_web_app')}
    closeTooltip={$tStore('apps.web_cancel')}
    {onClose}
  >
    <div class="web-app-drawer-content">
      <BentoCard variant="announcement" color="amber" class="web-app-notice">
        <div class="web-app-notice-row">
          <Info size={16} class="web-app-notice-icon" />
          <div class="web-app-notice-copy">
            <strong class="web-app-notice-title">
              {$tStore('apps.web_warning_title')}
            </strong>
            <p class="web-app-notice-desc">
              {$tStore('apps.web_warning_desc')}
            </p>
          </div>
        </div>
      </BentoCard>

      <form class="web-app-form" novalidate onsubmit={handleSubmit}>
        <div class="web-app-field">
          <label for="web-app-url" class="web-app-label">
            {$tStore('apps.web_url_label')}
            <span class="web-app-required" aria-hidden="true">*</span>
          </label>
          <span id="web-app-url-hint" class="web-app-hint">
            {$tStore('apps.web_url_hint')}
          </span>
          <input
            bind:this={urlInputEl}
            id="web-app-url"
            name="url"
            type="text"
            class="web-app-input"
            class:is-invalid={Boolean(urlError)}
            bind:value={urlValue}
            required
            inputmode="url"
            autocorrect="off"
            autocapitalize="none"
            spellcheck="false"
            enterkeyhint="next"
            aria-invalid={urlError ? 'true' : 'false'}
            aria-describedby={urlError
              ? 'web-app-url-hint web-app-url-error'
              : 'web-app-url-hint'}
            onblur={handleUrlBlur}
            oninput={handleUrlInput}
          />
          {#if urlError}
            <div id="web-app-url-error" class="web-app-error">
              <AlertCircle size={14} aria-hidden="true" />
              <span>{urlError}</span>
            </div>
          {/if}
        </div>

        <div class="web-app-field">
          <label for="web-app-name" class="web-app-label">
            {$tStore('apps.web_name_label')}
          </label>
          <span id="web-app-name-hint" class="web-app-hint">
            {$tStore('apps.web_name_hint')}
          </span>
          <input
            id="web-app-name"
            name="name"
            type="text"
            class="web-app-input"
            bind:value={nameValue}
            maxlength={40}
            enterkeyhint="done"
            aria-describedby="web-app-name-hint"
          />
        </div>

        <div class="web-app-actions">
          <button
            type="button"
            class="web-app-btn web-app-btn-secondary"
            onclick={onClose}
          >
            {$tStore('apps.web_cancel')}
          </button>
          <button type="submit" class="web-app-btn web-app-btn-primary">
            {$tStore('apps.web_save')}
          </button>
        </div>
      </form>

      <div class="visually-hidden" aria-live="polite">{liveAnnouncement}</div>
    </div>
  </DrawerPanel>
{/if}

<style src="../../styles/overlays/apps/WebAppModal.css"></style>
