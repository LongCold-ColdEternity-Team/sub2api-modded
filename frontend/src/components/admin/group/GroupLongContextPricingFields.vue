<template>
  <div class="mt-3 space-y-2 rounded-lg border border-gray-200 p-3 dark:border-dark-500">
    <div class="grid gap-3 sm:grid-cols-2">
      <label>
        <span class="input-label">{{ t('admin.groups.modelPricing.longContextThreshold') }}</span>
        <input
          v-model.number="threshold"
          class="input"
          data-testid="long-context-threshold"
          type="number"
          min="0"
          max="1000000000"
          step="1"
          placeholder="256000"
        />
      </label>
      <label>
        <span class="input-label">{{ t('admin.groups.modelPricing.longContextMultiplier') }}</span>
        <input
          v-model.number="multiplier"
          class="input"
          data-testid="long-context-multiplier"
          type="number"
          min="1"
          max="1000"
          step="any"
          placeholder="2"
        />
      </label>
    </div>
    <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.groups.modelPricing.longContextCustomHint') }}</p>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const threshold = defineModel<number | string>('threshold', { required: true })
const multiplier = defineModel<number | string>('multiplier', { required: true })
</script>
