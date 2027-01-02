<template>
  <div class="public-info">
    <header class="public-info-header">
      <div class="public-info-wrap public-info-nav">
        <RouterLink to="/home" class="public-info-brand">
          <span><img :src="siteLogo || '/gateway-mark.svg'" alt="" /></span>
          {{ siteName }}
        </RouterLink>
        <LocaleSwitcher />
      </div>
    </header>

    <main>
      <div class="public-info-hero">
        <div class="public-info-wrap">
          <RouterLink to="/home" class="public-info-back">
            <Icon name="arrowLeft" size="sm" /> {{ t('publicSite.backHome') }}
          </RouterLink>
          <p class="public-info-kicker">{{ t('publicSite.guide') }}</p>
          <h1>{{ title }}</h1>
          <p>{{ t('publicSite.' + page + '.intro', { site: siteName }) }}</p>
        </div>
      </div>

      <div v-if="page === 'contact'" class="public-info-wrap public-info-layout public-info-contact">
        <aside class="public-info-contact-card" aria-labelledby="contact-channel">
          <div class="public-info-icon"><Icon name="mail" size="lg" /></div>
          <h2 id="contact-channel">{{ t('publicSite.contact.channel') }}</h2>
          <p v-if="contactInfo">{{ t(isEmail ? 'publicSite.contact.channelBody' : 'publicSite.contact.otherChannelBody') }}</p>
          <a v-if="contactHref" :href="contactHref" class="public-info-contact-address">{{ contactInfo }}</a>
          <p v-else-if="contactInfo" class="public-info-contact-address">{{ contactInfo }}</p>
          <p v-else>{{ t('publicSite.contact.unconfigured') }}</p>
          <a v-if="isEmail" :href="composeEmail" class="public-info-action">
            {{ t('publicSite.contact.emailAction') }} <Icon name="arrowRight" size="sm" />
          </a>
        </aside>
        <article class="public-info-topics" aria-labelledby="contact-topics">
          <h2 id="contact-topics">{{ t('publicSite.contact.topicsTitle') }}</h2>
          <section v-for="topic in contactTopics" :key="topic.key" class="public-info-topic">
            <div class="public-info-icon"><Icon :name="topic.icon" size="md" /></div>
            <div>
              <h3>{{ t('publicSite.contact.topics.' + topic.key + '.title') }}</h3>
              <p>{{ t('publicSite.contact.topics.' + topic.key + '.body') }}</p>
            </div>
          </section>
          <section class="public-info-safety">
            <Icon name="shield" size="md" />
            <div>
              <h3>{{ t('publicSite.contact.safetyTitle') }}</h3>
              <p>{{ t('publicSite.contact.safetyBody') }}</p>
            </div>
          </section>
        </article>
      </div>

      <div v-else class="public-info-wrap public-info-layout">
        <aside class="public-info-aside">
          <nav v-if="!configuredDocument" :aria-label="t('publicSite.sectionsTitle')" class="public-info-contents">
            <h2>{{ t('publicSite.sectionsTitle') }}</h2>
            <a v-for="section in sections" :key="section" :href="'#' + section">
              {{ t('publicSite.' + page + '.sections.' + section + '.title') }}
            </a>
          </nav>
          <div class="public-info-help">
            <h2>{{ t('publicSite.supportTitle') }}</h2>
            <p>{{ t('publicSite.supportBody') }}</p>
            <RouterLink to="/contact" class="public-info-link">
              {{ t('publicSite.seeContact') }} <Icon name="arrowRight" size="sm" />
            </RouterLink>
          </div>
        </aside>

        <article v-if="configuredDocument" class="public-info-article public-document" v-html="renderedDocument"></article>
        <article v-else class="public-info-article">
          <section v-for="section in sections" :id="section" :key="section">
            <h2>{{ t('publicSite.' + page + '.sections.' + section + '.title') }}</h2>
            <p>{{ t('publicSite.' + page + '.sections.' + section + '.body') }}</p>
          </section>
        </article>
      </div>
    </main>

    <footer class="public-info-footer">
      <div class="public-info-wrap">
        <span>&copy; {{ new Date().getFullYear() }} {{ siteName }}</span>
        <PublicSiteLinks />
      </div>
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
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import { sanitizeUrl } from '@/utils/url'
import '@/styles/publicTypography.css'

const appStore = useAppStore()
const route = useRoute()
const { t } = useI18n()
const policySections = {
  terms: ['service', 'account', 'acceptable', 'pricing', 'availability', 'changes'],
  privacy: ['collect', 'process', 'providers', 'storage', 'cookies', 'rights'],
  'refund-policy': ['eligible', 'paid', 'submit', 'review', 'outcome', 'exceptions'],
} as const

