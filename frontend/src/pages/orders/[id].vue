<script setup lang="ts">
definePage({
  name: 'order-detail',
  props: true,
  meta: { layout: 'app', requiresAuth: true, title: 'Заказ' },
})

import { computed, onMounted, reactive, ref, watch } from 'vue'
import { message } from 'antdv-next'
import { useRoute, useRouter } from 'vue-router'

import { ordersApi } from '@/api/orders'
import { clientEquipmentApi } from '@/api/clientEquipment'
import { equipmentApi } from '@/api/equipment'
import { productsApi } from '@/api/products'
import { servicesApi } from '@/api/services'
import { tasksApi } from '@/api/tasks'
import { taskTypesApi } from '@/api/taskTypes'
import { usersApi } from '@/api/users'
import { useAutoRefresh } from '@/composables/autoRefresh'
import { useBarcodeContext } from '@/composables/barcodeContext'
import TaskTypeForm from '@/components/domain/TaskTypeForm.vue'
import AttachmentPanel from '@/components/domain/AttachmentPanel.vue'
import DetailRow from '@/components/domain/DetailRow.vue'
import NewCompanyEquipmentModal from '@/components/domain/NewCompanyEquipmentModal.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import OrderSketchCard from '@/components/domain/OrderSketchCard.vue'
import ServiceOptionsFields from '@/components/domain/ServiceOptionsFields.vue'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import BaseModal from '@/components/ui/BaseModal.vue'
import AppPhoneInput from '@/components/ui/AppPhoneInput.vue'
import BarcodeField from '@/components/ui/BarcodeField.vue'
import EntitySelect from '@/components/ui/EntitySelect.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import AppTextarea from '@/components/ui/AppTextarea.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import {
  FULFILLMENT_HINTS,
  FULFILLMENT_LABELS,
  ORDER_STATUS_META,
  ORDER_STATUS_OPTIONS,
  PAYMENT_METHOD_LABELS,
  TASK_STATUS_META,
} from '@/constants/orders'
import { CASH_REGISTER_TASK_TYPE_ID } from '@/constants/taskTypes'
import { useAuthStore } from '@/stores/auth'
import type {
  ClientEquipment,
  Order,
  OrderExtraCharge,
  OrderPaymentOperation,
  EquipmentItem,
  EquipmentType,
  OrderItem,
  OrderReturn,
  OrderStatus,
  OrderTask,
  OrderTaskPayload,
  Product,
  Service,
  FulfillmentType,
  TaskStatus,
  TaskType,
  User,
} from '@/types'
import { errorText, showErrors } from '@/utils/errors'
import { isPhoneComplete } from '@/utils/phone'
import { printBarcodeLabel, printQrLabel, qrCodePngDataUrl } from '@/utils/barcode'
import { formatDate, formatDateTime, formatPersonName, formatPrice, shortId } from '@/utils/format'

const props = defineProps<{ id: string }>()
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()

const order = ref<Order | null>(null)
const clients = ref<User[]>([])
const services = ref<Service[]>([])
const products = ref<Product[]>([])
const engineers = ref<User[]>([])
const loading = ref(true)
const actionLoading = ref(false)
const purchasedEquipment = ref<ClientEquipment[]>([])
const showPurchasedEquipmentModal = ref(false)
const showPaymentModal = ref(false)
const paymentSaving = ref(false)
const paymentMode = ref<'payment' | 'refund'>('payment')
const paymentForm = reactive({
  amount: '',
  method: 'cash',
  comment: '',
})
const showExtraChargeModal = ref(false)
const extraChargeSaving = ref(false)
const extraChargeForm = reactive({
  amount: '',
  comment: '',
})
const paymentMethodLabels: Record<string, string> = {
  cash: 'Наличные',
  card: 'Карта',
  transfer: 'Перевод',
}

const showEditOrderModal = ref(false)
const editOrderSaving = ref(false)
const editOrderForm = ref<EditOrderForm>({
  clientId: '',
  engineerId: '',
  contactName: '',
  contactPhone: '',
  fulfillment: 'pickup',
  address: '',
  comment: '',
  isAsap: false,
  workStartDate: '',
  dueDate: '',
})

const showProductModal = ref(false)
const selectedProductId = ref('')
const productQuantity = ref(1)
const productSaving = ref(false)
const showIssueEquipmentModal = ref(false)
const issueEquipmentSaving = ref(false)
const selectedIssueProductIds = ref<string[]>([])

const showEquipmentModal = ref(false)
const showNewEquipmentModal = ref(false)
const saleEquipment = ref<EquipmentItem[]>([])
const selectedEquipmentId = ref('')
const equipmentLoading = ref(false)
const equipmentSaving = ref(false)
const showManualEquipmentModal = ref(false)
const manualEquipmentSaving = ref(false)
const manualEquipmentBarcodeValid = ref(true)
const equipmentTypes = ref<EquipmentType[]>([])
const equipmentTypesLoading = ref(false)
const manualEquipmentForm = reactive({
  typeId: '',
  name: '',
  model: '',
  barcode: '',
  serialNumber: '',
  comment: '',
})
const manualEquipmentTypeOptions = computed(() =>
  equipmentTypes.value.map((type) => ({ value: String(type.id), label: type.name })),
)
const manualEquipmentBarcodeType = computed<'cartridge' | 'equipment'>(() => {
  const type = equipmentTypes.value.find(
    (item) => String(item.id) === manualEquipmentForm.typeId,
  )
  return type?.code === 'cartridge' ? 'cartridge' : 'equipment'
})

const showReturnModal = ref(false)
const returnProductId = ref('')
const returnProductName = ref('')
const returnAmount = ref<number | null>(null)
const returnReason = ref('')
const returnFinal = ref(false)
const returnSaving = ref(false)

const showTaskDetailsModal = ref(false)
const detailsTask = ref<OrderTask | null>(null)
const showTaskReturnModal = ref(false)
const returnTask = ref<OrderTask | null>(null)
const taskReturnReason = ref('')
const taskReturnAmount = ref<number | null>(null)
const taskReturnFinal = ref(false)
const taskReturnSaving = ref(false)

const showTaskStatusModal = ref(false)
const taskStatusTask = ref<OrderTask | null>(null)
const taskStatusTarget = ref<TaskStatus | null>(null)
const taskStatusReason = ref('')
const taskStatusWorkDone = ref('')
const taskStatusRegistrationNumber = ref('')
const taskStatusSaving = ref(false)

const showTaskModal = ref(false)
const taskTypes = ref<TaskType[]>([])
const defaultTaskTypeId = computed(
  () =>
    taskTypes.value.find((type) => type.code === 'ordinary')?.id ??
    taskTypes.value[0]?.id ??
    '',
)
const selectedTaskTypeId = ref('')
const taskAdding = ref(false)

const showEditTaskModal = ref(false)
const editingTask = ref<OrderTask | null>(null)
const editTaskPayload = ref<OrderTaskPayload | null>(null)
const editTaskSaving = ref(false)

const showItemsEditor = ref(false)
const editorItems = ref<EditableItem[]>([])
const editorServiceId = ref('')
const editorOptions = ref<Record<string, string>>({})
const editorQuantity = ref(1)
const editorSaving = ref(false)

const completingItem = ref<OrderItem | null>(null)
const workDone = ref('')
const itemSaving = ref(false)

const priceItem = ref<OrderItem | null>(null)
const newItemPrice = ref('')
const priceComment = ref('')
const priceSaving = ref(false)

const showStatusModal = ref(false)
const statusValue = ref<OrderStatus>('new')
const statusComment = ref('')
const statusSaving = ref(false)

interface EditableItem {
  key: string
  service: Service
  options: Record<string, string>
  quantity: number
  unitPrice: number
}

interface DisplayEquipment {
  key: string
  name: string
  model: string
  barcode: string
  serial_number: string
  comment: string
  typeName?: string
}

const EVENT_LABELS: Record<string, string> = {
  product_added: 'Добавлена позиция',
  product_removed: 'Удалена позиция',
  items_updated: 'Изменён состав услуг',
  equipment_updated: 'Изменён состав оборудования',
  task_added: 'Добавлена задача',
  task_removed: 'Удалена задача',
  task_updated: 'Изменена задача',
  payment_confirmed: 'Оплата подтверждена',
  return_created: 'Оформлен возврат',
  return_updated: 'Изменён возврат',
  return_finalized: 'Возврат окончательный',
  external_status: 'Статус из внешней системы',
}

function eventLabel(type?: string): string {
  return (type && EVENT_LABELS[type]) || 'Событие'
}

const STATUS_TIMELINE_COLORS: Record<OrderStatus, string> = {
  new: '#3b82f6',
  formed: '#0ea5e9',
  ready: '#22c55e',
  completed: '#10b981',
}

const canManage = computed(() => auth.role === 'manager' || auth.role === 'admin')
const canEditExtraCharges = computed(
  () => canManage.value && order.value?.status !== 'completed',
)
const isAdmin = computed(() => auth.role === 'admin')
const isClient = computed(() => auth.role === 'client')
const isEngineer = computed(() => auth.role === 'engineer')
const orderQrPng = computed(() =>
  order.value?.number ? qrCodePngDataUrl(order.value.number) : '',
)
const canDeleteOrder = computed(() => {
  if (!isAdmin.value || !order.value) return false
  return order.value.payment_status === 'unpaid' && order.value.paid_amount === 0
})
const orderPaidAndCompleted = computed(
  () =>
    order.value?.status === 'completed' &&
    (order.value?.payment_status === 'paid' ||
      order.value?.payment_status === 'partial_refunded'),
)
const detailsTaskReturns = computed(
  () =>
    order.value?.returns?.filter((item) => item.task_id === detailsTask.value?.id) ?? [],
)
const editFulfillmentOptions = (Object.keys(FULFILLMENT_LABELS) as FulfillmentType[]).map(
  (value) => ({ value, label: FULFILLMENT_LABELS[value] }),
)
const editFulfillmentHint = computed(
  () => FULFILLMENT_HINTS[editOrderForm.value.fulfillment] ?? '',
)
const editClientOptions = computed(() => {
  const options = clients.value.map((client) => ({
    value: client.id,
    label: formatPersonName(client),
  }))
  const current = order.value?.client
  if (current && !options.some((option) => option.value === current.id)) {
    options.unshift({ value: current.id, label: formatPersonName(current) })
  }
  return options
})
const canMarkItems = computed(
  () => order.value?.status === 'formed' && canManage.value,
)
const progressTasks = computed(() => order.value?.tasks ?? [])
const allTasksDone = computed(() => {
  if (!order.value) return false
  if (progressTasks.value.length > 0) {
    return progressTasks.value.every(
      (task) =>
        task.status === 'done' ||
        task.status === 'returned' ||
        task.status === 'refused',
    )
  }
  return order.value.items.every((item) => Boolean(item.completed_at))
})
const visibleStatusOptions = computed(() => {
  if (!order.value) return []
  if (order.value.status === 'formed' && allTasksDone.value) {
    return ORDER_STATUS_OPTIONS.filter((option) => option.value === 'ready')
  }
  return []
})
const displayEquipment = computed<DisplayEquipment[]>(() => {
  if (!order.value) return []
  if (order.value.equipment?.length) {
    return order.value.equipment.map((item) => ({
      key: item.id,
      name: item.name,
      model: item.model,
      barcode: item.barcode,
      serial_number: item.serial_number,
      comment: item.comment,
    }))
  }
  const byBarcode = new Map<string, DisplayEquipment>()
  for (const task of order.value.tasks ?? []) {
    for (const item of task.equipment) {
      if (byBarcode.has(item.equipment_barcode)) continue
      byBarcode.set(item.equipment_barcode, {
        key: `task-${item.id}`,
        name: item.equipment_name || item.equipment_barcode,
        model: '',
        barcode: item.equipment_barcode,
        serial_number: '',
        comment: 'Из задачи',
      })
    }
  }
  return [...byBarcode.values()]
})

