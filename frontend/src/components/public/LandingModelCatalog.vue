<template>
  <section id="models" class="model-section" aria-labelledby="model-heading">
    <div class="model-heading">
      <div>
        <p class="model-eyebrow"><span></span>{{ t('publicSite.catalog.label') }}</p>
        <h2 id="model-heading">{{ t('publicSite.catalog.title') }}</h2>
        <p class="model-intro">{{ t('publicSite.catalog.intro') }}</p>
      </div>
      <RouterLink v-if="plazaAvailable" to="/model-plaza" class="model-link">
        {{ t('publicSite.catalog.pricing') }} <Icon name="arrowRight" size="sm" />
      </RouterLink>
    </div>

    <div class="model-browser" :aria-busy="loading">
      <div class="model-tools">
        <label class="model-search">
          <Icon name="search" size="md" aria-hidden="true" />
          <span class="sr-only">{{ t('publicSite.catalog.search') }}</span>
          <input v-model="query" type="search" :placeholder="t('publicSite.catalog.search')" autocomplete="off" />
        </label>
        <span class="model-source" aria-live="polite">
          <span :class="{ 'model-source-live': hasLiveModels }"></span>
          {{ loading ? t('publicSite.catalog.loading') : hasLiveModels ? t('publicSite.catalog.live') : t('publicSite.catalog.example') }}
        </span>
      </div>
      <div class="model-filters" role="group" :aria-label="t('publicSite.catalog.filter')">
        <button type="button" :aria-pressed="provider === 'all'" @click="provider = 'all'">
          {{ t('publicSite.catalog.all') }}
        </button>
        <button
          v-for="platform in platforms" :key="platform" type="button"
          :aria-pressed="provider === platform" @click="provider = platform"
        >
          {{ providerName(platform) }}
        </button>
      </div>

      <div v-if="filtered.length" class="model-grid">
        <article v-for="model in filtered.slice(0, limit)" :key="modelKey(model)" class="model-card" :data-platform="model.platform">
          <div class="model-card-top">
            <span class="model-mark" aria-hidden="true"><Icon :name="modelIcon(model.kind)" size="sm" /></span>
            <button
              type="button" class="model-copy" :aria-label="t('publicSite.catalog.copy', { model: model.name })"
              :title="t('publicSite.catalog.copy', { model: model.name })" @click="copyModel(model.name)"
            >
              <Icon :name="copied === model.name ? 'check' : 'copy'" size="sm" />
            </button>
          </div>
          <span class="model-provider">{{ providerName(model.platform) }}</span>
          <h3>{{ model.name }}</h3>
          <p v-if="model.kind">{{ t('publicSite.catalog.kinds.' + model.kind) }}</p>
          <p v-else-if="model.groups.length">{{ model.groups.join(' · ') }}</p>
        </article>
      </div>
      <p v-else class="model-empty" role="status">{{ t('publicSite.catalog.noResults') }}</p>

      <div class="model-bottom">
        <p aria-live="polite">{{ t('publicSite.catalog.count', { shown: Math.min(limit, filtered.length), total: filtered.length }) }}</p>
        <button v-if="filtered.length > limit" type="button" class="model-more" @click="limit += PAGE_SIZE">
          {{ t('publicSite.catalog.more') }} <Icon name="chevronDown" size="sm" />
        </button>
        <span class="sr-only" role="status">{{ copyStatus }}</span>
      </div>
    </div>
    <p class="model-footnote">
      <Icon name="infoCircle" size="sm" aria-hidden="true" />
      {{ hasLiveModels ? t('publicSite.catalog.liveNote') : t('publicSite.catalog.exampleNote') }}
    </p>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { getModelPlaza } from '@/api/modelPlaza'
import { platformDisplayName } from '@/constants/platformCatalog'
import { landingModelExamples, type LandingModelKind } from './landingModelExamples'

const props = defineProps<{
  plazaAvailable: boolean
  authenticated: boolean
}>()

type CatalogModel = {
  name: string
  platform: string
  kind?: LandingModelKind
  groups: string[]
}

