<template>
  <!-- Custom Home Content: Full Page Mode -->
  <div v-if="hasHomeContent" class="min-h-screen">
    <!-- iframe mode -->
    <iframe
      v-if="isHomeContentUrl"
      :src="homeContent.trim()"
      class="h-screen w-full border-0"
      allowfullscreen
    ></iframe>
    <!-- HTML mode - SECURITY: homeContent is admin-only setting, XSS risk is acceptable -->
    <div v-else v-html="homeContent"></div>
  </div>

  <!-- Compact Home Page -->
  <div
    v-else-if="compactHomeEnabled"
    data-testid="compact-home"
    class="flex min-h-screen flex-col bg-gray-50 text-gray-900 dark:bg-dark-950 dark:text-white"
  >
    <header class="border-b border-gray-200 px-4 py-4 sm:px-6 dark:border-dark-800">
      <nav class="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-3 sm:gap-4">
        <div class="flex min-w-0 flex-1 items-center gap-3">
          <img
            :src="siteLogo || '/logo.svg'"
            alt="Logo"
            class="h-9 w-9 shrink-0 rounded-lg object-contain"
          />
          <span class="min-w-0 truncate text-base font-semibold">{{ siteName }}</span>
        </div>
        <div class="flex max-w-full shrink-0 flex-wrap items-center justify-end gap-2">
          <LocaleSwitcher />
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 dark:text-dark-400 dark:hover:bg-dark-800"
            :title="t('home.viewDocs')"
          >
            <Icon name="book" size="md" />
          </a>
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="flex h-10 shrink-0 items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium text-gray-500 hover:bg-gray-100 hover:text-gray-700 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
            :title="t('nav.modelPlaza')"
          >
            <Icon name="grid" size="md" />
            <span class="hidden sm:inline">{{ t('nav.modelPlaza') }}</span>
          </router-link>
          <button
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 dark:text-dark-400 dark:hover:bg-dark-800"
            :title="isDark ? t('home.switchToLight') : t('home.switchToDark')"
            @click="toggleTheme"
          >
            <Icon v-if="isDark" name="sun" size="md" />
            <Icon v-else name="moon" size="md" />
          </button>
          <router-link
            :to="isAuthenticated ? dashboardPath : '/login'"
            class="inline-flex min-h-10 shrink-0 items-center justify-center rounded-lg bg-gray-900 px-4 py-2 text-sm font-medium text-white hover:bg-gray-800 dark:bg-white dark:text-gray-900 dark:hover:bg-gray-200"
          >
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </router-link>
        </div>
      </nav>
    </header>

    <main class="flex min-w-0 flex-1 items-center justify-center px-4 py-16 sm:px-6">
      <div class="min-w-0 max-w-2xl text-center">
        <img
          :src="siteLogo || '/logo.svg'"
          alt="Logo"
          class="mx-auto mb-6 h-20 w-20 rounded-2xl object-contain"
        />
        <h1 class="[overflow-wrap:anywhere] text-3xl font-bold md:text-4xl">{{ siteName }}</h1>
        <p class="mt-4 whitespace-pre-wrap [overflow-wrap:anywhere] text-base text-gray-600 dark:text-dark-300">{{ siteSubtitle }}</p>
        <router-link
          :to="isAuthenticated ? dashboardPath : '/login'"
          class="mt-8 inline-flex min-h-10 items-center justify-center rounded-lg bg-primary-600 px-5 py-2.5 text-sm font-medium text-white hover:bg-primary-700"
        >
          {{ isAuthenticated ? t('home.goToDashboard') : t('home.login') }}
        </router-link>
      </div>
    </main>

    <footer class="min-w-0 border-t border-gray-200 px-4 py-5 text-center text-sm text-gray-500 [overflow-wrap:anywhere] sm:px-6 dark:border-dark-800 dark:text-dark-400">
      <PublicSiteLinks class="mb-3 justify-center" />
      &copy; {{ currentYear }} {{ siteName }}
    </footer>
  </div>

  <div v-else class="landing-page" data-testid="full-home">
    <div class="landing-masthead">
      <header class="landing-header">
        <nav class="landing-wrap landing-nav" :aria-label="t('publicSite.links')">
          <RouterLink to="/home" class="landing-brand">
            <span class="landing-brand-mark"><img :src="landingLogo" alt="" /></span>
            <span>{{ siteName }}</span>
          </RouterLink>
          <div class="landing-nav-links">
            <a href="#models">{{ t('publicSite.landing.navModels') }}</a>
            <RouterLink v-if="showModelPlazaEntry" to="/model-plaza">{{ t('nav.modelPlaza') }}</RouterLink>
            <a href="#get-started">{{ t('publicSite.landing.navStart') }}</a>
            <a href="#billing">{{ t('publicSite.landing.navBilling') }}</a>
            <RouterLink to="/contact">{{ t('publicSite.contact.title') }}</RouterLink>
          </div>
          <div class="landing-nav-actions">
            <LocaleSwitcher />
            <button
              type="button" class="landing-theme"
              :aria-label="isDark ? t('home.switchToLight') : t('home.switchToDark')"
              @click="toggleTheme"
            >
              <Icon :name="isDark ? 'sun' : 'moon'" size="sm" />
            </button>
            <RouterLink :to="entryPath" class="landing-nav-login">
              {{ isAuthenticated ? t('home.dashboard') : t('home.login') }} <Icon name="arrowRight" size="xs" />
            </RouterLink>
          </div>
        </nav>
      </header>

      <main id="landing-main">
        <section class="landing-wrap landing-hero" aria-labelledby="hero-heading">
          <div class="landing-hero-copy">
            <p class="landing-kicker"><span></span>{{ t('publicSite.landing.heroKicker') }}</p>
            <h1 id="hero-heading">
              {{ t('publicSite.landing.heroTitle') }}<br />
              <em>{{ t('publicSite.landing.heroAccent') }}</em>
            </h1>
            <p class="landing-hero-body">{{ t('publicSite.landing.heroBody') }}</p>
            <div class="landing-hero-actions">
              <RouterLink :to="getStartedPath" class="landing-button landing-button-bright">
                {{ startLabel }} <Icon name="arrowRight" size="sm" />
              </RouterLink>
              <a href="#models" class="landing-button landing-button-glass">
                {{ t('publicSite.landing.navModels') }} <Icon name="chevronDown" size="sm" />
              </a>
            </div>
            <p class="landing-hero-note"><Icon name="shield" size="sm" />{{ t('publicSite.landing.heroNote') }}</p>
          </div>

          <div class="landing-artwork">
            <img class="landing-artwork-image" src="/landing/hero-ribbon.webp" alt="" fetchpriority="high" width="1280" height="720" />
            <div class="landing-demo">
              <div class="landing-demo-heading">
                <span><Icon name="sparkles" size="sm" /> {{ t('publicSite.landing.demoLabel') }}</span>
                <span>{{ t('publicSite.landing.demoExample') }}</span>
              </div>
              <div class="landing-demo-tabs" role="group" :aria-label="t('publicSite.landing.demoLabel')">
                <button
                  v-for="item in demoTasks" :key="item.key" type="button"
                  :aria-pressed="activeTask === item.key" @click="activeTask = item.key"
                >
                  {{ t('publicSite.landing.demo.' + item.key + '.label') }}
                </button>
              </div>
              <div :key="activeTask" class="landing-demo-message" aria-live="polite">
                <p>{{ t('publicSite.landing.demo.' + activeTask + '.prompt') }}</p>
                <span v-if="demoModel">
                  <span class="landing-demo-model-mark" aria-hidden="true"><ModelIcon :model="demoModel" size="12px" /></span>
                  {{ demoModel }}
                </span>
              </div>
            </div>
          </div>
        </section>

        <section class="landing-provider-strip" :aria-label="t('publicSite.landing.families')">
          <div class="landing-wrap landing-provider-row">
            <p>{{ t('publicSite.landing.families') }}</p>
            <div>
              <span>OpenAI</span><span>Anthropic</span><span>Google</span><span>xAI</span><span>DeepSeek</span><span>Kimi</span>
            </div>
          </div>
        </section>

        <div class="landing-light-content">
          <LandingModelCatalog :plaza-available="showModelPlazaEntry" :authenticated="isAuthenticated" />

          <section class="landing-benefits">
            <div class="landing-wrap landing-section">
              <p class="landing-section-label">{{ t('publicSite.landing.benefitLabel') }}</p>
              <h2>{{ t('publicSite.landing.capabilities') }}</h2>
              <div class="landing-benefit-grid">
                <article v-for="item in capabilities" :key="item.key">
                  <span class="landing-icon-tile"><Icon :name="item.icon" size="md" /></span>
                  <h3>{{ t('publicSite.landing.' + item.key + '.title') }}</h3>
                  <p>{{ t('publicSite.landing.' + item.key + '.body') }}</p>
                </article>
              </div>
            </div>
          </section>

          <section id="get-started" class="landing-wrap landing-section landing-split">
            <div>
              <p class="landing-section-label">{{ t('publicSite.landing.navStart') }}</p>
              <h2>{{ t('publicSite.landing.start') }}</h2>
              <p class="landing-section-intro">{{ t('publicSite.landing.startBody') }}</p>
              <a v-if="docUrl" :href="docUrl" class="landing-inline-link">
                {{ t('home.viewDocs') }} <Icon name="arrowRight" size="sm" />
              </a>
              <RouterLink v-else :to="getStartedPath" class="landing-inline-link">
                {{ startLabel }} <Icon name="arrowRight" size="sm" />
              </RouterLink>
            </div>
            <ol class="landing-steps">
              <li v-for="(step, index) in steps" :key="step">
                <span>{{ index + 1 }}</span>
                <div>
                  <h3>{{ t('publicSite.landing.steps.' + step + '.title') }}</h3>
                  <p>{{ t('publicSite.landing.steps.' + step + '.body') }}</p>
                </div>
              </li>
            </ol>
          </section>

          <section id="billing" class="landing-wrap landing-billing-wrap">
            <div class="landing-billing">
              <div>
                <p class="landing-kicker"><span></span>{{ t('publicSite.landing.navBilling') }}</p>
                <h2>{{ t('publicSite.landing.billing') }}</h2>
                <p>{{ t(billingAvailable ? 'publicSite.landing.billingBody' : 'publicSite.landing.billingUnavailableBody') }}</p>
                <RouterLink to="/refund-policy" class="landing-inline-link">
                  {{ t('publicSite.refund-policy.title') }} <Icon name="arrowRight" size="sm" />
                </RouterLink>
              </div>
              <aside aria-labelledby="billing-checklist">
                <span class="landing-billing-icon"><Icon name="creditCard" size="lg" /></span>
                <h3 id="billing-checklist">{{ t(billingAvailable ? 'publicSite.landing.billingChecklist' : 'publicSite.landing.costChecklist') }}</h3>
                <ul>
                  <li v-for="item in billingAvailable ? billingChecks : costChecks" :key="item">
                    <Icon name="check" size="sm" />{{ t('publicSite.landing.billingChecks.' + item) }}
                  </li>
                </ul>
              </aside>
            </div>
          </section>

          <section class="landing-wrap landing-section landing-split">
            <div>
              <p class="landing-section-label">{{ t('publicSite.landing.helpLabel') }}</p>
              <h2>{{ t('publicSite.landing.faq') }}</h2>
              <p class="landing-section-intro">{{ t('publicSite.landing.faqBody') }}</p>
              <RouterLink to="/contact" class="landing-inline-link">
                {{ t('publicSite.landing.contactAction') }} <Icon name="arrowRight" size="sm" />
              </RouterLink>
            </div>
            <div class="landing-faq">
              <details v-for="question in questions" :key="question">
                <summary>
                  {{ t('publicSite.landing.questions.' + question + '.title') }}
                  <Icon name="chevronDown" size="sm" aria-hidden="true" />
                </summary>
                <p>{{ t('publicSite.landing.questions.' + question + '.body') }}</p>
              </details>
            </div>
          </section>
        </div>
      </main>
    </div>
    <footer class="landing-footer">
      <div class="landing-wrap landing-footer-inner">
        <RouterLink to="/home" class="landing-brand">
          <span class="landing-brand-mark"><img :src="landingLogo" alt="" /></span>
          <span>{{ siteName }}</span>
        </RouterLink>
        <PublicSiteLinks />
        <span class="landing-copyright">&copy; {{ currentYear }} {{ siteName }}</span>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import ModelIcon from '@/components/common/ModelIcon.vue'
