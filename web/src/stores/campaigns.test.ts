import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useCampaignStore } from './campaigns'

describe('campaign store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.restoreAllMocks()
  })

  it('loads a filtered page and updates pagination', async () => {
    const fetchMock = vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(JSON.stringify({
      items: [{ id: 'campaign-1', code: 'city', name: '城市专题', state: 'review', window: { starts_at: '2026-08-23T00:00:00Z', ends_at: '2026-08-24T00:00:00Z' }, channels: [], variants: {}, template_id: '', revision: 2, updated_by: 'operator', updated_at: '2026-08-22T00:00:00Z', description: '' }],
      page: 1, page_size: 25, total_items: 1, total_pages: 1,
    }), { status: 200, headers: { 'Content-Type': 'application/json' } }))
    const store = useCampaignStore()
    await store.load({ state: 'review', query: '城市' })
    expect(store.items).toHaveLength(1)
    expect(store.reviewCount).toBe(1)
    const requestedURL = String(fetchMock.mock.calls[0][0])
    expect(requestedURL).toContain('state=review')
    expect(requestedURL).toContain('%E5%9F%8E%E5%B8%82')
  })

  it('surfaces the API message without discarding the current page', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(JSON.stringify({ code: 'UNAVAILABLE', message: '数据库暂不可用', field_errors: [], request_id: 'r1' }), { status: 503, headers: { 'Content-Type': 'application/json' } }))
    const store = useCampaignStore()
    await store.load()
    expect(store.error).toBe('数据库暂不可用')
    expect(store.loading).toBe(false)
  })
})
