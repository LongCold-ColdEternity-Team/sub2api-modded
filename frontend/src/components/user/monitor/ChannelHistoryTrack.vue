<template>
  <div class="mt-auto pt-4">
    <div class="mb-1.5 flex flex-wrap justify-between gap-x-2 text-[11px] text-gray-600 dark:text-stone-400">
      <span>{{ historyLabel }}</span>
      <span v-if="countdownSeconds !== undefined">{{ t('monitorCommon.nextUpdateIn', { n: countdownSeconds }) }}</span>
    </div>
    <div
      class="grid h-7 grid-cols-[repeat(30,minmax(0,1fr))] gap-0.5 sm:gap-1"
      data-testid="channel-history"
      role="group"
      :aria-label="historyLabel"
    >
      <span
        v-for="(slot, index) in displaySlots"
        :key="index"
        class="min-w-0 rounded-[3px]"
        :class="tones[slot.status ?? 'empty']"
        :data-record-status="slot.status ?? 'empty'"
        :title="slot.label"
        role="img"
        :aria-label="slot.label"
      />
    </div>
    <div class="mt-1.5 flex justify-between text-[11px] text-gray-600 dark:text-stone-400" aria-hidden="true">
      <span>{{ startLabel || t('channelStatus.cards.earlier') }}</span>
      <span>{{ endLabel || t('channelStatus.cards.latest') }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { RECENT_CHANNEL_RECORDS, type ChannelHistorySlot } from './channelStatusPresentation'

const props = defineProps<{
  slots: ChannelHistorySlot[]
  historyLabel: string
  startLabel?: string
  endLabel?: string
  countdownSeconds?: number
}>()
const { t } = useI18n()
const tones = {
  operational: 'bg-emerald-600 dark:bg-[#0fa47a]',
  degraded: 'bg-amber-500 dark:bg-[#df920b]',
  unavailable: 'bg-red-600 dark:bg-[#d43d3d]',
  empty: 'bg-stone-300 dark:bg-[#57534e]',
}
const displaySlots = computed(() => {
  const recent = props.slots.slice(-RECENT_CHANNEL_RECORDS)
  const missing = RECENT_CHANNEL_RECORDS - recent.length
  const empty = { status: null, label: t('channelStatus.cards.noRecord') }
  return [...Array.from({ length: missing }, () => empty), ...recent]
})
</script>
