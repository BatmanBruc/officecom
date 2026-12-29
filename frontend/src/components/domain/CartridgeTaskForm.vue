<script setup lang="ts">
import TaskFormBase from '@/components/domain/TaskFormBase.vue'
import type { OrderTaskPayload, TaskType, User } from '@/types'

defineOptions({ inheritAttrs: false })

defineProps<{
  clientId: string
  clientPhone?: string
  taskTypeId: string
  preloadedTaskType?: TaskType | null
  initialTask?: OrderTaskPayload
  engineers?: User[]
  defaultEngineerId?: string
  lockEquipment?: boolean
  submitLabel?: string
}>()
</script>

<template>
  <TaskFormBase kind="cartridge" v-bind="{ ...$props, ...$attrs }" />
</template>
