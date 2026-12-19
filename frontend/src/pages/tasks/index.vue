<script setup lang="ts">
definePage({
  name: 'tasks',
  meta: {
    layout: 'app',
    requiresAuth: true,
    roles: ['manager', 'admin', 'engineer'],
    title: 'Задачи',
  },
})

import { message } from 'antdv-next'
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { clientEquipmentApi } from '@/api/clientEquipment'
import { ordersApi } from '@/api/orders'
import { tasksApi } from '@/api/tasks'
import { taskTypesApi } from '@/api/taskTypes'
import { usersApi } from '@/api/users'
import CartridgeTaskForm from '@/components/domain/CartridgeTaskForm.vue'
import { useAutoRefresh } from '@/composables/autoRefresh'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import AppTextarea from '@/components/ui/AppTextarea.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { useBarcodeContext } from '@/composables/barcodeContext'
import { TASK_STATUS_META } from '@/constants/orders'
import { useAuthStore } from '@/stores/auth'
import type {
  Order,
  OrderReturn,
  OrderTask,
  OrderTaskPayload,
  TaskStatus,
  TaskType,
  User,
} from '@/types'
import { errorText } from '@/utils/errors'
import { formatDate, formatPersonName, shortId } from '@/utils/format'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const canManage = computed(() => auth.role === 'manager' || auth.role === 'admin')
const isOrdinaryList = computed(() => String(route.query.type ?? '') === 'ordinary')
const engineers = ref<User[]>([])
const assigningTaskId = ref('')
const deletingTaskId = ref('')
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
const showCreateTask = ref(false)
const createTaskLoading = ref(false)
const createTaskSaving = ref(false)
const createTaskError = ref('')
const createOrders = ref<Order[]>([])
const createTaskTypes = ref<TaskType[]>([])
const createOrderId = ref('')
const createTaskTypeId = ref('')
const createWithoutOrder = ref(false)

const createOrderOptions = computed(() =>
  createOrders.value.map((order) => ({
    value: order.id,
    label: `Заказ #${order.number || order.external_id || shortId(order.id)} · ${
      order.client ? formatPersonName(order.client) : order.contact_name || 'Без клиента'
    }`,
  })),
)
const createTaskTypeOptions = computed(() =>
  createTaskTypes.value.map((type) => ({ value: type.id, label: type.name })),
)
const selectedCreateOrder = computed(
  () => createOrders.value.find((order) => order.id === createOrderId.value) ?? null,
)
const selectedCreateTaskType = computed(
  () => createTaskTypes.value.find((type) => type.id === createTaskTypeId.value) ?? null,
)
const canShowCreateTaskForm = computed(
  () =>
    Boolean(selectedCreateTaskType.value) &&
    (createWithoutOrder.value || Boolean(selectedCreateOrder.value)),
)

const statusOptions: { value: TaskStatus | 'all'; label: string }[] = [
  { value: 'all', label: 'Все статусы' },
  { value: 'created', label: TASK_STATUS_META.created.label },
  { value: 'in_progress', label: TASK_STATUS_META.in_progress.label },
  { value: 'postponed', label: TASK_STATUS_META.postponed.label },
  { value: 'done', label: TASK_STATUS_META.done.label },
  { value: 'refused', label: TASK_STATUS_META.refused.label },
  { value: 'returned', label: TASK_STATUS_META.returned.label },
]

const TASK_TRANSITIONS: Record<TaskStatus, TaskStatus[]> = {
  created: ['in_progress', 'postponed'],
  postponed: ['in_progress'],
  in_progress: ['postponed', 'done'],
  done: ['returned'],
  refused: [],
  returned: ['in_progress'],
}

interface TaskAction {
  status: TaskStatus
  label: string
}

const actionTask = ref<OrderTask | null>(null)
const actionStatus = ref<TaskStatus | null>(null)
const actionModalOpen = ref(false)
const actionSaving = ref(false)
const actionError = ref('')
const actionReason = ref('')
const actionWorkDone = ref('')
const actionRefundAmount = ref<number | null>(null)
const actionRefundFinal = ref(false)
const directSavingId = ref('')
const openingTaskByBarcode = ref(false)

const modalTitle = computed(() => {
  if (!actionStatus.value) return 'Статус задачи'
  return `Задача: ${TASK_STATUS_META[actionStatus.value].label}`
})

