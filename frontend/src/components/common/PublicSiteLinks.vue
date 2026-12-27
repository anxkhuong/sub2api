<template>
  <nav :aria-label="t('publicSite.links')" class="flex flex-wrap gap-x-6 gap-y-3 text-sm text-gray-600 dark:text-dark-300">
    <RouterLink v-for="page in pages" :key="page" :to="'/' + page" class="hover:text-primary-700 dark:hover:text-primary-300">
      {{ t('publicSite.' + page + '.title') }}
    </RouterLink>
  </nav>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const pages = ['terms', 'privacy', 'refund-policy', 'contact']
</script>
