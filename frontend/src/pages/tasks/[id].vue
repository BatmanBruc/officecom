<script setup lang="ts">
definePage({
  name: 'task-detail',
  meta: {
    layout: 'app',
    requiresAuth: true,
    roles: ['manager', 'admin', 'engineer'],
    title: 'Задача',
  },
})

import { message } from 'antdv-next'
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { productsApi } from '@/api/products'
import { tasksApi } from '@/api/tasks'
import { taskTypesApi } from '@/api/taskTypes'
import ComponentSlot from '@/components/domain/ComponentSlot.vue'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppTextarea from '@/components/ui/AppTextarea.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { useAutoRefresh } from '@/composables/autoRefresh'
import { useBarcodeContext } from '@/composables/barcodeContext'
import { TASK_STATUS_META } from '@/constants/orders'
import { useAuthStore } from '@/stores/auth'
import type {
  OrderTask,
  Product,
  TaskHistoryItem,
  TaskProductItem,
  TaskType,
  TaskTypeProduct,
  TaskStatus,
} from '@/types'
import { errorText } from '@/utils/errors'
import { formatDateTime, formatPersonName, shortId } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const taskId = computed(() => String((route.params as { id?: string }).id ?? ''))
const task = ref<OrderTask | null>(null)
const taskType = ref<TaskType | null>(null)
const isOrdinaryTask = computed(() => taskType.value?.code === 'ordinary')
const history = ref<TaskHistoryItem[]>([])
const productCatalog = ref<Product[]>([])
const catalogLoaded = ref(false)
const catalogLoading = ref(false)
const showProductPicker = ref(false)
const pickerGroup = ref<TaskTypeProduct | null>(null)
const selectedProductId = ref('')
const pickerError = ref('')
let catalogPromise: Promise<Product[]> | null = null
const showDescriptionModal = ref(false)
const descriptionDraft = ref('')
const descriptionSaving = ref(false)
const descriptionError = ref('')
const showServicesModal = ref(false)
const selectedServiceIds = ref<string[]>([])
const servicesSaving = ref(false)
const servicesError = ref('')
const showOrdinaryStatusModal = ref(false)
const ordinaryStatusTarget = ref<TaskStatus | null>(null)
const ordinaryStatusReason = ref('')
const ordinaryStatusWorkDone = ref('')
const ordinaryStatusSaving = ref(false)
const ordinaryStatusError = ref('')
const ordinaryActionSaving = ref(false)
const loading = ref(false)
const error = ref('')
const scanning = ref(false)
const now = ref(Date.now())
let clock: number | undefined

