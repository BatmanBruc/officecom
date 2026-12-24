<script setup lang="ts">
import { computed, useId } from 'vue'

defineProps<{
  label?: string
  options: { value: string; label: string }[]
  placeholder?: string
  error?: string
  required?: boolean
  disabled?: boolean
  showSearch?: boolean
  optionFilterProp?: string
  listHeight?: number
}>()

const model = defineModel<string>()
const id = useId()

const value = computed({
  get: () => (model.value === '' ? undefined : model.value),
  set: (next: string | null | undefined) => {
    model.value = next ?? ''
  },
})
</script>

<template>
  <div>
    <label v-if="label" :for="id" class="mb-1.5 block text-sm font-medium text-slate-700">
      {{ label }}
      <span v-if="required" class="text-red-500">*</span>
    </label>

    <a-select
      :id="id"
      v-model:value="value"
      :options="options"
      :placeholder="placeholder"
      :disabled="disabled"
      :show-search="showSearch"
      :option-filter-prop="optionFilterProp"
      :list-height="listHeight"
      :status="error ? 'error' : undefined"
      size="large"
      class="w-full"
    />

    <p v-if="error" class="mt-1.5 text-xs text-red-600">{{ error }}</p>
  </div>
</template>