import PublicSiteLinks from '@/components/common/PublicSiteLinks.vue'
import LandingModelCatalog from '@/components/public/LandingModelCatalog.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import '@/styles/publicTypography.css'

const { t } = useI18n()

const authStore = useAuthStore()
const appStore = useAppStore()

// Site settings - directly from appStore (already initialized from injected config)
const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || t('publicSite.landing.heroKicker'))
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))
const homeContent = computed(() => appStore.cachedPublicSettings?.home_content || '')
const hasHomeContent = computed(() => homeContent.value.trim().length > 0)
const compactHomeEnabled = computed(() => appStore.cachedPublicSettings?.compact_home_enabled === true)
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))

// Check if homeContent is a URL (for iframe display)
const isHomeContentUrl = computed(() => {
  const content = homeContent.value.trim()
  return content.startsWith('http://') || content.startsWith('https://')
})

// Theme
const isDark = ref(document.documentElement.classList.contains('dark'))

const landingLogo = computed(() => siteLogo.value || '/gateway-mark.svg')
const steps = ['account', 'key', 'request']
const questions = ['models', 'integration', 'pricing', 'payment', 'security']
const billingChecks = ['amount', 'reference', 'history']
const costChecks = ['model', 'unit', 'support']
const billingAvailable = computed(() => appStore.cachedPublicSettings?.payment_enabled === true)
const demoTasks = [
  { key: 'write', model: 'claude-sonnet-5' },
  { key: 'code', model: 'gpt-5.6-sol' },
  { key: 'image', model: 'gemini-3.8-flash' },
] as const
const activeTask = ref<(typeof demoTasks)[number]['key']>('write')
const demoModel = computed(() => demoTasks.find((task) => task.key === activeTask.value)?.model)
const capabilities = [
  { key: 'models', icon: 'grid' },
  { key: 'keys', icon: 'key' },
  { key: 'usage', icon: 'chart' },
] as const