const taskEquipmentBarcodes = computed(() => {
  const set = new Set<string>()
  for (const task of order.value?.tasks ?? []) {
    for (const item of task.equipment) {
      if (item.equipment_barcode) set.add(item.equipment_barcode)
    }
  }
  return set
})

const manualEquipment = computed<DisplayEquipment[]>(() => {
  if (!order.value?.equipment?.length) return []
  return order.value.equipment
    .filter((item) => !taskEquipmentBarcodes.value.has(item.barcode))
    .map((item) => ({
      key: item.id,
      name: item.name,
      model: item.model,
      barcode: item.barcode,
      serial_number: item.serial_number,
      comment: item.comment,
      typeName: item.type?.name ?? '',
    }))
})

async function loadEquipmentTypes(): Promise<void> {
  if (equipmentTypes.value.length > 0) return
  equipmentTypesLoading.value = true
  try {
    equipmentTypes.value = await equipmentApi.listTypes()
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось загрузить типы оборудования'))
  } finally {
    equipmentTypesLoading.value = false
  }
}

function openManualEquipmentModal(): void {
  manualEquipmentForm.typeId = ''
  manualEquipmentForm.name = ''
  manualEquipmentForm.model = ''
  manualEquipmentForm.barcode = ''
  manualEquipmentForm.serialNumber = ''
  manualEquipmentForm.comment = ''
  manualEquipmentBarcodeValid.value = true
  showManualEquipmentModal.value = true
  void loadEquipmentTypes()
}

async function saveManualEquipment(): Promise<void> {
  const current = order.value
  if (!current) return
  const name = manualEquipmentForm.name.trim()
  const barcode = manualEquipmentForm.barcode.trim()
  const errors: string[] = []
  if (!manualEquipmentForm.typeId) {
    errors.push('Выберите тип оборудования')
  }
  if (!name) {
    errors.push('Укажите название оборудования')
  }
  if (!barcode) {
    errors.push('Укажите штрихкод оборудования')
  } else if (!manualEquipmentBarcodeValid.value) {
    errors.push('Введите корректный штрихкод EAN-13')
  }
  if ((current.equipment ?? []).some((item) => item.barcode.trim() === barcode)) {
    errors.push('Оборудование с таким штрихкодом уже есть в заказе')
  }
  if (errors.length) {
    showErrors(errors)
    return
  }
  manualEquipmentSaving.value = true
  try {
    const equipment = (current.equipment ?? []).map((item) => ({
      name: item.name,
      model: item.model,
      barcode: item.barcode,
      serial_number: item.serial_number,
      comment: item.comment,
      ...(item.type_id ? { type_id: item.type_id } : {}),
    }))
    equipment.push({
      name,
      model: manualEquipmentForm.model.trim(),
      barcode,
      serial_number: manualEquipmentForm.serialNumber.trim(),
      comment: manualEquipmentForm.comment.trim(),
      type_id: Number(manualEquipmentForm.typeId),
    })
    order.value = await ordersApi.update(current.id, { equipment })
    showManualEquipmentModal.value = false
    message.success('Оборудование добавлено')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось добавить оборудование'))
  } finally {
    manualEquipmentSaving.value = false
  }
}

interface DisplayProduct {
  id: string
  key: string
  name: string
  quantity: number
  unitPrice?: number
  totalPrice?: number
  source: 'order' | 'task'
}

interface EditOrderForm {
  clientId: string
  engineerId: string
  contactName: string
  contactPhone: string
  fulfillment: FulfillmentType
  address: string
  comment: string
  isAsap: boolean
  workStartDate: string
  dueDate: string
}

const canAddProducts = computed(
  () => canManage.value && order.value?.status !== 'completed',
)
const paymentBalance = computed(() => {
  const current = order.value
  if (!current) return 0
  return (
    Math.round(
      (current.total_price - (current.paid_amount - current.refunded_amount)) * 100,
    ) / 100
  )
})
const eligibleOrderProducts = computed(() =>
  (order.value?.products ?? []).filter(
    (product) =>
      !product.equipment_issued_at &&
      (Boolean(product.product_id) || Boolean(product.equipment_id)),
  ),
)
async function load(silent = false): Promise<void> {
  if (!silent) {
    loading.value = true
  }
  try {
    const loaded = await ordersApi.get(props.id)
    order.value = loaded
    if (canManage.value && loaded.status === 'new') {
      await router.replace({ name: 'order-new', query: { draft: loaded.id } })
      return
    }
    if (detailsTask.value) {
      const updated = loaded.tasks?.find((task) => task.id === detailsTask.value?.id)
      if (updated) detailsTask.value = updated
    }
  } catch (e) {
    if (!silent) {
      message.error(errorText(e, 'Не удалось загрузить заказ'))
    }
  } finally {
    if (!silent) loading.value = false
  }
}

async function loadEngineers(): Promise<void> {
  if (!canManage.value) return
  try {
    const data = await usersApi.list({ role: 'engineer', limit: 100 })
    engineers.value = data.items
  } catch {
    engineers.value = []
  }
}

async function loadServices(): Promise<void> {
  if (!canManage.value) return
  try {
    services.value = await servicesApi.list({ includeInactive: true, limit: 100 })
  } catch {
    services.value = []
  }
}

const productOptions = computed(() =>
  products.value.map((product) => ({
    value: product.id,
    label: `${product.name} · ${formatPrice(product.price)} / ${product.unit || 'шт'}`,
  })),
)
const orderEngineerOptions = computed(() =>
  engineers.value.map((engineer) => ({
    value: engineer.id,
    label: formatPersonName(engineer),
  })),
)

const equipmentSaleOptions = computed(() =>
  saleEquipment.value.map((item) => ({
    value: String(item.id),
    label: `${item.name}${item.barcode ? ` · ${item.barcode}` : ''} · ${formatPrice(item.sale_price)}`,
  })),
)

async function loadProducts(): Promise<void> {
  if (!canManage.value) return
  try {
    const data = await productsApi.list({ limit: 100 })
    products.value = data.items
  } catch {
    products.value = []
  }
}

async function loadTaskTypes(): Promise<void> {
  if (!canManage.value) return
  try {
    taskTypes.value = await taskTypesApi.list()
  } catch {
    taskTypes.value = []
  }
}

async function loadClients(): Promise<void> {
  try {
    const data = await usersApi.list({ role: 'client', limit: 100 })
    clients.value = data.items
  } catch {
    clients.value = []
  }
}

function toDateTimeLocal(value?: string | null): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  const local = new Date(date.getTime() - date.getTimezoneOffset() * 60000)
  return local.toISOString().slice(0, 16)
}

function openEditOrder(): void {
  if (!order.value) return
  if (!canManage.value) {
    message.error('Редактировать заказ может менеджер или администратор')
    return
  }
  if (order.value.status === 'completed') {
    message.error('Нельзя редактировать завершённый заказ')
    return
  }
  editOrderForm.value = {
    clientId: order.value.client?.id ?? '',
    engineerId: order.value.engineer_id ?? '',
    contactName: order.value.contact_name ?? '',
    contactPhone: order.value.contact_phone ?? '',
    fulfillment: order.value.fulfillment_type,
    address: order.value.address ?? '',
    comment: order.value.comment ?? '',
    isAsap: order.value.is_asap,
    workStartDate: toDateTimeLocal(order.value.work_start_date),
    dueDate: toDateTimeLocal(order.value.due_date),
  }
  showEditOrderModal.value = true
  void loadClients()
}

async function saveOrderEdit(): Promise<void> {
  if (!order.value) return
  const form = editOrderForm.value
  const errors: string[] = []
  if (!form.contactName.trim()) {
    errors.push('Укажите контактное лицо')
  }
  if (!form.contactPhone.trim()) {
    errors.push('Укажите телефон')
  } else if (!isPhoneComplete(form.contactPhone)) {
    errors.push('Телефон должен содержать 11 цифр в формате +7')
  }
  if (form.fulfillment === 'delivery' && !form.address.trim()) {
    errors.push('Для выезда нужен адрес')
  }
  if (errors.length) {
    showErrors(errors)
    return
  }

  editOrderSaving.value = true
  try {
    const previousEngineerId = order.value.engineer_id ?? ''
    let updated = await ordersApi.update(order.value.id, {
      ...(form.clientId ? { client_id: form.clientId } : {}),
      contact_name: form.contactName.trim(),
      contact_phone: form.contactPhone.trim(),
      fulfillment_type: form.fulfillment,
      address: form.fulfillment === 'delivery' ? form.address.trim() : '',
      comment: form.comment.trim(),
      is_asap: form.isAsap,
      work_start_date: form.workStartDate
        ? new Date(form.workStartDate).toISOString()
        : null,
      clear_work_start_date: !form.workStartDate,
      due_date: !form.isAsap && form.dueDate ? new Date(form.dueDate).toISOString() : null,
      clear_due_date: !form.isAsap && !form.dueDate,
    })
    if (form.engineerId && form.engineerId !== previousEngineerId) {
      updated = await ordersApi.assign(updated.id, { engineer_id: form.engineerId })
    }
    order.value = updated
    showEditOrderModal.value = false
    message.success('Заказ сохранён')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось сохранить заказ'))
  } finally {
    editOrderSaving.value = false
  }
}

function openTaskModal(): void {
  if (!canManage.value) {
    message.error('Добавлять задачи может менеджер или администратор')
    return
  }
  if (!order.value?.client?.id) return
  selectedTaskTypeId.value = defaultTaskTypeId.value
  showTaskModal.value = true
  if (taskTypes.value.length === 0) void loadTaskTypes()
}

async function saveTask(value: {
  tasks: { payload: OrderTaskPayload }[]
}): Promise<void> {
  if (!order.value) return
  taskAdding.value = true
  try {
    for (const item of value.tasks) {
      await tasksApi.create(order.value.id, item.payload)
    }
    showTaskModal.value = false
    await load()
    message.success('Задача добавлена')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось добавить задачу'))
  } finally {
    taskAdding.value = false
  }
}

function openEditTask(key: string): void {
  const task = order.value?.tasks?.find((item) => item.id === key)
  if (!task) return
  if (!task.task_type_id) {
    message.error('У задачи не указан тип, изменение недоступно')
    return
  }
  editingTask.value = task
  editTaskPayload.value = {
    task_type_id: task.task_type_id,
    equipment_ids: task.equipment
      .map((item) => item.client_equipment_id)
      .filter((id): id is number => id != null),
    service_selections: task.services
      .filter((item) => item.task_type_service_id || item.service_id)
      .map((item) => ({
        ...(item.task_type_service_id
          ? { task_type_service_id: item.task_type_service_id }
          : {}),
        service_id: item.service_id,
        quantity: item.quantity,
      })),
    product_selections: task.products
      .filter((item) => item.task_type_product_id)
      .map((item) => ({
        task_type_product_id: item.task_type_product_id!,
        product_id: item.product_id,
        quantity: item.quantity,
      })),
    ...(task.engineer_id ? { engineer_id: task.engineer_id } : {}),
    ...(task.client_comment ? { comment: task.client_comment } : {}),
    ...(task.due_date ? { due_date: task.due_date } : {}),
    ...(task.attributes ? { attributes: { ...task.attributes } } : {}),
  }
  showEditTaskModal.value = true
}

async function saveEditedTask(value: {
  tasks: { payload: OrderTaskPayload }[]
}): Promise<void> {
  if (!editingTask.value) return
  const payload = value.tasks[0]?.payload
  if (!payload) return

  editTaskSaving.value = true
  try {
    await tasksApi.updateComposition(editingTask.value.id, {
      services: payload.service_selections,
      products: payload.product_selections,
    })
    await tasksApi.update(editingTask.value.id, {
      ...(payload.engineer_id
        ? { engineer_id: payload.engineer_id }
        : { clear_engineer: true }),
      ...(payload.comment !== undefined ? { comment: payload.comment } : {}),
      ...(payload.attributes ? { attributes: payload.attributes } : {}),
    })
    showEditTaskModal.value = false
    editingTask.value = null
    editTaskPayload.value = null
    await load()
    message.success('Задача изменена')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось изменить задачу'))
  } finally {
    editTaskSaving.value = false
  }
}