// Сохранить можно только когда заполнено обязательное поле для выбранного перехода.
const actionCanSubmit = computed(() => {
  const target = actionStatus.value
  if (!target) return false
  const reason = actionReason.value.trim()
  const workDone = actionWorkDone.value.trim()
  if (target === 'done') return workDone.length > 0
  if (target === 'postponed' || target === 'refused' || target === 'returned') {
    return reason.length > 0
  }
  return true
})

function actionLabel(current: TaskStatus, target: TaskStatus): string {
  if (target === 'in_progress') return current === 'returned' ? 'Вернуть в работу' : 'В работу'
  if (target === 'postponed') return 'Отложить'
  if (target === 'done') return 'Выполнено'
  if (target === 'refused') return 'Отказ'
  if (target === 'returned') return 'Оформить возврат'
  return TASK_STATUS_META[target].label
}

function actionsFor(task: OrderTask): TaskAction[] {
  // Импортированные задачи доступны только для просмотра.
  if (isImportedTask(task)) return []
  if (auth.role === 'engineer' && task.engineer_id !== auth.user?.id) {
    if (
      !task.engineer_id &&
      (!task.order_id || task.order_status === 'formed') &&
      (TASK_TRANSITIONS[task.status] ?? []).includes('in_progress') &&
      !(task.status === 'returned' && latestReturn(task)?.final)
    ) {
      return [{ status: 'in_progress', label: 'Взять в работу' }]
    }
    return []
  }
  return (TASK_TRANSITIONS[task.status] ?? [])
    .filter((target) => {
      if (target === 'in_progress' && !task.engineer_id) return false
      if (
        target === 'returned' &&
        (!task.order_id ||
          task.order_status !== 'completed' ||
          (task.order_payment_status !== 'paid' &&
            task.order_payment_status !== 'partial_refunded'))
      ) {
        return false
      }
      if (task.status === 'returned' && target === 'in_progress' && latestReturn(task)?.final) {
        return false
      }
      if (
        auth.role === 'engineer' &&
        (target === 'refused' || target === 'returned')
      ) {
        return false
      }
      return true
    })
    .map((target) => ({ status: target, label: actionLabel(task.status, target) }))
}

function isImportedTask(task: OrderTask): boolean {
  return !task.order_id && (Boolean(task.external_id) || !task.task_type_id)
}

function canOpenTask(task: OrderTask): boolean {
  return Boolean(task.order_id || task.task_type_id)
}

function canViewTask(task: OrderTask): boolean {
  if (canManage.value) return true
  if (task.engineer_id === auth.user?.id) return true
  if (task.engineer_id) return false
  if (!task.order_id) return Boolean(task.task_type_id)
  return task.order_status === 'formed'
}

function latestReturn(task: OrderTask): OrderReturn | undefined {
  return task.returns?.[0]
}

async function load(silent = false): Promise<void> {
  if (!silent) {
    loading.value = true
    error.value = ''
  }
  try {
    const data = await tasksApi.list({
      page: page.value,
      limit,
      ...(search.value.trim() ? { search: search.value.trim() } : {}),
      ...(status.value !== 'all' ? { status: status.value } : {}),
      ...(isOrdinaryList.value ? { task_type_code: 'ordinary' } : {}),
    })
    tasks.value = data.items
    total.value = data.total
    error.value = ''
  } catch (caught) {
    if (!silent) {
      error.value = errorText(caught, 'Не удалось загрузить задачи')
    }
  } finally {
    if (!silent) loading.value = false
  }
}

function onPageChange(next: number): void {
  page.value = next
  void load()
}

function openOrder(task: OrderTask): void {
  if (!task.order_id) return
  void router.push({ name: 'order-detail', params: { id: task.order_id } })
}

function openTask(task: OrderTask): void {
  void router.push({ name: 'task-detail', params: { id: task.id } })
}