// Auth state
const isAuthenticated = computed(() => authStore.isAuthenticated)
const modelPlazaRequiresAuth = computed(
  () => appStore.cachedPublicSettings?.model_plaza_require_auth === true,
)
const showModelPlazaEntry = computed(
  () => modelPlazaEnabled.value && (isAuthenticated.value || !modelPlazaRequiresAuth.value),
)
const isAdmin = computed(() => authStore.isAdmin)
const dashboardPath = computed(() => isAdmin.value ? '/admin/dashboard' : '/dashboard')
const entryPath = computed(() => isAuthenticated.value ? dashboardPath.value : '/login')
const getStartedPath = computed(() =>
  !isAuthenticated.value && appStore.cachedPublicSettings?.registration_enabled ? '/register' : entryPath.value,
)

const startLabel = computed(() =>
  isAuthenticated.value ? t('home.goToDashboard')
    : getStartedPath.value === '/register' ? t('publicSite.landing.createAccount') : t('home.login'),
)

// Current year for footer
const currentYear = computed(() => new Date().getFullYear())

// Toggle theme
function toggleTheme() {
  isDark.value = !isDark.value
  document.documentElement.classList.toggle('dark', isDark.value)
  localStorage.setItem('theme', isDark.value ? 'dark' : 'light')
}

// Initialize theme
function initTheme() {
  const savedTheme = localStorage.getItem('theme')
  if (
    savedTheme === 'dark' ||
    (!savedTheme && window.matchMedia('(prefers-color-scheme: dark)').matches)
  ) {
    isDark.value = true
    document.documentElement.classList.add('dark')
  }
}

onMounted(() => {
  initTheme()

  // Check auth state
  authStore.checkAuth()

  // Ensure public settings are loaded (will use cache if already loaded from injected config)
  if (!appStore.publicSettingsLoaded) {
    appStore.fetchPublicSettings()
  }
})
</script>

<style src="./homeLanding.css"></style>
