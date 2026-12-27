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

  <div v-else class="min-h-screen bg-[#f8f9f5] text-[#17231e] dark:bg-[#101914] dark:text-[#edf3e7]">
    <header class="border-b border-[#d9e2d6] dark:border-[#30423a]">
      <nav class="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4 px-5 py-5 sm:px-10">
        <a href="/home" class="flex min-w-0 items-center gap-3 font-semibold">
          <img :src="landingLogo" alt="" class="h-9 w-9 rounded-lg bg-[#dce9d5] object-contain p-1" />
          <span class="max-w-44 truncate">{{ siteName }}</span>
        </a>
        <div class="order-last flex w-full flex-wrap items-center gap-5 text-sm font-medium sm:order-none sm:w-auto">
          <a class="hover:underline" href="#get-started">{{ t('publicSite.landing.navStart') }}</a>
          <a class="hover:underline" href="#billing">{{ t('publicSite.landing.navBilling') }}</a>
          <RouterLink v-if="showModelPlazaEntry" class="hover:underline" to="/model-plaza">{{ t('nav.modelPlaza') }}</RouterLink>
          <a v-if="docUrl" class="hover:underline" :href="docUrl">{{ t('home.docs') }}</a>
        </div>
        <div class="flex items-center gap-2">
          <LocaleSwitcher />
          <button
            type="button"
            class="rounded-full p-2 hover:bg-[#e8eee3] dark:hover:bg-[#293b31]"
            :aria-label="isDark ? t('home.switchToLight') : t('home.switchToDark')"
            @click="toggleTheme"
          >
            <Icon :name="isDark ? 'sun' : 'moon'" size="md" />
          </button>
          <RouterLink :to="entryPath" class="rounded-full bg-[#204734] px-4 py-2 text-sm font-semibold text-white hover:bg-[#2b5d45]">
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </RouterLink>
        </div>
      </nav>
    </header>

    <main>
      <section class="mx-auto grid max-w-7xl items-center gap-12 px-5 py-16 sm:px-10 lg:grid-cols-[1.05fr_0.95fr] lg:py-24">
        <div class="min-w-0">
          <p class="mb-5 font-mono text-sm font-medium text-[#38604a] dark:text-[#a8c7a2] [overflow-wrap:anywhere]">{{ siteSubtitle }}</p>
          <h1 class="max-w-3xl text-[clamp(3rem,7vw,6rem)] font-semibold leading-[0.98] tracking-[-0.065em]">{{ t('publicSite.landing.heroTitle') }}</h1>
          <p class="mt-7 max-w-md text-lg leading-8 text-[#4c6053] dark:text-[#b4c5b9]">{{ t('publicSite.landing.heroBody') }}</p>
          <div class="mt-8 flex flex-wrap gap-3">
            <RouterLink :to="getStartedPath" class="rounded-full bg-[#204734] px-6 py-3 font-semibold text-white hover:bg-[#2b5d45]">
              {{ isAuthenticated ? t('home.goToDashboard') : t('home.getStarted') }}
            </RouterLink>
            <a href="#get-started" class="rounded-full border border-[#a6b7a8] px-6 py-3 font-medium hover:bg-[#e8eee3] dark:hover:bg-[#293b31]">{{ t('publicSite.landing.navStart') }} ↓</a>
          </div>
        </div>
        <div class="terminal-container min-w-0 overflow-hidden rounded-2xl border border-[#30463b] bg-[#15251c] text-[#e2f1da] shadow-2xl shadow-[#203e2b]/20">
          <div class="flex items-center gap-2 border-b border-[#385143] px-5 py-4 font-mono text-sm">
            <span aria-hidden="true" class="h-2 w-2 rounded-full bg-[#b4df9e]"></span>
            <span>POST /v1/chat/completions</span>
          </div>
          <div class="gateway-preview grid min-h-60 place-items-center px-6 py-6" aria-hidden="true">
            <div class="grid h-44 w-44 place-items-center rounded-full border border-[#6d967c] bg-[#d8ecc9] shadow-[0_0_70px_#7ba76755] sm:h-52 sm:w-52">
              <img :src="landingLogo" alt="" class="h-24 w-24 object-contain sm:h-32 sm:w-32" />
            </div>
          </div>
          <div class="border-t border-[#385143] px-5 py-4 font-mono text-xs leading-6 text-[#b6d2bc]">
            Authorization: Bearer &lt;API_KEY&gt;
          </div>
        </div>
      </section>

      <section class="border-y border-[#d9e2d6] bg-[#edf3e9] dark:border-[#30423a] dark:bg-[#182720]">
        <div class="mx-auto max-w-7xl px-5 py-16 sm:px-10">
          <h2 class="text-3xl font-semibold tracking-tight sm:text-4xl">{{ t('publicSite.landing.capabilities') }}</h2>
          <div class="mt-8 grid gap-4 md:grid-cols-3">
            <article v-for="item in capabilities" :key="item.key" class="rounded-2xl border border-[#cfdccd] bg-white/70 p-6 dark:border-[#385144] dark:bg-[#22342a]">
              <Icon :name="item.icon" size="lg" class="mb-6 text-[#38604a] dark:text-[#b8dbab]" />
              <h3 class="text-xl font-semibold">{{ t('publicSite.landing.' + item.key + '.title') }}</h3>
              <p class="mt-3 leading-7 text-[#4c6053] dark:text-[#b4c5b9]">{{ t('publicSite.landing.' + item.key + '.body') }}</p>
            </article>
          </div>
        </div>
      </section>

      <section id="get-started" class="mx-auto grid max-w-7xl scroll-mt-6 gap-8 px-5 py-16 sm:px-10 lg:grid-cols-[1fr_1.25fr]">
        <h2 class="max-w-md text-3xl font-semibold tracking-tight sm:text-4xl">{{ t('publicSite.landing.start') }}</h2>
        <ol class="divide-y divide-[#d9e2d6] border-y border-[#d9e2d6] dark:divide-[#30423a] dark:border-[#30423a]">
          <li v-for="(step, index) in steps" :key="step" class="flex gap-5 py-6">
            <span class="grid h-9 w-9 shrink-0 place-items-center rounded-full bg-[#e0ebda] font-mono text-sm font-semibold text-[#204734]">{{ index + 1 }}</span>
            <div>
              <h3 class="text-lg font-semibold">{{ t('publicSite.landing.steps.' + step + '.title') }}</h3>
              <p class="mt-2 leading-7 text-[#4c6053] dark:text-[#b4c5b9]">{{ t('publicSite.landing.steps.' + step + '.body') }}</p>
            </div>
          </li>
        </ol>
      </section>

      <section id="billing" class="mx-auto max-w-7xl scroll-mt-6 px-5 sm:px-10">
        <div class="flex flex-col items-start justify-between gap-6 rounded-2xl bg-[#204734] p-7 text-[#f3f8ee] sm:p-12 lg:flex-row lg:items-center">
          <div class="max-w-2xl">
            <h2 class="text-3xl font-semibold tracking-tight sm:text-4xl">{{ t('publicSite.landing.billing') }}</h2>
            <p class="mt-4 leading-7 text-[#d2e4d4]">{{ t('publicSite.landing.billingBody') }}</p>
          </div>
          <RouterLink to="/refund-policy" class="shrink-0 rounded-full bg-[#d8ecc9] px-5 py-3 font-semibold text-[#204734] hover:bg-white">
            {{ t('publicSite.refund-policy.title') }}
          </RouterLink>
        </div>
      </section>

      <section class="mx-auto grid max-w-7xl gap-8 px-5 py-16 sm:px-10 lg:grid-cols-[1fr_1.25fr]">
        <h2 class="text-3xl font-semibold tracking-tight sm:text-4xl">{{ t('publicSite.landing.faq') }}</h2>
        <div class="divide-y divide-[#d9e2d6] border-y border-[#d9e2d6] dark:divide-[#30423a] dark:border-[#30423a]">
          <details v-for="question in questions" :key="question" class="py-5">
            <summary class="cursor-pointer font-semibold">{{ t('publicSite.landing.questions.' + question + '.title') }}</summary>
            <p class="mt-3 leading-7 text-[#4c6053] dark:text-[#b4c5b9]">{{ t('publicSite.landing.questions.' + question + '.body') }}</p>
          </details>
        </div>
      </section>
    </main>
    <footer class="border-t border-[#d9e2d6] dark:border-[#30423a]">
      <div class="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-5 px-5 py-8 sm:px-10">
        <span class="text-sm font-semibold">&copy; {{ currentYear }} {{ siteName }}</span>
        <PublicSiteLinks />
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import PublicSiteLinks from '@/components/common/PublicSiteLinks.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { t } = useI18n()

const authStore = useAuthStore()
const appStore = useAppStore()

// Site settings - directly from appStore (already initialized from injected config)
const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'AI API Gateway Platform')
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
const questions = ['models', 'payment', 'security']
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

<style scoped>
.gateway-preview {
  background-image: linear-gradient(#6d967c26 1px, transparent 1px),
    linear-gradient(90deg, #6d967c26 1px, transparent 1px),
    radial-gradient(ellipse at center, #355942, #15251c 72%);
  background-size: 28px 28px, 28px 28px, 100% 100%;
}
</style>
