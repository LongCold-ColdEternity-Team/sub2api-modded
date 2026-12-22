<template>
  <button
    type="button"
    class="flex w-full min-w-0 flex-col rounded-2xl border border-stone-200 bg-white p-4 text-left transition-colors hover:border-stone-400 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500 dark:border-[#302c28] dark:bg-[#151412] dark:hover:border-stone-500 sm:p-5"
    @click="emit('click')"
  >
    <div class="flex items-start justify-between gap-3">
      <div class="min-w-0">
        <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
          <h2 class="min-w-0 break-words text-base font-bold text-gray-900 dark:text-white">{{ item.name }}</h2>
          <span class="rounded-md bg-stone-100 px-1.5 py-0.5 text-[11px] font-medium text-stone-700 dark:bg-stone-800 dark:text-stone-300">{{ providerLabel(item.provider) }}</span>
        </div>
        <p class="mt-1 break-words text-xs text-gray-600 dark:text-stone-400">
          {{ [item.group_name, formatMonitorModel(item.primary_model)].filter(Boolean).join(' · ') }}
        </p>
      </div>
      <ChannelStatusBadge :status="currentStatus" />
    </div>

    <p v-if="currentStatus && currentStatus !== 'operational'" class="mt-2 text-xs text-gray-600 dark:text-stone-400">
      {{ t(`monitorCommon.channelStatus.${currentStatus}.description`) }}
    </p>

    <dl class="mt-4 grid grid-cols-2 gap-3 text-xs sm:grid-cols-4">
      <div v-for="metric in metrics" :key="metric.label" class="min-w-0">
        <dt class="text-gray-600 dark:text-stone-400">{{ metric.label }}</dt>
        <dd class="mt-1 font-semibold tabular-nums text-gray-900 dark:text-stone-100">{{ metric.value }}</dd>
      </div>
    </dl>

    <MonitorQuotaView v-if="quotaVisible" :snapshot="item.latest_quota" class="mt-3" />

    <ChannelHistoryTrack
      :slots="history"
      :history-label="t('monitorCommon.history30pts', { n: RECENT_CHANNEL_RECORDS })"
      :countdown-seconds="countdownSeconds"
    />
  </button>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UserMonitorView } from '@/api/channelMonitor'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'
import { isChannelMonitorQuotaVisible } from '@/utils/featureFlags'
import MonitorQuotaView from '@/components/common/MonitorQuotaView.vue'
import ChannelStatusBadge from './ChannelStatusBadge.vue'
import ChannelHistoryTrack from './ChannelHistoryTrack.vue'
import { probeCardStatus, RECENT_CHANNEL_RECORDS } from './channelStatusPresentation'

const props = defineProps<{
  item: UserMonitorView
  window: '7d' | '15d' | '30d'
  availabilityValue: number | null
  countdownSeconds: number
}>()

const emit = defineEmits<{ click: [] }>()
const { t } = useI18n()
const { providerLabel, formatLatency, formatMonitorModel, formatRelativeTime, formatPercent } = useChannelMonitorFormat()
const currentStatus = computed(() => probeCardStatus(props.item.primary_status))
const quotaVisible = computed(() => isChannelMonitorQuotaVisible() && !!props.item.latest_quota)
const history = computed(() => (props.item.timeline ?? []).slice(0, RECENT_CHANNEL_RECORDS).reverse().map(point => {
  const status = probeCardStatus(point.status)
  const label = status ? t(`monitorCommon.channelStatus.${status}.label`) : t('channelStatus.cards.noRecord')
  const latency = point.latency_ms == null ? '' : ` · ${formatLatency(point.latency_ms)} ms`
  return { status, label: `${formatRelativeTime(point.checked_at)} · ${label}${latency}` }
}))

function recentRate(minutes: number) {
  const now = Date.now()
  const start = now - minutes * 60_000
  const records = (props.item.timeline ?? []).filter(point => {
    const time = Date.parse(point.checked_at)
    return time >= start && time <= now && probeCardStatus(point.status) !== null
  })
  if (!records.length) return '—'
  const available = records.filter(point => point.status === 'operational' || point.status === 'degraded').length
  return formatPercent(available * 100 / records.length)
}

const metrics = computed(() => [
  { label: t('channelStatus.cards.success30m'), value: recentRate(30) },
  { label: t('channelStatus.cards.availability5m'), value: recentRate(5) },
  { label: t('monitorCommon.dialogLatency'), value: props.item.primary_latency_ms == null ? '—' : `${formatLatency(props.item.primary_latency_ms)} ms` },
  {
    label: `${t(`channelStatus.windowTab.${props.window}`)} · ${t('monitorCommon.availabilityPrefix')}`,
    value: currentStatus.value && props.availabilityValue != null ? formatPercent(props.availabilityValue) : '—',
  },
])
</script>