function closeEditTask(): void {
  showEditTaskModal.value = false
  editingTask.value = null
  editTaskPayload.value = null
}

function openProductModal(): void {
  selectedProductId.value = ''
  productQuantity.value = 1
  showProductModal.value = true
  if (products.value.length === 0) void loadProducts()
}

async function openEquipmentModal(): Promise<void> {
  selectedEquipmentId.value = ''
  showEquipmentModal.value = true
  equipmentLoading.value = true
  try {
    const data = await equipmentApi.list({ limit: 100 })
    saleEquipment.value = data.items.filter(
      (item) => item.owner_type === 'company' && item.sale_price > 0,
    )
  } catch (caught) {
    saleEquipment.value = []
    message.error(errorText(caught, 'Не удалось загрузить оборудование'))
  } finally {
    equipmentLoading.value = false
  }
}

async function saveEquipment(): Promise<void> {
  if (!order.value || !selectedEquipmentId.value) {
    message.error('Выберите оборудование')
    return
  }
  equipmentSaving.value = true
  try {
    order.value = await ordersApi.addEquipment(
      order.value.id,
      Number(selectedEquipmentId.value),
    )
    showEquipmentModal.value = false
    message.success('Оборудование добавлено')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось добавить оборудование'))
  } finally {
    equipmentSaving.value = false
  }
}

function onCompanyEquipmentCreated(equipment: EquipmentItem): void {
  saleEquipment.value = [...saleEquipment.value, equipment]
  selectedEquipmentId.value = String(equipment.id)
  showNewEquipmentModal.value = false
  void saveEquipment()
}

async function saveProduct(): Promise<void> {
  if (!order.value || !selectedProductId.value) {
    message.error('Выберите товар')
    return
  }
  productSaving.value = true
  try {
    order.value = await ordersApi.addProduct(
      order.value.id,
      selectedProductId.value,
      productQuantity.value,
    )
    showProductModal.value = false
  } catch (e) {
    message.error(errorText(e, 'Не удалось добавить товар'))
  } finally {
    productSaving.value = false
  }
}

async function addProductByBarcode(code: string): Promise<void> {
  if (!order.value) return
  if (!canAddProducts.value) {
    message.error('Добавлять товары может назначенный инженер')
    return
  }
  try {
    const page = await productsApi.list({ search: code, limit: 5 })
    const product = page.items.find(
      (item) => item.barcode === code || item.external_barcode === code,
    )
    if (!product) {
      message.error(`Товар со штрихкодом ${code} не найден`)
      return
    }
    order.value = await ordersApi.addProduct(order.value.id, product.id, 1)
    message.success(`Добавлен товар: ${product.name}`)
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось добавить товар по штрихкоду'))
  }
}

async function addEquipmentProductByBarcode(code: string): Promise<void> {
  if (!order.value) return
  if (!canAddProducts.value) {
    message.error('Добавлять товары может назначенный инженер или менеджер')
    return
  }
  try {
    const linkPage = await clientEquipmentApi.list({ search: code, limit: 5 })
    const link = linkPage.items.find(
      (item) => item.barcode === code || item.equipment?.barcode === code,
    )
    let equipment = link?.equipment ?? null
    if (!equipment) {
      const equipmentPage = await equipmentApi.list({ search: code, limit: 5 })
      equipment = equipmentPage.items.find((item) => item.barcode === code) ?? null
    }
    if (!equipment) {
      message.error(`Оборудование со штрихкодом ${code} не найдено`)
      return
    }
    if (equipment.owner_type !== 'company') {
      message.error('Оборудование принадлежит клиенту, для него создаётся задача')
      return
    }
    if (equipment.sale_price <= 0) {
      message.error('У оборудования не указана цена продажи')
      return
    }
    order.value = await ordersApi.addEquipment(order.value.id, equipment.id)
    message.success(`Добавлено оборудование: ${equipment.name}`)
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось добавить оборудование в заказ'))
  }
}

useBarcodeContext({
  id: 'order-detail.equipment-sale',
  routes: ['order-detail'],
  priority: 60,
  isActive: () => Boolean(order.value),
  handle: (code) => {
    if (!code.startsWith('24')) return false
    void addEquipmentProductByBarcode(code)
    return true
  },
})

useBarcodeContext({
  id: 'order-detail.product-barcode',
  routes: ['order-detail'],
  priority: 50,
  isActive: () => Boolean(order.value),
  handle: (code) => {
    if (!code.startsWith('20')) return false
    void addProductByBarcode(code)
    return true
  },
})

useBarcodeContext({
  id: 'order-detail.task-details',
  routes: ['order-detail'],
  priority: 80,
  isActive: () =>
    Boolean(order.value) &&
    !showTaskDetailsModal.value &&
    !showTaskReturnModal.value &&
    !showReturnModal.value,
  handle: (code) => {
    if (!code.startsWith('24')) return false
    void openTaskByEquipmentCode(code)
    return true
  },
})

function removeProduct(item: DisplayProduct): void {
  if (!order.value || item.source !== 'order') return
  void runAction(() => ordersApi.removeProduct(order.value!.id, item.id))
}

function hasProductReturn(productId: string): boolean {
  return (order.value?.returns ?? []).some(
    (item) => item.target_type === 'product' && item.order_product_id === productId,
  )
}

function openProductReturn(product: DisplayProduct): void {
  if (!order.value || product.source !== 'order') return
  returnProductId.value = product.id
  returnProductName.value = product.name
  returnAmount.value = product.totalPrice ?? 0
  returnReason.value = ''
  returnFinal.value = false
  showReturnModal.value = true
}

async function saveProductReturn(): Promise<void> {
  if (!order.value) return
  const reason = returnReason.value.trim()
  const errors: string[] = []
  if (!reason) {
    errors.push('Укажите причину возврата')
  }
  const amount = returnAmount.value ?? 0
  if (amount <= 0) {
    errors.push('Укажите сумму возврата')
  }
  if (errors.length) {
    showErrors(errors)
    return
  }
  returnSaving.value = true
  try {
    order.value = await ordersApi.createReturn(order.value.id, {
      target_type: 'product',
      order_product_id: returnProductId.value,
      reason,
      final: returnFinal.value,
      amount,
    })
    showReturnModal.value = false
    message.success('Возврат оформлен')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось оформить возврат'))
  } finally {
    returnSaving.value = false
  }
}

function returnTargetName(item: OrderReturn): string {
  if (item.target_type === 'task') {
    const task = order.value?.tasks?.find((entry) => entry.id === item.task_id)
    return task?.task_type_name || 'Задача'
  }
  const product = order.value?.products?.find((entry) => entry.id === item.order_product_id)
  return product?.product_name || 'Товар'
}

function taskValue(task: OrderTask): number {
  return (
    task.services.reduce((sum, service) => sum + (service.total_price ?? 0), 0) +
    task.products.reduce(
      (sum, product) =>
        sum + (product.product_type?.code === 'toner' ? 0 : (product.total_price ?? 0)),
      0,
    )
  )
}

function openTaskDetails(task: OrderTask, syncQuery = true): void {
  detailsTask.value = task
  showTaskDetailsModal.value = true
  // Ссылка на задачу живёт в query: «Назад» закрывает окно, а не уводит со страницы.
  if (syncQuery && route.query.task !== task.id) {
    // push, а не replace: шаг назад должен вернуть к заказу без окна.
    void router.push({ query: { ...route.query, task: task.id } })
  }
}

function openTaskPage(task: OrderTask): void {
  void router.push({ name: 'task-detail', params: { id: task.id } })
}

function closeTaskDetails(): void {
  showTaskDetailsModal.value = false
  detailsTask.value = null
  if (route.query.task) {
    // replace, чтобы закрытие окна не добавляло ещё одну запись в историю.
    const query = { ...route.query }
    delete query.task
    void router.replace({ query })
  }
}

function openTaskReturnFromDetails(): void {
  if (!detailsTask.value) return
  const task = detailsTask.value
  closeTaskDetails()
  openTaskReturn(task)
}

function openTaskReturn(task: OrderTask): void {
  if (!canManage.value) {
    message.error('Оформлять возврат может менеджер или администратор')
    return
  }
  returnTask.value = task
  taskReturnReason.value = ''
  taskReturnAmount.value = taskValue(task)
  taskReturnFinal.value = false
  showTaskReturnModal.value = true
}

async function saveTaskReturn(): Promise<void> {
  if (!order.value || !returnTask.value) return
  const reason = taskReturnReason.value.trim()
  const errors: string[] = []
  if (!reason) {
    errors.push('Укажите причину возврата')
  }
  const amount = taskReturnAmount.value ?? 0
  if (amount <= 0) {
    errors.push('Укажите сумму возврата')
  }
  if (taskReturnFinal.value && !orderPaidAndCompleted.value) {
    errors.push('Окончательный отказ доступен только после оплаты и завершения заказа')
  }
  if (errors.length) {
    showErrors(errors)
    return
  }

  taskReturnSaving.value = true
  try {
    await tasksApi.update(returnTask.value.id, {
      status: 'returned',
      return_reason: reason,
      refund_amount: amount,
      refund_final: taskReturnFinal.value,
    })
    showTaskReturnModal.value = false
    await load()
    message.success('Возврат оформлен')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось оформить возврат'))
  } finally {
    taskReturnSaving.value = false
  }
}

const TASK_STATUS_ACTIONS: Record<TaskStatus, TaskStatus[]> = {
  created: ['in_progress', 'postponed'],
  postponed: ['in_progress'],
  in_progress: ['postponed', 'done'],
  done: [],
  refused: [],
  returned: ['in_progress'],
}

function taskStatusActions(task: OrderTask): TaskStatus[] {
  if (!canManage.value) return []
  return (TASK_STATUS_ACTIONS[task.status] ?? []).filter((target) => {
    if (target === 'in_progress' && !task.engineer_id) return false
    if (task.status === 'returned' && target === 'in_progress' && task.returns?.[0]?.final) {
      return false
    }
    return true
  })
}

function taskStatusActionLabel(current: TaskStatus, target: TaskStatus): string {
  if (target === 'in_progress') return current === 'returned' ? 'Вернуть в работу' : 'В работу'
  if (target === 'postponed') return 'Отложить'
  if (target === 'done') return 'Выполнено'
  if (target === 'refused') return 'Отказ'
  return TASK_STATUS_META[target].label
}

function openTaskStatusModal(task: OrderTask, target: TaskStatus): void {
  taskStatusTask.value = task
  taskStatusTarget.value = target
  taskStatusReason.value = ''
  taskStatusWorkDone.value = ''
  taskStatusRegistrationNumber.value = String(
    task.attributes?.registratsionnyy_nomer ?? '',
  ).trim()
  showTaskStatusModal.value = true
}

function handleTaskStatusAction(task: OrderTask, target: TaskStatus): void {
  openTaskStatusModal(task, target)
}

