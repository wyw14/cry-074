import { defineComponent, h, onMounted, ref, watch } from 'vue'
import { Plus, Search } from '@lucide/vue'
import { RouterLink } from 'vue-router'
import PageHeader from '../components/page-header'
import StatusBadge from '../components/status-badge'
import { useCampaignStore } from '../stores/campaigns'
import type { CampaignState } from '../types'

const campaignStates: Array<[CampaignState | '', string]> = [
  ['', '全部状态'], ['draft', '草稿'], ['review', '待审核'], ['returned', '已退回'],
  ['finalized', '已定稿'], ['archived', '已归档'],
]

export default defineComponent({
  name: 'CampaignLibraryWorkspace',
  setup() {
    const store = useCampaignStore()
    const query = ref('')
    const state = ref<CampaignState | ''>('')
    let debounce: number | undefined
    onMounted(() => { void store.load() })
    watch([query, state], () => {
      window.clearTimeout(debounce)
      debounce = window.setTimeout(() => { void store.load({ query: query.value, state: state.value }) }, 250)
    })

    return () => h('section', [
      h(PageHeader, { title: '专题库', description: '管理渠道规格、发布窗口和各尺寸内容版本。' }, {
        default: () => h('button', { class: 'primary-button', type: 'button' }, [h(Plus, { size: 17 }), ' 新建专题']),
      }),
      h('div', { class: 'filter-bar' }, [
        h('label', { class: 'search-field' }, [
          h(Search, { size: 17 }),
          h('input', { value: query.value, type: 'search', placeholder: '搜索专题名称或编码', onInput: (event: Event) => { query.value = (event.target as HTMLInputElement).value } }),
        ]),
        h('select', { value: state.value, 'aria-label': '按状态筛选', onChange: (event: Event) => { state.value = (event.target as HTMLSelectElement).value as CampaignState | '' } },
          campaignStates.map(([value, label]) => h('option', { value }, label))),
      ]),
      store.error ? h('p', { class: 'error-banner' }, store.error) : null,
      h('div', { class: 'table-shell' }, h('table', { class: 'data-table campaign-table' }, [
        h('thead', h('tr', ['专题', '状态', '渠道', '发布时间', '版本', '最近更新', ''].map((name) => h('th', name)))),
        h('tbody', [
          ...store.items.map((campaign) => h('tr', { key: campaign.id }, [
            h('td', [h('strong', campaign.name), h('small', campaign.code)]),
            h('td', h(StatusBadge, { state: campaign.state })),
            h('td', campaign.channels.map((item) => item.display_name).join('、')),
            h('td', new Date(campaign.window.starts_at).toLocaleString('zh-CN')),
            h('td', `R${campaign.revision}`),
            h('td', new Date(campaign.updated_at).toLocaleString('zh-CN')),
            h('td', { class: 'row-actions' }, [
              h(RouterLink, { to: `/campaigns/${campaign.id}/editor` }, { default: () => '编辑' }),
              h(RouterLink, { to: `/campaigns/${campaign.id}/history` }, { default: () => '历史' }),
            ]),
          ])),
          !store.loading && store.items.length === 0 ? h('tr', h('td', { colspan: 7, class: 'empty-cell' }, '没有符合当前条件的专题')) : null,
        ]),
      ])),
    ])
  },
})
