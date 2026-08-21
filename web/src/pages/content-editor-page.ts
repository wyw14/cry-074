import { computed, defineComponent, h, onMounted, reactive, ref } from 'vue'
import { Eye, Save, Send, Undo2 } from '@lucide/vue'
import { RouterLink, useRoute } from 'vue-router'
import PageHeader from '../components/page-header'
import StatusBadge from '../components/status-badge'
import { request } from '../api/client'
import { useCampaignStore } from '../stores/campaigns'
import type { Campaign, ContentDraft } from '../types'

function textValue(event: Event) {
  return (event.target as HTMLInputElement | HTMLTextAreaElement).value
}

function editorField(label: string, control: ReturnType<typeof h>, counter?: string) {
  return h('label', [h('span', label), control, counter ? h('small', counter) : null])
}

export default defineComponent({
  name: 'ContentEditorWorkspace',
  setup() {
    const route = useRoute()
    const store = useCampaignStore()
    const selectedKey = ref('')
    const message = ref('')
    const form = reactive({ headline: '', subtitle: '', hero: '' })
    const campaignID = computed(() => String(route.params.id))
    const draftKeys = computed(() => Object.keys(store.active?.variants ?? {}).sort())
    const selectedDraft = computed(() => store.active?.variants[selectedKey.value] ?? null)

    function loadForm() {
      const draft = selectedDraft.value
      form.headline = draft?.copy_fields.headline ?? ''
      form.subtitle = draft?.copy_fields.subtitle ?? ''
      form.hero = draft?.asset_bindings.hero ?? ''
    }

    function selectDraft(key: string) {
      selectedKey.value = key
      loadForm()
    }

    onMounted(async () => {
      await store.select(campaignID.value)
      selectDraft(draftKeys.value[0] ?? '')
    })

    async function save() {
      if (!store.active || !selectedDraft.value) return
      const [channel, dimension] = selectedKey.value.split(':')
      message.value = ''
      try {
        const draft = await request<ContentDraft>(`/api/v1/campaigns/${store.active.id}/drafts/${channel}/${dimension}`, {
          method: 'PATCH',
          body: JSON.stringify({
            revision: store.active.revision,
            copy_fields: { headline: form.headline, subtitle: form.subtitle },
            asset_bindings: { hero: form.hero },
            regions: {},
          }),
        })
        const updated: Campaign = {
          ...store.active,
          revision: store.active.revision + 1,
          variants: { ...store.active.variants, [selectedKey.value]: draft },
        }
        store.replaceActive(updated)
        message.value = '当前尺寸已保存'
      } catch (cause) {
        message.value = cause instanceof Error ? cause.message : '保存失败'
      }
    }

    async function syncAll() {
      if (!store.active || !selectedDraft.value) return
      const [channel, dimension] = selectedKey.value.split(':')
      try {
        await request(`/api/v1/campaigns/${store.active.id}/drafts/${channel}/${dimension}/sync`, {
          method: 'POST',
          body: JSON.stringify({ revision: store.active.revision }),
        })
        message.value = '未设置局部覆盖的尺寸已同步'
        await store.select(store.active.id)
      } catch (cause) {
        message.value = cause instanceof Error ? cause.message : '同步失败'
      }
    }

    function headerActions() {
      return [
        store.active ? h(RouterLink, {
          class: 'secondary-button',
          to: `/campaigns/${store.active.id}/preview`,
        }, { default: () => [h(Eye, { size: 17 }), ' 尺寸预览'] }) : null,
        h('button', {
          class: 'primary-button',
          type: 'button',
          disabled: !store.editable,
          onClick: () => { void save() },
        }, [h(Save, { size: 17 }), ' 保存']),
      ]
    }

    function dimensionNavigation(active: Campaign) {
      return h('aside', { class: 'dimension-list' }, [
        h('div', { class: 'editor-campaign-state' }, [
          h(StatusBadge, { state: active.state }),
          h('span', `版本 R${active.revision}`),
        ]),
        h('h2', '渠道与尺寸'),
        ...draftKeys.value.map((key) => {
          const [channel, dimension] = key.split(':')
          return h('button', {
            key,
            type: 'button',
            class: { active: key === selectedKey.value },
            onClick: () => selectDraft(key),
          }, [h('strong', channel), h('span', dimension)])
        }),
      ])
    }

    function editingForm() {
      return h('section', { class: 'editor-form' }, [
        h('div', { class: 'section-heading' }, [
          h('div', [h('h2', selectedKey.value || '尚未生成尺寸草稿'), h('p', '局部修改会覆盖后续全局同步')]),
          h('button', { class: 'secondary-button', type: 'button', onClick: () => { void syncAll() } }, [
            h(Undo2, { size: 16 }), ' 同步到其他尺寸',
          ]),
        ]),
        h('div', { class: 'form-grid' }, [
          editorField('主标题', h('input', {
            value: form.headline,
            type: 'text',
            maxlength: 48,
            onInput: (event: Event) => { form.headline = textValue(event) },
          }), `${[...form.headline].length}/48`),
          editorField('副标题', h('textarea', {
            value: form.subtitle,
            rows: 4,
            maxlength: 100,
            onInput: (event: Event) => { form.subtitle = textValue(event) },
          }), `${[...form.subtitle].length}/100`),
          editorField('主视觉素材 ID', h('input', {
            value: form.hero,
            type: 'text',
            placeholder: 'asset-...',
            onInput: (event: Event) => { form.hero = textValue(event) },
          })),
        ]),
        h('div', { class: 'locked-note' }, [
          h(Send, { size: 17 }),
          h('span', '品牌标识区域由模板锁定，无法在尺寸草稿中覆盖。'),
        ]),
      ])
    }

    function livePreview() {
      return h('aside', { class: 'live-preview' }, [
        h('span', '即时预览'),
        h('div', { class: 'preview-canvas' }, [
          h('div', { class: 'preview-brand' }, 'BRAND'),
          h('div', { class: 'preview-copy' }, [
            h('strong', form.headline || '主标题'),
            h('p', form.subtitle || '副标题内容'),
          ]),
          h('small', selectedKey.value),
        ]),
      ])
    }

    return () => h('section', [
      h(PageHeader, {
        title: store.active?.name ?? '内容编辑',
        description: '统一编辑主文案，再对特定尺寸保留局部覆盖。',
      }, { default: headerActions }),
      message.value ? h('p', { class: 'notice-banner' }, message.value) : null,
      store.active ? h('div', { class: 'editor-layout' }, [
        dimensionNavigation(store.active),
        editingForm(),
        livePreview(),
      ]) : null,
    ])
  },
})