async function saveTaskStatus(): Promise<void> {
  if (!taskStatusTask.value || !taskStatusTarget.value) return
  const target = taskStatusTarget.value
  const task = taskStatusTask.value
  const reason = taskStatusReason.value.trim()
  const workDone = taskStatusWorkDone.value.trim()
  const registrationNumber = taskStatusRegistrationNumber.value.trim()
  const needsRegistration =
    target === 'done' && task.task_type_id === CASH_REGISTER_TASK_TYPE_ID
  const errors: string[] = []
  if (target === 'postponed' && !reason) {
    errors.push('Укажите причину откладывания')
  }
  if (target === 'done' && !workDone) {
    errors.push('Опишите, что сделано')
  }
  if (target === 'refused' && !reason) {
    errors.push('Укажите причину отказа')
  }
  if (needsRegistration && !registrationNumber) {
    errors.push('Укажите регистрационный номер кассы')
  }
  if (errors.length) {
    showErrors(errors)
    return
  }

  taskStatusSaving.value = true
  try {
    await tasksApi.update(task.id, {
      status: target,
      ...(target === 'postponed' ? { postpone_reason: reason } : {}),
      ...(target === 'done' ? { work_done: workDone } : {}),
      ...(target === 'refused' ? { return_reason: reason } : {}),
      ...(needsRegistration
        ? {
            attributes: {
              ...(task.attributes ?? {}),
              registratsionnyy_nomer: registrationNumber,
            },
          }
        : {}),
    })
    showTaskStatusModal.value = false
    await load()
    message.success(`Статус задачи: ${TASK_STATUS_META[target].label}`)
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось изменить статус задачи'))
  } finally {
    taskStatusSaving.value = false
  }
}

function findTaskByEquipmentBarcode(code: string): OrderTask | undefined {
  return order.value?.tasks?.find((task) =>
    task.equipment.some((item) => item.equipment_barcode === code),
  )
}

async function findTaskByEquipmentCode(code: string): Promise<OrderTask | undefined> {
  const direct = findTaskByEquipmentBarcode(code)
  if (direct) return direct
  try {
    const links = await clientEquipmentApi.list({ search: code, limit: 10 })
    const linkIDs = new Set(
      links.items
        .filter((item) => item.barcode === code || item.equipment?.barcode === code)
        .map((item) => item.id),
    )
    if (linkIDs.size === 0) return undefined
    return order.value?.tasks?.find((task) =>
      task.equipment.some(
        (item) =>
          item.client_equipment_id != null && linkIDs.has(item.client_equipment_id),
      ),
    )
  } catch {
    return undefined
  }
}

async function openTaskByEquipmentCode(code: string): Promise<void> {
  const task = await findTaskByEquipmentCode(code)
  if (task) {
    openTaskDetails(task)
    return
  }
  await addEquipmentProductByBarcode(code)
}

function openTaskFromQuery(): void {
  const raw = route.query.task
  const taskId = Array.isArray(raw) ? raw[0] : raw
  if (!taskId) return
  const task = order.value?.tasks?.find((item) => item.id === taskId)
  if (task) {
    // Query уже содержит задачу — второй записи в истории не создаём.
    openTaskDetails(task, false)
  }
}

onMounted(async () => {
  await load()
  openTaskFromQuery()
  void loadEngineers()
  void loadServices()
  void loadProducts()
  void loadTaskTypes()
})

const hasOpenOrderDialog = computed(() =>
  Boolean(
    loading.value ||
      actionLoading.value ||
      showEditOrderModal.value ||
      showPurchasedEquipmentModal.value ||
      showProductModal.value ||
      showEquipmentModal.value ||
      showManualEquipmentModal.value ||
      manualEquipmentSaving.value ||
      showReturnModal.value ||
      showTaskDetailsModal.value ||
      showTaskReturnModal.value ||
      showTaskStatusModal.value ||
      showTaskModal.value ||
      showEditTaskModal.value ||
      showItemsEditor.value ||
      showStatusModal.value ||
      completingItem.value ||
      priceItem.value,
  ),
)

useAutoRefresh(() => load(true), {
  interval: 3000,
  enabled: () => !hasOpenOrderDialog.value,
})

watch(
  () => route.query.task,
  (next) => {
    if (!next) {
      // «Назад» убрал задачу из query — закрываем окно, не трогая URL.
      showTaskDetailsModal.value = false
      detailsTask.value = null
      return
    }
    if (order.value) openTaskFromQuery()
  },
)

async function runAction(action: () => Promise<Order>): Promise<void> {
  if (!order.value) return
  actionLoading.value = true
  try {
    order.value = await action()
  } catch (e) {
    message.error(errorText(e, 'Не удалось выполнить действие'))
  } finally {
    actionLoading.value = false
  }
}

function openStatusModal(): void {
  if (!order.value) return
  const options = visibleStatusOptions.value
  if (!options.length) {
    message.info('Для текущего статуса ручной переход недоступен')
    return
  }
  statusValue.value = options[0].value
  statusComment.value = ''
  showStatusModal.value = true
}

async function saveStatus(): Promise<void> {
  if (!order.value) return
  statusSaving.value = true
  try {
    order.value = await ordersApi.setStatus(
      order.value.id,
      statusValue.value,
      statusComment.value.trim(),
    )
    showStatusModal.value = false
  } catch (e) {
    message.error(errorText(e, 'Не удалось изменить статус'))
  } finally {
    statusSaving.value = false
  }
}

function openPriceItem(item: OrderItem): void {
  priceItem.value = item
  newItemPrice.value = item.unit_price.toString()
  priceComment.value = ''
}

async function saveItemPrice(): Promise<void> {
  if (!order.value || !priceItem.value) return
  const price = Number(newItemPrice.value.replace(',', '.'))
  if (!Number.isFinite(price) || price <= priceItem.value.unit_price) {
    message.error('Новая цена должна быть выше текущей')
    return
  }

  priceSaving.value = true
  try {
    order.value = await ordersApi.updateItemPrice(
      order.value.id,
      priceItem.value.id,
      price,
      priceComment.value.trim(),
    )
    priceItem.value = null
  } catch (e) {
    message.error(errorText(e, 'Не удалось изменить цену'))
  } finally {
    priceSaving.value = false
  }
}

function openCompleteItem(item: OrderItem): void {
  completingItem.value = item
  workDone.value = ''
}

async function saveItemCompletion(): Promise<void> {
  if (!order.value || !completingItem.value) return
  const value = workDone.value.trim()
  if (!value) {
    message.error('Заполните, что сделано по услуге')
    return
  }
  itemSaving.value = true
  try {
    order.value = await ordersApi.completeItem(
      order.value.id,
      completingItem.value.id,
      value,
    )
    completingItem.value = null
    workDone.value = ''
  } catch (e) {
    message.error(errorText(e, 'Не удалось отметить услугу'))
  } finally {
    itemSaving.value = false
  }
}

async function confirmPayment(): Promise<void> {
  const current = order.value
  if (!current) return
  actionLoading.value = true
  try {
    const updated = await ordersApi.confirmPayment(current.id)
    order.value = updated
    message.success('Оплата подтверждена')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось подтвердить оплату'))
  } finally {
    actionLoading.value = false
  }
}

function openPaymentModal(mode: 'payment' | 'refund'): void {
  paymentMode.value = mode
  const amount = Math.abs(paymentBalance.value)
  paymentForm.amount = amount ? amount.toFixed(2) : ''
  paymentForm.method = 'cash'
  paymentForm.comment = ''
  showPaymentModal.value = true
}

async function savePayment(): Promise<void> {
  const current = order.value
  if (!current || paymentSaving.value) return
  const amount = Number(paymentForm.amount.replace(',', '.'))
  if (!Number.isFinite(amount) || amount <= 0) {
    message.error('Укажите сумму')
    return
  }
  paymentSaving.value = true
  try {
    const payload = {
      amount,
      method: paymentForm.method,
      comment: paymentForm.comment.trim(),
    }
    order.value =
      paymentMode.value === 'payment'
        ? await ordersApi.recordPayment(current.id, payload)
        : await ordersApi.recordRefund(current.id, payload)
    showPaymentModal.value = false
    message.success(paymentMode.value === 'payment' ? 'Платёж внесён' : 'Возврат оформлен')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось сохранить операцию'))
  } finally {
    paymentSaving.value = false
  }
}

function openExtraChargeModal(): void {
  extraChargeForm.amount = ''
  extraChargeForm.comment = ''
  showExtraChargeModal.value = true
}

async function saveExtraCharge(): Promise<void> {
  const current = order.value
  if (!current || extraChargeSaving.value) return
  const amount = Number(String(extraChargeForm.amount).replace(',', '.'))
  if (!Number.isFinite(amount) || amount <= 0) {
    message.error('Укажите сумму')
    return
  }
  const comment = extraChargeForm.comment.trim()
  if (!comment) {
    message.error('Укажите комментарий')
    return
  }
  extraChargeSaving.value = true
  try {
    order.value = await ordersApi.addExtraCharge(current.id, { amount, comment })
    showExtraChargeModal.value = false
    message.success('Дополнительная сумма добавлена')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось добавить сумму'))
  } finally {
    extraChargeSaving.value = false
  }
}

async function removeExtraCharge(extra: OrderExtraCharge): Promise<void> {
  const current = order.value
  if (!current) return
  if (!window.confirm(`Удалить дополнительную сумму «${extra.comment}»?`)) return
  try {
    order.value = await ordersApi.removeExtraCharge(current.id, extra.id)
    message.success('Дополнительная сумма удалена')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось удалить сумму'))
  }
}

function paymentOperationLabel(item: OrderPaymentOperation): string {
  return item.kind === 'payment' ? 'Платёж' : 'Возврат'
}

function printPurchasedBarcode(item: ClientEquipment): void {
  if (!printBarcodeLabel(item.barcode) && !printQrLabel(item.barcode)) {
    message.error('Разрешите всплывающие окна для печати штрихкода')
  }
}

function openIssueEquipmentModal(): void {
  selectedIssueProductIds.value = []
  showIssueEquipmentModal.value = true
}

function toggleIssueProduct(productId: string, checked: boolean): void {
  if (checked) {
    if (!selectedIssueProductIds.value.includes(productId)) {
      selectedIssueProductIds.value = [...selectedIssueProductIds.value, productId]
    }
  } else {
    selectedIssueProductIds.value = selectedIssueProductIds.value.filter(
      (id) => id !== productId,
    )
  }
}

function printIssuedEquipment(items: ClientEquipment[]): void {
  let blocked = false
  for (const item of items) {
    if (!item.barcode || (!printBarcodeLabel(item.barcode) && !printQrLabel(item.barcode))) {
      blocked = true
    }
  }
  if (blocked) {
    purchasedEquipment.value = items
    showPurchasedEquipmentModal.value = true
    message.error('Разрешите всплывающие окна для печати QR-кодов')
  }
}

async function issueOrderEquipment(): Promise<void> {
  const current = order.value
  if (!current || issueEquipmentSaving.value) return
  if (selectedIssueProductIds.value.length === 0) {
    message.error('Выберите товары')
    return
  }
  issueEquipmentSaving.value = true
  try {
    const updated = await ordersApi.issueEquipment(
      current.id,
      selectedIssueProductIds.value,
    )
    order.value = updated
    showIssueEquipmentModal.value = false
    const issued = updated.purchased_equipment ?? []
    message.success(`Оформлено оборудование: ${issued.length}`)
    printIssuedEquipment(issued)
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось оформить оборудование'))
  } finally {
    issueEquipmentSaving.value = false
  }
}

function printOrderQr(): void {
  const number = order.value?.number
  if (!number) {
    message.error('У заказа нет номера')
    return
  }
  if (!printQrLabel(number, `Заказ № ${number}`)) {
    message.error('Разрешите всплывающие окна для печати QR-кода')
  }
}

const orderDeleting = ref(false)

async function deleteOrder(): Promise<void> {
  if (!order.value) return
  const number = order.value.number || order.value.external_id || shortId(order.value.id)
  if (!window.confirm(`Удалить заказ #${number} вместе с задачами и историей? Действие необратимо.`)) {
    return
  }
  orderDeleting.value = true
  try {
    await ordersApi.remove(order.value.id)
    message.success('Заказ удалён')
    await router.push('/orders')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось удалить заказ'))
  } finally {
    orderDeleting.value = false
  }
}

const taskDeleting = ref('')

