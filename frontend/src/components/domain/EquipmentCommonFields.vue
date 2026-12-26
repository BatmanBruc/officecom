<script setup lang="ts">
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import AppInput from '@/components/ui/AppInput.vue'
import type { EquipmentTypeField } from '@/types'

const props = defineProps<{
  fields: EquipmentTypeField[]
}>()

const model = defineModel<Record<string, unknown>>({ required: true })

function parentField(field: EquipmentTypeField): EquipmentTypeField | null {
  if (!field.depends_on_field_id) return null
  return props.fields.find((item) => item.id === field.depends_on_field_id) ?? null
}

function isFieldEnabled(field: EquipmentTypeField, seen = new Set<number>()): boolean {
  const parent = parentField(field)
  if (!parent) return true
  if (seen.has(parent.id)) return true
  seen.add(parent.id)
  if (!parent.is_active) return false
  const parentValue = model.value[parent.field_key]
  if (parentValue === undefined || parentValue === null || String(parentValue).trim() === '') {
    return false
  }
  return isFieldEnabled(parent, seen)
}

function valueOf(field: EquipmentTypeField): string {
  const value = model.value[field.field_key]
  return value == null ? '' : String(value)
}

function setValue(field: EquipmentTypeField, value: unknown): void {
  const next = { ...model.value }
  if (value === '' || value === undefined || value === null) {
    delete next[field.field_key]
  } else {
    next[field.field_key] = value
  }
  model.value = next
}

function optionsFor(field: EquipmentTypeField): { value: string; label: string }[] {
  const all = props.fields.flatMap((item) => item.options ?? [])
  const optionFields = new Map<number, EquipmentTypeField>()
  for (const item of props.fields) {
    for (const option of item.options ?? []) optionFields.set(option.id, item)
  }

  return (field.options ?? [])
    .filter((option) => {
      if (!option.is_active) return false
      if (!option.parent_id) return true
      const parentOption = all.find((item) => item.id === option.parent_id)
      if (!parentOption) return false
      const parentField = optionFields.get(parentOption.field_id)
      if (!parentField) return false
      const current = String(model.value[parentField.field_key] ?? '')
      return current === parentOption.value || current === parentOption.label
    })
    .map((option) => ({ value: option.value, label: option.label }))
}
</script>

<template>
  <div v-if="fields.length" class="grid gap-4 sm:grid-cols-2">
    <div v-for="field in fields" :key="field.id">
      <label class="mb-1.5 block text-sm font-medium text-slate-700">
        {{ field.label }}
      </label>
      <a-auto-complete
        v-if="field.options?.length"
        :value="valueOf(field)"
        :options="optionsFor(field)"
        :disabled="!isFieldEnabled(field)"
        class="w-full"
        @update:value="(value: string) => setValue(field, value)"
      />
      <AppCheckbox
        v-else-if="field.data_type === 'bool'"
        :model-value="Boolean(model[field.field_key])"
        :disabled="!isFieldEnabled(field)"
        @update:model-value="(value: boolean) => setValue(field, value)"
      />
      <AppInput
        v-else
        :model-value="valueOf(field)"
        :disabled="!isFieldEnabled(field)"
        :type="field.data_type === 'date' ? 'date' : field.data_type === 'text' ? 'text' : 'number'"
        @update:model-value="(value) => setValue(field, value)"
      />
    </div>
  </div>
</template>