const { t, locale } = useI18n()
const PAGE_SIZE = 8
const query = ref('')
const provider = ref('all')
const limit = ref(PAGE_SIZE)
const loading = ref(false)
const liveModels = ref<CatalogModel[]>([])
const copied = ref('')
const copyStatus = ref('')
const examples: CatalogModel[] = landingModelExamples.map((model) => ({ ...model, groups: [] }))
const hasLiveModels = computed(() => liveModels.value.length > 0)
const models = computed(() => hasLiveModels.value ? liveModels.value : examples)
const platforms = computed(() => [...new Set(models.value.map((model) => model.platform))])
const filtered = computed(() => {
  const search = query.value.trim().toLowerCase()
  return models.value.filter((model) => {
    if (provider.value !== 'all' && model.platform !== provider.value) return false
    return !search || [model.name, providerName(model.platform), ...model.groups]
      .some((value) => value.toLowerCase().includes(search))
  })
})

function modelKey(model: Pick<CatalogModel, 'platform' | 'name'>): string {
  return JSON.stringify([model.platform, model.name])
}

const exampleKinds = new Map(examples.map((model) => [modelKey(model), model.kind]))

function providerName(platform: string): string {
  if (platform === 'gemini') return 'Google'
  if (platform === 'grok') return 'xAI'
  if (platform === 'composite') return t('publicSite.catalog.composite')
  return platformDisplayName(platform)
}

function modelIcon(kind?: LandingModelKind) {
  if (kind === 'image') return 'sparkles'
  if (kind === 'code') return 'terminal'
  if (kind === 'fast') return 'bolt'
  return 'grid'
}

watch([query, provider], () => { limit.value = PAGE_SIZE })
watch(platforms, (next) => {
  if (provider.value !== 'all' && !next.includes(provider.value)) provider.value = 'all'
})

watch([() => props.plazaAvailable, () => props.authenticated, locale], async ([available], _, onCleanup) => {
  liveModels.value = []
  loading.value = available
  if (!available) return
  const controller = new AbortController()
  onCleanup(() => controller.abort())
  try {
    const response = await getModelPlaza({ signal: controller.signal })
    if (controller.signal.aborted) return
    const entries = new Map<string, CatalogModel>()
    for (const group of response.groups) {
      for (const model of group.models) {
        const name = model.name.trim()
        const platform = model.platform || group.platform
        if (!name || !platform) continue
        const key = modelKey({ name, platform })
        const entry = entries.get(key) ?? { name, platform, kind: exampleKinds.get(key), groups: [] }
        if (group.name && !entry.groups.includes(group.name)) entry.groups.push(group.name)
        entries.set(key, entry)
      }
    }
    liveModels.value = [...entries.values()].sort(
      (a, b) => a.platform.localeCompare(b.platform) || a.name.localeCompare(b.name),
    )
  } catch {
    // The editorial examples remain available when the published catalogue cannot be loaded.
  } finally {
    if (!controller.signal.aborted) loading.value = false
  }
}, { immediate: true })

async function copyModel(name: string) {
  copied.value = ''
  try {
    await navigator.clipboard.writeText(name)
    copied.value = name
    copyStatus.value = t('publicSite.catalog.copied', { model: name })
  } catch {
    copyStatus.value = t('publicSite.catalog.copyFailed')
  }
}
</script>

<style scoped>
.model-section {
  max-width: 80rem;
  margin: 0 auto;
  padding: 5.5rem var(--landing-gutter, 1.25rem);
  scroll-margin-top: 2rem;
}

.model-heading {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 1.25rem;
  margin-bottom: 1.75rem;
}