const isEngineer = computed(() => auth.role === 'engineer')
const isImported = computed(
  () =>
    Boolean(
      task.value &&
        !task.value.order_id &&
        (Boolean(task.value.external_id) || !task.value.task_type_id),
    ),
)
const isOrderCompleted = computed(() => task.value?.order_status === 'completed')
const hasOpenReturn = computed(() =>
  (task.value?.returns ?? []).some((item) => !item.final),
)
const statusMeta = computed(() => (task.value ? TASK_STATUS_META[task.value.status] : null))
const refillActive = computed(
  () => Boolean(task.value?.refill_started_at) && !task.value?.refill_finished_at,
)
const workRunning = computed(
  () => task.value?.status === 'in_progress' && Boolean(task.value?.work_started_at),
)
const refillRunning = computed(
  () => task.value?.status === 'in_progress' && refillActive.value,
)
const workSeconds = computed(() => {
  const current = task.value
  if (!current?.work_started_at) return 0
  const end =
    current.status === 'done'
      ? current.completed_at
      : current.status === 'postponed'
        ? current.work_stopped_at
        : null
  return Math.max(
    0,
    elapsedSeconds(current.work_started_at, end) - (current.work_paused_seconds ?? 0),
  )
})
const workTimerLabel = computed(() => {
  const current = task.value
  if (!current?.work_started_at) return 'не запущен'
  if (current.status === 'done') return 'завершён'
  if (current.status === 'postponed') return 'на паузе'
  return workRunning.value ? 'идёт' : 'не запущен'
})
const refillSeconds = computed(() => {
  const current = task.value
  if (!current?.refill_started_at) return 0
  return elapsedSeconds(current.refill_started_at, current.refill_finished_at)
})
const showReadOnlyNotice = computed(
  () =>
    isEngineer.value &&
    !isImported.value &&
    isOrderCompleted.value &&
    !hasOpenReturn.value,
)
const showProcessNotes = computed(
  () => task.value?.status !== 'done' && (showReadOnlyNotice.value || isImported.value),
)
const canRunActions = computed(() => {
  const current = task.value
  if (!current || isImported.value) return false
  if (current.status === 'done' || current.status === 'refused') return false
  if (isOrderCompleted.value) {
    if (!hasOpenReturn.value) return false
    if (current.status !== 'returned' && current.status !== 'in_progress') return false
  }
  if (isEngineer.value && current.engineer_id && auth.user?.id !== current.engineer_id) {
    return false
  }
  return true
})
const canStartTask = computed(() => {
  const current = task.value
  if (!current) return false
  return isEngineer.value || Boolean(current.engineer_id)
})
const ORDINARY_TASK_TRANSITIONS: Record<TaskStatus, TaskStatus[]> = {
  created: ['in_progress', 'postponed'],
  postponed: ['in_progress'],
  in_progress: ['postponed', 'done'],
  done: [],
  refused: [],
  returned: ['in_progress'],
}
interface OrdinaryStatusAction {
  status: TaskStatus
  label: string
}
const ordinaryStatusActions = computed<OrdinaryStatusAction[]>(() => {
  const current = task.value
  if (!current || !isOrdinaryTask.value || !canRunActions.value) return []
  const transitions = ORDINARY_TASK_TRANSITIONS[current.status] ?? []
  if (isEngineer.value && current.engineer_id !== auth.user?.id) {
    if (
      !current.engineer_id &&
      (!current.order_id || current.order_status === 'formed') &&
      transitions.includes('in_progress')
    ) {
      return [{ status: 'in_progress', label: 'Взять в работу' }]
    }
    return []
  }
  const targets = transitions
    .filter((target) => {
      if (target === 'in_progress' && !current.engineer_id) return false
      return true
    })
    .sort((left, right) => Number(left === 'postponed') - Number(right === 'postponed'))
  return targets.map((target) => ({
      status: target,
      label:
        target === 'in_progress'
          ? current.status === 'returned'
            ? 'Вернуть в работу'
            : 'Взять в работу'
          : target === 'postponed'
            ? 'Отложить'
            : target === 'done'
              ? 'Закончить'
              : TASK_STATUS_META[target].label,
    }))
})
const canEditDescription = computed(
  () =>
    Boolean(task.value) &&
    isOrdinaryTask.value &&
    canRunActions.value &&
    !(isEngineer.value && !task.value?.engineer_id),
)
const ordinaryServiceOptions = computed(() =>
  (taskType.value?.services ?? [])
    .filter((item) => Boolean(item.group_id))
    .map((item) => ({
      value: item.id,
      label: item.service?.name ?? 'Услуга',
    })),
)
const canEditOrdinaryServices = computed(() => {
  const current = task.value
  if (!current || !isOrdinaryTask.value || isImported.value || !canRunActions.value) {
    return false
  }
  if (current.status === 'done' || current.status === 'returned') return false
  return !isEngineer.value || current.engineer_id === auth.user?.id
})
const ordinaryStatusTitle = computed(() => {
  if (ordinaryStatusTarget.value === 'postponed') return 'Отложить задачу'
  if (ordinaryStatusTarget.value === 'done') return 'Выполнить задачу'
  return 'Статус задачи'
})
const ordinaryStatusCanSubmit = computed(() => {
  if (ordinaryStatusTarget.value === 'done') {
    return ordinaryStatusWorkDone.value.trim().length > 0
  }
  return ordinaryStatusReason.value.trim().length > 0
})
const equipmentBarcode = computed(
  () =>
    task.value?.equipment.find((item) => Boolean(item.equipment_barcode))?.equipment_barcode ??
    '',
)
const workAction = computed<{ label: string; barcode: string; disabled: boolean } | null>(() => {
  const current = task.value
  if (!current || !canRunActions.value) return null
  if (current.status === 'in_progress') {
    return {
      label: 'Завершить задачу',
      barcode: equipmentBarcode.value,
      disabled: refillActive.value || !equipmentBarcode.value,
    }
  }
  if (
    current.status === 'created' ||
    current.status === 'postponed' ||
    current.status === 'returned'
  ) {
    if (!canStartTask.value) return null
    return {
      label:
        current.status === 'returned'
          ? 'Вернуть в работу'
          : !current.engineer_id && isEngineer.value
            ? 'Взять в работу'
            : 'Начать работу',
      barcode: equipmentBarcode.value,
      disabled: !equipmentBarcode.value,
    }
  }
  return null
})
const hasRefillService = computed(() =>
  (taskType.value?.services ?? []).some(
    (item) => Boolean(item.group_id) && item.service?.slug === 'cartridge-refill',
  ),
)
const tonerGroup = computed(() => productGroups.value.find((group) => isTonerGroup(group)))
const canToggleComponents = computed(() => {
  const status = task.value?.status
  if (!canRunActions.value || !status) return false
  if (isOrdinaryTask.value) {
    return status === 'created' || status === 'postponed' || status === 'in_progress'
  }
  return status === 'in_progress'
})
const refillAction = computed<{ label: string } | null>(() => {
  if (
    isOrdinaryTask.value ||
    !canRunActions.value ||
    task.value?.status !== 'in_progress' ||
    !hasRefillService.value ||
    !tonerGroup.value
  ) {
    return null
  }
  return { label: refillActive.value ? 'Завершить заправку' : 'Начать заправку' }
})
const PRODUCT_LABELS: Record<string, string> = {
  chip: 'Чип',
  toner: 'Тонер',
  drum: 'Барабан',
  photoreceptor: 'Фотовал',
  roller: 'Ролик заряда',
  blade: 'Ракель',
  doctor_blade: 'Дозирующее лезвие',
  magnetic_shaft: 'Магнитный вал',
}
const productGroups = computed(() =>
  [...(taskType.value?.products ?? [])]
    .filter((group) => group.product_type?.code !== 'cartridge')
    .sort((left, right) => left.sort_order - right.sort_order),
)
const visibleProductGroups = computed(() => {
  const groups = productGroups.value
  if (!catalogLoaded.value) return groups
  return groups.filter(
    (group) =>
      Boolean(productForGroup(group)) ||
      productCatalog.value.some(
        (product) => product.product_type_id === group.product_type_id && Boolean(product.barcode),
      ),
  )
})
const visibleProductGroupsCount = computed(() => visibleProductGroups.value.length)
const filledVisibleSlotCount = computed(
  () => visibleProductGroups.value.filter((group) => slotFilled(group)).length,
)
const pickerOptions = computed(() => {
  const typeID = pickerGroup.value?.product_type_id
  return productCatalog.value
    .filter((product) => product.product_type_id === typeID && product.barcode)
    .map((product) => ({
      value: product.id,
      label: `${product.name}${product.barcode ? ` · ${product.barcode}` : ''}`,
    }))
})

