<script setup lang="ts">
import { useId } from 'vue'

withDefaults(
  defineProps<{
    label?: string
    placeholder?: string
    rows?: number
    hint?: string
    error?: string
    maxlength?: number
  }>(),
  { rows: 4 },
)

const model = defineModel<string>()
const id = useId()
</script>

<template>
  <div>
    <label v-if="label" :for="id" class="mb-1.5 block text-sm font-medium text-slate-900">
      {{ label }}
    </label>

    <a-textarea
      :id="id"
      v-model:value="model"
      :rows="rows"
      :placeholder="placeholder"
      :maxlength="maxlength"
      :status="error ? 'error' : undefined"
      class="w-full"
    />

    <p v-if="error" class="mt-1.5 text-xs text-red-600">{{ error }}</p>
    <p v-else-if="hint" class="mt-1.5 text-xs text-slate-500">{{ hint }}</p>
  </div>
</template>
