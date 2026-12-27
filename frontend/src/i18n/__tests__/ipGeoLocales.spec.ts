import { describe, expect, it } from 'vitest'

import en from '../locales/en'
import vietnamese from '../locales/vi'

describe('usage ipGeo locale keys', () => {
  it('contains vietnamese labels for IP geolocation UI', () => {
    expect(vietnamese.usage.ipGeo.fetch).toBe('Tra cứu khu vực')
    expect(vietnamese.usage.ipGeo.fetching).toBe('Đang tra cứu…')
    expect(vietnamese.usage.ipGeo.failed).toBe('Tra cứu thất bại')
    expect(vietnamese.usage.ipGeo.private).toBe('Địa chỉ mạng riêng')
    expect(vietnamese.usage.ipGeo.batchFetch).toBe('Tra cứu khu vực hàng loạt')
    expect(vietnamese.usage.ipGeo.pending).toBe('{count} IP đang chờ tra cứu')
  })

  it('contains en labels for IP geolocation UI', () => {
    expect(en.usage.ipGeo.fetch).toBe('Fetch region')
    expect(en.usage.ipGeo.fetching).toBe('Fetching...')
    expect(en.usage.ipGeo.failed).toBe('Failed')
    expect(en.usage.ipGeo.private).toBe('Private address')
    expect(en.usage.ipGeo.batchFetch).toBe('Batch fetch regions')
    expect(en.usage.ipGeo.pending).toBe('{count} IPs pending')
  })
})
