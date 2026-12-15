<script setup lang="ts">
import { computed, useId } from 'vue'

withDefaults(
  defineProps<{
    label?: string
    type?: 'text' | 'email' | 'password' | 'tel' | 'number' | 'date' | 'search'
    placeholder?: string
    hint?: string
    error?: string
    autocomplete?: string
    required?: boolean
    disabled?: boolean
    inputmode?: 'text' | 'numeric' | 'decimal' | 'tel' | 'email'
    min?: string | number
    size?: 'small' | 'middle' | 'large'
  }>(),
  { type: 'text', size: 'large' },
)

const model = defineModel<string | number>()
const id = useId()

const value = computed({
  get: () => model.value,
  set: (next: string | number | null) => {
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

    <a-input-password
      v-if="type === 'password'"
      :id="id"
      v-model:value="value"
      :placeholder="placeholder"
      :autocomplete="autocomplete"
      :disabled="disabled"
      :status="error ? 'error' : undefined"
      :size="size"
      class="w-full"
    />
    <a-input
      v-else
      :id="id"
      v-model:value="value"
      :type="type"
      :placeholder="placeholder"
      :autocomplete="autocomplete"
      :required="required"
      :disabled="disabled"
      :inputmode="inputmode"
      :min="min"
      :status="error ? 'error' : undefined"
      :size="size"
      class="w-full"
    />

    <p v-if="error" class="mt-1.5 text-xs text-red-600">{{ error }}</p>
    <p v-else-if="hint" class="mt-1.5 text-xs text-slate-500">{{ hint }}</p>
  </div>
</template>