async function openTaskByBarcode(code: string): Promise<void> {
  if (auth.role !== 'engineer' || openingTaskByBarcode.value) return
  const value = code.trim()
  if (!value) return
  openingTaskByBarcode.value = true
  try {
    const linkIds = new Set<number>()
    try {
      const links = await clientEquipmentApi.list({ search: value, limit: 10 })
      for (const link of links.items) {
        if (link.barcode === value || link.equipment?.barcode === value) {
          linkIds.add(link.id)
        }
      }
    } catch {
      // Если связь с оборудованием не найдена, ищем по штрихкоду задачи.
    }

    const page = await tasksApi.list({
      search: value,
      limit: 100,
      has_equipment: true,
    })
    const matches = page.items.filter(
      (task) =>
        Boolean(task.order_id) &&
        task.equipment.some(
          (item) =>
            item.equipment_barcode === value ||
            (item.client_equipment_id != null && linkIds.has(item.client_equipment_id)),
        ),
    )
    const engineerId = auth.user?.id
    const assigned =
      matches.find(
        (task) => task.engineer_id === engineerId && task.status === 'in_progress',
      ) ??
      matches.find(
        (task) =>
          task.engineer_id === engineerId &&
          ['created', 'postponed', 'returned'].includes(task.status),
      )
    const unassigned = matches.find(
      (task) =>
        !task.engineer_id &&
        task.order_status === 'formed' &&
        ['created', 'postponed', 'returned'].includes(task.status),
    )
    const task = assigned ?? unassigned
    if (!task) {
      message.info('Активная задача по этому картриджу не найдена')
      return
    }
    if (!task.engineer_id) {
      await tasksApi.claim(task.id)
    } else if (task.status !== 'in_progress') {
      await tasksApi.update(task.id, { status: 'in_progress' })
    }
    await router.push({ name: 'task-detail', params: { id: task.id } })
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось открыть задачу по штрихкоду'))
  } finally {
    openingTaskByBarcode.value = false
  }
}

useBarcodeContext({
  id: 'tasks-list.cartridge-scan',
  routes: ['tasks'],
  priority: 100,
  isActive: () =>
    auth.role === 'engineer' &&
    !actionModalOpen.value &&
    !openingTaskByBarcode.value,
  handle: (code) => {
    if (auth.role !== 'engineer') return false
    void openTaskByBarcode(code)
    return true
  },
})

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

watch(
  () => route.query.type,
  () => {
    page.value = 1
    void load()
  },
)

async function loadEngineers(): Promise<void> {
  if (!canManage.value) return
  try {
    const data = await usersApi.list({ role: 'engineer', limit: 100 })
    engineers.value = data.items
  } catch {
    engineers.value = []
  }
}

async function openCreateTask(): Promise<void> {
  if (!canManage.value) return
  showCreateTask.value = true
  createTaskError.value = ''
  createTaskLoading.value = true
  try {
    const [orderPage, types] = await Promise.all([
      ordersApi.list({ limit: 100 }),
      taskTypesApi.list(),
    ])
    createOrders.value = orderPage.items.filter((order) => order.status !== 'completed')
    createTaskTypes.value = types
    createWithoutOrder.value = createOrders.value.length === 0
    if (!createOrders.value.some((order) => order.id === createOrderId.value)) {
      createOrderId.value = createOrders.value[0]?.id ?? ''
    }
    if (!createTaskTypes.value.some((type) => type.id === createTaskTypeId.value)) {
      const preferred = isOrdinaryList.value
        ? createTaskTypes.value.find((type) => type.code === 'ordinary')
        : createTaskTypes.value.find((type) => type.code === 'cartridge_work')
      createTaskTypeId.value = preferred?.id ?? createTaskTypes.value[0]?.id ?? ''
    }
  } catch (caught) {
    createTaskError.value = errorText(caught, 'Не удалось загрузить заказы и типы задач')
  } finally {
    createTaskLoading.value = false
  }
}

function openNewOrder(): void {
  showCreateTask.value = false
  void router.push({ name: 'order-new' })
}

