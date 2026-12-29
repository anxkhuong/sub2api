<template>
  <BaseDialog :show="true" :title="t('publicSite.bankReview.title')" width="wide" @close="emit('close')">
    <div class="space-y-3" :aria-busy="loading">
      <div class="flex items-center justify-end">
        <button type="button" class="btn btn-secondary btn-sm" :disabled="loading || busy" @click="load()">
          {{ t('common.refresh') }}
        </button>
      </div>
      <p v-if="loading" class="py-6 text-center text-sm">{{ t('common.processing') }}</p>
      <p v-else-if="items.length === 0" class="py-6 text-center text-sm">{{ t('publicSite.bankReview.empty') }}</p>
      <article v-for="item in items" v-else :key="item.id" class="rounded-lg border border-gray-200 p-4 dark:border-dark-700">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <p class="break-all font-mono text-sm">{{ item.id }}</p>
          <p class="font-semibold">{{ formatPaymentAmount(item.amount, 'VND', locale) }}</p>
        </div>
        <p class="mt-2 text-sm text-gray-600 dark:text-dark-300">
          {{ new Date(item.occurred_at).toLocaleString(locale) }} · {{ t('publicSite.bankReview.' + item.reason, item.reason) }}
        </p>
        <p v-if="item.code" class="mt-1 text-sm text-gray-600 dark:text-dark-300">
          {{ t('publicSite.bankReview.originalCode', { code: item.code }) }}
        </p>
        <form class="mt-3 flex flex-wrap items-end gap-2" @submit.prevent="choose(item, false)">
          <label v-if="item.direction === 'in'" class="min-w-40 flex-1 text-sm">
            {{ t('publicSite.bankReview.orderCode') }}
            <input v-model.trim="codes[item.id]" class="input mt-1 uppercase" required maxlength="8" autocomplete="off" />
          </label>
          <label class="min-w-48 flex-1 text-sm">
            {{ t('publicSite.bankReview.note') }}
            <input v-model.trim="notes[item.id]" class="input mt-1" required maxlength="500" />
          </label>
          <button v-if="item.direction === 'in'" type="submit" class="btn btn-primary btn-sm" :disabled="busy">{{ t('publicSite.bankReview.approve') }}</button>
          <button type="button" class="btn btn-secondary btn-sm" :disabled="busy" @click="choose(item, true)">{{ t('publicSite.bankReview.dismiss') }}</button>
        </form>
      </article>
      <Pagination v-if="total > 0" :page="page" :total="total" :page-size="size" @update:page="changePage" @update:page-size="changeSize" />
    </div>
  </BaseDialog>
  <ConfirmDialog
    :show="pending !== null"
    :title="pending?.dismiss ? t('publicSite.bankReview.dismiss') : t('publicSite.bankReview.approve')"
    :message="pending?.dismiss ? t('publicSite.bankReview.confirmDismiss') : t('publicSite.bankReview.confirmApprove')"
    @confirm="review"
    @cancel="pending = null"
  />
  <TotpStepUpDialog :controller="stepUp" />
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminPaymentAPI, type BankTransferReview } from '@/api/admin/payment'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Pagination from '@/components/common/Pagination.vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { formatPaymentAmount } from '@/components/payment/currency'
import { isStepUpCancelled, useStepUp } from '@/composables/useStepUp'
import { useAppStore } from '@/stores/app'
import { extractI18nErrorMessage } from '@/utils/apiError'

const emit = defineEmits<{ close: []; reviewed: [] }>()
const { t, locale } = useI18n()
const appStore = useAppStore()
const stepUp = useStepUp()
const loading = ref(false)
const busy = ref(false)
const page = ref(1)
const size = ref(20)
const total = ref(0)
const items = ref<BankTransferReview[]>([])
const codes = reactive<Record<string, string>>(Object.create(null))
const notes = reactive<Record<string, string>>(Object.create(null))
const pending = ref<{ id: string; code: string; dismiss: boolean; note: string } | null>(null)

async function load() {
  if (loading.value) return
  loading.value = true
  try {
    const { data } = await adminPaymentAPI.getBankTransfers(page.value, size.value)
    total.value = data.total
    items.value = data.items
    for (const item of data.items) codes[item.id] ??= item.code
  } catch (error) {
    appStore.showError(extractI18nErrorMessage(error, t, 'payment.errors', t('common.error')))
  } finally {
    loading.value = false
  }
}

function changePage(value: number) {
  page.value = value
  void load()
}
function changeSize(value: number) {
  size.value = value
  changePage(1)
}
function choose(item: BankTransferReview, dismiss: boolean) {
  const note = notes[item.id]?.trim()
  if (!note) {
    appStore.showError(t('payment.errors.BANK_TRANSFER_REVIEW_NOTE_REQUIRED'))
    return
  }
  pending.value = { id: item.id, code: codes[item.id] || '', dismiss, note }
}

async function review() {
  if (!pending.value || busy.value) return
  const request = pending.value
  pending.value = null
  busy.value = true
  try {
    await stepUp.run(() => adminPaymentAPI.reviewBankTransfer(request.id, request.code, request.dismiss, request.note))
    delete codes[request.id]
    delete notes[request.id]
    if (items.value.length === 1 && page.value > 1) page.value--
    await load()
    appStore.showSuccess(t('common.success'))
    emit('reviewed')
  } catch (error) {
    if (isStepUpCancelled(error)) return
    appStore.showError(extractI18nErrorMessage(error, t, 'payment.errors', t('common.error')))
  } finally {
    busy.value = false
  }
}

onMounted(load)
</script>
