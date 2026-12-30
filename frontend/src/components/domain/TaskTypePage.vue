<script setup lang="ts">
import { computed, onMounted, ref, watch, type Component } from 'vue'

import { tasksApi } from '@/api/tasks'
import CartridgeTaskPage from '@/components/domain/CartridgeTaskPage.vue'
import CashRegisterTaskPage from '@/components/domain/CashRegisterTaskPage.vue'
import OrdinaryTaskPage from '@/components/domain/OrdinaryTaskPage.vue'
import VideoSurveillanceTaskPage from '@/components/domain/VideoSurveillanceTaskPage.vue'
import AppButton from '@/components/ui/AppButton.vue'
import {
  CARTRIDGE_TASK_TYPE_ID,
  CASH_REGISTER_TASK_TYPE_ID,
  ORDINARY_TASK_TYPE_ID,
  VIDEO_SURVEILLANCE_TASK_TYPE_ID,
} from '@/constants/taskTypes'
import type { OrderTask } from '@/types'
import { errorText } from '@/utils/errors'

const props = defineProps<{ taskId: string }>()

const taskPageComponents: Record<string, Component> = {
  [CARTRIDGE_TASK_TYPE_ID]: CartridgeTaskPage,
  [ORDINARY_TASK_TYPE_ID]: OrdinaryTaskPage,
  [CASH_REGISTER_TASK_TYPE_ID]: CashRegisterTaskPage,
  [VIDEO_SURVEILLANCE_TASK_TYPE_ID]: VideoSurveillanceTaskPage,
}

const loading = ref(true)
const error = ref('')
const task = ref<OrderTask | null>(null)

const pageComponent = computed<Component>(
  () => taskPageComponents[task.value?.task_type_id ?? ''] ?? OrdinaryTaskPage,
)

async function load(): Promise<void> {
  const requestedId = props.taskId
  task.value = null
  error.value = ''
  loading.value = true
  try {
    const loaded = await tasksApi.get(requestedId)
    if (requestedId !== props.taskId) return
    task.value = loaded
  } catch (caught) {
    if (requestedId !== props.taskId) return
    error.value = errorText(caught, 'Не удалось загрузить задачу')
  } finally {
    if (requestedId === props.taskId) loading.value = false
  }
}

onMounted(load)
watch(() => props.taskId, load)
</script>

<template>
  <div v-if="loading" class="py-16 text-center text-sm text-slate-500">
    Загрузка задачи…
  </div>
  <div
    v-else-if="error"
    class="rounded-xl border border-red-200 bg-red-50 px-5 py-6 text-sm text-red-700"
  >
    {{ error }}
    <AppButton variant="secondary" class="mt-3" @click="load">Повторить</AppButton>
  </div>
  <component
    :is="pageComponent"
    :key="task.id"
    v-else-if="task"
    :initial-task="task"
  />
</template>