async function saveCreatedTask(value: {
  tasks: { payload: OrderTaskPayload }[]
}): Promise<void> {
  if (createTaskSaving.value) return
  if (!createWithoutOrder.value && !createOrderId.value) return
  createTaskSaving.value = true
  createTaskError.value = ''
  try {
    for (const item of value.tasks) {
      if (createWithoutOrder.value) {
        await tasksApi.createStandalone({
          task_type_id: item.payload.task_type_id,
          ...(item.payload.engineer_id ? { engineer_id: item.payload.engineer_id } : {}),
          equipment_ids: item.payload.equipment_ids,
          service_selections: item.payload.service_selections,
          product_selections: item.payload.product_selections,
          ...(item.payload.comment ? { comment: item.payload.comment } : {}),
        })
      } else {
        await tasksApi.create(createOrderId.value, item.payload)
      }
    }
    showCreateTask.value = false
    message.success('Задача создана')
    await load()
  } catch (caught) {
    createTaskError.value = errorText(caught, 'Не удалось создать задачу')
  } finally {
    createTaskSaving.value = false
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

async function removeTask(task: OrderTask): Promise<void> {
  const name = task.task_type_name || 'задачу'
  if (!window.confirm(`Удалить «${name}»? Действие необратимо.`)) return
  deletingTaskId.value = task.id
  try {
    await tasksApi.remove(task.id)
    message.success('Задача удалена')
    await load()
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось удалить задачу'))
  } finally {
    deletingTaskId.value = ''
  }
}

async function handleTaskAction(task: OrderTask, target: TaskStatus): Promise<void> {
  if (target === 'in_progress') {
    directSavingId.value = task.id
    try {
      if (auth.role === 'engineer' && !task.engineer_id) {
        await tasksApi.claim(task.id)
      } else {
        await tasksApi.update(task.id, { status: target })
      }
      message.success(
        task.status === 'returned' ? 'Задача возвращена в работу' : 'Задача взята в работу',
      )
      if (auth.role === 'engineer') {
        await router.push({ name: 'task-detail', params: { id: task.id } })
      } else {
        await load()
      }
    } catch (caught) {
      message.error(errorText(caught, 'Не удалось взять задачу в работу'))
      await load()
    } finally {
      directSavingId.value = ''
    }
    return
  }

  actionTask.value = task
  actionStatus.value = target
  actionReason.value = ''
  actionWorkDone.value = ''
  actionRefundAmount.value =
    target === 'returned'
      ? task.services.reduce(
          (sum, service) => sum + (service.total_price ?? 0),
          0,
        ) +
        task.products.reduce(
          (sum, product) => sum + (product.total_price ?? 0),
          0,
        )
      : null
  actionRefundFinal.value = false
  actionError.value = ''
  actionModalOpen.value = true
}

async function submitTaskAction(): Promise<void> {
  const task = actionTask.value
  const target = actionStatus.value
  if (!task || !target) return

  const reason = actionReason.value.trim()
  const workDone = actionWorkDone.value.trim()

  if (target === 'postponed' && !reason) {
    actionError.value = 'Укажите причину, по которой задача отложена'
    return
  }
  if (target === 'done' && !workDone) {
    actionError.value = 'Опишите, что сделано по задаче'
    return
  }
  if ((target === 'refused' || target === 'returned') && !reason) {
    actionError.value = 'Укажите причину отказа или возврата'
    return
  }

  actionSaving.value = true
  actionError.value = ''
  try {
    await tasksApi.update(task.id, {
      status: target,
      ...(target === 'postponed' ? { postpone_reason: reason } : {}),
      ...(target === 'done' ? { work_done: workDone } : {}),
      ...(target === 'refused' || target === 'returned'
        ? { return_reason: reason }
        : {}),
      ...(target === 'returned'
        ? {
            refund_amount: actionRefundAmount.value ?? 0,
            refund_final: actionRefundFinal.value,
          }
        : {}),
    })
    actionModalOpen.value = false
    message.success(`Статус задачи: ${TASK_STATUS_META[target].label}`)
    await load()
  } catch (caught) {
    actionError.value = errorText(caught, 'Не удалось изменить статус задачи')
  } finally {
    actionSaving.value = false
  }
}

onMounted(() => {
  void load()
  void loadEngineers()
})

useAutoRefresh(() => load(true), {
  interval: 3000,
  enabled: () =>
    !loading.value &&
    !showCreateTask.value &&
    !actionModalOpen.value &&
    !openingTaskByBarcode.value,
})
</script>

<template>
  <div>
    <PageHeader
      :title="isOrdinaryList ? 'Общие задачи' : 'Задачи'"
      :description="isOrdinaryList
        ? 'Задачи типа «Общая».'
        : auth.role === 'engineer'
          ? ''
          : 'Задачи по заказам и отдельные задачи: исполнитель, срок и статус.'"
    >
      <template #actions>
        <AppButton v-if="canManage" variant="primary" @click="openCreateTask">
          <template #icon><AppIcon name="plus" class="size-4" /></template>
          Создать задачу
        </AppButton>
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
            data-barcode-field="true"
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

      <div v-else-if="tasks.length === 0" class="rounded-2xl border border-slate-200 bg-white px-5 py-8">
        <AppEmptyState
          title="Задачи не найдены"
          description="Измените фильтры или создайте задачу."
        />
      </div>

      <div v-else class="grid gap-4">
        <article
          v-for="task in tasks"
          :key="task.id"
          class="rounded-2xl border border-slate-200 bg-white p-5 transition hover:border-brand-300"
        >
          <div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-2">
                <h2 class="text-base font-semibold text-slate-900">{{ task.task_type_name }}</h2>
                <AppBadge :tone="TASK_STATUS_META[task.status].tone">
                  {{ TASK_STATUS_META[task.status].label }}
                </AppBadge>
                <AppBadge v-if="auth.role === 'engineer' && !task.engineer_id" tone="info">
                  Без исполнителя
                </AppBadge>
              </div>
              <p class="mt-1 text-xs text-slate-500">
                <template v-if="task.order_id">
                  Заказ: {{ shortId(task.order_id) }}
                </template>
                <template v-else>
                  {{
                    task.task_type_id
                      ? 'Без заказа'
                      : task.client_name || 'Импортированная задача'
                  }}
                  <span v-if="!task.task_type_id && task.external_number">
                    · №{{ task.external_number }}
                  </span>
                </template>
                · создана {{ formatDate(task.created_at) }}
              </p>
              <p
                v-if="task.client_comment"
                class="mt-2 line-clamp-2 whitespace-pre-line text-xs text-slate-500"
              >
                Описание: {{ task.client_comment }}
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
              <p v-if="task.postpone_reason" class="mt-2 text-xs text-amber-700">
                Причина откладывания: {{ task.postpone_reason }}
              </p>
              <p v-if="task.work_done" class="mt-2 text-xs text-emerald-700">
                Что сделано: {{ task.work_done }}
              </p>
              <template v-if="latestReturn(task)">
                <p v-if="latestReturn(task)?.reason" class="mt-2 text-xs text-rose-700">
                  Причина возврата: {{ latestReturn(task)?.reason }}
                </p>
                <p v-if="latestReturn(task)?.amount" class="mt-1 text-xs text-slate-500">
                  Сумма возврата: {{ latestReturn(task)?.amount }} ₽
                  <span v-if="latestReturn(task)?.final"> · окончательно</span>
                  <span v-else> · не окончательно</span>
                </p>
              </template>

              <div class="mt-3 flex flex-wrap gap-2">
                <AppButton
                  v-for="action in actionsFor(task)"
                  :key="action.status"
                  size="sm"
                  :variant="action.status === 'done' ? 'success' : 'secondary'"
                  :loading="directSavingId === task.id"
                  @click="handleTaskAction(task, action.status)"
                >
                  {{ action.label }}
                </AppButton>
                <a-button
                  v-if="canManage && canOpenTask(task)"
                  type="text"
                  danger
                  size="small"
                  :loading="deletingTaskId === task.id"
                  @click="removeTask(task)"
                >
                  Удалить
                </a-button>
              </div>
            </div>

            <div class="flex shrink-0 flex-col items-start gap-2 sm:items-end">
              <span v-if="task.due_date" class="text-xs text-slate-500">
                До {{ formatDate(task.due_date) }}
              </span>
              <div
                v-if="canManage && canOpenTask(task)"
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
              <span
                v-if="isImportedTask(task)"
                class="rounded-full bg-slate-100 px-2.5 py-1 text-xs font-medium text-slate-600"
              >
                Только просмотр
              </span>
              <AppButton
                v-if="task.order_id && (canManage || task.engineer_id === auth.user?.id)"
                size="sm"
                variant="secondary"
                @click="openOrder(task)"
              >
                Открыть заказ
              </AppButton>
              <AppButton
                v-if="canOpenTask(task) && canViewTask(task)"
                size="sm"
                variant="primary"
                @click="openTask(task)"
              >
                Открыть задачу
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

    <a-modal
      :open="actionModalOpen"
      :title="modalTitle"
      :mask-closable="false"
      @cancel="actionModalOpen = false"
    >
      <div class="space-y-4">
        <div v-if="actionTask" class="rounded-xl border border-slate-200 bg-slate-50/60 p-3">
          <p class="text-sm font-medium text-slate-900">{{ actionTask.task_type_name }}</p>
          <p class="mt-1 text-xs text-slate-500">
            Текущий статус: {{ TASK_STATUS_META[actionTask.status].label }}
          </p>
        </div>

        <AppTextarea
          v-if="actionStatus === 'postponed'"
          v-model="actionReason"
          label="Причина откладывания"
          placeholder="Например: ждём запчасти или ответа клиента"
          :rows="3"
          :maxlength="2000"
        />

        <AppTextarea
          v-if="actionStatus === 'done'"
          v-model="actionWorkDone"
          label="Что сделано"
          placeholder="Опишите результат работы"
          :rows="4"
          :maxlength="2000"
        />

        <AppTextarea
          v-if="actionStatus === 'refused' || actionStatus === 'returned'"
          v-model="actionReason"
          :label="actionStatus === 'refused' ? 'Причина отказа' : 'Причина возврата'"
          placeholder="Например: клиент отказался платить / запросил возврат"
          :rows="3"
          :maxlength="2000"
        />

        <template v-if="actionStatus === 'returned'">
          <div>
            <label class="mb-1.5 block text-sm font-medium text-slate-700">Сумма возврата, ₽</label>
            <a-input-number
              v-model:value="actionRefundAmount"
              :min="0"
              :precision="2"
              class="w-full"
            />
          </div>
          <a-checkbox v-model:checked="actionRefundFinal">
            Окончательный возврат
          </a-checkbox>
          <p class="text-xs text-slate-500">
            Окончательный отказ доступен только после оплаты и завершения заказа.
          </p>
        </template>

        <p v-if="actionError" class="rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
          {{ actionError }}
        </p>
      </div>

      <template #footer>
        <AppButton variant="secondary" @click="actionModalOpen = false">Отмена</AppButton>
        <AppButton :loading="actionSaving" :disabled="!actionCanSubmit" @click="submitTaskAction">
          Сохранить
        </AppButton>
      </template>
    </a-modal>

    <AppModal
      v-if="showCreateTask"
      wide
      title="Создать задачу"
      description="Выберите заказ или создайте задачу без заказа."
      @close="showCreateTask = false"
    >
      <div v-if="createTaskLoading" class="py-8 text-center text-sm text-slate-500">
        Загрузка…
      </div>
      <div v-else class="space-y-4">
        <div
          v-if="createOrders.length === 0"
          class="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800"
        >
          <p>
            Открытых заказов нет. Задача будет создана без заказа.
          </p>
          <AppButton
            class="mt-2"
            size="sm"
            variant="secondary"
            @click="openNewOrder"
          >
            Создать заказ
          </AppButton>
        </div>
        <a-checkbox v-model:checked="createWithoutOrder">
          Без заказа (отдельная задача)
        </a-checkbox>
        <AppSelect
          v-if="!createWithoutOrder"
          v-model="createOrderId"
          label="Заказ"
          :options="createOrderOptions"
          placeholder="Выберите заказ"
        />
        <p v-if="!createWithoutOrder && createOrders.length === 0" class="text-sm text-slate-500">
          Нет заказов, в которые можно добавить задачу.
        </p>
        <AppSelect
          v-if="createWithoutOrder || selectedCreateOrder"
          v-model="createTaskTypeId"
          label="Тип задачи"
          :options="createTaskTypeOptions"
          placeholder="Выберите тип задачи"
        />
        <p v-if="createWithoutOrder" class="text-xs text-slate-500">
          Задача будет создана без привязки к заказу.
        </p>
        <p v-if="createTaskError" class="text-sm text-red-600">{{ createTaskError }}</p>
        <CartridgeTaskForm
          v-if="canShowCreateTaskForm"
          :key="`${createWithoutOrder ? 'standalone' : selectedCreateOrder?.id || ''}-${createTaskTypeId}`"
          :client-id="createWithoutOrder ? '' : selectedCreateOrder?.client?.id || ''"
          :task-type-id="createTaskTypeId"
          :engineers="engineers"
          submit-label="Создать задачу"
          @saved="saveCreatedTask"
          @cancel="showCreateTask = false"
        />
      </div>
    </AppModal>
  </div>
</template>
