<template>
  <div>
    <div class="flex items-start justify-between gap-4">
      <div>
        <label :id="labelId" class="input-label mb-0">
          {{ t('admin.accounts.builtInSystemPrompt.label') }}
        </label>
        <p class="input-hint">{{ t('admin.accounts.builtInSystemPrompt.hint') }}</p>
      </div>
      <Toggle v-model="enabled" :aria-labelledby="labelId" data-testid="built-in-system-prompt-toggle" />
    </div>
    <textarea
      v-if="enabled"
      v-model="prompt"
      class="input mt-2"
      rows="4"
      data-testid="built-in-system-prompt"
      :aria-labelledby="labelId"
      :placeholder="t('admin.accounts.builtInSystemPrompt.placeholder')"
    ></textarea>
  </div>
</template>

<script setup lang="ts">
import { useId } from 'vue'
import { useI18n } from 'vue-i18n'
import Toggle from '@/components/common/Toggle.vue'

const enabled = defineModel<boolean>('enabled', { required: true })
const prompt = defineModel<string>('prompt', { required: true })

const { t } = useI18n()
const labelId = useId()
</script>
