import { computed, defineComponent, h } from 'vue'

const labels: Record<string, string> = {
  draft: '草稿',
  review: '待审核',
  returned: '已退回',
  finalized: '已定稿',
  withdrawn: '已撤回',
  archived: '已归档',
  queued: '排队中',
  validating: '校验中',
  packaging: '打包中',
  completed: '已完成',
  failed: '失败',
  cancelled: '已取消',
}

export default defineComponent({
  name: 'StatusBadge',
  props: { state: { type: String, required: true } },
  setup(props) {
    const label = computed(() => labels[props.state] ?? props.state)
    return () => h('span', { class: ['status-badge', `status-${props.state}`] }, label.value)
  },
})
