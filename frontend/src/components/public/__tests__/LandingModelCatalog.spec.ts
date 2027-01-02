import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { getModelPlaza, type ModelPlazaResponse } from '@/api/modelPlaza'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import publicSite from '@/i18n/locales/vi/publicSite'
import LandingModelCatalog from '../LandingModelCatalog.vue'

vi.mock('@/api/modelPlaza', () => ({ getModelPlaza: vi.fn() }))

const fetchCatalog = vi.mocked(getModelPlaza)

function mountCatalog(plazaAvailable: boolean) {
  return mount(LandingModelCatalog, {
    props: { plazaAvailable, authenticated: false },
    global: {
      plugins: [createI18n({ legacy: false, locale: 'vi', messages: { vi: { publicSite } } })],
      stubs: { RouterLink: RouterLinkStub, Icon: true },
    },
  })
}

describe('Home model catalogue', () => {
  beforeEach(() => fetchCatalog.mockReset())

  it('keeps the example catalogue searchable without fetching a disabled plaza', async () => {
    const wrapper = mountCatalog(false)
    expect(fetchCatalog).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain(publicSite.catalog.example)
    expect(wrapper.findAll('article')).toHaveLength(8)

    await wrapper.get('input').setValue('claude-sonnet-5')
    expect(wrapper.findAll('article h3').map((heading) => heading.text())).toEqual(['claude-sonnet-5'])
    wrapper.unmount()
  })

  it('uses model family logos even when the model is served by another platform', async () => {
    const wrapper = mountCatalog(false)
    await wrapper.get('.model-more').trigger('click')
    await wrapper.get('.model-more').trigger('click')

    const cards = wrapper.findAll('article')
    expect(cards).toHaveLength(22)
    const logo = (name: string) => cards.find((card) => card.get('h3').text() === name)!.get('.model-mark svg path').attributes('d')
    expect(wrapper.findAll('.model-mark svg')).toHaveLength(cards.length)
    expect(logo('gpt-oss:120b')).toBe(logo('gpt-6'))
    expect(logo('claude-sonnet-5')).not.toBe(logo('gpt-6'))
    expect(wrapper.get('article[data-platform="kimi"]').getComponent(PlatformIcon).props('platform')).toBe('kimi')
    wrapper.unmount()
  })

  it('shows each returned model once and drops published data when access is removed', async () => {
    const model = { name: 'published-model', platform: 'openai', pricing: null, official_pricing: null }
    fetchCatalog.mockResolvedValue({
      description: '',
      groups: [
        { id: 1, name: 'Standard', models: [model] },
        { id: 2, name: 'Premium', models: [model] },
      ],
    } as ModelPlazaResponse)
    const wrapper = mountCatalog(true)
    await flushPromises()

    expect(fetchCatalog).toHaveBeenCalledOnce()
    expect(wrapper.text()).toContain(publicSite.catalog.live)
    expect(wrapper.findAll('article h3').map((heading) => heading.text())).toEqual(['published-model'])
    expect(wrapper.get('article').text()).toContain('Standard · Premium')
    expect(wrapper.get('article').getComponent(PlatformIcon).props('platform')).toBe('openai')

    await wrapper.setProps({ plazaAvailable: false })
    expect(wrapper.text()).toContain(publicSite.catalog.example)
    expect(wrapper.text()).not.toContain('published-model')
    wrapper.unmount()
  })
})
