<!--
  @component LegalTab
  @description Displays embedded Privacy Policy, Terms of Service, and MIT License documents
  directly inside Settings with optional GitHub links.
-->
<script lang="ts">
  import { onMount } from 'svelte'
  import { Call } from '@wailsio/runtime'
  import { ArrowUpRight } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import SegmentedControl from '../../SegmentedControl.svelte'
  import SettingActionButton from '../SettingActionButton.svelte'
  import MarkdownViewer from '../../MarkdownViewer.svelte'
  import { tStore } from '../../../store'

  interface LegalDocsPayload {
    privacy: string
    terms: string
    license: string
    repoUrl: string
  }

  type LegalDocKey = 'privacy' | 'terms' | 'license'

  let activeDoc = $state<LegalDocKey>('privacy')
  let loading = $state(true)
  let docs = $state<LegalDocsPayload>({
    privacy: '',
    terms: '',
    license: '',
    repoUrl: 'https://github.com/kuraigu/Vinta'
  })

  const docOptions = $derived([
    { value: 'privacy', label: $tStore('legal.tab_privacy') },
    { value: 'terms', label: $tStore('legal.tab_terms') },
    { value: 'license', label: $tStore('legal.tab_license') }
  ])

  const docPaths: Record<LegalDocKey, string> = {
    privacy: 'PRIVACY.md',
    terms: 'TERMS.md',
    license: 'LICENSE'
  }

  let activeContent = $derived(docs[activeDoc] || '')
  let activeGithubUrl = $derived(
    `${docs.repoUrl}/blob/main/${docPaths[activeDoc]}`
  )

  onMount(() => {
    Call.ByName('Vinta/backend.App.GetLegalDocs')
      .then((res) => {
        if (res && typeof res === 'object') {
          const payload = res as Partial<LegalDocsPayload>
          docs = {
            privacy: payload.privacy ?? '',
            terms: payload.terms ?? '',
            license: payload.license ?? '',
            repoUrl: payload.repoUrl || 'https://github.com/kuraigu/Vinta'
          }
        }
      })
      .catch(() => {})
      .finally(() => {
        loading = false
      })
  })
</script>

<div class="setting-group legal-page">
  <div class="legal-header-row">
    <SegmentedControl
      options={docOptions}
      bind:value={activeDoc}
      size="sm"
      fullWidth={true}
    />
  </div>

  <BentoCard variant="bento" class="legal-doc-card">
    {#if loading}
      <div class="legal-status-text">{$tStore('legal.loading')}</div>
    {:else if !activeContent}
      <div class="legal-status-text">{$tStore('legal.empty')}</div>
    {:else if activeDoc === 'license'}
      <pre class="legal-license-text">{activeContent}</pre>
    {:else}
      <MarkdownViewer content={activeContent} />
    {/if}
  </BentoCard>

  <div class="legal-footer-row">
    <SettingActionButton
      href={activeGithubUrl}
      target="_blank"
      rel="noreferrer"
      fullWidth={true}
    >
      <ArrowUpRight size={14} strokeWidth={2} />
      <span>{$tStore('legal.open_on_github')}</span>
    </SettingActionButton>
  </div>
</div>

<style src="../../styles/settings/LegalTab.css"></style>