async function deleteTask(task: OrderTask): Promise<void> {
  const name = task.task_type_name || 'задачу'
  if (!window.confirm(`Удалить «${name}» из заказа? Действие необратимо.`)) return
  taskDeleting.value = task.id
  try {
    await tasksApi.remove(task.id)
    message.success('Задача удалена')
    await load()
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось удалить задачу'))
  } finally {
    taskDeleting.value = ''
  }
}

const editorService = computed(
  () => services.value.find((service) => service.id === editorServiceId.value) ?? null,
)

const editorTotal = computed(() =>
  editorItems.value.reduce((total, item) => total + item.unitPrice * item.quantity, 0),
)

watch(editorServiceId, () => {
  editorOptions.value = {}
})

function serviceFallback(item: Order['items'][number]): Service {
  return {
    id: item.service_id,
    slug: '',
    name: item.service_name,
    description: '',
    technical_doc_url: item.technical_doc_url,
    external_id: '',
    base_price: item.unit_price,
    without_price: false,
    currency: order.value?.currency ?? 'RUB',
    is_active: true,
    sort_order: 0,
    options: [],
  }
}

function choiceDelta(service: Service, key: string, value: string): number {
  const option = service.options.find((item) => item.key === key)
  if (!option || option.type !== 'select') return 0
  return option.choices?.find((choice) => choice.value === value)?.price_delta ?? 0
}

function calcUnitPrice(service: Service, values: Record<string, string>): number {
  let price = service.base_price
  for (const option of service.options) {
    const value = values[option.key] ?? ''
    price += choiceDelta(service, option.key, value)
    if (option.type === 'quantity' && value) {
      const amount = Number(value.replace(',', '.'))
      if (Number.isFinite(amount)) price += amount * (option.price_per_unit ?? 0)
    }
  }
  return Math.round(price * 100) / 100
}

function optionsSummary(service: Service, values: Record<string, string>): string {
  return service.options
    .map((option) => {
      const value = values[option.key]
      if (!value) return ''
      const choice = option.choices?.find((item) => item.value === value)
      if (option.type === 'quantity') {
        return `${option.label}: ${value}${option.unit ? ` ${option.unit}` : ''}`
      }
      return `${option.label}: ${choice?.label ?? (value === 'true' ? 'Да' : value === 'false' ? 'Нет' : value)}`
    })
    .filter(Boolean)
    .join(' · ')
}

async function openItemsEditor(): Promise<void> {
  if (!order.value) return
  if (!services.value.length) await loadServices()

  editorItems.value = order.value.items.map((item) => {
    const service = services.value.find((entry) => entry.id === item.service_id) ?? serviceFallback(item)
    const options = Object.fromEntries(item.options.map((option) => [option.key, option.value]))
    return {
      key: `${item.id}-${Math.random()}`,
      service,
      options,
      quantity: item.quantity,
      unitPrice: calcUnitPrice(service, options),
    }
  })
  editorServiceId.value = services.value[0]?.id ?? ''
  editorOptions.value = {}
  editorQuantity.value = 1
  showItemsEditor.value = true
}

function addEditorItem(): void {
  const service = editorService.value
  const errors: string[] = []
  if (!service) {
    errors.push('Выберите услугу')
  }
  const quantity = Number(editorQuantity.value)
  if (!Number.isInteger(quantity) || quantity < 1 || quantity > 1000) {
    errors.push('Количество должно быть от 1 до 1000')
  }
  if (service) {
    for (const option of service.options) {
      const value = editorOptions.value[option.key]?.trim() ?? ''
      if (option.required && !value) {
        errors.push(`Заполните опцию «${option.label}»`)
      }
    }
  }
  if (errors.length) {
    showErrors(errors)
    return
  }
  if (!service) return
  editorItems.value.push({
    key: `${service.id}-${Date.now()}`,
    service,
    options: { ...editorOptions.value },
    quantity,
    unitPrice: calcUnitPrice(service, editorOptions.value),
  })
  editorOptions.value = {}
  editorQuantity.value = 1
}

function removeEditorItem(key: string): void {
  editorItems.value = editorItems.value.filter((item) => item.key !== key)
}

async function saveItems(): Promise<void> {
  if (!order.value) return
  if (editorItems.value.length === 0) {
    message.error('В заказе должна остаться хотя бы одна услуга')
    return
  }
  editorSaving.value = true
  try {
    order.value = await ordersApi.update(order.value.id, {
      items: editorItems.value.map((item) => ({
        service_id: item.service.id,
        options: item.options,
        quantity: item.quantity,
      })),
    })
    showItemsEditor.value = false
  } catch (e) {
    message.error(errorText(e, 'Не удалось изменить состав заказа'))
  } finally {
    editorSaving.value = false
  }
}

</script>

