<script setup lang="ts">
definePage({
  name: 'tasks',
  meta: {
    layout: 'app',
    requiresAuth: true,
    roles: ['manager', 'admin', 'engineer'],
    title: 'Задачи с картриджами',
  },
})

import { message } from 'antdv-next'
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import { tasksApi } from '@/api/tasks'
import { usersApi } from '@/api/users'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { useAuthStore } from '@/stores/auth'
import type { OrderTask, TaskStatus, User } from '@/types'
import { errorText } from '@/utils/errors'
import { formatDate, formatPersonName, shortId } from '@/utils/format'

const router = useRouter()
const auth = useAuthStore()
const canManage = computed(() => auth.role === 'manager' || auth.role === 'admin')
const engineers = ref<User[]>([])
const assigningTaskId = ref('')
const engineerOptions = computed(() => [
  { value: '', label: 'Не назначен' },
  ...engineers.value.map((engineer) => ({
    value: engineer.id,
    label: formatPersonName(engineer),
  })),
])
const tasks = ref<OrderTask[]>([])
const total = ref(0)
const page = ref(1)
const limit = 20
const search = ref('')
const status = ref<TaskStatus | 'all'>('all')
const loading = ref(false)
const error = ref('')

const statusOptions: { value: TaskStatus | 'all'; label: string }[] = [
  { value: 'all', label: 'Все статусы' },
  { value: 'new', label: 'Новая' },
  { value: 'assigned', label: 'Назначена' },
  { value: 'in_progress', label: 'В работе' },
  { value: 'waiting', label: 'Ожидание' },
  { value: 'done', label: 'Выполнена' },
  { value: 'canceled', label: 'Отменена' },
]

const visibleTasks = computed(() => tasks.value)

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const data = await tasksApi.list({
      page: page.value,
      limit,
      has_equipment: true,
      ...(search.value.trim() ? { search: search.value.trim() } : {}),
      ...(status.value !== 'all' ? { status: status.value } : {}),
    })
    tasks.value = data.items
    total.value = data.total
  } catch (caught) {
    error.value = errorText(caught, 'Не удалось загрузить задачи')
  } finally {
    loading.value = false
  }
}

function onPageChange(next: number): void {
  page.value = next
  void load()
}

function openOrder(task: OrderTask): void {
  void router.push({ name: 'order-detail', params: { id: task.order_id } })
}

function statusTone(taskStatus: TaskStatus): 'info' | 'warning' | 'success' | 'danger' | 'neutral' {
  switch (taskStatus) {
    case 'done':
      return 'success'
    case 'canceled':
      return 'danger'
    case 'waiting':
    case 'in_progress':
      return 'warning'
    case 'assigned':
    case 'new':
      return 'info'
    default:
      return 'neutral'
  }
}

let searchTimer: ReturnType<typeof setTimeout> | undefined
watch(search, () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    page.value = 1
    void load()
  }, 300)
})

watch(status, () => {
  page.value = 1
  void load()
})

async function loadEngineers(): Promise<void> {
  if (!canManage.value) return
  try {
    const data = await usersApi.list({ role: 'engineer', limit: 100 })
    engineers.value = data.items
  } catch {
    engineers.value = []
  }
}

async function assignEngineer(task: OrderTask, engineerId: string): Promise<void> {
  assigningTaskId.value = task.id
  try {
    const updated = await tasksApi.update(
      task.id,
      engineerId ? { engineer_id: engineerId } : { clear_engineer: true },
    )
    const index = tasks.value.findIndex((item) => item.id === task.id)
    if (index >= 0) tasks.value[index] = updated
    message.success(engineerId ? 'Инженер назначен' : 'Инженер снят')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось назначить инженера'))
  } finally {
    assigningTaskId.value = ''
  }
}

onMounted(() => {
  void load()
  void loadEngineers()
})
</script>

<template>
  <div>
    <PageHeader
      title="Задачи с картриджами"
      description="Задачи по оборудованию клиентов и связанные с ними заказы."
    >
      <template #actions>
        <AppButton variant="secondary" :loading="loading" @click="load">
          <template #icon><AppIcon name="refresh" class="size-4" /></template>
          Обновить
        </AppButton>
      </template>
    </PageHeader>

    <div class="space-y-5">
      <div class="rounded-2xl border border-slate-200 bg-white p-5">
        <div class="grid gap-4 sm:grid-cols-[1fr_220px]">
          <AppInput
            v-model="search"
            label="Поиск"
            type="search"
            placeholder="Название, штрихкод, номер заказа"
          />
          <AppSelect v-model="status" label="Статус" :options="statusOptions" />
        </div>
      </div>

      <p v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700">
        {{ error }}
      </p>

      <div v-if="loading" class="rounded-2xl border border-slate-200 bg-white px-5 py-10 text-center text-sm text-slate-500">
        Загрузка…
      </div>

      <div v-else-if="visibleTasks.length === 0" class="rounded-2xl border border-slate-200 bg-white px-5 py-8">
        <AppEmptyState
          title="Задачи не найдены"
          description="Измените фильтры или создайте задачу в заказе."
        />
      </div>

      <div v-else class="grid gap-4">
        <article
          v-for="task in visibleTasks"
          :key="task.id"
          class="rounded-2xl border border-slate-200 bg-white p-5 transition hover:border-brand-300"
        >
          <div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-2">
                <h2 class="text-base font-semibold text-slate-900">{{ task.task_type_name }}</h2>
                <AppBadge :tone="statusTone(task.status)">
                  {{ statusOptions.find((option) => option.value === task.status)?.label || task.status }}
                </AppBadge>
              </div>
              <p class="mt-1 text-xs text-slate-500">
                Заказ: {{ shortId(task.order_id) }} · создана {{ formatDate(task.created_at) }}
              </p>

              <div class="mt-3 flex flex-wrap gap-2">
                <a-tag v-for="item in task.equipment" :key="item.id" color="blue">
                  {{ item.equipment_name || item.equipment_barcode }}
                  <span v-if="item.equipment_barcode" class="ml-1 font-mono text-xs opacity-70">
                    {{ item.equipment_barcode }}
                  </span>
                </a-tag>
              </div>

              <p v-if="task.services.length" class="mt-2 text-xs text-slate-500">
                Услуги: {{ task.services.map((item) => item.service_name).join(', ') }}
              </p>
            </div>

            <div class="flex shrink-0 flex-col items-start gap-2 sm:items-end">
              <span v-if="task.due_date" class="text-xs text-slate-500">
                До {{ formatDate(task.due_date) }}
              </span>
              <div
                v-if="canManage && task.status !== 'done' && task.status !== 'canceled'"
                class="flex items-center gap-2"
              >
                <span class="text-xs text-slate-500">Инженер</span>
                <a-select
                  :value="task.engineer_id || ''"
                  :options="engineerOptions"
                  :loading="assigningTaskId === task.id"
                  size="small"
                  class="w-44"
                  @change="(value: string) => assignEngineer(task, value)"
                />
              </div>
              <span v-else-if="task.engineer_id" class="text-xs text-slate-500">
                Инженер: {{ shortId(task.engineer_id) }}
              </span>
              <AppButton size="sm" variant="secondary" @click="openOrder(task)">
                Открыть заказ
              </AppButton>
            </div>
          </div>
        </article>
      </div>

      <div v-if="total > limit" class="flex items-center justify-between gap-3">
        <span class="text-sm text-slate-500">Всего: {{ total }}</span>
        <a-pagination
          :current="page"
          :page-size="limit"
          :total="total"
          :disabled="loading"
          @change="onPageChange"
        />
      </div>
    </div>
  </div>
</template>
