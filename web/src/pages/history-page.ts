import { defineComponent, h, onMounted, ref } from 'vue'
import { ArrowLeft, GitCompareArrows, RotateCcw, Save } from '@lucide/vue'
import { RouterLink, useRoute } from 'vue-router'
import PageHeader from '../components/page-header'
import { request } from '../api/client'
import { useCampaignStore } from '../stores/campaigns'

type Snapshot = { id: string; revision: number; reason: string; checksum: string; created_by: string; created_at: string }
type VersionDifference = { path: string; before: string; after: string }

export default defineComponent({
  name: 'CampaignHistoryWorkspace',
  setup() {
    const route = useRoute()
    const store = useCampaignStore()
    const snapshots = ref<Snapshot[]>([])
    const selected = ref<string[]>([])
    const differences = ref<VersionDifference[]>([])

    async function load() {
      await store.select(String(route.params.id))
      snapshots.value = (await request<{ items: Snapshot[] }>(`/api/v1/campaigns/${route.params.id}/snapshots`)).items
    }

    async function capture() {
      await request(`/api/v1/campaigns/${route.params.id}/snapshots`, {
        method: 'POST', body: JSON.stringify({ reason: '运营手工保存版本' }),
      })
      await load()
    }

    async function restore(snapshotID: string) {
      if (!store.active) return
      await request(`/api/v1/campaigns/${route.params.id}/restore`, {
        method: 'POST',
        headers: { 'X-Actor-ID': 'admin-local', 'X-Actor-Name': '本地管理员', 'X-Actor-Role': 'admin' },
        body: JSON.stringify({ snapshot_id: snapshotID, revision: store.active.revision, reason: '恢复已确认的历史内容' }),
      })
      await load()
    }

    async function compareSelected() {
      if (selected.value.length !== 2) return
      const query = new URLSearchParams({ left: selected.value[0], right: selected.value[1] })
      differences.value = (await request<{ items: VersionDifference[] }>(`/api/v1/campaigns/${route.params.id}/snapshot-differences?${query}`)).items
    }

    function toggleSnapshot(snapshotID: string, checked: boolean) {
      selected.value = checked
        ? [...selected.value, snapshotID]
        : selected.value.filter((id) => id !== snapshotID)
    }

    onMounted(() => { void load() })
    return () => h('section', [
      h(PageHeader, { title: '版本与历史', description: '保存、比较和恢复专题内容，并追踪操作审计。' }, {
        default: () => [
          h(RouterLink, { class: 'secondary-button', to: `/campaigns/${route.params.id}/editor` }, { default: () => [h(ArrowLeft, { size: 17 }), ' 返回编辑'] }),
          h('button', { class: 'secondary-button', type: 'button', disabled: selected.value.length !== 2, onClick: () => { void compareSelected() } }, [h(GitCompareArrows, { size: 17 }), ' 比较版本']),
          h('button', { class: 'primary-button', type: 'button', onClick: () => { void capture() } }, [h(Save, { size: 17 }), ' 保存快照']),
        ],
      }),
      h('div', { class: 'history-list' }, [
        ...snapshots.value.map((snapshot) => h('article', { key: snapshot.id, class: 'history-row' }, [
          h('input', {
            checked: selected.value.includes(snapshot.id),
            type: 'checkbox',
            value: snapshot.id,
            disabled: selected.value.length >= 2 && !selected.value.includes(snapshot.id),
            'aria-label': `选择版本 R${snapshot.revision}`,
            onChange: (event: Event) => toggleSnapshot(snapshot.id, (event.target as HTMLInputElement).checked),
          }),
          h('div', { class: 'version-number' }, `R${snapshot.revision}`),
          h('div', [
            h('h2', snapshot.reason),
            h('p', `${new Date(snapshot.created_at).toLocaleString('zh-CN')} · ${snapshot.created_by}`),
            h('code', `${snapshot.checksum.slice(0, 20)}…`),
          ]),
          h('button', { class: 'secondary-button', type: 'button', onClick: () => { void restore(snapshot.id) } }, [h(RotateCcw, { size: 16 }), ' 恢复']),
        ])),
        snapshots.value.length === 0 ? h('p', { class: 'empty-state' }, '当前专题还没有版本快照') : null,
      ]),
      differences.value.length ? h('section', { class: 'difference-panel' }, [
        h('div', { class: 'section-heading' }, h('div', [h('h2', '版本差异'), h('p', `${differences.value.length} 处业务字段变化`)])),
        h('table', { class: 'data-table' }, [
          h('thead', h('tr', [h('th', '字段'), h('th', '原值'), h('th', '新值')])),
          h('tbody', differences.value.map((item) => h('tr', { key: item.path }, [h('td', h('code', item.path)), h('td', item.before), h('td', item.after)]))),
        ]),
      ]) : null,
    ])
  },
})
