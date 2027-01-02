import { describe, expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'
import en from '@/i18n/locales/en'
import vi from '@/i18n/locales/vi'
import { emailSeverityOptions } from '../emailSeverity'

describe('email severity options', () => {
  it.each([
    ['vi', ['Tất cả mức độ', 'Nghiêm trọng (P0)', 'Cảnh báo (P1)', 'Thông tin (P2/P3)']],
    ['en', ['All severities', 'Critical (P0)', 'Warning (P1)', 'Info (P2/P3)']]
  ] as const)('matches email routing in %s without changing stored values', (locale, labels) => {
    const { t } = createI18n({ legacy: false, locale, fallbackLocale: false, messages: { en, vi } }).global
    const options = emailSeverityOptions(t)
    expect(options.map(option => option.value)).toEqual(['', 'critical', 'warning', 'info'])
    expect(options.map(option => option.label)).toEqual(labels)
  })
})
