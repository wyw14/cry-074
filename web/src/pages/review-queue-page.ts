import { defineComponent, h, onMounted } from 'vue'
import { Check, MessageSquareReply } from '@lucide/vue'
import PageHeader from '../components/page-header'
import StatusBadge from '../components/status-badge'
import { request } from '../api/client'
import { useCampaignStore } from '../stores/campaigns'

export default defineComponent({
  name: 'ReviewQueueWorkspace',
  setup() {
    const store = useCampaignStore()
    onMounted(() => { void store.load({ state: 'review' }) })

    async function decide(id: string, revision: number, action: 'return' | 'finalize') {
      await request(`/api/v1/campaigns/${id}/review-actions`, {
        method: 'POST',
        headers: { 'X-Actor-ID': 'reviewer-local', 'X-Actor-Name': '本地审核', 'X-Actor-Role': 'reviewer' },
        body: JSON.stringify({ revision, action, comment: action === 'return' ? '请补充移动端主视觉' : '' }),
      })
      await store.load({ state: 'review' })
    }

    return () => h('section', [
      h(PageHeader, { title: '审核队列', description: '按发布时间检查渠道完整性并完成退回或定稿。' }),
      h('div', { class: 'review-list' }, [
        ...store.items.map((campaign) => h('article', { key: campaign.id, class: 'review-row' }, [
          h('div', [
            h(StatusBadge, { state: campaign.state }),
            h('h2', campaign.name),
            h('p', `${campaign.channels.length} 个渠道 · ${Object.keys(campaign.variants).length} 个尺寸草稿`),
          ]),
          h('div', { class: 'review-window' }, [
            h('span', '计划发布'), h('strong', new Date(campaign.window.starts_at).toLocaleString('zh-CN')),
          ]),
          h('div', { class: 'review-actions' }, [
            h('button', { class: 'secondary-button', type: 'button', onClick: () => { void decide(campaign.id, campaign.revision, 'return') } }, [
              h(MessageSquareReply, { size: 16 }), ' 退回',
            ]),
            h('button', { class: 'primary-button', type: 'button', onClick: () => { void decide(campaign.id, campaign.revision, 'finalize') } }, [
              h(Check, { size: 16 }), ' 定稿',
            ]),
          ]),
        ])),
        !store.loading && store.items.length === 0 ? h('p', { class: 'empty-state' }, '当前没有等待审核的专题') : null,
      ]),
    ])
  },
})
