import { computed, defineComponent, h, onMounted, ref } from 'vue'
import { ArrowLeft, Columns3, RefreshCw } from '@lucide/vue'
import { RouterLink, useRoute } from 'vue-router'
import PageHeader from '../components/page-header'
import { useCampaignStore } from '../stores/campaigns'

export default defineComponent({
  name: 'DimensionPreviewWorkspace',
  setup() {
    const route = useRoute()
    const store = useCampaignStore()
    const mode = ref<'all' | 'differences'>('all')
    const drafts = computed(() => Object.entries(store.active?.variants ?? {}))
    onMounted(() => { void store.select(String(route.params.id)) })

    function modeButton(value: 'all' | 'differences', icon: typeof Columns3, label: string) {
      return h('button', {
        type: 'button', class: { active: mode.value === value }, onClick: () => { mode.value = value },
      }, [h(icon, { size: 15 }), ` ${label}`])
    }

    return () => h('section', [
      h(PageHeader, { title: '尺寸预览', description: '并排检查各渠道主视觉、文案和局部覆盖。' }, {
        default: () => [
          h(RouterLink, { class: 'secondary-button', to: `/campaigns/${route.params.id}/editor` }, {
            default: () => [h(ArrowLeft, { size: 17 }), ' 返回编辑'],
          }),
          h('div', { class: 'segmented-control' }, [
            modeButton('all', Columns3, '全部'),
            modeButton('differences', RefreshCw, '仅差异'),
          ]),
        ],
      }),
      h('div', { class: 'preview-grid' }, drafts.value.map(([key, draft]) => h('article', {
        key, class: 'size-preview',
      }, [
        h('header', [
          h('strong', key),
          Object.keys(draft.overrides).length ? h('span', `${Object.keys(draft.overrides).length} 处覆盖`) : null,
        ]),
        h('div', { class: ['preview-canvas', { mobile: key.includes('mobile') }] }, [
          h('div', { class: 'preview-brand' }, 'BRAND'),
          h('div', { class: 'preview-copy' }, [
            h('strong', draft.copy_fields.headline || '主标题'),
            h('p', draft.copy_fields.subtitle || '副标题'),
          ]),
          h('small', draft.asset_bindings.hero || '未绑定主视觉'),
        ]),
      ]))),
    ])
  },
})