function isTonerGroup(group: TaskTypeProduct): boolean {
  return group.product_type?.code === 'toner'
}

function productForGroup(group: TaskTypeProduct): TaskProductItem | undefined {
  return task.value?.products.find(
    (item) =>
      item.task_type_product_id === group.id ||
      (item.product_type_id != null && item.product_type_id === group.product_type_id),
  )
}

function groupLabel(group: TaskTypeProduct): string {
  const code = group.product_type?.code
  return (code && PRODUCT_LABELS[code]) || group.product_type?.name || 'Комплектующая'
}

function slotFilled(group: TaskTypeProduct): boolean {
  if (productForGroup(group)) return true
  return isTonerGroup(group) && Boolean(task.value?.refill_started_at)
}

function slotRunning(group: TaskTypeProduct): boolean {
  return isTonerGroup(group) && refillActive.value
}

function slotCaption(group: TaskTypeProduct): string {
  const product = productForGroup(group)
  if (product) {
    return product.quantity > 1
      ? `${product.product_name} × ${product.quantity}`
      : product.product_name
  }
  if (isTonerGroup(group) && task.value?.refill_started_at) {
    return refillActive.value ? 'Заправка идёт' : 'Заправка завершена'
  }
  return 'Не установлено'
}

async function ensureCatalog(): Promise<Product[]> {
  if (catalogLoaded.value) return productCatalog.value
  if (!catalogPromise) {
    catalogLoading.value = true
    catalogPromise = (async () => {
      const items: Product[] = []
      let page = 1
      for (;;) {
        const data = await productsApi.list({ page, limit: 100 })
        items.push(...data.items)
        if (data.items.length === 0 || items.length >= data.total) break
        page += 1
      }
      productCatalog.value = items
      catalogLoaded.value = true
      return items
    })().finally(() => {
      catalogPromise = null
      catalogLoading.value = false
    })
  }
  return catalogPromise
}

function elapsedSeconds(start: string, end?: string | null): number {
  const startMs = new Date(start).getTime()
  if (!Number.isFinite(startMs)) return 0
  const endMs = end ? new Date(end).getTime() : now.value
  if (!Number.isFinite(endMs)) return 0
  return Math.max(0, Math.floor((endMs - startMs) / 1000))
}

function formatDuration(totalSeconds: number): string {
  const hours = Math.floor(totalSeconds / 3600)
  const minutes = Math.floor((totalSeconds % 3600) / 60)
  const seconds = totalSeconds % 60
  return [hours, minutes, seconds]
    .map((part) => String(part).padStart(2, '0'))
    .join(':')
}