const contactTopics = [
  { key: 'account', icon: 'key' },
  { key: 'api', icon: 'terminal' },
  { key: 'billing', icon: 'creditCard' },
] as const

const page = computed<keyof typeof policySections | 'contact'>(() => {
  if (route.name === 'privacy' || route.name === 'refund-policy' || route.name === 'contact') return route.name
  return 'terms'
})
const sections = computed(() => page.value === 'contact' ? [] : policySections[page.value])
const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(settings.value?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const contactInfo = computed(() => (settings.value?.contact_info || '').trim())
const isEmail = computed(() => /^[^\s@?&#]+@[^\s@?&#]+\.[^\s@?&#]+$/.test(contactInfo.value))
const contactHref = computed(() => {
  if (isEmail.value) return 'mailto:' + encodeURIComponent(contactInfo.value).replace('%40', '@')
  return /^https?:\/\//i.test(contactInfo.value) ? sanitizeUrl(contactInfo.value) : ''
})
const composeEmail = computed(() => contactHref.value + '?subject=' + encodeURIComponent(t('publicSite.contact.emailSubject', { site: siteName.value })))
const configuredDocument = computed(() => {
  if (page.value === 'contact') return undefined
  return settings.value?.login_agreement_documents?.find((doc) => doc.id === page.value && doc.content_md.trim())
})
const title = computed(() => configuredDocument.value?.title || t('publicSite.' + page.value + '.title'))
const renderedDocument = computed(() =>
  DOMPurify.sanitize(marked.parse(configuredDocument.value?.content_md || '', { async: false }))
)

onMounted(() => appStore.fetchPublicSettings())
</script>

<style scoped>
.public-info {
  min-height: 100vh;
  background: var(--landing-bg);
  color: var(--landing-text);
}

.public-info-wrap {
  max-width: 75rem;
  margin-inline: auto;
  padding-inline: var(--landing-gutter);
}

.public-info-header {
  border-bottom: 1px solid var(--landing-border);
  background: var(--landing-surface);
}

.public-info-nav,
.public-info-brand,
.public-info-back,
.public-info-link,
.public-info-action {
  display: flex;
  align-items: center;
}

.public-info-nav {
  justify-content: space-between;
  gap: 1rem;
  padding-block: .85rem;
}

.public-info-brand {
  gap: .65rem;
  min-width: 0;
  font-family: var(--landing-display);
  font-size: 1.23rem;
  font-weight: 700;
}

.public-info-brand span {
  display: grid;
  place-items: center;
  flex: none;
  width: 2.2rem;
  height: 2.2rem;
  border-radius: .58rem;
  background: #dff3ac;
}

.public-info-brand img {
  width: 1.6rem;
  height: 1.6rem;
  object-fit: contain;
}

.public-info-hero {
  border-bottom: 1px solid var(--landing-border);
  background: linear-gradient(110deg, var(--landing-tint), var(--landing-bg));
}

.public-info-hero .public-info-wrap {
  padding-block: clamp(2rem, 5vw, 3.65rem);
}

.public-info-back,
.public-info-link {
  width: fit-content;
  gap: .4rem;
  color: var(--landing-accent);
  font-size: .88rem;
  font-weight: 700;
}

.public-info-back:hover,
.public-info-link:hover {
  text-decoration: underline;
}

.public-info-kicker {
  margin-top: 1.6rem;
  color: var(--landing-accent);
  font-size: .76rem;
  font-weight: 750;
  letter-spacing: .095em;
  text-transform: uppercase;
}

.public-info h1, .public-info h2, .public-info h3 {
  font-family: var(--landing-display);
}

.public-info h1 {
  margin: .52rem 0 .85rem;
  font-size: clamp(2.2rem, 5.4vw, 4.35rem);
  font-weight: 720;
  letter-spacing: -.05em;
  line-height: 1.08;
  overflow-wrap: anywhere;
}

.public-info-hero p:last-child {
  max-width: 42rem;
  color: var(--landing-muted);
  font-size: 1.06rem;
  line-height: 1.7;
}

.public-info-layout {
  display: grid;
  grid-template-columns: minmax(0, 15rem) minmax(0, 1fr);
  align-items: start;
  gap: clamp(1.4rem, 4vw, 3rem);
  padding-block: clamp(2rem, 5vw, 3.5rem);
}

.public-info-aside {
  position: sticky;
  top: 1rem;
  display: grid;
  gap: 1rem;
}

.public-info-contents,
.public-info-help,
.public-info-contact-card,
.public-info-article {
  border: 1px solid var(--landing-border);
  border-radius: .95rem;
  background: var(--landing-surface);
}

.public-info-contents,
.public-info-help,
.public-info-contact-card {
  padding: 1rem;
}

.public-info-contents h2,
.public-info-help h2 {
  font-size: 1rem;
  font-weight: 700;
}

.public-info-contents a {
  display: block;
  margin-top: .3rem;
  padding: .28rem .38rem;
  border-radius: .32rem;
  color: var(--landing-muted);
  font-size: .83rem;
}

.public-info-contents a:hover,
.public-info-contents a:focus-visible {
  background: var(--landing-tint);
  color: var(--landing-accent);
}

.public-info-help p,
.public-info-contact-card p {
  margin: .45rem 0 .75rem;
  color: var(--landing-muted);
  font-size: .9rem;
  line-height: 1.6;
}

.public-info-article {
  padding: clamp(1.25rem, 4vw, 2.4rem);
}

.public-info-article section {
  max-width: 75ch;
  scroll-margin-top: 1rem;
}

.public-info-article section + section {
  margin-top: 1.45rem;
  padding-top: 1.45rem;
  border-top: 1px solid var(--landing-border);
}

.public-info-article h2,
.public-info-topics > h2 {
  font-size: clamp(1.3rem, 2.5vw, 1.65rem);
  font-weight: 700;
  letter-spacing: -.024em;
}

.public-info-article p {
  margin-top: .55rem;
  color: var(--landing-muted);
  line-height: 1.75;
  white-space: pre-line;
}

.public-info-contact {
  grid-template-columns: minmax(0, 19rem) minmax(0, 1fr);
}

.public-info-contact-card {
  padding: 1.25rem;
}

.public-info-contact-card h2 {
  margin-top: .65rem;
  font-size: 1.4rem;
  font-weight: 700;
}

.public-info-contact-address {
  display: block;
  color: var(--landing-accent);
  font-weight: 700;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

a.public-info-contact-address:hover {
  text-decoration: underline;
}

.public-info-action {
  justify-content: center;
  gap: .42rem;
  margin-top: 1rem;
  min-height: 2.55rem;
  padding: .48rem .7rem;
  border-radius: .55rem;
  background: #254b35;
  color: #f5f9f2;
  font-size: .88rem;
  font-weight: 700;
}

.public-info-action:hover {
  background: #376548;
}

.public-info-topic, .public-info-safety {
  display: flex;
  align-items: flex-start;
  gap: .8rem;
  margin-top: .75rem;
  padding: .92rem;
  border: 1px solid var(--landing-border);
  border-radius: .7rem;
  background: var(--landing-surface);
}

.public-info-icon {
  display: grid;
  flex: none;
  place-items: center;
  width: 2.6rem;
  height: 2.6rem;
  border-radius: .55rem;
  background: var(--landing-tint);
  color: var(--landing-accent);
}

.public-info-topic h3, .public-info-safety h3 {
  font-size: 1.06rem;
  font-weight: 700;
}

.public-info-topic p, .public-info-safety p {
  margin-top: .3rem;
  color: var(--landing-muted);
  line-height: 1.65;
}

.public-info-safety {
  background: var(--landing-tint);
}

.public-info-safety > svg {
  flex: none;
  margin-top: .14rem;
  color: var(--landing-accent);
}

.public-info-footer {
  border-top: 1px solid var(--landing-border);
  background: var(--landing-surface);
}

.public-info-footer .public-info-wrap {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 1rem;
  padding-block: 1.4rem;
  color: var(--landing-muted);
  font-size: .85rem;
}

.public-document :deep(h2), .public-document :deep(h3) {
  margin: 1.25rem 0 .5rem;
  font-size: 1.3rem;
  font-weight: 700;
}

.public-document :deep(p), .public-document :deep(ul), .public-document :deep(ol) {
  margin-bottom: .9rem;
  line-height: 1.75;
  overflow-wrap: anywhere;
}

.public-document :deep(ul) { list-style: disc; padding-left: 1.3rem; }
.public-document :deep(ol) { list-style: decimal; padding-left: 1.3rem; }
.public-document :deep(a) { color: var(--landing-accent); text-decoration: underline; }

@media (max-width: 700px) {
  .public-info-layout, .public-info-contact { grid-template-columns: 1fr; }
  .public-info-aside { position: static; }
  .public-info-help { display: none; }
}
</style>
