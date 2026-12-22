import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { describe, expect, it } from 'vitest'
import type { HealthState, MonitorMatrixRow, MonitorMetric } from '@/api/channelMonitorV2'
import zh from '@/i18n/locales/zh/dashboard'
import zhV2 from '@/i18n/locales/zh/channelMonitorV2'
import ChannelTrafficCardGrid from '../ChannelTrafficCardGrid.vue'

const latency = { sample_count: 0, p50_ms: null, p95_ms: null, avg_ms: null }
function metrics(errorRate: number): MonitorMetric {
  return {
    request_count: 0, success_requests: 0, error_requests: 0, token_count: 0, rpm: 0, tpm: 0,
    error_rate: errorRate, cache_rate: 0, cache_rate_numerator: 0, cache_rate_denominator: 0,
    ttft: latency, duration: latency,
  }
}
function bucket(index: number, state: HealthState, errorRate = 0) {
  return {
    bucket_start: new Date(Date.UTC(2026, 0, 1, 0, index)).toISOString(),
    metrics: metrics(errorRate),
    health: { overall: state, error_rate: state, ttft: state, minimum_sample: 10 },
  }
}
function row(state: HealthState, errorRate = 0, count = 1): MonitorMatrixRow {
  const latest = bucket(60, state, errorRate)
  return {
    platform: 'openai', group_id: 11, group_name: 'OpenAI test',
    metrics: latest.metrics, health: latest.health,
    buckets: count === 0 ? [] : [
      latest,
      ...Array.from({ length: count - 1 }, (_, index) => bucket(index, 'healthy')),
    ],
  }
}
function render(item: MonitorMatrixRow) {
  return mount(ChannelTrafficCardGrid, {
    props: { rows: [item], showThroughput: false },
    global: { plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh: { ...zh, ...zhV2 } } })] },
  })
}

describe('channel traffic status cards', () => {
  it.each([
    ['healthy', 0, '运行正常'],
    ['critical', 0.2, '性能下降'],
    ['unknown', 1, '暂不可用'],
  ] as const)('maps the latest %s sample without relying on redacted request counts', (state, rate, label) => {
    const wrapper = render(row(state, rate, 35))
    expect(wrapper.get('[data-testid="channel-status-badge"]').text()).toBe(label)
    const cells = wrapper.findAll('[data-record-status]')
    expect(cells).toHaveLength(30)
    expect(cells.at(-1)?.attributes('title')).toContain(label)
    expect(cells.at(-2)?.attributes('title')).toContain('运行正常')
    expect(wrapper.text()).not.toContain('RPM')
    wrapper.unmount()
  })

  it('uses gray placeholders rather than reporting an outage for no traffic', () => {
    const wrapper = render(row('unknown', 0, 0))
    expect(wrapper.find('[data-testid="channel-status-badge"]').exists()).toBe(false)
    expect(wrapper.findAll('[data-record-status="empty"]')).toHaveLength(30)
    wrapper.unmount()
  })
})
