import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import type { UserMonitorView } from '@/api/channelMonitor'
import MonitorCard from '../monitor/MonitorCard.vue'

const { isQuotaVisible } = vi.hoisted(() => ({
  isQuotaVisible: vi.fn(() => false),
}))

vi.mock('@/utils/featureFlags', () => ({
  isChannelMonitorQuotaVisible: () => isQuotaVisible(),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key, te: () => true }),
  }
})

function makeItem(overrides: Partial<UserMonitorView> = {}): UserMonitorView {
  return {
    id: 1,
    name: 'claude-main',
    provider: 'kimi',
    group_name: '',
    primary_model: 'quota',
    primary_status: 'operational',
    primary_latency_ms: null,
    primary_ping_latency_ms: null,
    availability_7d: 100,
    extra_models: [],
    timeline: [],
    ...overrides,
  }
}

function mountCard(item: UserMonitorView) {
  return mount(MonitorCard, {
    props: {
      item,
      window: '7d',
      availabilityValue: 100,
      countdownSeconds: 0,
    },
  })
}

describe('MonitorCard quota snapshot visibility', () => {
  it.each([
    ['operational', 'monitorCommon.channelStatus.operational.label', null],
    ['degraded', 'monitorCommon.channelStatus.degraded.label', 'monitorCommon.channelStatus.degraded.description'],
    ['failed', 'monitorCommon.channelStatus.unavailable.label', 'monitorCommon.channelStatus.unavailable.description'],
    ['error', 'monitorCommon.channelStatus.unavailable.label', 'monitorCommon.channelStatus.unavailable.description'],
  ] as const)('maps %s to the three-state channel status copy', (status, label, description) => {
    const wrapper = mountCard(makeItem({ primary_status: status }))
    expect(wrapper.text()).toContain(label)
    if (description) expect(wrapper.text()).toContain(description)
    wrapper.unmount()
  })

  it('does not present untested channels as unavailable, and pads empty history with 30 gray cells', () => {
    const wrapper = mountCard(makeItem({ primary_status: '' as UserMonitorView['primary_status'] }))
    expect(wrapper.find('[data-testid="channel-status-badge"]').exists()).toBe(false)
    expect(wrapper.findAll('[data-record-status="empty"]')).toHaveLength(30)
    wrapper.unmount()
  })

  it('shows only the newest 30 checks with the latest check at the right edge', () => {
    const timeline = Array.from({ length: 32 }, (_, index) => ({
      status: index === 0 ? 'error' as const : index > 29 ? 'degraded' as const : 'operational' as const,
      latency_ms: null,
      ping_latency_ms: null,
      checked_at: new Date(Date.now() - index * 30_000).toISOString(),
    }))
    const wrapper = mountCard(makeItem({ timeline }))
    const cells = wrapper.findAll('[data-record-status]')
    expect(cells).toHaveLength(30)
    expect(cells[0].attributes('data-record-status')).toBe('operational')
    expect(cells.at(-1)?.attributes('data-record-status')).toBe('unavailable')
    expect(cells.at(-1)?.attributes('title')).not.toContain('- ms')
    wrapper.unmount()
  })

  it('hides the quota block when the system switch is off even if data exists', () => {
    isQuotaVisible.mockReturnValue(false)
    const wrapper = mountCard(
      makeItem({
        latest_quota: { source: 'cn_quota', success: true, fetched_at: '2026-08-18T00:00:00Z' },
      }),
    )
    expect(wrapper.find('[data-testid="monitor-quota-view"]').exists()).toBe(false)
  })

  it('renders the quota block when the switch is on and a snapshot exists', () => {
    isQuotaVisible.mockReturnValue(true)
    const wrapper = mountCard(
      makeItem({
        latest_quota: {
          source: 'cn_quota',
          success: true,
          plan_level: 'kimi-plus',
          tiers: [{ window: 'daily', label: 'requests', used_percent: 60 }],
          fetched_at: '2026-08-18T00:00:00Z',
        },
      }),
    )
    expect(wrapper.find('[data-testid="monitor-quota-view"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('kimi-plus')
  })

  it('never renders the quota block without a snapshot', () => {
    isQuotaVisible.mockReturnValue(true)
    const wrapper = mountCard(makeItem())
    expect(wrapper.find('[data-testid="monitor-quota-view"]').exists()).toBe(false)
  })

  // 占位符 "quota" 是主模型存储值，不得作为假模型名直接透出到用户端。
  it('shows the localized quota label instead of the raw placeholder model', () => {
    const wrapper = mountCard(makeItem())
    expect(wrapper.text()).toContain('monitorCommon.checkMode.quota')
  })

  it('keeps the real model name for probe monitors', () => {
    const wrapper = mountCard(makeItem({ primary_model: 'claude-sonnet-4-5' }))
    expect(wrapper.text()).toContain('claude-sonnet-4-5')
    expect(wrapper.text()).not.toContain('monitorCommon.checkMode.quota')
  })
})
