import { describe, expect, it } from 'vitest'

import en from '../locales/en/admin/accounts'
import vietnamese from '../locales/vi/admin/accounts'

describe('OpenAI WS mode locale descriptions', () => {
  it('documents the global v2 router requirement for account WS modes', () => {
    expect(vietnamese.accounts.openai.wsModeDesc).toContain('mode_router_v2_enabled=true')
    expect(en.accounts.openai.wsModeDesc).toContain('mode_router_v2_enabled=true')
  })
})