async function load(silent = false): Promise<void> {
  if (!silent) {
    loading.value = true
    error.value = ''
  }
  try {
    const loaded = await tasksApi.get(taskId.value)
    task.value = loaded
    error.value = ''
    if (!silent || !taskType.value || taskType.value.id !== loaded.task_type_id) {
      taskType.value = null
      if (loaded.task_type_id) {
        try {
          taskType.value = await taskTypesApi.get(loaded.task_type_id)
        } catch {
          taskType.value = null
        }
      }
    }
    if (taskType.value?.products.some((group) => group.product_type?.code !== 'cartridge')) {
      void ensureCatalog().catch(() => undefined)
    }
    try {
      history.value = await tasksApi.events(loaded.id)
    } catch {
      if (!silent) history.value = []
    }
  } catch (caught) {
    if (!silent) {
      task.value = null
      error.value = errorText(caught, 'Не удалось загрузить задачу')
    }
  } finally {
    if (!silent) loading.value = false
  }
}

async function processScan(rawCode: string): Promise<boolean> {
  const code = rawCode.trim()
  if (!code || !task.value || scanning.value) return false
  scanning.value = true
  try {
    const result = await tasksApi.scan(task.value.id, code)
    task.value = result.task
    message.success(result.message)
    if (result.action === 'task_completed') {
      closeTaskPage()
      return true
    }
    await loadHistory()
    return true
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось обработать штрихкод'))
    return false
  } finally {
    scanning.value = false
  }
}

function runWorkAction(): void {
  const action = workAction.value
  if (!action || action.disabled) return
  void processScan(action.barcode)
}

async function runRefillAction(): Promise<void> {
  const group = tonerGroup.value
  if (!group) return
  try {
    const products = await ensureCatalog()
    const product = products.find(
      (item) => item.product_type_id === group.product_type_id && item.barcode,
    )
    if (!product) {
      message.error('В справочнике нет тонера для заправки')
      return
    }
    await processScan(product.barcode)
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось загрузить тонер'))
  }
}

async function openProductPicker(group: TaskTypeProduct): Promise<void> {
  pickerGroup.value = group
  selectedProductId.value = ''
  pickerError.value = ''
  showProductPicker.value = true
  try {
    await ensureCatalog()
  } catch (caught) {
    pickerError.value = errorText(caught, 'Не удалось загрузить комплектующие')
  }
}

async function installSelectedProduct(): Promise<void> {
  const product = productCatalog.value.find((item) => item.id === selectedProductId.value)
  if (!product?.barcode) {
    pickerError.value = 'Выберите комплектующую'
    return
  }
  if (await processScan(product.barcode)) {
    showProductPicker.value = false
  }
}

async function removeGroupProduct(group: TaskTypeProduct): Promise<void> {
  const item = productForGroup(group)
  if (!item) return
  try {
    const products = await ensureCatalog()
    let product = products.find((entry) => entry.id === item.product_id)
    if (!product) product = await productsApi.get(item.product_id)
    if (!product.barcode) {
      message.error('У товара не указан штрихкод')
      return
    }
    await processScan(product.barcode)
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось загрузить товар'))
  }
}

function openDescriptionModal(): void {
  descriptionDraft.value = task.value?.client_comment ?? ''
  descriptionError.value = ''
  showDescriptionModal.value = true
}

async function saveDescription(): Promise<void> {
  const current = task.value
  if (!current) return
  const description = descriptionDraft.value.trim()
  if (!description) {
    descriptionError.value = 'Укажите описание задачи'
    return
  }
  descriptionSaving.value = true
  descriptionError.value = ''
  try {
    task.value = await tasksApi.update(current.id, { comment: description })
    showDescriptionModal.value = false
    message.success('Описание задачи сохранено')
  } catch (caught) {
    descriptionError.value = errorText(caught, 'Не удалось сохранить описание')
  } finally {
    descriptionSaving.value = false
  }
}

function openServicesModal(): void {
  selectedServiceIds.value = (task.value?.services ?? [])
    .map((item) => item.task_type_service_id)
    .filter((id): id is string => Boolean(id))
  servicesError.value = ''
  showServicesModal.value = true
}

async function saveServices(): Promise<void> {
  const current = task.value
  if (!current) return
  const templates = taskType.value?.services ?? []
  const services: { task_type_service_id: string; service_id: string }[] = []
  for (const serviceId of selectedServiceIds.value) {
    const template = templates.find((item) => item.id === serviceId)
    if (!template) {
      servicesError.value = 'Выбрана недоступная услуга'
      return
    }
    services.push({ task_type_service_id: template.id, service_id: template.service_id })
  }
  servicesSaving.value = true
  servicesError.value = ''
  try {
    task.value = await tasksApi.updateComposition(current.id, { services })
    showServicesModal.value = false
    await loadHistory()
    message.success('Услуги задачи сохранены')
  } catch (caught) {
    servicesError.value = errorText(caught, 'Не удалось сохранить услуги')
  } finally {
    servicesSaving.value = false
  }
}

