<script setup lang="ts">
import { computed } from 'vue'

import CashRegisterModelField from '@/components/domain/CashRegisterModelField.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppPhoneInput from '@/components/ui/AppPhoneInput.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import type { TaskTypeField } from '@/types'
import { activeTaskFieldOptions, activeTaskFields } from '@/utils/taskFields'

const props = defineProps<{
  fields: TaskTypeField[]
  modelValue: Record<string, unknown>
  disabled?: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: Record<string, unknown>]
}>()

const fields = computed(() => activeTaskFields(props.fields))

function valueOf(field: TaskTypeField): unknown {
  return props.modelValue[field.field_key]
}

function update(field: TaskTypeField, value: unknown): void {
  emit('update:modelValue', {
    ...props.modelValue,
    [field.field_key]: value,
  })
}
</script>

<template>
  <div v-if="fields.length" class="grid gap-4 sm:grid-cols-2">
    <div v-for="field in fields" :key="field.id">
      <AppCheckbox
        v-if="field.data_type === 'bool'"
        :model-value="Boolean(valueOf(field))"
        :disabled="disabled"
        :label="field.required ? `${field.label} *` : field.label"
        @update:model-value="update(field, $event)"
      />
      <CashRegisterModelField
        v-else-if="field.data_type === 'cash_register_model'"
        :model-value="String(valueOf(field) ?? '')"
        :label="field.label"
        :required="field.required"
        :disabled="disabled"
        @update:model-value="update(field, $event)"
      />
      <AppPhoneInput
        v-else-if="field.data_type === 'phone'"
        :model-value="String(valueOf(field) ?? '')"
        :label="field.label"
        :required="field.required"
        :disabled="disabled"
        @update:model-value="update(field, $event)"
      />
      <AppSelect
        v-else-if="field.data_type === 'select'"
        :model-value="String(valueOf(field) ?? '')"
        :label="field.label"
        :required="field.required"
        :disabled="disabled"
        :options="
          activeTaskFieldOptions(field).map((option) => ({
            value: option.value,
            label: option.label,
          }))
        "
        @update:model-value="update(field, $event)"
      />
      <AppInput
        v-else
        :model-value="String(valueOf(field) ?? '')"
        :label="field.label"
        :type="field.data_type === 'number' ? 'number' : field.data_type === 'date' ? 'date' : 'text'"
        :required="field.required"
        :disabled="disabled"
        @update:model-value="update(field, $event)"
      />
    </div>
  </div>
</template>
