<template>
  <span
    v-if="status"
    data-testid="channel-status-badge"
    :data-status="status"
    class="inline-flex shrink-0 items-center gap-1.5 rounded-full px-2.5 py-1 text-xs font-semibold"
    :class="tones[status]"
  >
    <span class="h-1.5 w-1.5 rounded-full bg-current" aria-hidden="true" />
    {{ t(`monitorCommon.channelStatus.${status}.label`) }}
  </span>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { ChannelCardStatus } from './channelStatusPresentation'

defineProps<{ status: ChannelCardStatus | null }>()
const { t } = useI18n()
const tones = {
  operational: 'bg-emerald-50 text-emerald-800 dark:bg-emerald-500/15 dark:text-emerald-300',
  degraded: 'bg-amber-50 text-amber-800 dark:bg-amber-500/15 dark:text-amber-300',
  unavailable: 'bg-red-50 text-red-800 dark:bg-red-500/15 dark:text-red-300',
}
</script>
