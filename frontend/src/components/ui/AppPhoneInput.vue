<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'

import { formatPhone } from '@/utils/phone'

withDefaults(
  defineProps<{
    label?: string
    placeholder?: string
    autocomplete?: string
    required?: boolean
    disabled?: boolean
    size?: 'small' | 'middle' | 'large'
  }>(),
  {
    placeholder: '+7 (___) ___-__-__',
    autocomplete: 'tel',
    required: false,
    disabled: false,
    size: 'large',
  },
)

const model = defineModel<string>({ default: '' })
const id = useId()
const focused = ref(false)

const display = computed({
  get: () => {
    const formatted = formatPhone(model.value ?? '')
    if (!formatted && focused.value) return '+7'
    return formatted
  },
  set: (value: string) => {
    model.value = formatPhone(value)
  },
})

watch(
  model,
  (value) => {
    const next = formatPhone(value ?? '')
    if (next !== (value ?? '')) model.value = next
  },
  { immediate: true },
)
</script>

<template>
  <div>
    <label v-if="label" :for="id" class="mb-1.5 block text-sm font-medium text-slate-700">
      {{ label }}
      <span v-if="required" class="text-red-500">*</span>
    </label>

    <a-input
      :id="id"
      v-model:value="display"
      :placeholder="placeholder"
      :autocomplete="autocomplete"
      :disabled="disabled"
      :size="size"
      :required="required"
      :maxlength="18"
      inputmode="tel"
      class="w-full"
      @focus="focused = true"
      @blur="focused = false"
    />
  </div>
</template>
