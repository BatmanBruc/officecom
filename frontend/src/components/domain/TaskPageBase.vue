<script setup lang="ts">
import { message } from 'antdv-next'
import { computed, nextTick, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { clientEquipmentApi } from '@/api/clientEquipment'
import { productsApi } from '@/api/products'
import { listAllActiveServices } from '@/api/services'
import { tasksApi } from '@/api/tasks'
import { taskTypesApi } from '@/api/taskTypes'
import AttachmentPanel from '@/components/domain/AttachmentPanel.vue'
import TaskFreeServicesField from '@/components/domain/TaskFreeServicesField.vue'
import TaskFieldInputs from '@/components/domain/TaskFieldInputs.vue'
import TaskTypeForm from '@/components/domain/TaskTypeForm.vue'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import AppTextarea from '@/components/ui/AppTextarea.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { useAutoRefresh } from '@/composables/autoRefresh'
import { useBarcodeContext } from '@/composables/barcodeContext'
import { TASK_STATUS_META } from '@/constants/orders'
import { useAuthStore } from '@/stores/auth'
import type {
  OrderTask,
  OrderTaskPayload,
  Product,
  Service,
  TaskEquipment,
  TaskHistoryItem,
  TaskType,
  TaskTypeProduct,
  TaskStatus,
} from '@/types'
import { errorText, showErrors } from '@/utils/errors'
import { formatDateTime, formatPersonName, shortId } from '@/utils/format'
import { optionsToValues, serviceOptionSummary } from '@/utils/serviceOptions'
import {
  activeTaskFields,
  cashRegisterWorkflowRows,
  initTaskFieldValues,
  taskFieldDisplayValue,
  validateTaskFieldValuesAll,
} from '@/utils/taskFields'

const props = defineProps<{
  kind: 'ordinary' | 'cartridge' | 'cash_register' | 'other'
  initialTask?: OrderTask | null
}>()

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const taskId = computed(() => String((route.params as { id?: string }).id ?? ''))
const task = ref<OrderTask | null>(props.initialTask ?? null)
const taskType = ref<TaskType | null>(null)
const isOrdinaryTask = computed(() => props.kind === 'ordinary')
const isCartridgeTask = computed(() => props.kind === 'cartridge')
const isCashRegisterTask = computed(
  () =>
    props.kind === 'cash_register' ||
    taskType.value?.code === 'cash_register_registration',
)
const history = ref<TaskHistoryItem[]>([])
const productCatalog = ref<Product[]>([])
const catalogLoaded = ref(false)
let catalogPromise: Promise<Product[]> | null = null
const showDescriptionModal = ref(false)
const descriptionDraft = ref('')
const descriptionSaving = ref(false)
const showServicesModal = ref(false)
const completionServiceQuantities = ref<Record<string, number>>({})
const completionProductQuantities = ref<Record<string, number>>({})
const selectedServiceIds = ref<string[]>([])
const selectedFreeServiceIds = ref<string[]>([])
const catalogServices = ref<Service[]>([])
const catalogServicesLoading = ref(false)
const servicesSaving = ref(false)
const showTaskProductModal = ref(false)
const taskProductSaving = ref(false)
const taskProductForm = reactive({ productId: '', quantity: 1 })
const showOrdinaryStatusModal = ref(false)
const showFieldsModal = ref(false)
const showDetailsModal = ref(false)
const fieldDraft = ref<Record<string, unknown>>({})
const fieldsSaving = ref(false)
const showEditTaskModal = ref(false)
const editTaskPayload = ref<OrderTaskPayload | null>(null)
const editTaskSaving = ref(false)
const showCashRegisterCompletionModal = ref(false)
const cashRegisterNumber = ref('')
const cashRegisterCompletionBarcode = ref('')
const cashRegisterCompletionSaving = ref(false)
const ordinaryStatusTarget = ref<TaskStatus | null>(null)
const ordinaryStatusReason = ref('')
const ordinaryStatusWorkDone = ref('')
const ordinaryStatusSaving = ref(false)
const ordinaryActionSaving = ref(false)
const POSTPONE_DEFAULT_REASON = 'Уточнение у клиента'
const loading = ref(false)
const scanning = ref(false)
const now = ref(Date.now())
const SCAN_START_COOLDOWN_MS = 10_000
const scanCooldownUntil = ref(0)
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
const canEditTaskForm = computed(
  () =>
    Boolean(task.value?.task_type_id) &&
    !isImported.value &&
    canRunActions.value,
)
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
const canPostponeByHotkey = computed(() => {
  const current = task.value
  if (!current || !canRunActions.value) return false
  if (isOrdinaryTask.value) {
    return ordinaryStatusActions.value.some((action) => action.status === 'postponed')
  }
  if (current.status !== 'created' && current.status !== 'in_progress') return false
  return !(isEngineer.value && !current.engineer_id)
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
const serviceGroups = computed(() =>
  (taskType.value?.service_groups ?? []).filter((group) =>
    (taskType.value?.services ?? []).some((item) => item.group_id === group.id),
  ),
)
const freeServiceMode = computed(
  () => Boolean(taskType.value) && (taskType.value?.services.length ?? 0) === 0,
)
const freeServiceOptions = computed(() =>
  catalogServices.value.map((service) => ({ value: service.id, label: service.name })),
)
const serviceFieldLabel = computed(() =>
  serviceGroups.value.length === 1 ? serviceGroups.value[0].name : 'Услуги',
)
const serviceOptionRows = computed(() =>
  (task.value?.services ?? [])
    .filter((item) => (item.options ?? []).length > 0)
    .map((item) => ({
      id: item.id,
      serviceName: item.service_name,
      summary: serviceOptionSummary(item.options ?? []),
    })),
)
const showTaskServices = computed(
  () =>
    Boolean(task.value?.services.length) ||
    (!isOrdinaryTask.value &&
      (serviceGroups.value.length > 0 || freeServiceMode.value)),
)
const canEditOrdinaryServices = computed(() => {
  const current = task.value
  if (!current || !isOrdinaryTask.value || isImported.value || !canRunActions.value) {
    return false
  }
  if (current.status === 'done' || current.status === 'returned') return false
  return !isEngineer.value || current.engineer_id === auth.user?.id
})
const taskFields = computed(() => taskType.value?.fields ?? [])
const taskFieldRows = computed(() =>
  activeTaskFields(taskFields.value).map((field) => ({
    label: field.label,
    value: taskFieldDisplayValue(field, task.value?.attributes?.[field.field_key]),
  })),
)
const workflowRows = computed(() =>
  cashRegisterWorkflowRows(task.value?.attributes?.workflow_steps),
)
const requisiteRows = computed(() => [...taskFieldRows.value, ...workflowRows.value])
const canEditTaskFields = computed(() => {
  const current = task.value
  if (!current || !activeTaskFields(taskFields.value).length || isImported.value) {
    return false
  }
  if (!canRunActions.value) return false
  return !(isEngineer.value && !current.engineer_id)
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
  return true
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
const showRefillTimer = computed(() => isCartridgeTask.value && hasRefillService.value)
const tonerGroup = computed(() => productGroups.value.find((group) => isTonerGroup(group)))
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
const productGroups = computed(() =>
  [...(taskType.value?.products ?? [])]
    .filter((group) => group.product_type?.code !== 'cartridge')
    .sort((left, right) => left.sort_order - right.sort_order),
)
const allowedTaskProducts = computed(() =>
  (taskType.value?.products ?? []).filter((item) => Boolean(item.product_id)),
)
const taskProductOptions = computed(() =>
  allowedTaskProducts.value.map((item) => ({
    value: item.product_id as string,
    label: `${item.product?.name ?? 'Товар'}${item.product?.unit ? ` · ${item.product.unit}` : ''}`,
  })),
)
const showTaskProducts = computed(
  () => (task.value?.products.length ?? 0) > 0 || allowedTaskProducts.value.length > 0,
)
function isTonerGroup(group: TaskTypeProduct): boolean {
  return group.product_type?.code === 'toner'
}

async function ensureCatalog(): Promise<Product[]> {
  if (catalogLoaded.value) return productCatalog.value
  if (!catalogPromise) {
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

async function hydrate(loaded: OrderTask, silent = false): Promise<void> {
  task.value = loaded
  if (loaded.status === 'in_progress' && loaded.work_started_at) {
    const startedAt = new Date(loaded.work_started_at).getTime()
    if (Number.isFinite(startedAt)) {
      scanCooldownUntil.value = Math.max(
        scanCooldownUntil.value,
        startedAt + SCAN_START_COOLDOWN_MS,
      )
    }
  }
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
}

async function load(silent = false): Promise<void> {
  if (!silent) {
    loading.value = true
  }
  try {
    const loaded = await tasksApi.get(taskId.value)
    await hydrate(loaded, silent)
  } catch (caught) {
    if (!silent) {
      task.value = null
      message.error(errorText(caught, 'Не удалось загрузить задачу'))
    }
  } finally {
    if (!silent) loading.value = false
  }
}

function isCashRegisterCompletionCode(code: string): boolean {
  const current = task.value
  if (
    !current ||
    !isCashRegisterTask.value ||
    current.status !== 'in_progress' ||
    refillActive.value
  ) {
    return false
  }
  const normalized = code.trim().toLowerCase()
  return current.equipment.some(
    (item) => (item.equipment_barcode ?? '').trim().toLowerCase() === normalized,
  )
}

function openCashRegisterCompletion(code: string): void {
  if (!task.value) return
  cashRegisterCompletionBarcode.value = code
  cashRegisterNumber.value = String(
    task.value.attributes?.registratsionnyy_nomer ?? '',
  ).trim()
  showCashRegisterCompletionModal.value = true
}

function closeCashRegisterCompletion(): void {
  showCashRegisterCompletionModal.value = false
  cashRegisterCompletionBarcode.value = ''
}

async function submitCashRegisterCompletion(): Promise<void> {
  const current = task.value
  const barcode = cashRegisterCompletionBarcode.value
  const number = cashRegisterNumber.value.trim()
  if (!current || !barcode) return
  if (!number) {
    message.error('Укажите регистрационный номер кассы')
    return
  }
  cashRegisterCompletionSaving.value = true
  try {
    task.value = await tasksApi.update(current.id, {
      attributes: {
        ...(current.attributes ?? {}),
        registratsionnyy_nomer: number,
      },
    })
    showCashRegisterCompletionModal.value = false
    cashRegisterCompletionBarcode.value = ''
    await processScan(barcode, true)
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось сохранить регистрационный номер'))
  } finally {
    cashRegisterCompletionSaving.value = false
  }
}

async function processScan(
  rawCode: string,
  skipCashRegisterPrompt = false,
): Promise<boolean> {
  const code = rawCode.trim()
  if (!code || !task.value || scanning.value) return false
  if (showCashRegisterCompletionModal.value) return false
  if (Date.now() < scanCooldownUntil.value) {
    const seconds = Math.max(1, Math.ceil((scanCooldownUntil.value - Date.now()) / 1000))
    message.info(`Повторное сканирование будет доступно через ${seconds} сек`)
    return false
  }
  if (!skipCashRegisterPrompt && isCashRegisterCompletionCode(code)) {
    openCashRegisterCompletion(code)
    return false
  }
  scanning.value = true
  try {
    const result = await tasksApi.scan(task.value.id, code)
    task.value = result.task
    if (result.action === 'task_started') {
      scanCooldownUntil.value = Date.now() + SCAN_START_COOLDOWN_MS
    }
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

function openDescriptionModal(): void {
  descriptionDraft.value = task.value?.client_comment ?? ''
  showDescriptionModal.value = true
}

async function saveDescription(): Promise<void> {
  const current = task.value
  if (!current) return
  const description = descriptionDraft.value.trim()
  if (!description) {
    message.error('Укажите описание задачи')
    return
  }
  descriptionSaving.value = true
  try {
    task.value = await tasksApi.update(current.id, { comment: description })
    showDescriptionModal.value = false
    message.success('Описание задачи сохранено')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось сохранить описание'))
  } finally {
    descriptionSaving.value = false
  }
}

function openTaskEdit(): void {
  const current = task.value
  if (!current?.task_type_id) return
  editTaskPayload.value = {
    task_type_id: current.task_type_id,
    equipment_ids: current.equipment
      .map((item) => item.client_equipment_id)
      .filter((id): id is number => id != null),
    service_selections: current.services
      .filter((item) => item.task_type_service_id || item.service_id)
      .map((item) =>
        item.task_type_service_id
          ? {
              task_type_service_id: item.task_type_service_id,
              service_id: item.service_id,
              quantity: item.quantity,
              options: optionsToValues(item.options),
            }
          : {
              service_id: item.service_id,
              quantity: item.quantity,
              options: optionsToValues(item.options),
            },
      ),
    product_selections: current.products
      .filter((item) => item.task_type_product_id)
      .map((item) => ({
        task_type_product_id: item.task_type_product_id!,
        product_id: item.product_id,
      })),
    ...(current.engineer_id ? { engineer_id: current.engineer_id } : {}),
    ...(current.client_comment ? { comment: current.client_comment } : {}),
    ...(current.due_date ? { due_date: current.due_date } : {}),
    ...(current.attributes ? { attributes: { ...current.attributes } } : {}),
  }
  showEditTaskModal.value = true
}

function closeTaskEdit(): void {
  showEditTaskModal.value = false
  editTaskPayload.value = null
}

async function saveTaskEdit(value: {
  tasks: { payload: OrderTaskPayload }[]
}): Promise<void> {
  const current = task.value
  const payload = value.tasks[0]?.payload
  if (!current || !payload) return
  editTaskSaving.value = true
  try {
    await tasksApi.updateComposition(current.id, {
      services: payload.service_selections,
      products: payload.product_selections,
    })
    await tasksApi.update(current.id, {
      ...(payload.engineer_id
        ? { engineer_id: payload.engineer_id }
        : { clear_engineer: true }),
      comment: payload.comment ?? '',
      ...(payload.attributes ? { attributes: payload.attributes } : {}),
    })
    closeTaskEdit()
    await load()
    message.success('Задача изменена')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось изменить задачу'))
  } finally {
    editTaskSaving.value = false
  }
}

function openFieldsModal(): void {
  fieldDraft.value = initTaskFieldValues(taskFields.value, task.value?.attributes)
  showFieldsModal.value = true
}

async function saveTaskFields(): Promise<void> {
  const current = task.value
  if (!current) return
  const errors = validateTaskFieldValuesAll(taskFields.value, fieldDraft.value)
  if (errors.length) {
    showErrors(errors)
    return
  }
  fieldsSaving.value = true
  try {
    task.value = await tasksApi.update(current.id, {
      attributes: { ...(current.attributes ?? {}), ...fieldDraft.value },
    })
    showFieldsModal.value = false
    await loadHistory()
    message.success('Реквизиты сохранены')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось сохранить реквизиты'))
  } finally {
    fieldsSaving.value = false
  }
}

function openServicesModal(): void {
  if (freeServiceMode.value) {
    selectedFreeServiceIds.value = (task.value?.services ?? []).map(
      (item) => item.service_id,
    )
    catalogServicesLoading.value = true
    void listAllActiveServices()
      .then((services) => {
        catalogServices.value = services
      })
      .catch(() => {
        message.error('Не удалось загрузить услуги')
      })
      .finally(() => {
        catalogServicesLoading.value = false
      })
  } else {
    selectedServiceIds.value = (task.value?.services ?? [])
      .map((item) => item.task_type_service_id)
      .filter((id): id is string => Boolean(id))
  }
  showServicesModal.value = true
}

function initCompletionServiceQuantities(current: OrderTask): void {
  completionServiceQuantities.value = Object.fromEntries(
    current.services.map((service) => [service.id, service.quantity ?? 1]),
  )
}

function initCompletionProductQuantities(current: OrderTask): void {
  completionProductQuantities.value = Object.fromEntries(
    current.products.map((product) => [product.id, product.quantity ?? 1]),
  )
}

function completionServiceQuantityErrors(): string[] {
  const errors: string[] = []
  for (const service of task.value?.services ?? []) {
    const quantity = completionServiceQuantities.value[service.id]
    if (!Number.isInteger(quantity) || quantity < 0) {
      errors.push(`Укажите количество услуги: ${service.service_name}`)
    }
  }
  return errors
}

function completionProductQuantityErrors(): string[] {
  const errors: string[] = []
  for (const product of task.value?.products ?? []) {
    const quantity = completionProductQuantities.value[product.id]
    if (!Number.isInteger(quantity) || quantity < 0) {
      errors.push(`Укажите количество товара: ${product.product_name}`)
    }
  }
  return errors
}

async function saveCompletionServiceQuantities(current: OrderTask): Promise<void> {
  for (const service of current.services) {
    const quantity = completionServiceQuantities.value[service.id]
    if (quantity === service.quantity) continue
    await tasksApi.updateServiceQuantity(current.id, service.id, { quantity })
  }
}

async function saveCompletionProductQuantities(current: OrderTask): Promise<void> {
  for (const product of current.products) {
    const quantity = completionProductQuantities.value[product.id]
    if (quantity === product.quantity) continue
    await tasksApi.updateProductQuantity(current.id, product.id, { quantity })
  }
}

function changeCompletionServiceQuantity(serviceId: string, delta: number): void {
  const current = completionServiceQuantities.value[serviceId] ?? 1
  completionServiceQuantities.value[serviceId] = Math.min(
    100000,
    Math.max(0, current + delta),
  )
}

function changeCompletionProductQuantity(productId: string, delta: number): void {
  const current = completionProductQuantities.value[productId] ?? 1
  completionProductQuantities.value[productId] = Math.min(
    100000,
    Math.max(0, current + delta),
  )
}

async function removeCompletionService(serviceId: string): Promise<void> {
  const current = task.value
  if (!current) return
  try {
    task.value = await tasksApi.removeService(current.id, serviceId)
    delete completionServiceQuantities.value[serviceId]
    await loadHistory()
    message.success('Услуга удалена')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось удалить услугу'))
  }
}

async function removeCompletionProduct(productId: string): Promise<void> {
  const current = task.value
  if (!current) return
  try {
    task.value = await tasksApi.removeProduct(current.id, productId)
    delete completionProductQuantities.value[productId]
    message.success('Товар удалён')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось удалить товар'))
  }
}

function syncCompletionProductQuantities(current: OrderTask, productId?: string): void {
  if (!showOrdinaryStatusModal.value) return
  const next = { ...completionProductQuantities.value }
  for (const product of current.products) {
    if (!(product.id in next) || (productId && product.product_id === productId)) {
      next[product.id] = product.quantity ?? 1
    }
  }
  completionProductQuantities.value = next
}

function openTaskProductModal(): void {
  if (!allowedTaskProducts.value.length) return
  taskProductForm.productId = allowedTaskProducts.value[0]?.product_id ?? ''
  taskProductForm.quantity = 1
  showTaskProductModal.value = true
}

async function saveTaskProduct(): Promise<void> {
  const current = task.value
  if (!current || taskProductSaving.value) return
  if (!taskProductForm.productId) {
    message.error('Выберите товар')
    return
  }
  if (!Number.isInteger(taskProductForm.quantity) || taskProductForm.quantity < 1) {
    message.error('Укажите количество товара')
    return
  }
  taskProductSaving.value = true
  try {
    task.value = await tasksApi.addProduct(current.id, {
      product_id: taskProductForm.productId,
      quantity: taskProductForm.quantity,
    })
    syncCompletionProductQuantities(task.value, taskProductForm.productId)
    showTaskProductModal.value = false
    await loadHistory()
    message.success('Товар добавлен в задачу')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось добавить товар'))
  } finally {
    taskProductSaving.value = false
  }
}


async function saveServices(): Promise<void> {
  const current = task.value
  if (!current) return
  const templates = taskType.value?.services ?? []
  const existingByTemplate = new Map(
    current.services
      .filter((service) => service.task_type_service_id)
      .map((service) => [service.task_type_service_id, service.quantity]),
  )
  const existingByService = new Map(
    current.services.map((service) => [service.service_id, service.quantity]),
  )
  const existingOptionsByTemplate = new Map(
    current.services
      .filter((service) => service.task_type_service_id)
      .map((service) => [service.task_type_service_id, optionsToValues(service.options)]),
  )
  const existingOptionsByService = new Map(
    current.services.map((service) => [service.service_id, optionsToValues(service.options)]),
  )
  const services: OrderTaskPayload['service_selections'] = []
  if (freeServiceMode.value) {
    for (const serviceId of selectedFreeServiceIds.value) {
      services.push({
        service_id: serviceId,
        quantity: existingByService.get(serviceId) ?? 1,
        options: existingOptionsByService.get(serviceId) ?? {},
      })
    }
  } else {
    for (const serviceId of selectedServiceIds.value) {
      const template = templates.find((item) => item.id === serviceId)
      if (!template) {
        message.error('Выбрана недоступная услуга')
        return
      }
      services.push({
        task_type_service_id: template.id,
        service_id: template.service_id,
        quantity: existingByTemplate.get(template.id) ?? template.quantity ?? 1,
        options: existingOptionsByTemplate.get(template.id) ?? {},
      })
    }
  }
  servicesSaving.value = true
  try {
    task.value = await tasksApi.updateComposition(current.id, { services })
    showServicesModal.value = false
    await loadHistory()
    message.success('Услуги задачи сохранены')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось сохранить услуги'))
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
  if (target === 'done') {
    initCompletionServiceQuantities(current)
    initCompletionProductQuantities(current)
  }
  showOrdinaryStatusModal.value = true
}

async function submitOrdinaryStatus(): Promise<void> {
  const current = task.value
  const target = ordinaryStatusTarget.value
  if (!current || !target) return
  if (target === 'postponed' && !ordinaryStatusReason.value.trim()) {
    ordinaryStatusReason.value = POSTPONE_DEFAULT_REASON
  }
  const reason = ordinaryStatusReason.value.trim()
  const workDone = ordinaryStatusWorkDone.value.trim()
  const errors: string[] = []
  if (target === 'done' && !workDone) {
    errors.push('Опишите, что сделано по задаче')
  }
  if (target === 'done') {
    errors.push(...completionServiceQuantityErrors())
    errors.push(...completionProductQuantityErrors())
  }
  if (errors.length) {
    showErrors(errors)
    return
  }
  ordinaryStatusSaving.value = true
  try {
    if (target === 'done') {
      await saveCompletionServiceQuantities(current)
      await saveCompletionProductQuantities(current)
    }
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
    message.error(errorText(caught, 'Не удалось изменить статус задачи'))
  } finally {
    ordinaryStatusSaving.value = false
  }
}

async function openPostponeModal(): Promise<void> {
  if (!task.value || !canPostponeByHotkey.value || hasOpenTaskDialog.value) return
  ordinaryStatusTarget.value = 'postponed'
  ordinaryStatusReason.value = ''
  ordinaryStatusWorkDone.value = ''
  showOrdinaryStatusModal.value = true
  await nextTick()
  document.querySelector<HTMLTextAreaElement>('[role="dialog"] textarea')?.focus()
}

function onTaskHotkey(event: KeyboardEvent): void {
  if (event.key === 'F9') {
    if (event.repeat) return
    if (!canPostponeByHotkey.value || hasOpenTaskDialog.value) return
    event.preventDefault()
    void openPostponeModal()
    return
  }
  if (event.key !== 'Enter' || !showOrdinaryStatusModal.value) return
  if (ordinaryStatusTarget.value !== 'postponed' || event.isComposing) return
  if (event.shiftKey || event.ctrlKey || event.altKey || event.metaKey) return
  if (!(event.target instanceof HTMLTextAreaElement) || ordinaryStatusSaving.value) return
  event.preventDefault()
  if (!ordinaryStatusReason.value.trim()) {
    ordinaryStatusReason.value = POSTPONE_DEFAULT_REASON
  }
  void submitOrdinaryStatus()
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

async function openEquipmentPage(item: TaskEquipment): Promise<void> {
  try {
    let equipmentId: number | null = null
    if (item.client_equipment_id) {
      const link = await clientEquipmentApi.get(item.client_equipment_id)
      equipmentId = link.equipment_id
    } else if (item.equipment_barcode) {
      const page = await clientEquipmentApi.list({
        search: item.equipment_barcode,
        limit: 10,
      })
      const link = page.items.find(
        (entry) =>
          entry.barcode === item.equipment_barcode ||
          entry.equipment?.barcode === item.equipment_barcode,
      )
      equipmentId = link?.equipment_id ?? null
    }
    if (!equipmentId) {
      message.error('Оборудование не найдено')
      return
    }
    await router.push(`/equipment/${equipmentId}`)
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось открыть оборудование'))
  }
}

useBarcodeContext({
  id: 'task-detail.scan',
  routes: ['task-detail'],
  priority: 100,
  isActive: () =>
    isEngineer.value && !isOrdinaryTask.value && !scanning.value,
  handle: (code) => {
    if (!isEngineer.value || isOrdinaryTask.value) return false
    void processScan(code)
    return true
  },
})

onMounted(() => {
  window.addEventListener('keydown', onTaskHotkey, true)
  clock = window.setInterval(() => {
    now.value = Date.now()
  }, 1000)
  if (props.initialTask) {
    void hydrate(props.initialTask, true)
  } else {
    void load()
  }
})

const hasOpenTaskDialog = computed(() =>
  Boolean(
      loading.value ||
      scanning.value ||
      showDescriptionModal.value ||
      showServicesModal.value ||
      showOrdinaryStatusModal.value ||
      showFieldsModal.value ||
      showEditTaskModal.value ||
      showCashRegisterCompletionModal.value ||
      descriptionSaving.value ||
      servicesSaving.value ||
      ordinaryStatusSaving.value ||
      fieldsSaving.value ||
      editTaskSaving.value ||
      cashRegisterCompletionSaving.value ||
      ordinaryActionSaving.value,
  ),
)

useAutoRefresh(() => load(true), {
  interval: 3000,
  enabled: () => !hasOpenTaskDialog.value,
})

onUnmounted(() => {
  window.removeEventListener('keydown', onTaskHotkey, true)
  if (clock) window.clearInterval(clock)
})
</script>

<template>
  <div>
    <PageHeader
      :title="task ? task.task_type_name : 'Задача'"
    >
      <template #actions>
        <AppBadge v-if="task?.order_is_asap" tone="danger">Срочно</AppBadge>
        <AppBadge v-if="statusMeta" :tone="statusMeta.tone">{{ statusMeta.label }}</AppBadge>
        <a-button
          v-if="isOrdinaryTask"
          type="text"
          shape="circle"
          title="Сведения"
          aria-label="Сведения"
          @click="showDetailsModal = true"
        >
          <AppIcon name="info" class="size-4" />
        </a-button>
        <AppButton v-if="canEditTaskForm" variant="secondary" @click="openTaskEdit">
          Редактировать
        </AppButton>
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
      Задача не найдена
      <AppButton variant="secondary" class="mt-3" @click="load">Повторить</AppButton>
    </div>

    <div v-else class="space-y-4">
      <section
        v-if="!isOrdinaryTask && task.client_comment"
        class="rounded-2xl border border-slate-200 bg-white px-4 py-3"
      >
        <p class="text-xs text-slate-400">Комментарий</p>
        <p class="mt-1 whitespace-pre-line text-base font-medium leading-relaxed text-slate-900 sm:text-lg">
          {{ task.client_comment }}
        </p>
      </section>

      <section
        v-if="!isOrdinaryTask && task.equipment.length"
        class="rounded-2xl border border-slate-200 bg-white px-4 py-3"
      >
        <p class="text-xs text-slate-400">
          {{ isCartridgeTask ? 'Картридж' : 'Оборудование' }}
        </p>
        <div
          v-for="item in task.equipment"
          :key="item.id"
          class="mt-1 flex flex-wrap items-baseline gap-x-2"
        >
          <button
            type="button"
            class="cursor-pointer text-left font-medium text-brand-700 underline decoration-brand-300 underline-offset-2 hover:text-brand-900"
            @click="openEquipmentPage(item)"
          >
            {{ item.equipment_name || item.equipment_barcode }}
          </button>
          <span
            v-if="item.equipment_barcode && item.equipment_barcode !== item.equipment_name"
            class="font-mono text-[11px] text-slate-400"
          >
            {{ item.equipment_barcode }}
          </span>
        </div>
      </section>

      <section
        v-if="showTaskServices"
        class="rounded-2xl border border-slate-200 bg-white px-4 py-3"
      >
        <div class="flex items-start justify-between gap-2">
          <p class="text-xs text-slate-400">{{ serviceFieldLabel }}</p>
          <AppButton
            v-if="canEditTaskForm"
            size="sm"
            variant="secondary"
            @click="openTaskEdit"
          >
            Изменить
          </AppButton>
        </div>
        <div v-if="task.services.length" class="mt-1 flex flex-wrap gap-1.5">
          <AppBadge v-for="service in task.services" :key="service.id" tone="info">
            {{ service.service_name }}
            <template v-if="service.quantity > 1"> × {{ service.quantity }}</template>
          </AppBadge>
        </div>
        <dl
          v-if="serviceOptionRows.length"
          class="mt-2 space-y-1 text-sm text-slate-700"
        >
          <div
            v-for="row in serviceOptionRows"
            :key="row.id"
            class="flex flex-wrap gap-x-2"
          >
            <dt class="text-slate-400">{{ row.serviceName }}:</dt>
            <dd>{{ row.summary }}</dd>
          </div>
        </dl>
        <p v-if="!task.services.length" class="mt-1 text-sm text-slate-400">—</p>
      </section>

      <section
        v-if="requisiteRows.length"
        class="rounded-2xl border border-slate-200 bg-white p-4"
      >
        <div class="flex items-center justify-between gap-2">
          <h3 class="text-sm font-semibold text-slate-900">Реквизиты</h3>
          <AppButton
            v-if="canEditTaskFields"
            size="sm"
            variant="ghost"
            @click="openFieldsModal"
          >
            Изменить
          </AppButton>
        </div>
        <dl class="mt-3 grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2 lg:grid-cols-3">
          <div v-for="(row, index) in requisiteRows" :key="index">
            <dt class="text-xs text-slate-400">{{ row.label }}</dt>
            <dd class="mt-0.5 whitespace-pre-line text-slate-800">{{ row.value }}</dd>
          </div>
        </dl>
      </section>

      <div class="grid gap-3 sm:grid-cols-2">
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
          v-if="showRefillTimer"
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

        <AttachmentPanel v-if="!isCartridgeTask" owner-type="task" :owner-id="task.id" />
      </div>

      <div class="space-y-5">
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
          v-if="showTaskProducts"
          class="rounded-2xl border border-slate-200 bg-white p-5"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h3 class="text-sm font-semibold text-slate-900">
              {{ isOrdinaryTask ? 'Товары' : 'Комплектующие' }}
            </h3>
            <AppButton
              v-if="canEditTaskForm && allowedTaskProducts.length"
              size="sm"
              variant="secondary"
              @click="openTaskProductModal"
            >
              <template #icon><AppIcon name="plus" class="size-4" /></template>
              Товар
            </AppButton>
          </div>
          <div v-if="task.products.length" class="mt-3 grid gap-2 sm:grid-cols-2">
            <div
              v-for="product in task.products"
              :key="product.id"
              class="flex items-center justify-between gap-2 rounded-xl border border-slate-200 px-3 py-2 text-sm"
            >
              <span class="text-slate-700">{{ product.product_name }}</span>
              <span class="text-xs text-slate-400">
                × {{ product.quantity }} {{ product.unit || 'шт' }}
              </span>
            </div>
          </div>
          <p v-else class="mt-3 text-sm text-slate-500">Товаров нет.</p>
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
      v-if="showDescriptionModal"
      title="Описание задачи"
      @close="showDescriptionModal = false"
    >
      <div class="space-y-3">
        <AppTextarea
          v-model="descriptionDraft"
          label="Описание"
          :rows="6"
          :maxlength="2000"
        />
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showDescriptionModal = false">Отмена</AppButton>
        <AppButton :loading="descriptionSaving" @click="saveDescription">Сохранить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showFieldsModal"
      title="Реквизиты"
      @close="showFieldsModal = false"
    >
      <div class="space-y-4">
        <TaskFieldInputs v-model="fieldDraft" :fields="taskFields" />
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showFieldsModal = false">Отмена</AppButton>
        <AppButton :loading="fieldsSaving" @click="saveTaskFields">Сохранить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showServicesModal"
      title="Услуги задачи"
      @close="showServicesModal = false"
    >
      <div v-if="freeServiceMode" class="space-y-3">
        <TaskFreeServicesField
          v-model="selectedFreeServiceIds"
          :options="freeServiceOptions"
          :loading="catalogServicesLoading"
        />
      </div>
      <div v-else-if="ordinaryServiceOptions.length" class="space-y-3">
        <label class="block text-sm font-medium text-slate-700">Услуги</label>
        <a-select
          v-model:value="selectedServiceIds"
          :options="ordinaryServiceOptions"
          mode="multiple"
          size="large"
          show-search
          option-filter-prop="label"
          allow-clear
          class="w-full"
        />
      </div>
      <p v-else class="text-sm text-slate-500">
        Услуг нет.
      </p>
      <template #footer>
        <AppButton variant="secondary" @click="showServicesModal = false">Отмена</AppButton>
        <AppButton
          :loading="servicesSaving"
          :disabled="
            (!freeServiceMode && ordinaryServiceOptions.length === 0) || servicesSaving
          "
          @click="saveServices"
        >
          Сохранить
        </AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showOrdinaryStatusModal && ordinaryStatusTarget"
      :title="ordinaryStatusTitle"
      width="480px"
      mobile-fullscreen
      @close="showOrdinaryStatusModal = false"
    >
      <div class="space-y-4">
        <AppTextarea
          v-if="ordinaryStatusTarget === 'postponed'"
          v-model="ordinaryStatusReason"
          label="Причина откладывания"
          :rows="3"
          :maxlength="2000"
        />
        <p
          v-if="ordinaryStatusTarget === 'postponed'"
          class="text-xs text-slate-500"
        >
          Если поле оставить пустым, будет указана причина «Уточнение у клиента».
          Enter — сохранить.
        </p>
        <AppTextarea
          v-else-if="ordinaryStatusTarget === 'done'"
          v-model="ordinaryStatusWorkDone"
          label="Что сделано"
          :rows="4"
          :maxlength="2000"
        />
        <div
          v-if="ordinaryStatusTarget === 'done' && task?.services.length"
          class="space-y-5"
        >
          <div
            v-for="service in task.services"
            :key="service.id"
            class="space-y-2.5"
          >
            <p class="text-sm font-medium text-slate-800">
              {{ service.service_name }} - количество
            </p>
            <div class="flex flex-wrap items-center gap-2">
              <div class="flex items-center gap-2">
                <a-button
                  shape="circle"
                  size="large"
                  aria-label="Уменьшить количество"
                  :disabled="(completionServiceQuantities[service.id] ?? 1) <= 0"
                  @click="changeCompletionServiceQuantity(service.id, -1)"
                >
                  <template #icon><AppIcon name="minus" class="size-4" /></template>
                </a-button>
                <a-input-number
                  v-model:value="completionServiceQuantities[service.id]"
                  :controls="false"
                  :min="0"
                  :max="100000"
                  :precision="0"
                  size="large"
                  class="quantity-input w-24 !h-12 !text-lg"
                />
                <a-button
                  shape="circle"
                  size="large"
                  aria-label="Увеличить количество"
                  @click="changeCompletionServiceQuantity(service.id, 1)"
                >
                  <template #icon><AppIcon name="plus" class="size-4" /></template>
                </a-button>
              </div>
            </div>
          </div>
        </div>
        <div
          v-if="
            ordinaryStatusTarget === 'done' &&
            (task?.products.length || allowedTaskProducts.length)
          "
          class="pt-4"
        >
          <p class="text-center text-sm font-medium text-slate-800">Товар</p>
          <div class="mt-2 border-t border-slate-300" />
          <div v-if="task?.products.length" class="mt-5 space-y-6">
            <div
              v-for="product in task.products"
              :key="product.id"
              class="space-y-2.5"
            >
              <p class="text-sm font-medium text-slate-800">
                {{ product.product_name }}
                <span class="text-xs font-normal text-slate-400">
                  · {{ product.unit || 'шт' }}
                </span>
              </p>
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="flex items-center gap-2">
                  <a-button
                    shape="circle"
                    size="large"
                    aria-label="Уменьшить количество"
                    :disabled="(completionProductQuantities[product.id] ?? 1) <= 0"
                    @click="changeCompletionProductQuantity(product.id, -1)"
                  >
                    <template #icon><AppIcon name="minus" class="size-4" /></template>
                  </a-button>
                  <a-input-number
                    v-model:value="completionProductQuantities[product.id]"
                    :controls="false"
                    :min="0"
                    :max="100000"
                    :precision="0"
                    size="large"
                    class="quantity-input w-24 !h-12 !text-lg"
                  />
                  <a-button
                    shape="circle"
                    size="large"
                    aria-label="Увеличить количество"
                    @click="changeCompletionProductQuantity(product.id, 1)"
                  >
                    <template #icon><AppIcon name="plus" class="size-4" /></template>
                  </a-button>
                </div>
                <button
                  type="button"
                  class="text-sm font-medium !text-red-500 hover:!text-red-600"
                  @click="removeCompletionProduct(product.id)"
                >
                  Удалить
                </button>
              </div>
            </div>
          </div>
          <div v-if="allowedTaskProducts.length" class="mt-6">
            <button
              type="button"
              class="w-full rounded-xl border border-slate-300 px-4 py-3 text-sm font-medium text-slate-800 transition-colors hover:bg-slate-50"
              @click="openTaskProductModal"
            >
              Добавить +
            </button>
          </div>
        </div>
        <div class="w-full">
          <AppButton
            block
            size="lg"
            class="!h-12"
            :loading="ordinaryStatusSaving"
            :disabled="!ordinaryStatusCanSubmit || ordinaryStatusSaving"
            @click="submitOrdinaryStatus"
          >
            Сохранить
          </AppButton>
        </div>
      </div>
    </AppModal>

    <AppModal
      v-if="showEditTaskModal"
      title="Редактировать задачу"
      width="760px"
      :mask-closable="false"
      @close="closeTaskEdit"
    >
      <div v-if="task && editTaskPayload" class="space-y-4">
        <p class="text-sm text-slate-500">
          Тип задачи: <span class="font-medium text-slate-900">{{ task.task_type_name }}</span>
        </p>
        <a-spin :spinning="editTaskSaving">
          <TaskTypeForm
            :key="task.id"
            :client-id="''"
            :client-phone="task.client_phone || ''"
            :task-type-id="task.task_type_id || ''"
            :initial-task="editTaskPayload"
            lock-equipment
            submit-label="Сохранить"
            @saved="saveTaskEdit"
            @cancel="closeTaskEdit"
          />
        </a-spin>
      </div>
    </AppModal>

    <AppModal
      v-if="showCashRegisterCompletionModal"
      title="Завершение задачи"
      :mask-closable="false"
      @close="closeCashRegisterCompletion"
    >
      <AppInput
        v-model="cashRegisterNumber"
        label="Регистрационный номер"
        required
      />
      <template #footer>
        <AppButton variant="secondary" @click="closeCashRegisterCompletion">
          Отмена
        </AppButton>
        <AppButton
          :loading="cashRegisterCompletionSaving"
          :disabled="
            !cashRegisterNumber.trim() ||
            cashRegisterCompletionSaving
          "
          @click="submitCashRegisterCompletion"
        >
          Завершить
        </AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showDetailsModal && task"
      title="Сведения"
      wide
      @close="showDetailsModal = false"
    >
      <dl class="grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2">
        <div v-if="task.order_id">
          <dt class="text-xs text-slate-400">Заказ</dt>
          <dd class="mt-0.5 font-medium text-slate-800">
            <RouterLink
              v-if="auth.canAccessSection('orders')"
              class="text-brand-700 hover:underline"
              :to="`/orders/${task.order_id}`"
            >
              {{ shortId(task.order_id) }}
            </RouterLink>
            <span v-else>{{ shortId(task.order_id) }}</span>
          </dd>
        </div>
        <div>
          <dt class="text-xs text-slate-400">Инженер</dt>
          <dd class="mt-0.5 text-slate-800">
            {{ task.engineer ? formatPersonName(task.engineer) : 'Не назначен' }}
          </dd>
        </div>
        <div>
          <dt class="text-xs text-slate-400">Создана</dt>
          <dd class="mt-0.5 text-slate-800">{{ formatDateTime(task.created_at) }}</dd>
        </div>
        <div>
          <dt class="text-xs text-slate-400">Оборудование</dt>
          <dd v-if="task.equipment.length" class="mt-0.5 space-y-0.5 text-slate-800">
            <div
              v-for="item in task.equipment"
              :key="item.id"
              class="flex flex-wrap items-baseline gap-x-2"
            >
              <button
                type="button"
                class="cursor-pointer text-left font-medium text-brand-700 underline decoration-brand-300 underline-offset-2 hover:text-brand-900"
                @click="openEquipmentPage(item)"
              >
                {{ item.equipment_name || item.equipment_barcode }}
              </button>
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
        <div
          v-if="task.services.length || serviceGroups.length || freeServiceMode"
          class="sm:col-span-2"
        >
          <dt class="text-xs text-slate-400">Услуги</dt>
          <dd v-if="task.services.length" class="mt-0.5">
            <div class="flex flex-wrap gap-1.5">
              <AppBadge
                v-for="service in task.services"
                :key="service.id"
                tone="info"
              >
                {{ service.service_name }}
                <template v-if="service.quantity > 1"> × {{ service.quantity }}</template>
              </AppBadge>
            </div>
            <dl
              v-if="serviceOptionRows.length"
              class="mt-2 space-y-1 text-sm text-slate-700"
            >
              <div
                v-for="row in serviceOptionRows"
                :key="row.id"
                class="flex flex-wrap gap-x-2"
              >
                <dt class="text-slate-400">{{ row.serviceName }}:</dt>
                <dd>{{ row.summary }}</dd>
              </div>
            </dl>
          </dd>
          <dd v-else class="mt-0.5 text-slate-400">—</dd>
        </div>
        <div class="sm:col-span-2">
          <dt class="text-xs text-slate-400">Описание задачи</dt>
          <dd class="mt-0.5 whitespace-pre-line text-slate-800">
            {{ task.client_comment || 'Описание не указано.' }}
          </dd>
        </div>
        <div v-if="task.work_done" class="sm:col-span-2">
          <dt class="text-xs text-slate-400">Что сделано</dt>
          <dd class="mt-0.5 text-slate-800">{{ task.work_done }}</dd>
        </div>
      </dl>
    </AppModal>

    <AppModal
      v-if="showTaskProductModal"
      title="Добавить товар"
      @close="showTaskProductModal = false"
    >
      <div class="space-y-4">
        <AppSelect
          v-model="taskProductForm.productId"
          label="Товар"
          :options="taskProductOptions"
          show-search
          option-filter-prop="label"
        />
        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Количество</label>
          <a-input-number
            v-model:value="taskProductForm.quantity"
            :min="1"
            :max="100000"
            :precision="0"
            size="large"
            class="w-full"
          />
        </div>
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showTaskProductModal = false">
          Отмена
        </AppButton>
        <AppButton :loading="taskProductSaving" @click="saveTaskProduct">
          Добавить
        </AppButton>
      </template>
    </AppModal>
  </div>
</template>

<style scoped>
.quantity-input :deep(input) {
  text-align: center;
  font-weight: 600;
}
</style>
