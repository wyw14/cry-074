import { computed, defineComponent, h, type Component } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'
import {
  CheckSquare,
  Clock3,
  FileOutput,
  Image,
  Layers3,
  LayoutDashboard,
  Library,
  PanelLeftClose,
} from '@lucide/vue'

type DeskLink = { to: string; label: string; icon: Component }
type DeskSection = { label: string; links: DeskLink[] }

const sections: DeskSection[] = [
  {
    label: '内容生产',
    links: [
      { to: '/', label: '生产看板', icon: LayoutDashboard },
      { to: '/campaigns', label: '专题库', icon: Library },
    ],
  },
  {
    label: '质量与交付',
    links: [
      { to: '/reviews', label: '审核队列', icon: CheckSquare },
      { to: '/exports', label: '导出中心', icon: FileOutput },
      { to: '/assets', label: '素材影响', icon: Image },
    ],
  },
]

function navigationSection(section: DeskSection) {
  return h('section', { class: 'navigation-section' }, [
    h('p', { class: 'navigation-label' }, section.label),
    h('nav', { class: 'primary-nav', 'aria-label': section.label },
      section.links.map((link) => h(RouterLink, { to: link.to, title: link.label }, {
        default: () => [h(link.icon, { size: 18 }), h('span', link.label)],
      }))),
  ])
}

export default defineComponent({
  name: 'ProductionDeskShell',
  setup() {
    const route = useRoute()
    const location = computed(() => {
      for (const section of sections) {
        const active = section.links.find((link) => link.to === route.path)
        if (active) return { section: section.label, page: active.label }
      }
      return { section: '专题生产', page: '内容工作区' }
    })

    return () => h('div', { class: 'app-shell' }, [
      h('aside', { class: 'sidebar', 'aria-label': '专题生产导航' }, [
        h('div', { class: 'brand' }, [
          h('div', { class: 'brand-mark' }, [h(Layers3, { size: 20 })]),
          h('div', [h('strong', '专题生产台'), h('span', '多渠道交付工作区')]),
        ]),
        ...sections.map(navigationSection),
        h('div', { class: 'sidebar-summary', 'aria-live': 'polite' }, [
          h('span', [h(Clock3, { size: 15 }), ' 下一个发布窗口']),
          h('strong', '今天 18:00'),
          h('small', '3 个尺寸待确认'),
        ]),
        h('button', { class: 'icon-button sidebar-control', type: 'button', title: '收起侧边栏', 'aria-label': '收起侧边栏' }, [
          h(PanelLeftClose, { size: 18 }),
        ]),
      ]),
      h('div', { class: 'workspace' }, [
        h('header', { class: 'topbar' }, [
          h('div', { class: 'workspace-location' }, [
            h('span', { class: 'breadcrumb' }, location.value.section),
            h('strong', location.value.page),
          ]),
          h('div', { class: 'topbar-actions' }, [
            h('span', { class: 'system-state' }, [h('i'), ' 离线服务已就绪']),
            h('button', { class: 'account-button', type: 'button' }, '本地运营'),
          ]),
        ]),
        h('main', { class: 'page-content', 'aria-label': location.value.page }, [h(RouterView)]),
      ]),
    ])
  },
})