async function handleOrdinaryStatusAction(target: TaskStatus): Promise<void> {
  const current = task.value
  if (!current || ordinaryActionSaving.value) return
  if (target === 'in_progress') {
    ordinaryActionSaving.value = true
    try {
      const updated =
        isEngineer.value && !current.engineer_id
          ? await tasksApi.claim(current.id)
          : await tasksApi.update(current.id, { status: target })
      task.value = updated
      message.success(
        current.status === 'returned' ? 'Задача возвращена в работу' : 'Задача взята в работу',
      )
      await loadHistory()
    } catch (caught) {
      message.error(errorText(caught, 'Не удалось изменить статус задачи'))
    } finally {
      ordinaryActionSaving.value = false
    }
    return
  }
  ordinaryStatusTarget.value = target
  ordinaryStatusReason.value = ''
  ordinaryStatusWorkDone.value = ''
  ordinaryStatusError.value = ''
  showOrdinaryStatusModal.value = true
}

async function submitOrdinaryStatus(): Promise<void> {
  const current = task.value
  const target = ordinaryStatusTarget.value
  if (!current || !target) return
  const reason = ordinaryStatusReason.value.trim()
  const workDone = ordinaryStatusWorkDone.value.trim()
  if (target === 'postponed' && !reason) {
    ordinaryStatusError.value = 'Укажите причину, по которой задача отложена'
    return
  }
  if (target === 'done' && !workDone) {
    ordinaryStatusError.value = 'Опишите, что сделано по задаче'
    return
  }
  ordinaryStatusSaving.value = true
  ordinaryStatusError.value = ''
  try {
    const updated = await tasksApi.update(current.id, {
      status: target,
      ...(target === 'postponed' ? { postpone_reason: reason } : {}),
      ...(target === 'done' ? { work_done: workDone } : {}),
    })
    task.value = updated
    showOrdinaryStatusModal.value = false
    message.success(`Статус задачи: ${TASK_STATUS_META[target].label}`)
    if (target === 'done') {
      closeTaskPage()
      return
    }
    await loadHistory()
  } catch (caught) {
    ordinaryStatusError.value = errorText(caught, 'Не удалось изменить статус задачи')
  } finally {
    ordinaryStatusSaving.value = false
  }
}

async function loadHistory(): Promise<void> {
  try {
    history.value = await tasksApi.events(taskId.value)
  } catch {
    // История не должна блокировать основную работу с задачей.
  }
}

function closeTaskPage(): void {
  const back = (router.options.history.state as { back?: string | null }).back
  if (back) {
    router.back()
    return
  }
  void router.push({ name: 'tasks' })
}

useBarcodeContext({
  id: 'task-detail.scan',
  routes: ['task-detail'],
  priority: 100,
  isActive: () => isEngineer.value && !isOrdinaryTask.value && !scanning.value,
  handle: (code) => {
    if (!isEngineer.value || isOrdinaryTask.value) return false
    void processScan(code)
    return true
  },
})

onMounted(() => {
  clock = window.setInterval(() => {
    now.value = Date.now()
  }, 1000)
  void load()
})

const hasOpenTaskDialog = computed(() =>
  Boolean(
    loading.value ||
      scanning.value ||
      showProductPicker.value ||
      showDescriptionModal.value ||
      showServicesModal.value ||
      showOrdinaryStatusModal.value ||
      descriptionSaving.value ||
      servicesSaving.value ||
      ordinaryStatusSaving.value ||
      ordinaryActionSaving.value,
  ),
)

useAutoRefresh(() => load(true), {
  interval: 3000,
  enabled: () => !hasOpenTaskDialog.value,
})

onUnmounted(() => {
  if (clock) window.clearInterval(clock)
})

watch(taskId, (value) => {
  if (value) void load()
})
</script>

