<template>
  <BaseDialog :show="true" :title="t('profile.authBindings.verifyBinding')" width="narrow" @close="emit('close')">
    <form class="space-y-4" @submit.prevent="submit">
      <p class="text-sm text-gray-600 dark:text-gray-400">{{ t('profile.authBindings.verifyBindingHint') }}</p>
      <label class="block text-sm">
        {{ t('auth.passwordLabel') }}
        <input v-model="password" type="password" autocomplete="current-password" maxlength="72" class="input mt-1" />
      </label>
      <label class="block text-sm">
        {{ t('profile.authBindings.authenticatorCode') }}
        <input v-model.trim="totpCode" type="text" inputmode="numeric" autocomplete="one-time-code" maxlength="6" pattern="[0-9]{6}" class="input mt-1" />
      </label>
      <div class="flex justify-end gap-2">
        <button type="button" class="btn btn-secondary" :disabled="busy" @click="emit('close')">{{ t('common.cancel') }}</button>
        <button type="submit" class="btn btn-primary" :disabled="busy || (!password && !totpCode)">{{ t('common.confirm') }}</button>
      </div>
    </form>
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { startOAuthBinding, type BindableOAuthProvider } from '@/api/user'
import type { WeChatOAuthPublicSettings } from '@/api/auth'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useAppStore } from '@/stores'

const props = defineProps<{
  provider: BindableOAuthProvider
  redirectTo: string
  wechatOAuthSettings?: WeChatOAuthPublicSettings | null
  wechatMode?: 'open' | 'mp' | null
}>()
const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const appStore = useAppStore()
const password = ref('')
const totpCode = ref('')
const busy = ref(false)

async function submit() {
  if (busy.value) return
  busy.value = true
  try {
    await startOAuthBinding(props.provider, {
      redirectTo: props.redirectTo,
      wechatOAuthSettings: props.wechatOAuthSettings,
      wechatMode: props.wechatMode,
    }, { password: password.value, totp_code: totpCode.value })
  } catch (err: unknown) {
    appStore.showError((err as { message?: string }).message || t('auth.loginFailed'))
  } finally {
    password.value = ''
    totpCode.value = ''
    busy.value = false
  }
}
</script>