<template>
  <div>
    <PageHeader
      :title="order ? `Заказ #${order.number || order.external_id || shortId(order.id)}` : `Заказ #${shortId(props.id)}`"
      eyebrow="Заказ"
    >
      <template #actions>
        <AppBadge v-if="order?.is_asap" tone="danger">Срочно</AppBadge>
        <AppButton
          v-if="canManage && order && order.status !== 'completed' && order.items.length > 0"
          size="sm"
          variant="secondary"
          @click="openItemsEditor"
        >
          Состав
        </AppButton>
        <AppButton
          v-if="canManage && order && order.status !== 'completed'"
          size="sm"
          variant="secondary"
          @click="openEditOrder"
        >
          Редактировать
        </AppButton>
        <AppButton
          v-if="order?.public_token && (isClient || canManage)"
          size="sm"
          variant="secondary"
          :to="order ? `/order/${order.public_token}` : ''"
        >
          <template #icon><AppIcon name="link" class="size-4" /></template>
          Ссылка
        </AppButton>
        <AppButton :to="isEngineer ? '/tasks' : '/orders'" variant="ghost">
          <template #icon><AppIcon name="arrow-left" class="size-4" /></template>
          {{ isEngineer ? 'К задачам' : 'К списку' }}
        </AppButton>
        <a-button
          v-if="canDeleteOrder"
          danger
          size="small"
          :loading="orderDeleting"
          @click="deleteOrder"
        >
          Удалить заказ
        </a-button>
      </template>
    </PageHeader>

    <div v-if="loading" class="py-16 text-center text-sm text-slate-500">
      Загрузка заказа…
    </div>

    <div v-else-if="!order" class="rounded-xl border border-red-200 bg-red-50 px-5 py-6 text-sm text-red-700">
      Заказ не найден
      <AppButton variant="secondary" class="mt-3" @click="load">Повторить</AppButton>
    </div>

    <div v-else class="space-y-6">
      <div
        v-if="order.number && !isEngineer"
        class="flex flex-wrap items-center gap-4 rounded-2xl border border-slate-200 bg-white p-5"
      >
        <div
          v-if="orderQrPng"
          class="w-28 shrink-0"
        >
          <img :src="orderQrPng" alt="QR-код заказа" class="block h-auto w-full" />
        </div>
        <div class="min-w-0 flex-1">
          <p class="text-xs uppercase tracking-wide text-slate-400">Номер заказа</p>
          <p class="mt-0.5 font-mono text-2xl font-semibold text-slate-900">
            {{ order.number }}
          </p>
          <AppButton class="mt-3" variant="secondary" @click="printOrderQr">
            <template #icon><AppIcon name="printer" class="size-4" /></template>
            Печать QR
          </AppButton>
        </div>
      </div>

      <OrderSketchCard
        :order="order"
        :show-header="false"
        :status-interactive="canManage && visibleStatusOptions.length > 0"
        @status-click="openStatusModal"
      >
        <template #tasks-actions>
          <AppButton
            v-if="canManage && order.status !== 'completed'"
            size="sm"
            variant="secondary"
            :disabled="!order.client"
            @click="openTaskModal"
          >
            <template #icon><AppIcon name="plus" class="size-4" /></template>
            Задача
          </AppButton>
        </template>

        <template #task-actions="{ task }">
          <AppButton
            v-if="canManage || isEngineer"
            size="sm"
            variant="secondary"
            @click="openTaskDetails(task)"
          >
            Детали
          </AppButton>
          <AppButton
            v-if="canManage || isEngineer"
            size="sm"
            variant="primary"
            @click="openTaskPage(task)"
          >
            Открыть задачу
          </AppButton>
          <AppButton
            v-for="target in taskStatusActions(task)"
            :key="target"
            size="sm"
            :variant="target === 'done' ? 'success' : 'secondary'"
            @click="handleTaskStatusAction(task, target)"
          >
            {{ taskStatusActionLabel(task.status, target) }}
          </AppButton>
          <AppButton
            v-if="canManage && orderPaidAndCompleted && task.status === 'done'"
            size="sm"
            variant="secondary"
            @click="openTaskReturn(task)"
          >
            Возврат
          </AppButton>
          <AppButton
            v-if="canManage && order.status !== 'completed'"
            size="sm"
            variant="ghost"
            @click="openEditTask(task.id)"
          >
            Изменить
          </AppButton>
          <a-button
            v-if="canManage && order.status !== 'completed'"
            type="text"
            danger
            size="small"
            :loading="taskDeleting === task.id"
            @click="deleteTask(task)"
          >
            Удалить
          </a-button>
        </template>

        <template #items-actions="{ item }">
          <template v-if="canMarkItems">
            <AppButton
              v-if="!item.completed_at"
              size="sm"
              variant="secondary"
              @click="openCompleteItem(item)"
            >
              Отметить выполненной
            </AppButton>
            <AppButton size="sm" variant="ghost" @click="openPriceItem(item)">
              Изменить цену
            </AppButton>
          </template>
        </template>

        <template #products-actions>
          <AppButton
            v-if="canManage && eligibleOrderProducts.length"
            size="sm"
            variant="secondary"
            @click="openIssueEquipmentModal"
          >
            <template #icon><AppIcon name="printer" class="size-4" /></template>
            Оформить оборудование
          </AppButton>
          <AppButton v-if="canAddProducts" size="sm" variant="secondary" @click="openProductModal">
            <template #icon><AppIcon name="plus" class="size-4" /></template>
            Товар
          </AppButton>
          <AppButton v-if="canAddProducts" size="sm" variant="secondary" @click="openEquipmentModal">
            <template #icon><AppIcon name="plus" class="size-4" /></template>
            Оборудование
          </AppButton>
        </template>

        <template #product-actions="{ product }">
          <AppButton
            v-if="
              canManage &&
              orderPaidAndCompleted &&
              product.source === 'task' &&
              product.task &&
              product.task.status === 'done'
            "
            size="sm"
            variant="ghost"
            @click="openTaskReturn(product.task)"
          >
            Возврат
          </AppButton>
          <AppButton
            v-if="
              canManage &&
              orderPaidAndCompleted &&
              product.source === 'order' &&
              !hasProductReturn(product.id)
            "
            size="sm"
            variant="ghost"
            @click="openProductReturn(product)"
          >
            Возврат
          </AppButton>
          <a-button
            v-if="canAddProducts && product.source === 'order' && !hasProductReturn(product.id)"
            type="text"
            danger
            size="small"
            @click="removeProduct(product)"
          >
            Удалить
          </a-button>
        </template>

        <template #left-additional>
          <div class="mt-4 space-y-4 border-t border-slate-100 pt-4">
            <section class="space-y-3">
              <h2 class="text-sm font-semibold text-slate-900">Дополнительно</h2>
              <div>
                <p class="text-[10px] font-semibold uppercase tracking-[0.12em] text-slate-400">
                  Комментарий к заказу
                </p>
                <p class="mt-1 whitespace-pre-line rounded-xl border border-slate-200 bg-slate-50/60 px-3 py-2.5 text-sm text-slate-700">
                  {{ order.comment || 'Комментарий не указан' }}
                </p>
              </div>
              <div class="grid gap-y-1">
                <DetailRow label="Менеджер">{{ order.manager ? formatPersonName(order.manager) : '—' }}</DetailRow>
                <DetailRow v-if="order.master" label="Мастер">{{ order.master }}</DetailRow>
                <DetailRow label="Создан">{{ formatDateTime(order.created_at) }}</DetailRow>
                <DetailRow label="Начало работ">{{ formatDateTime(order.work_start_date) }}</DetailRow>
                <DetailRow label="Выполнение">
                  {{ order.is_asap ? 'Как можно скорее' : formatDateTime(order.due_date) }}
                </DetailRow>
              </div>
            </section>
            <section
              v-if="manualEquipment.length || (canManage && order.status !== 'completed')"
              class="space-y-2 border-t border-slate-100 pt-3"
            >
              <div class="flex items-center justify-between gap-2">
                <h3 class="text-sm font-semibold text-slate-900">Оборудование вне задач</h3>
                <AppButton
                  v-if="canManage && order.status !== 'completed'"
                  size="sm"
                  variant="secondary"
                  @click="openManualEquipmentModal"
                >
                  <template #icon><AppIcon name="plus" class="size-4" /></template>
                  Добавить
                </AppButton>
              </div>
              <div v-if="manualEquipment.length" class="grid gap-2">
                <div
                  v-for="item in manualEquipment"
                  :key="item.key"
                  class="rounded-xl border border-slate-200 p-3"
                >
                  <p class="text-sm font-medium text-slate-900">{{ item.name }}</p>
                  <p v-if="item.typeName" class="mt-0.5 text-xs text-slate-500">
                    Тип: {{ item.typeName }}
                  </p>
                  <p v-if="item.model" class="mt-0.5 text-xs text-slate-500">Модель: {{ item.model }}</p>
                  <p v-if="item.serial_number" class="mt-0.5 text-xs text-slate-500">Серийный номер: {{ item.serial_number }}</p>
                  <p v-if="item.barcode" class="mt-0.5 font-mono text-xs text-slate-400">{{ item.barcode }}</p>
                  <p v-if="item.comment" class="mt-1 text-xs text-slate-600">{{ item.comment }}</p>
                </div>
              </div>
              <p v-else class="text-sm text-slate-500">Оборудования вне задач нет.</p>
            </section>
            <section v-if="order.returns?.length" class="space-y-2 border-t border-slate-100 pt-3">
              <h3 class="text-sm font-semibold text-slate-900">Возвраты</h3>
              <div class="space-y-2">
                <div
                  v-for="item in order.returns"
                  :key="item.id"
                  class="rounded-xl border border-slate-200 p-3"
                >
                  <div class="flex items-start justify-between gap-2">
                    <p class="min-w-0 text-sm font-medium text-slate-900">{{ returnTargetName(item) }}</p>
                    <AppBadge :tone="item.final ? 'danger' : 'warning'">
                      {{ item.final ? 'Окончательный' : 'Не окончательный' }}
                    </AppBadge>
                  </div>
                  <p class="mt-0.5 whitespace-pre-line text-xs text-slate-600">
                    {{ item.reason || 'Причина не указана' }}
                  </p>
                  <p class="mt-1 text-xs text-slate-500">
                    Сумма: {{ formatPrice(item.amount, order.currency) }}
                  </p>
                </div>
              </div>
            </section>
            <section v-if="order.payments?.length" class="space-y-2 border-t border-slate-100 pt-3">
              <h3 class="text-sm font-semibold text-slate-900">Платежи</h3>
              <div class="space-y-2">
                <div
                  v-for="item in order.payments"
                  :key="item.id"
                  class="rounded-xl border border-slate-200 p-3"
                >
                  <div class="flex items-start justify-between gap-2">
                    <p class="min-w-0 text-sm font-medium text-slate-900">
                      {{ paymentOperationLabel(item) }}
                    </p>
                    <p class="text-sm font-semibold tabular-nums text-slate-900">
                      {{ formatPrice(item.amount, order.currency) }}
                    </p>
                  </div>
                  <p class="mt-0.5 text-xs text-slate-500">
                    {{ paymentMethodLabels[item.method] ?? item.method }}
                    · {{ formatDateTime(item.created_at) }}
                  </p>
                  <p v-if="item.comment" class="mt-0.5 whitespace-pre-line text-xs text-slate-600">
                    {{ item.comment }}
                  </p>
                </div>
              </div>
            </section>
          </div>
        </template>

        <template #left-footer>
          <div class="mt-4 space-y-2 border-t border-slate-100 pt-3">
            <section
              v-if="canEditExtraCharges || (order.extra_charges?.length ?? 0) > 0"
              class="space-y-2 pb-1"
            >
              <div class="flex items-center justify-between gap-2">
                <p class="text-[10px] font-semibold uppercase tracking-[0.12em] text-slate-400">
                  Дополнительные суммы
                </p>
                <AppButton
                  v-if="canEditExtraCharges"
                  size="sm"
                  variant="secondary"
                  @click="openExtraChargeModal"
                >
                  <template #icon><AppIcon name="plus" class="size-4" /></template>
                  Сумма
                </AppButton>
              </div>
              <div v-if="order.extra_charges?.length" class="space-y-2">
                <div
                  v-for="extra in order.extra_charges"
                  :key="extra.id"
                  class="flex items-start justify-between gap-2 rounded-xl border border-slate-200 px-3 py-2"
                >
                  <div class="min-w-0">
                    <p class="whitespace-pre-line text-sm text-slate-700">
                      {{ extra.comment }}
                    </p>
                    <p class="mt-0.5 text-[11px] text-slate-400">
                      {{ extra.created_by ? formatPersonName(extra.created_by) : 'Менеджер' }}
                      · {{ formatDateTime(extra.created_at) }}
                    </p>
                  </div>
                  <div class="flex shrink-0 items-center gap-2">
                    <span class="text-sm font-medium tabular-nums text-slate-900">
                      {{ formatPrice(extra.amount, order.currency) }}
                    </span>
                    <a-button
                      v-if="canEditExtraCharges"
                      type="text"
                      danger
                      size="small"
                      @click="removeExtraCharge(extra)"
                    >
                      Удалить
                    </a-button>
                  </div>
                </div>
              </div>
            </section>
            <p class="text-xs text-slate-500">
              Способ оплаты: {{ PAYMENT_METHOD_LABELS[order.payment_method] }}
            </p>
            <p v-if="order.paid_at" class="text-xs text-slate-500">
              Оплачено: {{ formatDate(order.paid_at) }}
            </p>
            <p v-if="order.paid_amount" class="text-xs text-slate-500">
              Сумма оплаты: {{ formatPrice(order.paid_amount, order.currency) }}
            </p>
            <p v-if="order.refunded_amount" class="text-xs text-slate-500">
              Возвращено: {{ formatPrice(order.refunded_amount, order.currency) }}
            </p>
            <p
              v-if="paymentBalance !== 0"
              class="text-sm font-medium"
              :class="paymentBalance > 0 ? 'text-amber-700' : 'text-emerald-700'"
            >
              {{ paymentBalance > 0 ? 'К доплате' : 'К возврату' }}:
              {{ formatPrice(Math.abs(paymentBalance), order.currency) }}
            </p>
            <div class="flex flex-col gap-3">
              <AppButton
                v-if="canManage && paymentBalance > 0"
                block
                variant="secondary"
                @click="openPaymentModal('payment')"
              >
                Внести платёж
              </AppButton>
              <AppButton
                v-if="canManage && paymentBalance < 0"
                block
                variant="secondary"
                @click="openPaymentModal('refund')"
              >
                Вернуть часть суммы
              </AppButton>
              <AppButton
                v-if="
                  canManage &&
                  order.status === 'ready' &&
                  order.payment_status !== 'partial_refunded' &&
                  order.payment_status !== 'refunded'
                "
                block
                variant="success"
                :loading="actionLoading"
                :disabled="!allTasksDone"
                @click="confirmPayment"
              >
                {{ paymentBalance > 0 ? 'Оплатить остаток' : 'Завершить заказ' }}
              </AppButton>
            </div>
          </div>
        </template>
      </OrderSketchCard>

      <AttachmentPanel owner-type="order" :owner-id="order.id" />

      <div class="grid gap-6">
        <section class="space-y-4 rounded-2xl border border-slate-200 bg-white p-5">
          <h2 class="text-base font-semibold text-slate-900">История</h2>
          <a-timeline>
            <a-timeline-item
              v-for="entry in order.status_history"
              :key="entry.id"
              :color="entry.event_type ? 'gray' : STATUS_TIMELINE_COLORS[entry.status]"
            >
              <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
                <span class="text-sm font-semibold text-slate-900">
                  <template v-if="entry.event_type">{{ eventLabel(entry.event_type) }}</template>
                  <template v-else>
                    {{ ORDER_STATUS_META[entry.status].code }} · {{ ORDER_STATUS_META[entry.status].label }}
                  </template>
                </span>
                <span class="text-xs text-slate-500">{{ formatDate(entry.created_at) }}</span>
              </div>
              <p v-if="entry.comment" class="mt-1 whitespace-pre-line text-sm leading-6 text-slate-700">
                {{ entry.comment }}
              </p>
              <p v-if="entry.changed_by" class="mt-1 text-xs text-slate-500">
                {{ formatPersonName(entry.changed_by) }}
              </p>
            </a-timeline-item>
          </a-timeline>
        </section>
      </div>
    </div>
    <AppModal
      v-if="showEditOrderModal && order"
      title="Редактировать заказ"
      @close="showEditOrderModal = false"
    >
      <div class="space-y-4">
        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Клиент</label>
          <a-select
            v-model:value="editOrderForm.clientId"
            :options="editClientOptions"
            show-search
            option-filter-prop="label"
            class="w-full"
          />
        </div>
        <AppSelect
          v-model="editOrderForm.engineerId"
          label="Ответственный за заказ"
          :options="orderEngineerOptions"
          placeholder="Не назначен"
        />
        <AppInput
          v-model="editOrderForm.contactName"
          label="Контактное лицо"
          size="middle"
          required
        />
        <AppPhoneInput
          v-model="editOrderForm.contactPhone"
          label="Телефон"
          size="middle"
          required
        />
        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Способ получения</label>
          <a-select
            v-model:value="editOrderForm.fulfillment"
            :options="editFulfillmentOptions"
            class="w-full"
          />
          <AppInput
            v-if="editOrderForm.fulfillment === 'delivery'"
            v-model="editOrderForm.address"
            label="Адрес выезда"
            class="mt-3"
            size="middle"
          />
          <p v-if="editFulfillmentHint" class="mt-2 text-xs text-slate-400">
            {{ editFulfillmentHint }}
          </p>
        </div>
        <AppTextarea
          v-model="editOrderForm.comment"
          label="Комментарий к заказу"
          :rows="3"
          :maxlength="2000"
        />
        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">
            Дата и время начала работ
          </label>
          <a-input
            v-model:value="editOrderForm.workStartDate"
            type="datetime-local"
            class="w-full"
          />
        </div>
        <div>
          <a-checkbox v-model:checked="editOrderForm.isAsap">Как можно скорее</a-checkbox>
        </div>
        <div v-if="!editOrderForm.isAsap">
          <label class="mb-1.5 block text-sm font-medium text-slate-700">
            Дата и время выполнения
          </label>
          <a-input
            v-model:value="editOrderForm.dueDate"
            type="datetime-local"
            class="w-full"
          />
        </div>
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showEditOrderModal = false">Отмена</AppButton>
        <AppButton :loading="editOrderSaving" @click="saveOrderEdit">Сохранить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showPurchasedEquipmentModal"
      title="Оборудование клиента"
      @close="showPurchasedEquipmentModal = false"
    >
      <div class="space-y-2">
        <div
          v-for="item in purchasedEquipment"
          :key="item.id"
          class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 p-3"
        >
          <div class="min-w-0">
            <p class="text-sm font-medium text-slate-900">{{ item.name }}</p>
            <p class="mt-0.5 font-mono text-xs text-slate-500">{{ item.barcode }}</p>
          </div>
          <AppButton size="sm" variant="secondary" @click="printPurchasedBarcode(item)">
            <template #icon><AppIcon name="printer" class="size-4" /></template>
            Печать
          </AppButton>
        </div>
      </div>
      <template #footer>
        <AppButton @click="showPurchasedEquipmentModal = false">Готово</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showStatusModal && order"
      title="Статус заказа"
      @close="showStatusModal = false"
    >
      <div class="space-y-4">
        <AppSelect
          v-model="statusValue"
          label="Статус"
          :options="visibleStatusOptions"
        />
        <AppTextarea
          v-model="statusComment"
          label="Комментарий"
          :rows="3"
          :maxlength="2000"
        />
      </div>

      <template #footer>
        <AppButton variant="secondary" @click="showStatusModal = false">Отмена</AppButton>
        <AppButton :loading="statusSaving" @click="saveStatus">Сохранить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showItemsEditor && order"
      wide
      title="Состав заказа"
      @close="showItemsEditor = false"
    >
      <div class="space-y-4">
        <div v-if="editorItems.length === 0" class="rounded-xl border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500">
          Услуг нет.
        </div>

        <div v-else class="space-y-2">
          <div
            v-for="item in editorItems"
            :key="item.key"
            class="flex items-start justify-between gap-3 rounded-xl border border-slate-200 p-3"
          >
            <div class="min-w-0 flex-1">
              <p class="text-sm font-medium text-slate-900">{{ item.service.name }}</p>
              <p v-if="optionsSummary(item.service, item.options)" class="mt-0.5 text-xs text-slate-500">
                {{ optionsSummary(item.service, item.options) }}
              </p>
              <p class="mt-1 text-xs text-slate-500">
                {{ formatPrice(item.unitPrice, order.currency) }} за единицу
              </p>
            </div>
            <div class="flex items-center gap-2">
              <a-input-number
                v-model:value="item.quantity"
                :min="1"
                :max="1000"
                class="w-24"
              />
              <a-button
                type="text"
                danger
                shape="circle"
                size="small"
                aria-label="Удалить позицию"
                @click="removeEditorItem(item.key)"
              >
        <template #icon><AppIcon name="close" class="size-4" /></template>
              </a-button>
            </div>
          </div>
        </div>

        <div class="rounded-xl border border-slate-200 bg-slate-50/50 p-4">
          <h3 class="text-sm font-semibold text-slate-900">Добавить услугу</h3>
          <div class="mt-3 space-y-3">
            <AppSelect
              v-model="editorServiceId"
              label="Услуга"
              :options="services.map((service) => ({ value: service.id, label: service.name }))"
            />
            <div v-if="editorService" class="rounded-xl border border-slate-200 bg-white p-3">
              <div class="flex items-center justify-between gap-3">
                <p class="text-sm font-medium text-slate-900">{{ editorService.name }}</p>
                <span class="text-sm font-semibold text-slate-900">
                  {{ formatPrice(calcUnitPrice(editorService, editorOptions), editorService.currency) }}
                </span>
              </div>
              <div class="mt-3">
                <ServiceOptionsFields v-model="editorOptions" :options="editorService.options" />
              </div>
            </div>
            <div class="flex items-end gap-2">
              <div class="w-28">
                <label class="mb-1.5 block text-sm font-medium text-slate-700">Количество</label>
                <a-input-number
                  v-model:value="editorQuantity"
                  :min="1"
                  :max="1000"
                  class="w-full"
                  size="large"
                />
              </div>
              <AppButton variant="secondary" :disabled="!editorService" @click="addEditorItem">
        <template #icon><AppIcon name="plus" class="size-4" /></template>
                Добавить
              </AppButton>
            </div>
          </div>
        </div>

        <div class="flex items-center justify-between border-t border-slate-100 pt-3">
          <span class="text-sm text-slate-500">Итого</span>
          <span class="text-lg font-semibold text-slate-900">
            {{ formatPrice(editorTotal, order.currency) }}
          </span>
        </div>

      </div>

      <template #footer>
        <AppButton variant="secondary" @click="showItemsEditor = false">Отмена</AppButton>
        <AppButton :loading="editorSaving" :disabled="editorItems.length === 0" @click="saveItems">
          Сохранить состав
        </AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="completingItem && order"
      title="Завершение услуги"
      @close="completingItem = null"
    >
      <div class="space-y-4">
        <div class="rounded-xl border border-slate-200 bg-slate-50/60 p-3">
          <p class="text-sm font-medium text-slate-900">{{ completingItem.service_name }}</p>
          <p v-if="completingItem.options.length" class="mt-1 text-xs text-slate-500">
            {{ completingItem.options.map((option) => `${option.label}: ${option.value_label ?? option.value}`).join(' · ') }}
          </p>
        </div>

        <AppTextarea
          v-model="workDone"
          label="Что сделано"
          :rows="5"
          :maxlength="2000"
        />
      </div>

      <template #footer>
        <AppButton variant="secondary" @click="completingItem = null">Отмена</AppButton>
        <AppButton
          variant="success"
          :loading="itemSaving"
          :disabled="!workDone.trim()"
          @click="saveItemCompletion"
        >
          Отметить выполненной
        </AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="priceItem && order"
      title="Изменение стоимости услуги"
      @close="priceItem = null"
    >
      <div class="space-y-4">
        <div class="rounded-xl border border-slate-200 bg-slate-50/60 p-3">
          <p class="text-sm font-medium text-slate-900">{{ priceItem.service_name }}</p>
          <p class="mt-1 text-xs text-slate-500">
            Текущая цена: {{ formatPrice(priceItem.unit_price, order.currency) }}
          </p>
          <p v-if="priceItem.initial_unit_price" class="mt-0.5 text-xs text-slate-500">
            Начальная цена: {{ formatPrice(priceItem.initial_unit_price, order.currency) }}
          </p>
        </div>

        <AppInput
          v-model="newItemPrice"
          label="Новая цена, ₽"
          type="number"
        />

        <AppTextarea
          v-model="priceComment"
          label="Причина изменения"
          :rows="3"
        />
      </div>

      <template #footer>
        <AppButton variant="secondary" @click="priceItem = null">Отмена</AppButton>
        <AppButton :loading="priceSaving" @click="saveItemPrice">
          Повысить цену
        </AppButton>
      </template>
    </AppModal>
    <BaseModal
      v-if="showTaskModal"
      title="Новая задача"
      width="720px"
      :mask-closable="false"
      @close="showTaskModal = false"
    >
      <div class="space-y-4">
        <AppSelect
          v-model="selectedTaskTypeId"
          label="Тип задачи"
          :options="taskTypes.map((type) => ({ value: type.id, label: type.name }))"
          placeholder="Выберите тип задачи"
        />
        <TaskTypeForm
          v-if="selectedTaskTypeId"
          :key="selectedTaskTypeId"
          :client-id="order?.client?.id || ''"
          :client-phone="order?.contact_phone || order?.client?.phone || ''"
          :task-type-id="selectedTaskTypeId"
          :engineers="engineers"
          @saved="saveTask"
          @cancel="showTaskModal = false"
        />
      </div>
    </BaseModal>

    <BaseModal
      v-if="showEditTaskModal"
      title="Изменить задачу"
      width="720px"
      :mask-closable="false"
      @close="closeEditTask"
    >
      <div v-if="!order?.client" class="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800">
        Для задачи нужен клиент заказа.
      </div>
      <div v-else-if="editingTask && editTaskPayload" class="space-y-4">
        <p class="text-sm text-slate-500">
          Тип задачи: <span class="font-medium text-slate-900">{{ editingTask.task_type_name }}</span>
        </p>
        <a-spin :spinning="editTaskSaving">
          <TaskTypeForm
            :key="editingTask.id"
            :client-id="order?.client?.id || ''"
            :client-phone="order?.contact_phone || order?.client?.phone || ''"
            :task-type-id="editingTask.task_type_id || ''"
            :initial-task="editTaskPayload"
            :engineers="engineers"
            lock-equipment
            submit-label="Сохранить"
            @saved="saveEditedTask"
            @cancel="closeEditTask"
          />
        </a-spin>
      </div>
    </BaseModal>

    <a-modal
      :open="showProductModal"
      title="Добавить товар"
      :footer="null"
      @cancel="showProductModal = false"
    >
      <a-form layout="vertical">
        <a-form-item label="Товар">
          <a-select
            v-model:value="selectedProductId"
            :options="productOptions"
            placeholder="Выберите товар"
            show-search
            option-filter-prop="label"
          />
        </a-form-item>
        <a-form-item label="Количество">
          <a-input-number v-model:value="productQuantity" :min="1" :max="1000" class="w-full" />
        </a-form-item>
        <a-space class="flex justify-end">
          <a-button @click="showProductModal = false">Отмена</a-button>
          <a-button type="primary" :loading="productSaving" @click="saveProduct">
            Добавить
          </a-button>
        </a-space>
      </a-form>
    </a-modal>

    <AppModal
      v-if="showIssueEquipmentModal"
      title="Оформить оборудование"
      @close="showIssueEquipmentModal = false"
    >
      <div v-if="eligibleOrderProducts.length" class="space-y-3">
        <AppCheckbox
          v-for="product in eligibleOrderProducts"
          :key="product.id"
          :model-value="selectedIssueProductIds.includes(product.id)"
          @update:model-value="(checked) => toggleIssueProduct(product.id, checked)"
        >
          {{ product.product_name }}
          <span v-if="product.quantity > 1">
            × {{ product.quantity }} {{ product.unit || 'шт' }}
          </span>
        </AppCheckbox>
      </div>
      <p v-else class="text-sm text-slate-500">Нет товаров для оформления.</p>
      <template #footer>
        <AppButton variant="secondary" @click="showIssueEquipmentModal = false">
          Отмена
        </AppButton>
        <AppButton
          :loading="issueEquipmentSaving"
          :disabled="eligibleOrderProducts.length === 0"
          @click="issueOrderEquipment"
        >
          Оформить
        </AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showPaymentModal"
      :title="paymentMode === 'payment' ? 'Внести платёж' : 'Вернуть часть суммы'"
      @close="showPaymentModal = false"
    >
      <div class="space-y-4">
        <AppInput
          v-model="paymentForm.amount"
          label="Сумма, ₽"
          type="number"
          inputmode="decimal"
          required
        />
        <AppSelect
          v-model="paymentForm.method"
          label="Способ оплаты"
          :options="[
            { value: 'cash', label: 'Наличные' },
            { value: 'card', label: 'Карта' },
            { value: 'transfer', label: 'Перевод' },
          ]"
        />
        <AppTextarea
          v-model="paymentForm.comment"
          label="Комментарий"
          :rows="3"
          :maxlength="2000"
        />
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showPaymentModal = false">
          Отмена
        </AppButton>
        <AppButton :loading="paymentSaving" @click="savePayment">
          {{ paymentMode === 'payment' ? 'Внести' : 'Вернуть' }}
        </AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showExtraChargeModal"
      title="Дополнительная сумма"
      @close="showExtraChargeModal = false"
    >
      <div class="space-y-4">
        <AppInput
          v-model="extraChargeForm.amount"
          label="Сумма, ₽"
          type="number"
          inputmode="decimal"
          required
        />
        <AppTextarea
          v-model="extraChargeForm.comment"
          label="Комментарий"
          :rows="3"
          :maxlength="2000"
          required
        />
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showExtraChargeModal = false">
          Отмена
        </AppButton>
        <AppButton :loading="extraChargeSaving" @click="saveExtraCharge">
          Добавить
        </AppButton>
      </template>
    </AppModal>

    <a-modal
      :open="showReturnModal"
      title="Возврат товара"
      :footer="null"
      @cancel="showReturnModal = false"
    >
      <div class="space-y-3">
        <p class="text-sm font-medium text-slate-900">{{ returnProductName }}</p>
        <AppTextarea
          v-model="returnReason"
          label="Причина"
          :rows="3"
          :maxlength="2000"
        />
        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Сумма, ₽</label>
          <a-input-number
            v-model:value="returnAmount"
            :min="0"
            :precision="2"
            class="w-full"
          />
        </div>
        <a-checkbox v-model:checked="returnFinal">
          Окончательно
        </a-checkbox>
        <a-space class="flex justify-end">
          <a-button @click="showReturnModal = false">Отмена</a-button>
          <a-button type="primary" :loading="returnSaving" @click="saveProductReturn">
            Оформить возврат
          </a-button>
        </a-space>
      </div>
    </a-modal>

    <BaseModal
      v-if="showEquipmentModal"
      title="Добавить оборудование"
      @close="showEquipmentModal = false"
    >
      <EntitySelect
        v-model="selectedEquipmentId"
        label="Оборудование"
        :options="equipmentSaleOptions"
        :loading="equipmentLoading"
        :disabled="equipmentLoading"
        placeholder="Выберите оборудование"
        create-label="Создать оборудование"
        @create="showNewEquipmentModal = true"
      />
      <template #footer>
        <AppButton variant="secondary" @click="showEquipmentModal = false">Отмена</AppButton>
        <AppButton
          variant="primary"
          :loading="equipmentSaving"
          :disabled="equipmentLoading || !selectedEquipmentId"
          @click="saveEquipment"
        >
          Добавить
        </AppButton>
      </template>
    </BaseModal>

    <NewCompanyEquipmentModal
      :open="showNewEquipmentModal"
      @close="showNewEquipmentModal = false"
      @created="onCompanyEquipmentCreated"
    />

    <AppModal
      v-if="showManualEquipmentModal"
      title="Оборудование вне задач"
      @close="showManualEquipmentModal = false"
    >
      <div class="space-y-4">
        <AppSelect
          v-model="manualEquipmentForm.typeId"
          label="Тип оборудования"
          :options="manualEquipmentTypeOptions"
          :disabled="equipmentTypesLoading"
          show-search
          option-filter-prop="label"
          required
        />
        <AppInput v-model="manualEquipmentForm.name" label="Название" required />
        <BarcodeField
          v-model="manualEquipmentForm.barcode"
          label="Штрихкод"
          :barcode-type="manualEquipmentBarcodeType"
          required
          @validity="manualEquipmentBarcodeValid = $event"
        />
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showManualEquipmentModal = false">
          Отмена
        </AppButton>
        <AppButton :loading="manualEquipmentSaving" @click="saveManualEquipment">
          Добавить
        </AppButton>
      </template>
    </AppModal>

    <a-modal
      :open="showTaskDetailsModal"
      title="Задача"
      width="760px"
      :footer="null"
      @cancel="closeTaskDetails"
    >
      <div v-if="detailsTask" class="space-y-4">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0">
            <p class="text-base font-semibold text-slate-900">
              {{ detailsTask.task_type_name || 'Задача' }}
            </p>
            <p class="mt-0.5 text-xs text-slate-500">
              Заказ: {{ order ? `#${order.number || order.external_id || shortId(order.id)}` : shortId(detailsTask.order_id ?? '') }}
            </p>
          </div>
          <div class="flex shrink-0 items-center gap-2">
            <AppButton
              v-if="canManage || isEngineer"
              size="sm"
              variant="secondary"
              @click="openTaskPage(detailsTask)"
            >
              Открыть задачу
            </AppButton>
            <AppBadge :tone="TASK_STATUS_META[detailsTask.status].tone">
              {{ TASK_STATUS_META[detailsTask.status].label }}
            </AppBadge>
          </div>
        </div>

        <dl class="grid gap-x-6 gap-y-3 rounded-xl border border-slate-200 bg-slate-50/60 p-4 text-sm sm:grid-cols-2">
          <div>
            <dt class="text-xs text-slate-500">Инженер</dt>
            <dd class="mt-0.5 font-medium text-slate-900">
              {{ detailsTask.engineer ? formatPersonName(detailsTask.engineer) : 'Не назначен' }}
            </dd>
          </div>
          <div>
            <dt class="text-xs text-slate-500">Создана</dt>
            <dd class="mt-0.5 font-medium text-slate-900">{{ formatDateTime(detailsTask.created_at) }}</dd>
          </div>
          <div>
            <dt class="text-xs text-slate-500">Срок</dt>
            <dd class="mt-0.5 font-medium text-slate-900">{{ formatDateTime(detailsTask.due_date) }}</dd>
          </div>
          <div>
            <dt class="text-xs text-slate-500">Завершена</dt>
            <dd class="mt-0.5 font-medium text-slate-900">{{ formatDateTime(detailsTask.completed_at) }}</dd>
          </div>
        </dl>

        <div v-if="detailsTask.equipment.length">
          <h3 class="text-sm font-semibold text-slate-900">Оборудование</h3>
          <div class="mt-2 flex flex-wrap gap-2">
            <a-tag v-for="item in detailsTask.equipment" :key="item.id" color="blue">
              {{ item.equipment_name || item.equipment_barcode }}
              <span v-if="item.equipment_barcode" class="ml-1 font-mono text-xs opacity-70">
                {{ item.equipment_barcode }}
              </span>
            </a-tag>
          </div>
        </div>

        <div v-if="detailsTask.services.length">
          <h3 class="text-sm font-semibold text-slate-900">Услуги</h3>
          <div class="mt-2 space-y-2">
            <div
              v-for="service in detailsTask.services"
              :key="service.id"
              class="flex items-center justify-between gap-3 rounded-xl border border-slate-200 p-3 text-sm"
            >
              <span class="text-slate-700">{{ service.service_name }} × {{ service.quantity }}</span>
              <span class="font-medium tabular-nums text-slate-900">
                {{ formatPrice(service.total_price ?? (service.unit_price ?? 0) * service.quantity, order?.currency) }}
              </span>
            </div>
          </div>
        </div>

        <div v-if="detailsTask.products.length">
          <h3 class="text-sm font-semibold text-slate-900">Товары</h3>
          <div class="mt-2 space-y-2">
            <div
              v-for="product in detailsTask.products"
              :key="product.id"
              class="flex items-center justify-between gap-3 rounded-xl border border-slate-200 p-3 text-sm"
            >
              <span class="text-slate-700">
                {{ product.product_name }} × {{ product.quantity }} {{ product.unit || 'шт' }}
              </span>
              <span
                v-if="product.product_type?.code !== 'toner'"
                class="font-medium tabular-nums text-slate-900"
              >
                {{ formatPrice(product.total_price ?? (product.unit_price ?? 0) * product.quantity, order?.currency) }}
              </span>
            </div>
          </div>
        </div>

        <div v-if="detailsTask.client_comment || detailsTask.work_done || detailsTask.postpone_reason" class="space-y-2">
          <div v-if="detailsTask.client_comment">
            <h3 class="text-sm font-semibold text-slate-900">
              {{ detailsTask.task_type_name === 'По умолчанию' ? 'Описание задачи' : 'Комментарий' }}
            </h3>
            <p class="mt-1 whitespace-pre-line rounded-xl border border-slate-200 bg-slate-50/60 p-3 text-sm text-slate-700">
              {{ detailsTask.client_comment }}
            </p>
          </div>
          <div v-if="detailsTask.work_done">
            <h3 class="text-sm font-semibold text-slate-900">Что сделано</h3>
            <p class="mt-1 whitespace-pre-line rounded-xl border border-emerald-100 bg-emerald-50/60 p-3 text-sm text-emerald-900">
              {{ detailsTask.work_done }}
            </p>
          </div>
          <div v-if="detailsTask.postpone_reason">
            <h3 class="text-sm font-semibold text-slate-900">Причина откладывания</h3>
            <p class="mt-1 whitespace-pre-line rounded-xl border border-amber-100 bg-amber-50/60 p-3 text-sm text-amber-900">
              {{ detailsTask.postpone_reason }}
            </p>
          </div>
        </div>

        <div v-if="detailsTaskReturns.length">
          <h3 class="text-sm font-semibold text-slate-900">Возвраты</h3>
          <div class="mt-2 space-y-2">
            <p
              v-for="item in detailsTaskReturns"
              :key="item.id"
              class="rounded-xl border border-slate-200 p-3 text-xs text-slate-600"
            >
              {{ item.reason }}
              <span class="font-medium text-slate-900"> · {{ formatPrice(item.amount, order?.currency) }}</span>
              <span v-if="item.final"> · окончательный</span>
            </p>
          </div>
        </div>

        <div class="flex flex-wrap items-center justify-end gap-2 border-t border-slate-100 pt-4">
          <AppButton variant="secondary" @click="closeTaskDetails">Закрыть</AppButton>
          <AppButton
            v-if="canManage"
            :disabled="!(orderPaidAndCompleted && detailsTask.status === 'done')"
            @click="openTaskReturnFromDetails"
          >
            Возврат
          </AppButton>
        </div>
      </div>
    </a-modal>

    <a-modal
      :open="showTaskReturnModal"
      title="Возврат задачи"
      :footer="null"
      @cancel="showTaskReturnModal = false"
    >
      <div class="space-y-3">
        <div v-if="returnTask">
          <p class="text-sm font-medium text-slate-900">{{ returnTask.task_type_name }}</p>
          <p v-if="returnTask.equipment.length" class="mt-1 text-xs text-slate-500">
            {{ returnTask.equipment.map((item) => item.equipment_name || item.equipment_barcode).join(', ') }}
          </p>
        </div>
        <AppTextarea
          v-model="taskReturnReason"
          label="Причина"
          :rows="3"
          :maxlength="2000"
        />
        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Сумма, ₽</label>
          <a-input-number
            v-model:value="taskReturnAmount"
            :min="0"
            :precision="2"
            class="w-full"
          />
        </div>
        <a-checkbox v-model:checked="taskReturnFinal" :disabled="!orderPaidAndCompleted">
          Окончательно
        </a-checkbox>
        <a-space class="flex justify-end">
          <a-button @click="showTaskReturnModal = false">Отмена</a-button>
          <a-button type="primary" :loading="taskReturnSaving" @click="saveTaskReturn">
            Оформить возврат
          </a-button>
        </a-space>
      </div>
    </a-modal>

    <a-modal
      :open="showTaskStatusModal"
      title="Смена статуса задачи"
      :footer="null"
      @cancel="showTaskStatusModal = false"
    >
      <div v-if="taskStatusTask && taskStatusTarget" class="space-y-3">
        <div class="rounded-xl border border-slate-200 bg-slate-50/60 p-3">
          <p class="text-sm font-medium text-slate-900">{{ taskStatusTask.task_type_name }}</p>
          <p class="mt-1 text-xs text-slate-500">
            {{ TASK_STATUS_META[taskStatusTask.status].label }} →
            {{ TASK_STATUS_META[taskStatusTarget].label }}
          </p>
        </div>
        <AppTextarea
          v-if="taskStatusTarget === 'postponed'"
          v-model="taskStatusReason"
          label="Причина откладывания"
          :rows="3"
          :maxlength="2000"
        />
        <AppTextarea
          v-if="taskStatusTarget === 'done'"
          v-model="taskStatusWorkDone"
          label="Что сделано"
          :rows="4"
          :maxlength="2000"
        />
        <AppInput
          v-if="
            taskStatusTarget === 'done' &&
            taskStatusTask?.task_type_id === CASH_REGISTER_TASK_TYPE_ID
          "
          v-model="taskStatusRegistrationNumber"
          label="Регистрационный номер"
          required
        />
        <AppTextarea
          v-if="taskStatusTarget === 'refused'"
          v-model="taskStatusReason"
          label="Причина отказа"
          :rows="3"
          :maxlength="2000"
        />
        <a-space class="flex justify-end">
          <a-button @click="showTaskStatusModal = false">Отмена</a-button>
          <a-button type="primary" :loading="taskStatusSaving" @click="saveTaskStatus">
            Сохранить
          </a-button>
        </a-space>
      </div>
    </a-modal>
  </div>
</template>
