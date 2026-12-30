<script setup lang="ts">
import AppInput from '@/components/ui/AppInput.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import type { ServiceOption } from '@/types'
import { formatPrice } from '@/utils/format'

const props = withDefaults(
  defineProps<{
    options: ServiceOption[]
    emptyText?: string
  }>(),
  { emptyText: 'У услуги пока нет опций.' },
)

const values = defineModel<Record<string, string>>({ default: () => ({}) })

function currentValue(key: string): string {
  return values.value?.[key] ?? ''
}

function updateValue(key: string, value: string | number | undefined): void {
  if (value === undefined) return
  values.value = { ...(values.value ?? {}), [key]: String(value) }
}

function choicesFor(option: ServiceOption): { value: string; label: string }[] {
  if (option.type === 'boolean') {
    return [
      { value: 'true', label: 'Да' },
      { value: 'false', label: 'Нет' },
    ]
  }

  return (option.choices ?? []).map((choice) => ({
    value: choice.value,
    label: choice.price_delta
      ? `${choice.label} (${choice.price_delta > 0 ? '+' : ''}${formatPrice(choice.price_delta)})`
      : choice.label,
  }))
}
</script>

<template>
  <div v-if="props.options.length" class="space-y-4">
    <template v-for="option in props.options" :key="option.key">
      <AppSelect
        v-if="option.type === 'select' || option.type === 'boolean'"
        :model-value="currentValue(option.key)"
        :label="option.label"
        :options="choicesFor(option)"
        :placeholder="option.placeholder ?? 'Выберите значение'"
        :required="option.required"
        @update:model-value="updateValue(option.key, $event)"
      />
      <AppInput
        v-else-if="option.type === 'quantity'"
        :model-value="currentValue(option.key)"
        type="number"
        inputmode="decimal"
        :label="option.unit ? `${option.label}, ${option.unit}` : option.label"
        :placeholder="option.placeholder"
        :required="option.required"
        :min="option.min"
        @update:model-value="updateValue(option.key, $event)"
      />
      <AppInput
        v-else
        :model-value="currentValue(option.key)"
        :type="option.type === 'number' ? 'number' : 'text'"
        :label="option.label"
        :placeholder="option.placeholder"
        :required="option.required"
        @update:model-value="updateValue(option.key, $event)"
      />
    </template>
  </div>

  <p v-else class="text-sm text-slate-400">{{ props.emptyText }}</p>
</template>
