export const RECENT_CHANNEL_RECORDS = 30

export type ChannelCardStatus = 'operational' | 'degraded' | 'unavailable'
export type ChannelHistorySlot = { status: ChannelCardStatus | null; label: string }

export function probeCardStatus(status: string | null | undefined): ChannelCardStatus | null {
  if (status === 'operational' || status === 'degraded') return status
  if (status === 'failed' || status === 'error') return 'unavailable'
  return null
}

export function trafficCardStatus(state: string, errorRate: number): ChannelCardStatus | null {
  if (errorRate >= 1) return 'unavailable'
  if (state === 'healthy') return 'operational'
  if (state === 'warning' || state === 'critical') return 'degraded'
  return null
}
