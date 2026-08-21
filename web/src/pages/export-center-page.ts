import { defineComponent, h, onMounted, ref } from 'vue'
import { FileArchive, Play, RefreshCw } from '@lucide/vue'
import PageHeader from '../components/page-header'
import StatusBadge from '../components/status-badge'
import { request } from '../api/client'
import type { ExportTask, Page } from '../types'

export default defineComponent({
  name: 'ExportCenterWorkspace',
  setup() {
    const tasks = ref<ExportTask[]>([])
    const loading = ref(false)

    async function load() {
      loading.value = true
      try {
        tasks.value = (await request<Page<ExportTask>>('/api/v1/exports?page=1&page_size=50')).items
      } finally {
        loading.value = false
      }
    }

    async function processTask(id: string) {
      await request(`/api/v1/exports/${id}/process`, { method: 'POST' })
      await load()
    }

    onMounted(() => { void load() })
    return () => h('section', [
      h(PageHeader, { title: '导出中心', description: '校验渠道资源并生成带校验和的本地交付包。' }, {
        default: () => [
          h('button', { class: 'icon-button', type: 'button', title: '刷新导出任务', 'aria-label': '刷新导出任务', onClick: () => { void load() } }, h(RefreshCw, { size: 18 })),
          h('button', { class: 'primary-button', type: 'button' }, [h(FileArchive, { size: 17 }), ' 新建导出']),
        ],
      }),
      h('div', { class: 'table-shell' }, h('table', { class: 'data-table' }, [
        h('thead', h('tr', ['任务', '专题', '渠道', '格式', '状态', '交付结果', ''].map((name) => h('th', name)))),
        h('tbody', [
          ...tasks.value.map((task) => h('tr', { key: task.id }, [
            h('td', [h('strong', task.id.slice(0, 16)), h('small', `R${task.campaign_revision}`)]),
            h('td', task.campaign_id.slice(0, 16)),
            h('td', task.channels.join('、')),
            h('td', task.format.toUpperCase()),
            h('td', h(StatusBadge, { state: task.state })),
            h('td', task.package_sha256
              ? h('span', { class: 'checksum' }, `${task.package_sha256.slice(0, 12)}…`)
              : h('span', task.failure_code || '待生成')),
            h('td', task.state === 'queued' || task.state === 'failed'
              ? [h('button', { class: 'icon-button', type: 'button', title: '执行导出', 'aria-label': '执行导出', onClick: () => { void processTask(task.id) } }, h(Play, { size: 17 }))]
              : []),
          ])),
          ...(!loading.value && tasks.value.length === 0
            ? [h('tr', h('td', { colspan: 7, class: 'empty-cell' }, '尚未创建导出任务'))]
            : []),
        ]),
      ])),
    ])
  },
})
