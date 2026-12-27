import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

async function loadI18n(languages: string[]) {
  vi.spyOn(window.navigator, 'languages', 'get').mockReturnValue(languages)
  const module = await import('../index')
  await module.initI18n()
  return module
}

describe('supported locales', () => {
  beforeEach(() => {
    vi.resetModules()
    localStorage.clear()
  })

  afterEach(() => {
    vi.restoreAllMocks()
    localStorage.clear()
    document.documentElement.removeAttribute('lang')
  })

  it('offers English and Vietnamese and loads Vietnamese for a Vietnamese browser', async () => {
    const { availableLocales, getLocale, i18n } = await loadI18n(['vi-VN', 'en-US'])
    expect(availableLocales.map(({ code }) => code)).toEqual(['en', 'vi'])
    expect(getLocale()).toBe('vi')
    expect(document.documentElement.lang).toBe('vi')
    expect(i18n.global.t('common.save')).toBe('Lưu')
    expect(i18n.global.getLocaleMessage('en')).toHaveProperty('common.save', 'Save')
  })

  it('keeps a saved English choice', async () => {
    localStorage.setItem('sub2api_locale', 'en')
    const { getLocale } = await loadI18n(['vi-VN'])
    expect(getLocale()).toBe('en')
  })

  it('replaces an unsupported saved locale and ignores unsupported switch requests', async () => {
    localStorage.setItem('sub2api_locale', 'zh')
    const { getLocale, setLocale } = await loadI18n(['zh-CN', 'en-US'])
    await setLocale('zh')
    expect(getLocale()).toBe('en')
    expect(localStorage.getItem('sub2api_locale')).toBe('en')
  })
})
