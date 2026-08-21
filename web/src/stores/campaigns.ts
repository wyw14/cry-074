import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { request } from '../api/client'
import type { Campaign, CampaignState, Page } from '../types'

export const useCampaignStore = defineStore('campaigns', () => {
  const items = ref<Campaign[]>([])
  const active = ref<Campaign | null>(null)
  const loading = ref(false)
  const error = ref('')
  const page = ref(1)
  const totalPages = ref(1)

  const reviewCount = computed(() => items.value.filter((item) => item.state === 'review').length)
  const editable = computed(() => active.value !== null && ['draft', 'returned', 'withdrawn'].includes(active.value.state))

  async function load(filters: { state?: CampaignState | ''; query?: string } = {}) {
    loading.value = true
    error.value = ''
    const params = new URLSearchParams({ page: String(page.value), page_size: '25', sort: 'updated_at', direction: 'desc' })
    if (filters.state) params.set('state', filters.state)
    if (filters.query) params.set('query', filters.query)
    try {
      const result = await request<Page<Campaign>>(`/api/v1/campaigns?${params}`)
      items.value = result.items
      totalPages.value = Math.max(1, result.total_pages)
    } catch (cause) {
      error.value = cause instanceof Error ? cause.message : '专题列表加载失败'
    } finally {
      loading.value = false
    }
  }

  async function select(id: string) {
    loading.value = true
    error.value = ''
    try {
      active.value = await request<Campaign>(`/api/v1/campaigns/${id}`)
    } catch (cause) {
      error.value = cause instanceof Error ? cause.message : '专题详情加载失败'
    } finally {
      loading.value = false
    }
  }

  function replaceActive(campaign: Campaign) {
    active.value = campaign
    const index = items.value.findIndex((item) => item.id === campaign.id)
    if (index >= 0) items.value[index] = campaign
  }

  return { items, active, loading, error, page, totalPages, reviewCount, editable, load, select, replaceActive }
})
