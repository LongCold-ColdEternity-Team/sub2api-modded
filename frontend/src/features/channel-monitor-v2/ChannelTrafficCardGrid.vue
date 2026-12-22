<template>
  <div v-if="cards.length" class="grid grid-cols-1 gap-4 md:grid-cols-2">
    <article
      v-for="card in cards"
      :key="card.key"
      class="flex min-w-0 flex-col rounded-2xl border border-stone-200 bg-white p-4 dark:border-[#302c28] dark:bg-[#151412] sm:p-5"
    >
      <div class="flex items-start justify-between gap-3">
        <div class="min-w-0">
          <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
            <h2 class="min-w-0 break-words text-base font-bold text-gray-900 dark:text-white">{{ card.name }}</h2>
            <span v-if="card.provider" class="rounded-md bg-stone-100 px-1.5 py-0.5 text-[11px] font-medium text-stone-700 dark:bg-stone-800 dark:text-stone-300">{{ card.provider }}</span>
          </div>
          <p v-if="card.model" class="mt-1 break-words text-xs text-gray-600 dark:text-stone-400">{{ card.model }}</p>
        </div>
        <ChannelStatusBadge :status="card.status" />
      </div>
      <p v-if="card.status && card.status !== 'operational'" class="mt-2 text-xs text-gray-600 dark:text-stone-400">
        {{ t(`monitorCommon.channelStatus.${card.status}.description`) }}
      </p>
      <dl class="mt-4 grid grid-cols-2 gap-3 text-xs" :class="showThroughput ? 'sm:grid-cols-4' : 'sm:grid-cols-3'">
        <div v-for="metric in card.metrics" :key="metric.label" class="min-w-0">
          <dt class="text-gray-600 dark:text-stone-400">{{ metric.label }}</dt>
          <dd class="mt-1 font-semibold tabular-nums text-gray-900 dark:text-stone-100">{{ metric.value }}</dd>
        </div>
      </dl>
      <ChannelHistoryTrack :slots="card.history" :history-label="t('channelStatus.cards.trafficHistory', { n: RECENT_CHANNEL_RECORDS })" />
    </article>
  </div>
  <EmptyState v-else :title="t('channelMonitorV2.matrix.emptyTitle')" :description="t('channelMonitorV2.empty.description')" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { MonitorMatrixRow } from '@/api/channelMonitorV2'
import EmptyState from '@/components/common/EmptyState.vue'
import ChannelHistoryTrack from '@/components/user/monitor/ChannelHistoryTrack.vue'
import ChannelStatusBadge from '@/components/user/monitor/ChannelStatusBadge.vue'
import { RECENT_CHANNEL_RECORDS, trafficCardStatus } from '@/components/user/monitor/channelStatusPresentation'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'
import { formatMonitorMs, formatMonitorPercent, formatMonitorSuccessRateFromError, formatMonitorThroughput } from './monitorFormat'

const props = defineProps<{ rows: MonitorMatrixRow[]; showThroughput: boolean }>()
const { t, locale } = useI18n()
const { providerLabel } = useChannelMonitorFormat()
const timeFormatter = computed(() => new Intl.DateTimeFormat(locale.value || undefined, {
  month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit',
}))

const cards = computed(() => props.rows.map(row => {
  const buckets = (row.buckets ?? [])
    .map(bucket => ({ bucket, time: Date.parse(bucket.bucket_start) }))
    .filter(({ time }) => Number.isFinite(time))
    .sort((a, b) => a.time - b.time)
    .slice(-RECENT_CHANNEL_RECORDS)
  const latest = buckets.at(-1)?.bucket
  const status = latest ? trafficCardStatus(latest.health.overall, latest.metrics.error_rate) : null
  const hasMetrics = Boolean(buckets.length || row.metrics.request_count > 0 || row.health.overall !== 'unknown')
  const provider = providerLabel(row.platform)
  const model = row.model === '__other__' ? t('channelMonitorV2.otherModels') : row.model
  return {
    key: JSON.stringify([row.platform, row.group_id, row.model]),
    name: row.group_name || model || provider,
    provider: row.group_name || model ? provider : null,
    model: row.group_name ? model : undefined,
    status,
    metrics: [
      { label: t('channelMonitorV2.metrics.successRate'), value: hasMetrics ? formatMonitorSuccessRateFromError(row.metrics.error_rate) : '—' },
      { label: t('channelMonitorV2.metrics.ttft'), value: formatMonitorMs(row.metrics.ttft.p50_ms) },
      { label: t('channelMonitorV2.metrics.cacheRate'), value: hasMetrics ? formatMonitorPercent(row.metrics.cache_rate) : '—' },
      ...(props.showThroughput ? [{ label: t('channelMonitorV2.metrics.rpm'), value: hasMetrics ? formatMonitorThroughput(row.metrics.rpm) : '—' }] : []),
    ],
    history: buckets.map(({ bucket, time }) => {
      const status = trafficCardStatus(bucket.health.overall, bucket.metrics.error_rate)
      const label = status ? t(`monitorCommon.channelStatus.${status}.label`) : t('channelStatus.cards.insufficientData')
      return { status, label: `${timeFormatter.value.format(time)} · ${label}` }
    }),
  }
}))
</script>