<template>
  <div>
    <PageHeader
      :title="task ? task.task_type_name : 'Задача'"
      :description="isImported ? 'Импортированная задача' : ''"
    >
      <template #actions>
        <AppBadge v-if="statusMeta" :tone="statusMeta.tone">{{ statusMeta.label }}</AppBadge>
        <AppButton to="/tasks" variant="ghost">
          <template #icon><AppIcon name="arrow-left" class="size-4" /></template>
          К задачам
        </AppButton>
      </template>
    </PageHeader>

    <div v-if="loading" class="py-16 text-center text-sm text-slate-500">
      Загрузка задачи…
    </div>

    <div
      v-else-if="!task"
      class="rounded-xl border border-red-200 bg-red-50 px-5 py-6 text-sm text-red-700"
    >
      {{ error || 'Задача не найдена' }}
      <AppButton variant="secondary" class="mt-3" @click="load">Повторить</AppButton>
    </div>

    <div v-else class="space-y-4">
      <section class="rounded-2xl border border-slate-200 bg-white px-4 py-3">
        <p class="mb-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">
          Сведения
        </p>
        <dl class="grid gap-x-6 gap-y-2 text-xs sm:grid-cols-2 lg:grid-cols-4">
          <div v-if="task.order_id">
            <dt class="text-slate-400">Заказ</dt>
            <dd class="mt-0.5 font-medium text-slate-800">
              <RouterLink class="text-brand-700 hover:underline" :to="`/orders/${task.order_id}`">
                {{ shortId(task.order_id) }}
              </RouterLink>
            </dd>
          </div>
          <div>
            <dt class="text-slate-400">Инженер</dt>
            <dd class="mt-0.5 text-slate-800">
              {{ task.engineer ? formatPersonName(task.engineer) : 'Не назначен' }}
            </dd>
          </div>
          <div>
            <dt class="text-slate-400">Создана</dt>
            <dd class="mt-0.5 text-slate-800">{{ formatDateTime(task.created_at) }}</dd>
          </div>
          <div>
            <dt class="text-slate-400">Оборудование</dt>
            <dd v-if="task.equipment.length" class="mt-0.5 space-y-0.5 text-slate-800">
              <div
                v-for="item in task.equipment"
                :key="item.id"
                class="flex flex-wrap items-baseline gap-x-2"
              >
                <span>{{ item.equipment_name || item.equipment_barcode }}</span>
                <span
                  v-if="item.equipment_barcode && item.equipment_barcode !== item.equipment_name"
                  class="font-mono text-[11px] text-slate-400"
                >
                  {{ item.equipment_barcode }}
                </span>
              </div>
            </dd>
            <dd v-else class="mt-0.5 text-slate-400">—</dd>
          </div>
          <div v-if="task.services.length || isOrdinaryTask" class="sm:col-span-2 lg:col-span-4">
            <dt class="flex flex-wrap items-center gap-2 text-slate-400">
              <span>Услуги</span>
              <AppButton
                v-if="canEditOrdinaryServices"
                size="sm"
                variant="ghost"
                @click="openServicesModal"
              >
                {{ task.services.length ? 'Изменить' : 'Добавить' }}
              </AppButton>
            </dt>
            <dd v-if="task.services.length" class="mt-0.5 flex flex-wrap gap-1.5">
              <AppBadge v-for="service in task.services" :key="service.id" tone="info">
                {{ service.service_name }}
                <template v-if="service.quantity > 1"> × {{ service.quantity }}</template>
              </AppBadge>
            </dd>
            <dd v-else class="mt-0.5 text-slate-400">—</dd>
          </div>
          <div v-if="isOrdinaryTask" class="sm:col-span-2 lg:col-span-4">
            <dt class="flex flex-wrap items-center gap-2 text-slate-400">
              <span>Описание задачи</span>
              <AppButton
                v-if="canEditDescription"
                size="sm"
                variant="ghost"
                @click="openDescriptionModal"
              >
                Изменить
              </AppButton>
            </dt>
            <dd class="mt-0.5 whitespace-pre-line text-slate-800">
              {{ task.client_comment || 'Описание не указано.' }}
            </dd>
          </div>
          <div v-if="task.work_done" class="sm:col-span-2 lg:col-span-4">
            <dt class="text-slate-400">Что сделано</dt>
            <dd class="mt-0.5 text-slate-800">{{ task.work_done }}</dd>
          </div>
        </dl>
      </section>

      <div class="grid gap-3" :class="isOrdinaryTask ? '' : 'sm:grid-cols-2'">
        <section class="rounded-2xl border border-slate-200 bg-white p-4">
          <div class="flex items-center justify-between gap-2 text-sm">
            <span class="flex items-center gap-2 text-slate-500">
              <AppIcon name="clock" class="size-4" />
              Таймер работы
            </span>
            <span
              class="text-xs font-medium"
              :class="
                workRunning
                  ? 'text-emerald-600'
                  : task.status === 'postponed' && task.work_started_at
                    ? 'text-amber-600'
                    : 'text-slate-400'
              "
            >
              {{ workTimerLabel }}
            </span>
          </div>
          <p class="mt-2 font-mono text-3xl font-semibold tabular-nums text-slate-900">
            {{ formatDuration(workSeconds) }}
          </p>
          <AppButton
            v-if="!isOrdinaryTask && workAction"
            class="mt-3"
            size="lg"
            variant="secondary"
            block
            :disabled="scanning || workAction.disabled"
            @click="runWorkAction"
          >
            {{ workAction.label }}
          </AppButton>
          <div
            v-if="isOrdinaryTask && ordinaryStatusActions.length"
            class="mt-3 flex flex-col gap-2"
          >
            <AppButton
              v-for="action in ordinaryStatusActions"
              :key="action.status"
              size="lg"
              :variant="action.status === 'postponed' ? 'secondary' : 'primary'"
              block
              :loading="ordinaryActionSaving && action.status === 'in_progress'"
              :disabled="ordinaryActionSaving"
              @click="handleOrdinaryStatusAction(action.status)"
            >
              {{ action.label }}
            </AppButton>
          </div>
        </section>

        <section
          v-if="!isOrdinaryTask"
          class="rounded-2xl border border-slate-200 bg-white p-4"
        >
          <div class="flex items-center justify-between gap-2 text-sm">
            <span class="flex items-center gap-2 text-slate-500">
              <AppIcon name="clock" class="size-4" />
              Таймер заправки
            </span>
            <span
              class="text-xs font-medium"
              :class="refillRunning ? 'text-emerald-600' : 'text-slate-400'"
            >
              {{
                refillRunning
                  ? 'идёт'
                  : task.refill_started_at && task.refill_finished_at
                    ? 'завершён'
                    : 'не запущен'
              }}
            </span>
          </div>
          <p class="mt-2 font-mono text-3xl font-semibold tabular-nums text-slate-900">
            {{ formatDuration(refillSeconds) }}
          </p>
          <AppButton
            v-if="refillAction"
            class="mt-3"
            size="lg"
            variant="secondary"
            block
            :disabled="scanning"
            @click="runRefillAction"
          >
            {{ refillAction.label }}
          </AppButton>
        </section>
      </div>

      <div class="space-y-4">
        <section
          v-if="showProcessNotes"
          class="rounded-2xl border border-slate-200 bg-white p-5"
        >
          <p
            v-if="showReadOnlyNotice"
            class="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800"
          >
            Заказ завершён — задача доступна только для просмотра.
          </p>

          <p
            v-if="isImported"
            class="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800"
          >
            Импортированная задача доступна только для просмотра.
          </p>
        </section>

        <section
          v-if="isOrdinaryTask ? task.products.length > 0 : visibleProductGroups.length || task.products.length"
          class="rounded-2xl border border-slate-200 bg-white p-5"
        >
          <div class="flex items-center justify-between gap-3">
            <h3 class="text-sm font-semibold text-slate-900">
              {{ isOrdinaryTask ? 'Товары' : 'Комплектующие' }}
            </h3>
            <span v-if="!isOrdinaryTask" class="text-xs text-slate-400">
              {{
                visibleProductGroups.length
                  ? `${filledVisibleSlotCount} / ${visibleProductGroupsCount}`
                  : task.products.length
              }}
            </span>
          </div>
          <div
            v-if="!isOrdinaryTask && visibleProductGroups.length"
            class="mt-3 grid grid-cols-2 gap-2 sm:grid-cols-3 xl:grid-cols-4 2xl:grid-cols-5"
          >
            <ComponentSlot
              v-for="group in visibleProductGroups"
              :key="group.id"
              :code="group.product_type?.code"
              :label="groupLabel(group)"
              :caption="slotCaption(group)"
              :filled="slotFilled(group)"
              :running="slotRunning(group)"
              :show-action="canToggleComponents && group.product_type?.code !== 'toner'"
            >
              <template #action>
                <AppButton
                  v-if="productForGroup(group)"
                  size="sm"
                  variant="secondary"
                  block
                  :disabled="scanning"
                  @click="removeGroupProduct(group)"
                >
                  Снять
                </AppButton>
                <AppButton
                  v-else
                  size="sm"
                  variant="secondary"
                  block
                  :disabled="scanning"
                  @click="openProductPicker(group)"
                >
                  Установить
                </AppButton>
              </template>
            </ComponentSlot>
          </div>
          <div v-else-if="task.products.length" class="mt-3 grid gap-2 sm:grid-cols-2">
            <div
              v-for="product in task.products"
              :key="product.id"
              class="flex items-center justify-between gap-2 rounded-xl border border-slate-200 px-3 py-2 text-sm"
            >
              <span class="text-slate-700">{{ product.product_name }}</span>
              <span class="text-xs text-slate-400">× {{ product.quantity }}</span>
            </div>
          </div>
          <p v-else class="mt-2 text-sm text-slate-500">
            Комплектующие не предусмотрены.
          </p>
        </section>

        <section
          v-if="history.length"
          class="rounded-2xl border border-slate-200 bg-white p-5"
        >
          <h3 class="text-sm font-semibold text-slate-900">История</h3>
          <ol class="mt-4 space-y-4">
            <li v-for="item in history" :key="item.id" class="flex gap-3">
              <span class="mt-1.5 size-1.5 shrink-0 rounded-full bg-slate-300"></span>
              <div class="min-w-0">
                <p class="text-xs text-slate-700">{{ item.message }}</p>
                <p class="mt-0.5 text-[11px] text-slate-400">
                  {{ formatDateTime(item.created_at) }}
                  <template v-if="item.actor_name"> · {{ item.actor_name }}</template>
                </p>
              </div>
            </li>
          </ol>
        </section>
      </div>
    </div>

    <AppModal
      v-if="showProductPicker && pickerGroup"
      title="Установить комплектующую"
      :description="groupLabel(pickerGroup)"
      @close="showProductPicker = false"
    >
      <div class="space-y-3">
        <label class="mb-1.5 block text-sm font-medium text-slate-700">Комплектующая</label>
        <a-select
          v-model:value="selectedProductId"
          :options="pickerOptions"
          :loading="catalogLoading"
          placeholder="Выберите комплектующую"
          show-search
          option-filter-prop="label"
          class="w-full"
        />
        <p
          v-if="catalogLoaded && !catalogLoading && pickerOptions.length === 0"
          class="text-sm text-slate-500"
        >
          В справочнике нет комплектующих этого типа.
        </p>
        <p v-if="pickerError" class="text-sm text-red-600">{{ pickerError }}</p>
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showProductPicker = false">Отмена</AppButton>
        <AppButton
          :loading="scanning"
          :disabled="!selectedProductId || scanning"
          @click="installSelectedProduct"
        >
          Установить
        </AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showDescriptionModal"
      title="Описание задачи"
      description="Что нужно сделать по этой задаче."
      @close="showDescriptionModal = false"
    >
      <div class="space-y-3">
        <AppTextarea
          v-model="descriptionDraft"
          label="Описание"
          :rows="6"
          :maxlength="2000"
          placeholder="Опишите задачу"
        />
        <p v-if="descriptionError" class="text-sm text-red-600">{{ descriptionError }}</p>
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showDescriptionModal = false">Отмена</AppButton>
        <AppButton :loading="descriptionSaving" @click="saveDescription">Сохранить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showServicesModal"
      title="Услуги задачи"
      description="Выберите услуги, которые относятся к этой задаче."
      @close="showServicesModal = false"
    >
      <div v-if="ordinaryServiceOptions.length" class="space-y-3">
        <label class="block text-sm font-medium text-slate-700">Услуги</label>
        <a-select
          v-model:value="selectedServiceIds"
          :options="ordinaryServiceOptions"
          mode="multiple"
          size="large"
          allow-clear
          placeholder="Выберите услуги"
          class="w-full"
        />
      </div>
      <p v-else class="text-sm text-slate-500">
        В типе задачи пока нет доступных услуг.
      </p>
      <p v-if="servicesError" class="mt-3 text-sm text-red-600">{{ servicesError }}</p>
      <template #footer>
        <AppButton variant="secondary" @click="showServicesModal = false">Отмена</AppButton>
        <AppButton
          :loading="servicesSaving"
          :disabled="ordinaryServiceOptions.length === 0 || servicesSaving"
          @click="saveServices"
        >
          Сохранить
        </AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showOrdinaryStatusModal && ordinaryStatusTarget"
      :title="ordinaryStatusTitle"
      @close="showOrdinaryStatusModal = false"
    >
      <div class="space-y-3">
        <AppTextarea
          v-if="ordinaryStatusTarget === 'postponed'"
          v-model="ordinaryStatusReason"
          label="Причина откладывания"
          :rows="3"
          :maxlength="2000"
          placeholder="Укажите причину"
        />
        <AppTextarea
          v-else-if="ordinaryStatusTarget === 'done'"
          v-model="ordinaryStatusWorkDone"
          label="Что сделано"
          :rows="4"
          :maxlength="2000"
          placeholder="Опишите результат работы"
        />
        <p v-if="ordinaryStatusError" class="text-sm text-red-600">{{ ordinaryStatusError }}</p>
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showOrdinaryStatusModal = false">Отмена</AppButton>
        <AppButton
          :loading="ordinaryStatusSaving"
          :disabled="!ordinaryStatusCanSubmit || ordinaryStatusSaving"
          @click="submitOrdinaryStatus"
        >
          Сохранить
        </AppButton>
      </template>
    </AppModal>
  </div>
</template>
