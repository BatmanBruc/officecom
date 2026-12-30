<script setup lang="ts">
import type { EntitySelectOption } from '@/components/ui/EntitySelect.vue'

withDefaults(
  defineProps<{
    label?: string
    options: EntitySelectOption[]
    loading?: boolean
  }>(),
  {
    label: 'Услуги',
    loading: false,
  },
)

const model = defineModel<string[]>({ required: true })
</script>

<template>
  <div>
    <label class="mb-1.5 block text-sm font-medium text-slate-700">
      {{ label }}
    </label>
    <a-select
      v-model:value="model"
      :options="options"
      :loading="loading"
      mode="multiple"
      size="large"
      show-search
      option-filter-prop="label"
      allow-clear
      placeholder="Выберите услуги"
      class="w-full"
    />
  </div>
</template>
