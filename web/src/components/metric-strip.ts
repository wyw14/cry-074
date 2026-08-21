import { defineComponent, h, type PropType } from 'vue'

export type MetricItem = { label: string; value: number; tone?: string }

export default defineComponent({
  name: 'MetricStrip',
  props: {
    items: { type: Array as PropType<MetricItem[]>, required: true },
  },
  setup(props) {
    return () => h('div', { class: 'metric-strip' }, props.items.map((item) => h('div', {
      key: item.label,
      class: ['metric-item', item.tone],
    }, [h('span', item.label), h('strong', String(item.value))])))
  },
})
