import { afterEach, describe, expect, it, vi } from 'vitest'
import { startOAuthBinding } from '@/api/user'

const post = vi.hoisted(() => vi.fn())
vi.mock('@/api/client', () => ({ apiClient: { post } }))

describe('user API OAuth binding', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.clearAllMocks()
  })

  it('posts verification before following the provider redirect', async () => {
    const assign = vi.fn()
    vi.stubGlobal('location', { assign })
    const authorizeURL = 'https://oauth.example.com/authorize'
    post.mockResolvedValueOnce({ data: { authorize_url: authorizeURL } })

    await startOAuthBinding('wechat', {
      redirectTo: '/settings/profile',
      wechatMode: 'open'
    }, { password: '', totp_code: '123456' })

    expect(post).toHaveBeenCalledWith('/auth/oauth/binding/start', {
      provider: 'wechat', password: '', totp_code: '123456'
    }, { params: { redirect: '/settings/profile', mode: 'open' } })
    expect(assign).toHaveBeenCalledWith(authorizeURL)
  })
})
