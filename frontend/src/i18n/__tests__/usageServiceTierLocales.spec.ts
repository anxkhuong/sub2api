import { describe, expect, it } from 'vitest'

import en from '../locales/en'
import vietnamese from '../locales/vi'

describe('usage service tier locale keys', () => {
  it('contains vietnamese labels for service tier tooltip', () => {
    expect(vietnamese.usage.serviceTier).toBe("Mức dịch vụ")
    expect(vietnamese.usage.serviceTierPriority).toBe('Fast')
    expect(vietnamese.usage.serviceTierUltrafast).toBe('Ultrafast')
    expect(vietnamese.usage.serviceTierFlex).toBe('Flex')
    expect(vietnamese.usage.serviceTierStandard).toBe('Standard')
  })

  it('contains en labels for service tier tooltip', () => {
    expect(en.usage.serviceTier).toBe('Service tier')
    expect(en.usage.serviceTierPriority).toBe('Fast')
    expect(en.usage.serviceTierUltrafast).toBe('Ultrafast')
    expect(en.usage.serviceTierFlex).toBe('Flex')
    expect(en.usage.serviceTierStandard).toBe('Standard')
  })
})
