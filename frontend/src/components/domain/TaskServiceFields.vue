<script setup lang="ts">
import { computed } from 'vue'

import type { TaskType } from '@/types'

const props = defineProps<{
  taskType: TaskType
}>()

const model = defineModel<Record<string, string[]>>({ required: true })
const groups = computed(() =>
  props.taskType.service_groups.filter((group) =>
    props.taskType.services.some((item) => item.group_id === group.id),
  ),
)

function serviceOptions(groupId: string) {
  return props.taskType.services
    .filter((item) => item.group_id === groupId)
    .sort((left, right) => left.sort_order - right.sort_order)
    .map((item) => ({
      value: item.id,
      label: `${item.service?.name ?? 'Услуга'}${item.is_default ? ' · по умолчанию' : ''}`,
    }))
}

function setGroup(groupId: string, values: string[]): void {
  model.value = { ...model.value, [groupId]: values }
}

function setSingle(groupId: string, value?: string): void {
  setGroup(groupId, value ? [value] : [])
}
</script>

<template>
  <div class="space-y-4">
    <div v-for="group in groups" :key="group.id">
      <label class="mb-1.5 block text-sm font-medium text-slate-700">
        {{ group.name }}
      </label>
      <a-select
        v-if="group.max_select > 1"
        :value="model[group.id] ?? []"
        :options="serviceOptions(group.id)"
        mode="multiple"
        size="large"
        show-search
        option-filter-prop="label"
        :allow-clear="group.min_select === 0"
        placeholder="Выберите услуги"
        class="w-full"
        @update:value="(value: string[]) => setGroup(group.id, value)"
      />
      <a-select
        v-else
        :value="model[group.id]?.[0]"
        :options="serviceOptions(group.id)"
        size="large"
        show-search
        option-filter-prop="label"
        :allow-clear="group.min_select === 0"
        :placeholder="group.min_select === 0 ? 'Не выбрано' : undefined"
        class="w-full"
        @update:value="(value: string | undefined) => setSingle(group.id, value)"
      />
    </div>
  </div>
</template>
