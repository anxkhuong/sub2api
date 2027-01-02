import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { getModelPlaza, type ModelPlazaResponse } from '@/api/modelPlaza'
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

    await wrapper.setProps({ plazaAvailable: false })
    expect(wrapper.text()).toContain(publicSite.catalog.example)
    expect(wrapper.text()).not.toContain('published-model')
    wrapper.unmount()
  })
})
