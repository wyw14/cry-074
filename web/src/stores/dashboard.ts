import { defineStore } from 'pinia'
import { ref } from 'vue'
import { request } from '../api/client'
import type { DashboardMetrics } from '../types'

export const useDashboardStore = defineStore('dashboard', () => {
  const metrics = ref<DashboardMetrics>({ drafts: 0, waiting_review: 0, returned: 0, finalized: 0, export_failures: 0, expiring_assets: 0, upcoming_release: 0 })
  const loading = ref(false)
  const error = ref('')

  async function load() {
    loading.value = true
    error.value = ''
    try {
      metrics.value = await request<DashboardMetrics>('/api/v1/dashboard/metrics')
    } catch (cause) {
      error.value = cause instanceof Error ? cause.message : '看板加载失败'
    } finally {
      loading.value = false
    }
  }

  return { metrics, loading, error, load }
})
