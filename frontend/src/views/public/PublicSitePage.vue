<template>
  <div class="min-h-screen bg-gray-50 text-gray-900 dark:bg-dark-950 dark:text-white">
    <header class="border-b border-gray-200 bg-white dark:border-dark-800 dark:bg-dark-900">
      <div class="mx-auto flex max-w-5xl items-center justify-between gap-4 px-5 py-4 sm:px-8">
        <RouterLink to="/home" class="flex min-w-0 items-center gap-3 font-semibold">
          <img :src="siteLogo || '/gateway-mark.svg'" alt="" class="h-9 w-9 shrink-0 rounded-lg object-contain" />
          <span class="truncate">{{ siteName }}</span>
        </RouterLink>
        <LocaleSwitcher />
      </div>
    </header>

    <main class="mx-auto max-w-5xl px-5 py-12 sm:px-8 sm:py-20">
      <RouterLink to="/home" class="text-sm font-medium text-primary-700 dark:text-primary-300">
        ← {{ t('publicSite.backHome') }}
      </RouterLink>
      <h1 class="mb-8 mt-4 text-4xl font-semibold tracking-tight sm:text-5xl">{{ title }}</h1>

      <article v-if="configuredDocument" class="public-document rounded-2xl border border-gray-200 bg-white p-6 dark:border-dark-800 dark:bg-dark-900 sm:p-10" v-html="renderedDocument"></article>
      <div v-else class="space-y-6">
        <section v-for="section in ['overview', 'details', 'next']" :key="section">
          <h2 class="text-lg font-semibold">{{ t('publicSite.' + page + '.' + section + '.title') }}</h2>
          <p class="mt-2 max-w-3xl leading-7 text-gray-600 dark:text-dark-300">
            {{ t('publicSite.' + page + '.' + section + '.body') }}
          </p>
        </section>
        <div v-if="page === 'contact'" class="rounded-2xl border border-gray-200 bg-white p-6 dark:border-dark-800 dark:bg-dark-900">
          <a v-if="contactLink" :href="contactLink" class="break-all font-semibold text-primary-700 underline dark:text-primary-300">{{ contactInfo }}</a>
          <p v-else-if="contactInfo" class="whitespace-pre-wrap [overflow-wrap:anywhere]">{{ contactInfo }}</p>
          <p v-else>{{ t('publicSite.contact.unconfigured') }}</p>
        </div>
        <RouterLink v-else to="/contact" class="inline-block font-medium text-primary-700 underline dark:text-primary-300">
          {{ t('publicSite.contact.title') }}
        </RouterLink>
      </div>
    </main>
    <footer class="mx-auto max-w-5xl border-t border-gray-200 px-5 py-8 dark:border-dark-800 sm:px-8">
      <PublicSiteLinks />
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import DOMPurify from 'dompurify'
import { marked } from 'marked'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import PublicSiteLinks from '@/components/common/PublicSiteLinks.vue'
import { useAppStore } from '@/stores/app'
import { sanitizeUrl } from '@/utils/url'

const appStore = useAppStore()
const route = useRoute()
const { t } = useI18n()
const page = computed(() => String(route.name))
const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName)
const siteLogo = computed(() => sanitizeUrl(settings.value?.site_logo || '', { allowRelative: true, allowDataUrl: true }))
const contactInfo = computed(() => (settings.value?.contact_info || '').trim())
const contactLink = computed(() => {
  const value = contactInfo.value
  if (/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value)) return 'mailto:' + encodeURIComponent(value).replace('%40', '@')
  return /^https?:\/\//i.test(value) ? sanitizeUrl(value) : ''
})
const configuredDocument = computed(() => {
  if (page.value === 'contact') return undefined
  return settings.value?.login_agreement_documents?.find(doc => doc.id === page.value && doc.content_md.trim())
})
const title = computed(() => configuredDocument.value?.title || t('publicSite.' + page.value + '.title'))
const renderedDocument = computed(() =>
  DOMPurify.sanitize(marked.parse(configuredDocument.value?.content_md || '', { async: false }))
)

onMounted(() => appStore.fetchPublicSettings())
</script>

<style scoped>
.public-document :deep(h2), .public-document :deep(h3) {
  @apply mb-2 mt-6 text-xl font-semibold;
}
.public-document :deep(p), .public-document :deep(ul), .public-document :deep(ol) {
  @apply mb-4 leading-7 [overflow-wrap:anywhere];
}
.public-document :deep(ul) { @apply list-disc pl-6; }
.public-document :deep(ol) { @apply list-decimal pl-6; }
.public-document :deep(a) { @apply text-primary-700 underline dark:text-primary-300; }
</style>