.model-eyebrow {
  display: flex;
  align-items: center;
  gap: .5rem;
  color: var(--landing-accent, #35604b);
  font-size: .76rem;
  font-weight: 700;
  letter-spacing: .12em;
  text-transform: uppercase;
}

.model-eyebrow span,
.model-source span {
  width: .45rem;
  height: .45rem;
  border-radius: 50%;
  background: currentColor;
}

.model-heading h2 {
  margin: .6rem 0;
  font-size: clamp(2rem, 4.7vw, 3.65rem);
  font-weight: 650;
  letter-spacing: -.055em;
  line-height: 1.08;
}

.model-intro, .model-footnote, .model-bottom, .model-empty {
  color: var(--landing-muted, #4e6258);
}

.model-intro {
  max-width: 40rem;
  line-height: 1.7;
}

.model-browser {
  border: 1px solid var(--landing-border, #dce5db);
  border-radius: 1.4rem;
  background: var(--landing-surface, #fff);
  overflow: hidden;
}

.model-tools, .model-filters, .model-bottom {
  padding: 1rem 1.25rem;
}

.model-tools, .model-bottom {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: .75rem;
}

.model-tools {
  padding-bottom: 0;
}

.model-search {
  display: flex;
  flex: 1 1 15rem;
  align-items: center;
  gap: .65rem;
  max-width: 28rem;
  padding: .55rem .75rem;
  border: 1px solid var(--landing-border, #dce5db);
  border-radius: .65rem;
  background: var(--landing-bg, #f6f8f3);
  color: var(--landing-muted, #4e6258);
}

.model-search:focus-within {
  outline: 2px solid var(--landing-accent, #35604b);
  outline-offset: 2px;
}

.model-search input {
  min-width: 0;
  width: 100%;
  min-height: 1.55rem;
  color: var(--landing-text, #182922);
  background: transparent;
  outline: none;
}

.model-source {
  display: flex;
  align-items: center;
  gap: .45rem;
  padding: .45rem .6rem;
  border: 1px solid var(--landing-border, #dce5db);
  border-radius: .5rem;
  color: var(--landing-muted, #4e6258);
  font-size: .76rem;
}

.model-source .model-source-live {
  background: #54a76e;
}

.model-filters {
  display: flex;
  flex-wrap: wrap;
  gap: .45rem;
  border-bottom: 1px solid var(--landing-border, #dce5db);
}

.model-filters button {
  padding: .42rem .7rem;
  border-radius: .5rem;
  font-size: .81rem;
  font-weight: 600;
  color: var(--landing-muted, #4e6258);
}

.model-filters button:hover, .model-copy:hover {
  background: var(--landing-bg, #f6f8f3);
}

.model-filters button[aria-pressed='true'] {
  color: var(--landing-accent, #35604b);
  background: var(--landing-tint, #e4f0de);
}

.model-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 1px;
  background: var(--landing-border, #dce5db);
  border-bottom: 1px solid var(--landing-border, #dce5db);
}

.model-card {
  min-height: 9.5rem;
  padding: .95rem 1.1rem;
  background: var(--landing-surface, #fff);
  transition: background-color .2s ease;
}

.model-card:hover {
  background: var(--landing-bg, #f6f8f3);
}

.model-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.model-mark {
  display: grid;
  place-items: center;
  width: 2rem;
  height: 2rem;
  border-radius: .5rem;
  background: var(--landing-tint, #e4f0de);
  color: var(--landing-accent, #35604b);
}

.model-card[data-platform='anthropic'] .model-mark {
  background: #f4e8db;
  color: #8f4b34;
}

.model-card[data-platform='gemini'] .model-mark {
  background: #e5edfa;
  color: #405d9b;
}

.model-card[data-platform='grok'] .model-mark {
  background: #ebe7f3;
  color: #615078;
}

.model-copy {
  display: grid;
  place-items: center;
  width: 2rem;
  height: 2rem;
  border-radius: .5rem;
  color: var(--landing-muted, #4e6258);
}

.model-provider {
  display: block;
  margin-top: .6rem;
  color: var(--landing-muted, #4e6258);
  font-size: .72rem;
  font-weight: 600;
}

.model-card h3 {
  font-size: .91rem;
  font-weight: 700;
  overflow-wrap: anywhere;
}

.model-card p {
  margin-top: .2rem;
  color: var(--landing-muted, #4e6258);
  font-size: .78rem;
  overflow-wrap: anywhere;
}

.model-bottom {
  font-size: .83rem;
}

.model-empty {
  padding: 2rem 1.25rem;
  text-align: center;
}

.model-link, .model-more {
  display: inline-flex;
  align-items: center;
  gap: .5rem;
  min-height: 2.5rem;
  font-size: .9rem;
  font-weight: 700;
  color: var(--landing-accent, #35604b);
}

.model-link:hover, .model-more:hover {
  text-decoration: underline;
}

.model-footnote {
  display: flex;
  align-items: flex-start;
  gap: .5rem;
  margin-top: .85rem;
  font-size: .83rem;
  line-height: 1.6;
}

.model-footnote svg {
  flex: none;
  margin-top: .13rem;
}

@media (max-width: 880px) {
  .model-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}

@media (max-width: 620px) {
  .model-section { padding-block: 3.5rem; }
  .model-heading { align-items: flex-start; flex-direction: column; }
  .model-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .model-card { padding-inline: .8rem; }
  .model-filters, .model-tools, .model-bottom { padding-inline: .85rem; }
}
</style>
