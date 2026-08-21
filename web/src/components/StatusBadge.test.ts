import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import StatusBadge from './status-badge'

describe('StatusBadge', () => {
  it('renders a stable Chinese label for workflow states', () => {
    const wrapper = mount(StatusBadge, { props: { state: 'finalized' } })
    expect(wrapper.text()).toBe('已定稿')
    expect(wrapper.classes()).toContain('status-finalized')
  })
})
