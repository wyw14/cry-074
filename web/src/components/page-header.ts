import { defineComponent, h } from 'vue'

export default defineComponent({
  name: 'PageHeader',
  props: {
    title: { type: String, required: true },
    description: { type: String, required: true },
  },
  setup(props, { slots }) {
    return () => h('header', { class: 'page-header' }, [
      h('div', [h('h1', props.title), h('p', props.description)]),
      h('div', { class: 'page-actions' }, slots.default?.()),
    ])
  },
})
