<script setup lang="ts">
import { computed, onMounted, ref, watch, type Component } from 'vue'
import { message } from 'antdv-next'

import { taskTypesApi } from '@/api/taskTypes'
import CartridgeTaskForm from '@/components/domain/CartridgeTaskForm.vue'
import CashRegisterTaskForm from '@/components/domain/CashRegisterTaskForm.vue'
import OrdinaryTaskForm from '@/components/domain/OrdinaryTaskForm.vue'
import {
  CARTRIDGE_TASK_TYPE_ID,
  CASH_REGISTER_TASK_TYPE_ID,
  ORDINARY_TASK_TYPE_ID,
} from '@/constants/taskTypes'
import type { OrderTaskPayload, TaskType, User } from '@/types'
import { apiErrorText } from '@/utils/errors'

defineOptions({ inheritAttrs: false })

const props = defineProps<{
  clientId: string
  clientPhone?: string
  taskTypeId: string
  initialTask?: OrderTaskPayload
  engineers?: User[]
  defaultEngineerId?: string
  lockEquipment?: boolean
  submitLabel?: string
}>()

const taskFormComponents: Record<string, Component> = {
  [CARTRIDGE_TASK_TYPE_ID]: CartridgeTaskForm,
  [ORDINARY_TASK_TYPE_ID]: OrdinaryTaskForm,
  [CASH_REGISTER_TASK_TYPE_ID]: CashRegisterTaskForm,
}

const loading = ref(false)
const error = ref('')
const taskType = ref<TaskType | null>(null)

const formComponent = computed<Component>(
  () => taskFormComponents[props.taskTypeId] ?? CartridgeTaskForm,
)

const formProps = computed(() => {
  const common = {
    clientId: props.clientId,
    clientPhone: props.clientPhone,
    initialTask: props.initialTask,
    submitLabel: props.submitLabel,
  }
  if (formComponent.value === CashRegisterTaskForm) {
    return {
      ...common,
      taskType: taskType.value,
    }
  }
  return {
    ...common,
    taskTypeId: props.taskTypeId,
    preloadedTaskType: taskType.value,
    engineers: props.engineers,
    defaultEngineerId: props.defaultEngineerId,
    lockEquipment: props.lockEquipment,
  }
})

async function load(): Promise<void> {
  if (!props.taskTypeId) {
    taskType.value = null
    error.value = 'Сначала выберите тип задачи'
    return
  }
  loading.value = true
  error.value = ''
  try {
    taskType.value = await taskTypesApi.get(props.taskTypeId)
  } catch (caught) {
    taskType.value = null
    error.value = apiErrorText(caught, 'Не удалось загрузить форму задачи')
    message.error(error.value)
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => props.taskTypeId, load)
</script>

<template>
  <a-spin v-if="loading" class="block w-full py-8 text-center" />
  <div
    v-else-if="error"
    class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700"
  >
    {{ error }}
  </div>
  <component
    :is="formComponent"
    :key="taskType.id"
    v-else-if="taskType"
    v-bind="{ ...formProps, ...$attrs }"
  />
</template>
