import { computed, defineComponent, h, onMounted } from 'vue'
import { AlertTriangle, ArrowRight, CalendarClock, RotateCw } from '@lucide/vue'
import { RouterLink } from 'vue-router'
import { useDashboardStore } from '../stores/dashboard'
import MetricStrip from '../components/metric-strip'
import PageHeader from '../components/page-header'

const scheduledWork = [
  ['城市夏日生活节', 'CTY-SUMMER-26', '移动尺寸校对', '陈语', '今天 15:00', '素材授权', 'risk-high'],
  ['会员周年专题', 'MEMBER-8Y', '审核中', '林锐', '今天 17:30', '正常', 'risk-low'],
  ['秋季新品预热', 'AUTUMN-NEW', '导出校验', '蒋琦', '明天 10:00', '缺少尺寸', 'risk-mid'],
]

export default defineComponent({
  name: 'ProductionDashboard',
  setup() {
    const store = useDashboardStore()
    onMounted(() => { void store.load() })
    const metrics = computed(() => [
      { label: '制作中', value: store.metrics.drafts },
      { label: '等待审核', value: store.metrics.waiting_review, tone: 'metric-blue' },
      { label: '需要修改', value: store.metrics.returned, tone: 'metric-red' },
      { label: '已定稿', value: store.metrics.finalized, tone: 'metric-green' },
    ])

    function riskItem(icon: typeof AlertTriangle, title: string, detail: string) {
      return h('li', [h(icon, { size: 17 }), h('div', [h('strong', title), h('span', detail)])])
    }

    return () => h('section', [
      h(PageHeader, { title: '生产看板', description: '掌握专题推进、发布风险和个人待办。' }, {
        default: () => h('button', {
          class: 'icon-button', type: 'button', title: '刷新看板', 'aria-label': '刷新看板',
          onClick: () => { void store.load() },
        }, h(RotateCw, { size: 18 })),
      }),
      store.error ? h('p', { class: 'error-banner' }, store.error) : null,
      h(MetricStrip, { items: metrics.value }),
      h('div', { class: 'dashboard-grid' }, [
        h('section', { class: 'work-panel' }, [
          h('div', { class: 'section-heading' }, [
            h('div', [h('h2', '今天需要推进'), h('p', '按发布时间和风险排序')]),
            h(RouterLink, { to: '/campaigns', class: 'text-link' }, { default: () => ['查看专题库 ', h(ArrowRight, { size: 15 })] }),
          ]),
          h('table', { class: 'data-table' }, [
            h('thead', h('tr', ['专题', '当前环节', '负责人', '截止时间', '风险'].map((name) => h('th', name)))),
            h('tbody', scheduledWork.map((item) => h('tr', { key: item[1] }, [
              h('td', [h('strong', item[0]), h('small', item[1])]),
              h('td', item[2]), h('td', item[3]), h('td', item[4]),
              h('td', h('span', { class: ['risk', item[6]] }, item[5])),
            ]))),
          ]),
        ]),
        h('aside', { class: 'risk-panel' }, [
          h('div', { class: 'section-heading' }, h('div', [h('h2', '发布风险'), h('p', '需要优先处理')])),
          h('ul', { class: 'risk-list' }, [
            riskItem(AlertTriangle, `${store.metrics.expiring_assets} 个素材即将过期`, '未来 14 天内授权到期'),
            riskItem(CalendarClock, `${store.metrics.upcoming_release} 个专题即将发布`, '未来 72 小时发布窗口'),
            riskItem(AlertTriangle, `${store.metrics.export_failures} 个导出任务失败`, '交付包需要重新生成'),
          ]),
        ]),
      ]),
    ])
  },
})
