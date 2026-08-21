import { defineComponent, h, ref } from 'vue'
import { Search, ShieldAlert } from '@lucide/vue'
import PageHeader from '../components/page-header'
import { request } from '../api/client'

type AssetCandidate = {
  id: string
  name: string
  authorized_to: string
  usage_scopes: string[]
}

type AssetImpact = {
  asset_id: string
  campaign_ids: string[]
  draft_keys: string[]
  expired: boolean
  replacement_id?: string
}

type ImpactReport = {
  impact: AssetImpact
  replacement_candidates: AssetCandidate[]
}

function fieldLabel(title: string, control: ReturnType<typeof h>) {
  return h('label', [h('span', title), control])
}

function replacementTable(candidates: AssetCandidate[]) {
  return h('table', { class: 'data-table' }, [
    h('thead', h('tr', [h('th', '素材'), h('th', '授权到期'), h('th', '渠道')])),
    h('tbody', candidates.map((asset) => h('tr', { key: asset.id }, [
      h('td', [h('strong', asset.name), h('small', asset.id)]),
      h('td', new Date(asset.authorized_to).toLocaleDateString('zh-CN')),
      h('td', asset.usage_scopes.join('、')),
    ]))),
  ])
}

function reportView(report: ImpactReport) {
  const statusClass = report.impact.expired ? 'text-danger' : 'text-success'
  const statusText = report.impact.expired ? '不可用于发布' : '授权有效'
  return h('div', { class: 'impact-layout' }, [
    h('section', { class: 'impact-summary' }, [
      h('div', { class: 'section-heading' }, [
        h('div', [h('h2', '引用范围'), h('p', report.impact.asset_id)]),
        h(ShieldAlert, { size: 20 }),
      ]),
      h('dl', [
        h('div', [h('dt', '受影响专题'), h('dd', String(report.impact.campaign_ids.length))]),
        h('div', [h('dt', '受影响尺寸'), h('dd', String(report.impact.draft_keys.length))]),
        h('div', [h('dt', '当前状态'), h('dd', { class: statusClass }, statusText)]),
      ]),
      h('ul', report.impact.draft_keys.map((key) => h('li', { key }, key))),
    ]),
    h('section', { class: 'replacement-panel' }, [
      h('div', { class: 'section-heading' }, [
        h('div', [h('h2', '替代建议'), h('p', '按预设替代项与授权期限排序')]),
      ]),
      replacementTable(report.replacement_candidates),
    ]),
  ])
}

export default defineComponent({
  name: 'AssetImpactWorkspace',
  setup() {
    const assetID = ref('')
    const channel = ref('web')
    const report = ref<ImpactReport | null>(null)
    const problem = ref('')

    async function inspect() {
      problem.value = ''
      report.value = null
      try {
        const asset = encodeURIComponent(assetID.value.trim())
        const target = encodeURIComponent(channel.value)
        report.value = await request<ImpactReport>(`/api/v1/assets/${asset}/impact?channel=${target}`)
      } catch (cause) {
        problem.value = cause instanceof Error ? cause.message : '素材影响分析失败'
      }
    }

    return () => h('section', [
      h(PageHeader, { title: '素材影响', description: '检查授权、过期和缺失素材对发布专题的影响。' }),
      h('form', {
        class: 'impact-search',
        onSubmit(event: Event) {
          event.preventDefault()
          void inspect()
        },
      }, [
        fieldLabel('素材 ID', h('input', {
          value: assetID.value,
          required: true,
          type: 'text',
          placeholder: 'asset-...',
          onInput: (event: Event) => { assetID.value = (event.target as HTMLInputElement).value },
        })),
        fieldLabel('目标渠道', h('select', {
          value: channel.value,
          onChange: (event: Event) => { channel.value = (event.target as HTMLSelectElement).value },
        }, [
          h('option', { value: 'web' }, '官网'),
          h('option', { value: 'app' }, 'App'),
          h('option', { value: 'social' }, '社媒'),
        ])),
        h('button', { class: 'primary-button', type: 'submit' }, [h(Search, { size: 17 }), ' 分析影响']),
      ]),
      problem.value ? h('p', { class: 'error-banner' }, problem.value) : null,
      report.value ? reportView(report.value) : null,
    ])
  },
})
