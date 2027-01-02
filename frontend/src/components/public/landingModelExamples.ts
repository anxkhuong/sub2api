export type LandingModelKind = 'general' | 'reasoning' | 'fast' | 'code' | 'multimodal' | 'image'

type LandingModelExample = { platform: string; name: string; kind: LandingModelKind }

// Example IDs recognized by the gateway. Availability is determined by the site's published catalogue.
export const landingModelExamples: readonly LandingModelExample[] = [
  { platform: 'openai', name: 'gpt-6', kind: 'reasoning' },
  { platform: 'anthropic', name: 'claude-sonnet-5', kind: 'code' },
  { platform: 'gemini', name: 'gemini-3.8-flash', kind: 'multimodal' },
  { platform: 'grok', name: 'grok-4.20', kind: 'reasoning' },
  { platform: 'deepseek', name: 'deepseek-v4-pro', kind: 'code' },
  { platform: 'kimi', name: 'kimi-k3.1', kind: 'general' },
  { platform: 'openai', name: 'gpt-image-1.5', kind: 'image' },
  { platform: 'anthropic', name: 'claude-opus-5-5', kind: 'reasoning' },
  { platform: 'openai', name: 'gpt-5.6-sol', kind: 'reasoning' },
  { platform: 'openai', name: 'gpt-5.6-terra', kind: 'general' },
  { platform: 'openai', name: 'gpt-5.6-luna', kind: 'fast' },
  { platform: 'anthropic', name: 'claude-haiku-4-5', kind: 'fast' },
  { platform: 'gemini', name: 'gemini-3.7-flash', kind: 'multimodal' },
  { platform: 'gemini', name: 'gemini-3.6-flash', kind: 'fast' },
  { platform: 'gemini', name: 'gemini-3.5-pro', kind: 'reasoning' },
  { platform: 'gemini', name: 'gemini-3-pro-image-preview', kind: 'image' },
  { platform: 'grok', name: 'grok-imagine-image', kind: 'image' },
  { platform: 'deepseek', name: 'deepseek-v4-flash', kind: 'fast' },
  { platform: 'kimi', name: 'kimi-k2.6', kind: 'code' },
  { platform: 'zhipu', name: 'glm-5.2', kind: 'code' },
  { platform: 'minimax', name: 'minimax-m3', kind: 'general' },
  { platform: 'ollama_cloud', name: 'gpt-oss:120b', kind: 'reasoning' },
]
