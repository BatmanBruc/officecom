<script setup lang="ts">
definePage({
  name: 'order-detail',
  props: true,
  meta: { layout: 'app', requiresAuth: true, title: 'Заказ' },
})

import { computed, onMounted, ref, watch } from 'vue'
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
import CartridgeTaskForm from '@/components/domain/CartridgeTaskForm.vue'
import DetailRow from '@/components/domain/DetailRow.vue'
import OrderSketchCard from '@/components/domain/OrderSketchCard.vue'
import ServiceOptionsFields from '@/components/domain/ServiceOptionsFields.vue'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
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
import { useAuthStore } from '@/stores/auth'
import type {
  ClientEquipment,
  Order,
  EquipmentItem,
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
import { errorText } from '@/utils/errors'
import { printBarcodeLabel } from '@/utils/barcode'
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
const error = ref('')
const purchasedEquipment = ref<ClientEquipment[]>([])
const showPurchasedEquipmentModal = ref(false)

const showEditOrderModal = ref(false)
const editOrderSaving = ref(false)
const editOrderError = ref('')
const showOrderEngineerModal = ref(false)
const selectedOrderEngineerId = ref('')
const orderEngineerSaving = ref(false)
const orderEngineerError = ref('')
const editOrderForm = ref<EditOrderForm>({
  clientId: '',
  contactName: '',
  contactPhone: '',
  fulfillment: 'pickup',
  address: '',
  comment: '',
  isAsap: false,
  dueDate: '',
})

const showProductModal = ref(false)
const selectedProductId = ref('')
const productQuantity = ref(1)
const productSaving = ref(false)
const productError = ref('')

const showEquipmentModal = ref(false)
const saleEquipment = ref<EquipmentItem[]>([])
const selectedEquipmentId = ref('')
const equipmentLoading = ref(false)
const equipmentSaving = ref(false)
const equipmentError = ref('')

const showReturnModal = ref(false)
const returnProductId = ref('')
const returnProductName = ref('')
const returnAmount = ref<number | null>(null)
const returnReason = ref('')
const returnFinal = ref(false)
const returnSaving = ref(false)
const returnError = ref('')
const finalizingReturnId = ref('')

const showTaskDetailsModal = ref(false)
const detailsTask = ref<OrderTask | null>(null)
const showTaskReturnModal = ref(false)
const returnTask = ref<OrderTask | null>(null)
const taskReturnReason = ref('')
const taskReturnAmount = ref<number | null>(null)
const taskReturnFinal = ref(false)
const taskReturnSaving = ref(false)
const taskReturnError = ref('')

const showTaskStatusModal = ref(false)
const taskStatusTask = ref<OrderTask | null>(null)
const taskStatusTarget = ref<TaskStatus | null>(null)
const taskStatusReason = ref('')
const taskStatusWorkDone = ref('')
const taskStatusSaving = ref(false)
const taskStatusError = ref('')

const showTaskModal = ref(false)
const taskTypes = ref<TaskType[]>([])
const defaultTaskTypeId = computed(
  () =>
    taskTypes.value.find((type) => type.code === 'cartridge_work')?.id ??
    taskTypes.value[0]?.id ??
    '',
)
const selectedTaskTypeId = ref('')
const taskAdding = ref(false)
const taskError = ref('')

const showEditTaskModal = ref(false)
const editingTask = ref<OrderTask | null>(null)
const editTaskPayload = ref<OrderTaskPayload | null>(null)
const editTaskSaving = ref(false)
const editTaskError = ref('')

const showItemsEditor = ref(false)
const editorItems = ref<EditableItem[]>([])
const editorServiceId = ref('')
const editorOptions = ref<Record<string, string>>({})
const editorQuantity = ref(1)
const editorError = ref('')
const editorSaving = ref(false)

const completingItem = ref<OrderItem | null>(null)
const workDone = ref('')
const itemSaving = ref(false)
const itemError = ref('')

const priceItem = ref<OrderItem | null>(null)
const newItemPrice = ref('')
const priceComment = ref('')
const priceSaving = ref(false)
const priceError = ref('')

const showStatusModal = ref(false)
const statusValue = ref<OrderStatus>('new')
const statusComment = ref('')
const statusSaving = ref(false)
const statusError = ref('')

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
const isAdmin = computed(() => auth.role === 'admin')
const isClient = computed(() => auth.role === 'client')
const isEngineer = computed(() => auth.role === 'engineer')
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
const hasNonFinalTaskReturn = computed(() =>
  (order.value?.returns ?? []).some(
    (item) => item.target_type === 'task' && !item.final,
  ),
)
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
    }))
})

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
  contactName: string
  contactPhone: string
  fulfillment: FulfillmentType
  address: string
  comment: string
  isAsap: boolean
  dueDate: string
}

const canAddProducts = computed(
  () => canManage.value && order.value?.status !== 'completed',
)
async function load(silent = false): Promise<void> {
  if (!silent) {
    loading.value = true
    error.value = ''
  }
  try {
    const loaded = await ordersApi.get(props.id)
    order.value = loaded
    error.value = ''
    if (detailsTask.value) {
      const updated = loaded.tasks?.find((task) => task.id === detailsTask.value?.id)
      if (updated) detailsTask.value = updated
    }
  } catch (e) {
    if (!silent) {
      error.value = errorText(e, 'Не удалось загрузить заказ')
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
    label: `${product.name} · ${formatPrice(product.price)}`,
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

function openOrderEngineerModal(): void {
  if (!order.value) return
  selectedOrderEngineerId.value = order.value.engineer_id ?? ''
  orderEngineerError.value = ''
  showOrderEngineerModal.value = true
}

async function saveOrderEngineer(): Promise<void> {
  if (!order.value || !selectedOrderEngineerId.value) {
    orderEngineerError.value = 'Выберите инженера'
    return
  }
  orderEngineerSaving.value = true
  orderEngineerError.value = ''
  try {
    order.value = await ordersApi.assign(order.value.id, {
      engineer_id: selectedOrderEngineerId.value,
    })
    showOrderEngineerModal.value = false
    message.success('Ответственный за заказ назначен')
  } catch (caught) {
    orderEngineerError.value = errorText(caught, 'Не удалось назначить ответственного')
  } finally {
    orderEngineerSaving.value = false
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
    contactName: order.value.contact_name ?? '',
    contactPhone: order.value.contact_phone ?? '',
    fulfillment: order.value.fulfillment_type,
    address: order.value.address ?? '',
    comment: order.value.comment ?? '',
    isAsap: order.value.is_asap,
    dueDate: toDateTimeLocal(order.value.due_date),
  }
  editOrderError.value = ''
  showEditOrderModal.value = true
  void loadClients()
}

async function saveOrderEdit(): Promise<void> {
  if (!order.value) return
  const form = editOrderForm.value
  if (!form.contactName.trim()) {
    editOrderError.value = 'Укажите контактное лицо'
    return
  }
  if (!form.contactPhone.trim()) {
    editOrderError.value = 'Укажите телефон'
    return
  }
  if (form.fulfillment === 'delivery' && !form.address.trim()) {
    editOrderError.value = 'Для выезда нужен адрес'
    return
  }

  editOrderSaving.value = true
  editOrderError.value = ''
  try {
    order.value = await ordersApi.update(order.value.id, {
      ...(form.clientId ? { client_id: form.clientId } : {}),
      contact_name: form.contactName.trim(),
      contact_phone: form.contactPhone.trim(),
      fulfillment_type: form.fulfillment,
      address: form.fulfillment === 'delivery' ? form.address.trim() : '',
      comment: form.comment.trim(),
      is_asap: form.isAsap,
      due_date: !form.isAsap && form.dueDate ? new Date(form.dueDate).toISOString() : null,
      clear_due_date: !form.isAsap && !form.dueDate,
    })
    showEditOrderModal.value = false
    message.success('Заказ сохранён')
  } catch (caught) {
    editOrderError.value = errorText(caught, 'Не удалось сохранить заказ')
  } finally {
    editOrderSaving.value = false
  }
}

function openTaskModal(): void {
  if (!canManage.value) {
    message.error('Добавлять задачи может менеджер или администратор')
    return
  }
  selectedTaskTypeId.value = defaultTaskTypeId.value
  taskError.value = ''
  showTaskModal.value = true
  if (taskTypes.value.length === 0) void loadTaskTypes()
}

async function saveTask(value: {
  tasks: { payload: OrderTaskPayload }[]
}): Promise<void> {
  if (!order.value) return
  taskAdding.value = true
  taskError.value = ''
  try {
    for (const item of value.tasks) {
      await tasksApi.create(order.value.id, item.payload)
    }
    showTaskModal.value = false
    await load()
    message.success('Задача добавлена')
  } catch (caught) {
    taskError.value = errorText(caught, 'Не удалось добавить задачу')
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
      .filter((item) => item.task_type_service_id)
      .map((item) => ({
        task_type_service_id: item.task_type_service_id!,
        service_id: item.service_id,
      })),
    product_selections: task.products
      .filter((item) => item.task_type_product_id)
      .map((item) => ({
        task_type_product_id: item.task_type_product_id!,
        product_id: item.product_id,
      })),
    ...(task.engineer_id ? { engineer_id: task.engineer_id } : {}),
    ...(task.client_comment ? { comment: task.client_comment } : {}),
    ...(task.due_date ? { due_date: task.due_date } : {}),
  }
  editTaskError.value = ''
  showEditTaskModal.value = true
}

async function saveEditedTask(value: {
  tasks: { payload: OrderTaskPayload }[]
}): Promise<void> {
  if (!editingTask.value) return
  const payload = value.tasks[0]?.payload
  if (!payload) return

  editTaskSaving.value = true
  editTaskError.value = ''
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
    })
    showEditTaskModal.value = false
    editingTask.value = null
    editTaskPayload.value = null
    await load()
    message.success('Задача изменена')
  } catch (caught) {
    editTaskError.value = errorText(caught, 'Не удалось изменить задачу')
  } finally {
    editTaskSaving.value = false
  }
}

function closeEditTask(): void {
  showEditTaskModal.value = false
  editingTask.value = null
  editTaskPayload.value = null
  editTaskError.value = ''
}

function openProductModal(): void {
  selectedProductId.value = ''
  productQuantity.value = 1
  productError.value = ''
  showProductModal.value = true
  if (products.value.length === 0) void loadProducts()
}

async function openEquipmentModal(): Promise<void> {
  selectedEquipmentId.value = ''
  equipmentError.value = ''
  showEquipmentModal.value = true
  equipmentLoading.value = true
  try {
    const data = await equipmentApi.list({ limit: 100 })
    saleEquipment.value = data.items.filter(
      (item) => item.owner_type === 'company' && item.sale_price > 0,
    )
  } catch (caught) {
    saleEquipment.value = []
    equipmentError.value = errorText(caught, 'Не удалось загрузить оборудование')
  } finally {
    equipmentLoading.value = false
  }
}

async function saveEquipment(): Promise<void> {
  if (!order.value || !selectedEquipmentId.value) {
    equipmentError.value = 'Выберите оборудование'
    return
  }
  equipmentSaving.value = true
  equipmentError.value = ''
  try {
    order.value = await ordersApi.addEquipment(
      order.value.id,
      Number(selectedEquipmentId.value),
    )
    showEquipmentModal.value = false
    message.success('Оборудование добавлено')
  } catch (caught) {
    equipmentError.value = errorText(caught, 'Не удалось добавить оборудование')
  } finally {
    equipmentSaving.value = false
  }
}

async function saveProduct(): Promise<void> {
  if (!order.value || !selectedProductId.value) {
    productError.value = 'Выберите товар'
    return
  }
  productSaving.value = true
  productError.value = ''
  try {
    order.value = await ordersApi.addProduct(
      order.value.id,
      selectedProductId.value,
      productQuantity.value,
    )
    showProductModal.value = false
  } catch (e) {
    productError.value = errorText(e, 'Не удалось добавить товар')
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
    const product = page.items.find((item) => item.barcode === code)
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
  returnError.value = ''
  showReturnModal.value = true
}

async function saveProductReturn(): Promise<void> {
  if (!order.value) return
  const reason = returnReason.value.trim()
  if (!reason) {
    returnError.value = 'Укажите причину возврата'
    return
  }
  const amount = returnAmount.value ?? 0
  if (amount <= 0) {
    returnError.value = 'Укажите сумму возврата'
    return
  }
  returnSaving.value = true
  returnError.value = ''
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
    returnError.value = errorText(caught, 'Не удалось оформить возврат')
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

async function finalizeReturn(item: OrderReturn): Promise<void> {
  if (!order.value) return
  finalizingReturnId.value = item.id
  try {
    order.value = await ordersApi.updateReturn(order.value.id, item.id, { final: true })
    message.success('Возврат стал окончательным')
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось изменить возврат'))
  } finally {
    finalizingReturnId.value = ''
  }
}

function canFinalizeReturn(item: OrderReturn): boolean {
  return orderPaidAndCompleted.value
}

function taskValue(task: OrderTask): number {
  return (
    task.services.reduce((sum, service) => sum + (service.total_price ?? 0), 0) +
    task.products.reduce((sum, product) => sum + (product.total_price ?? 0), 0)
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
  taskReturnError.value = ''
  showTaskReturnModal.value = true
}

async function saveTaskReturn(): Promise<void> {
  if (!order.value || !returnTask.value) return
  const reason = taskReturnReason.value.trim()
  if (!reason) {
    taskReturnError.value = 'Укажите причину возврата'
    return
  }
  const amount = taskReturnAmount.value ?? 0
  if (amount <= 0) {
    taskReturnError.value = 'Укажите сумму возврата'
    return
  }
  if (taskReturnFinal.value && !orderPaidAndCompleted.value) {
    taskReturnError.value =
      'Окончательный отказ доступен только после оплаты и завершения заказа'
    return
  }

  taskReturnSaving.value = true
  taskReturnError.value = ''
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
    taskReturnError.value = errorText(caught, 'Не удалось оформить возврат')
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
  taskStatusError.value = ''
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
  if (target === 'postponed' && !reason) {
    taskStatusError.value = 'Укажите причину откладывания'
    return
  }
  if (target === 'done' && !workDone) {
    taskStatusError.value = 'Опишите, что сделано'
    return
  }
  if (target === 'refused' && !reason) {
    taskStatusError.value = 'Укажите причину отказа'
    return
  }

  taskStatusSaving.value = true
  taskStatusError.value = ''
  try {
    await tasksApi.update(task.id, {
      status: target,
      ...(target === 'postponed' ? { postpone_reason: reason } : {}),
      ...(target === 'done' ? { work_done: workDone } : {}),
      ...(target === 'refused' ? { return_reason: reason } : {}),
    })
    showTaskStatusModal.value = false
    await load()
    message.success(`Статус задачи: ${TASK_STATUS_META[target].label}`)
  } catch (caught) {
    taskStatusError.value = errorText(caught, 'Не удалось изменить статус задачи')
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
      showOrderEngineerModal.value ||
      showPurchasedEquipmentModal.value ||
      showProductModal.value ||
      showEquipmentModal.value ||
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
  error.value = ''
  try {
    order.value = await action()
  } catch (e) {
    error.value = errorText(e, 'Не удалось выполнить действие')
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
  statusError.value = ''
  showStatusModal.value = true
}

async function saveStatus(): Promise<void> {
  if (!order.value) return
  statusSaving.value = true
  statusError.value = ''
  try {
    order.value = await ordersApi.setStatus(
      order.value.id,
      statusValue.value,
      statusComment.value.trim(),
    )
    showStatusModal.value = false
  } catch (e) {
    statusError.value = errorText(e, 'Не удалось изменить статус')
  } finally {
    statusSaving.value = false
  }
}

function openPriceItem(item: OrderItem): void {
  priceItem.value = item
  newItemPrice.value = item.unit_price.toString()
  priceComment.value = ''
  priceError.value = ''
}

async function saveItemPrice(): Promise<void> {
  if (!order.value || !priceItem.value) return
  const price = Number(newItemPrice.value.replace(',', '.'))
  if (!Number.isFinite(price) || price <= priceItem.value.unit_price) {
    priceError.value = 'Новая цена должна быть выше текущей'
    return
  }

  priceSaving.value = true
  priceError.value = ''
  try {
    order.value = await ordersApi.updateItemPrice(
      order.value.id,
      priceItem.value.id,
      price,
      priceComment.value.trim(),
    )
    priceItem.value = null
  } catch (e) {
    priceError.value = errorText(e, 'Не удалось изменить цену')
  } finally {
    priceSaving.value = false
  }
}

function openCompleteItem(item: OrderItem): void {
  completingItem.value = item
  workDone.value = ''
  itemError.value = ''
}

async function saveItemCompletion(): Promise<void> {
  if (!order.value || !completingItem.value) return
  const value = workDone.value.trim()
  if (!value) {
    itemError.value = 'Заполните, что сделано по услуге'
    return
  }
  itemSaving.value = true
  itemError.value = ''
  try {
    order.value = await ordersApi.completeItem(
      order.value.id,
      completingItem.value.id,
      value,
    )
    completingItem.value = null
    workDone.value = ''
  } catch (e) {
    itemError.value = errorText(e, 'Не удалось отметить услугу')
  } finally {
    itemSaving.value = false
  }
}

async function confirmPayment(): Promise<void> {
  const current = order.value
  if (!current) return
  actionLoading.value = true
  error.value = ''
  try {
    const updated = await ordersApi.confirmPayment(current.id)
    order.value = updated
    if (updated.purchased_equipment?.length) {
      purchasedEquipment.value = updated.purchased_equipment
      showPurchasedEquipmentModal.value = true
      message.success(`Создано единиц оборудования: ${updated.purchased_equipment.length}`)
    } else {
      message.success('Оплата подтверждена')
    }
  } catch (caught) {
    error.value = errorText(caught, 'Не удалось подтвердить оплату')
  } finally {
    actionLoading.value = false
  }
}

function printPurchasedBarcode(item: ClientEquipment): void {
  if (!printBarcodeLabel(item.barcode, item.name)) {
    message.error('Разрешите всплывающие окна для печати штрихкода')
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
    error.value = errorText(caught, 'Не удалось удалить заказ')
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
  editorError.value = ''
})

function serviceFallback(item: Order['items'][number]): Service {
  return {
    id: item.service_id,
    slug: '',
    name: item.service_name,
    description: '',
    technical_doc_url: item.technical_doc_url,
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
  return service.options.reduce(
    (price, option) => price + choiceDelta(service, option.key, values[option.key] ?? ''),
    service.base_price,
  )
}

function optionsSummary(service: Service, values: Record<string, string>): string {
  return service.options
    .map((option) => {
      const value = values[option.key]
      if (!value) return ''
      const choice = option.choices?.find((item) => item.value === value)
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
  editorError.value = ''
  showItemsEditor.value = true
}

function addEditorItem(): void {
  editorError.value = ''
  const service = editorService.value
  if (!service) {
    editorError.value = 'Выберите услугу'
    return
  }
  const quantity = Number(editorQuantity.value)
  if (!Number.isInteger(quantity) || quantity < 1 || quantity > 1000) {
    editorError.value = 'Количество должно быть от 1 до 1000'
    return
  }
  for (const option of service.options) {
    const value = editorOptions.value[option.key]?.trim() ?? ''
    if (option.required && !value) {
      editorError.value = `Заполните опцию «${option.label}»`
      return
    }
  }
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
    editorError.value = 'В заказе должна остаться хотя бы одна услуга'
    return
  }
  editorSaving.value = true
  editorError.value = ''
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
    editorError.value = errorText(e, 'Не удалось изменить состав заказа')
  } finally {
    editorSaving.value = false
  }
}

</script>

<template>
  <div>
    <PageHeader
      :title="order ? `Заказ #${order.number || order.external_id || shortId(order.id)}` : `Заказ #${shortId(props.id)}`"
      description="Состав заказа, оборудование, оплата и история."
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
        <AppButton to="/orders" variant="ghost">
          <template #icon><AppIcon name="arrow-left" class="size-4" /></template>
          К списку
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
      {{ error || 'Заказ не найден' }}
      <AppButton variant="secondary" class="mt-3" @click="load">Повторить</AppButton>
    </div>

    <div v-else class="space-y-6">
      <p v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700">
        {{ error }}
      </p>

      <section class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200 bg-white px-4 py-3">
        <div>
          <p class="text-[11px] font-semibold uppercase tracking-wide text-slate-400">
            Ответственный за заказ
          </p>
          <p class="mt-0.5 text-sm font-medium text-slate-800">
            {{ order.engineer ? formatPersonName(order.engineer) : 'Не назначен' }}
          </p>
        </div>
        <AppButton
          v-if="canManage && order.status !== 'completed'"
          size="sm"
          variant="secondary"
          @click="openOrderEngineerModal"
        >
          {{ order.engineer ? 'Изменить' : 'Назначить' }}
        </AppButton>
      </section>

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
            variant="primary"
            @click="openTaskDetails(task)"
          >
            Открыть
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
                <DetailRow label="Выполнение">
                  {{ order.is_asap ? 'Как можно скорее' : formatDateTime(order.due_date) }}
                </DetailRow>
              </div>
            </section>
            <section v-if="manualEquipment.length" class="space-y-2 border-t border-slate-100 pt-3">
              <h3 class="text-sm font-semibold text-slate-900">Оборудование вне задач</h3>
              <div class="grid gap-2">
                <div
                  v-for="item in manualEquipment"
                  :key="item.key"
                  class="rounded-xl border border-slate-200 p-3"
                >
                  <p class="text-sm font-medium text-slate-900">{{ item.name }}</p>
                  <p v-if="item.model" class="mt-0.5 text-xs text-slate-500">Модель: {{ item.model }}</p>
                  <p v-if="item.serial_number" class="mt-0.5 text-xs text-slate-500">Серийный номер: {{ item.serial_number }}</p>
                  <p v-if="item.barcode" class="mt-0.5 font-mono text-xs text-slate-400">{{ item.barcode }}</p>
                  <p v-if="item.comment" class="mt-1 text-xs text-slate-600">{{ item.comment }}</p>
                </div>
              </div>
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
                    <AppBadge :tone="item.final ? 'success' : 'warning'">
                      {{ item.final ? 'Окончательный' : 'Не окончательный' }}
                    </AppBadge>
                  </div>
                  <p class="mt-0.5 whitespace-pre-line text-xs text-slate-600">
                    {{ item.reason || 'Причина не указана' }}
                  </p>
                  <p class="mt-1 text-xs text-slate-500">
                    Сумма: {{ formatPrice(item.amount, order.currency) }}
                  </p>
                  <AppButton
                    v-if="canManage && !item.final"
                    class="mt-2"
                    size="sm"
                    variant="secondary"
                    :disabled="!canFinalizeReturn(item)"
                    :loading="finalizingReturnId === item.id"
                    @click="finalizeReturn(item)"
                  >
                    Окончательный
                  </AppButton>
                </div>
              </div>
              <p
                v-if="hasNonFinalTaskReturn && !orderPaidAndCompleted"
                class="text-xs text-slate-500"
              >
                Окончательный отказ по задаче доступен только после оплаты и завершения заказа.
              </p>
            </section>
          </div>
        </template>

        <template #left-footer>
          <div class="mt-4 space-y-2 border-t border-slate-100 pt-3">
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
            <AppButton
              v-if="canManage && order.payment_status === 'unpaid' && order.status === 'ready'"
              block
              variant="success"
              :loading="actionLoading"
              :disabled="!allTasksDone"
              @click="confirmPayment"
            >
              Подтвердить оплату
            </AppButton>
            <p
              v-if="canManage && order.payment_status === 'unpaid' && order.status !== 'ready'"
              class="text-xs text-slate-500"
            >
              Подтверждение оплаты доступно после перехода заказа в «Готов».
            </p>
          </div>
        </template>
      </OrderSketchCard>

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
      description="Измените клиента, контакты, способ получения и дополнительные условия."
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
            placeholder="Выберите клиента"
            class="w-full"
          />
        </div>
        <AppInput
          v-model="editOrderForm.contactName"
          label="Контактное лицо"
          size="middle"
          required
        />
        <AppInput
          v-model="editOrderForm.contactPhone"
          label="Телефон"
          type="tel"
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
        <p v-if="editOrderError" class="text-sm text-red-600">{{ editOrderError }}</p>
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showEditOrderModal = false">Отмена</AppButton>
        <AppButton :loading="editOrderSaving" @click="saveOrderEdit">Сохранить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showOrderEngineerModal"
      title="Ответственный за заказ"
      description="Инженер будет назначен на все задачи этого заказа."
      @close="showOrderEngineerModal = false"
    >
      <AppSelect
        v-model="selectedOrderEngineerId"
        label="Инженер"
        :options="orderEngineerOptions"
        placeholder="Выберите инженера"
      />
      <p v-if="orderEngineerError" class="mt-3 text-sm text-red-600">{{ orderEngineerError }}</p>
      <template #footer>
        <AppButton variant="secondary" @click="showOrderEngineerModal = false">Отмена</AppButton>
        <AppButton
          :loading="orderEngineerSaving"
          :disabled="!selectedOrderEngineerId"
          @click="saveOrderEngineer"
        >
          Сохранить
        </AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showPurchasedEquipmentModal"
      title="Оборудование клиента"
      description="Купленные картриджи добавлены в оборудование клиента. Штрихкоды можно распечатать."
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
      description="Выберите новый статус и при необходимости добавьте комментарий."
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
          placeholder="Необязательно"
          :rows="3"
          :maxlength="2000"
        />
        <p v-if="statusError" class="rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
          {{ statusError }}
        </p>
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
      description="Можно удалить позиции, изменить количество и добавить услуги."
      @close="showItemsEditor = false"
    >
      <div class="space-y-4">
        <div v-if="editorItems.length === 0" class="rounded-xl border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500">
          В заказе не осталось услуг. Добавьте хотя бы одну.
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

        <p v-if="editorError" class="rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
          {{ editorError }}
        </p>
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
      description="Опишите, что именно сделано по этой услуге. Без описания отметить нельзя."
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
          placeholder="Например: заменил картридж, прочистил печатающую головку, проверил тестовую печать"
          :rows="5"
          :maxlength="2000"
          :error="itemError"
          hint="Обязательное поле, до 2000 символов."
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
      description="Новая цена должна быть выше начальной. Укажите причину изменения."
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
          :error="priceError"
        />

        <AppTextarea
          v-model="priceComment"
          label="Причина изменения"
          :rows="3"
          placeholder="Например: потребовалась замена дополнительного узла"
        />
      </div>

      <template #footer>
        <AppButton variant="secondary" @click="priceItem = null">Отмена</AppButton>
        <AppButton :loading="priceSaving" @click="saveItemPrice">
          Повысить цену
        </AppButton>
      </template>
    </AppModal>
    <a-modal
      :open="showTaskModal"
      title="Новая задача"
      :footer="null"
      width="720px"
      :mask-closable="false"
      @cancel="showTaskModal = false"
    >
      <div class="space-y-4">
        <AppSelect
          v-model="selectedTaskTypeId"
          label="Тип задачи"
          :options="taskTypes.map((type) => ({ value: type.id, label: type.name }))"
          placeholder="Выберите тип задачи"
        />
        <CartridgeTaskForm
          v-if="selectedTaskTypeId"
          :key="selectedTaskTypeId"
          :client-id="order?.client?.id || ''"
          :task-type-id="selectedTaskTypeId"
          :engineers="engineers"
          @saved="saveTask"
          @cancel="showTaskModal = false"
        />
        <p v-if="taskError" class="text-sm text-red-600">{{ taskError }}</p>
      </div>
    </a-modal>

    <a-modal
      :open="showEditTaskModal"
      title="Изменить задачу"
      :footer="null"
      width="720px"
      :mask-closable="false"
      @cancel="closeEditTask"
    >
      <div v-if="!order?.client" class="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800">
        Для задачи нужен клиент заказа.
      </div>
      <div v-else-if="editingTask && editTaskPayload" class="space-y-4">
        <p class="text-sm text-slate-500">
          Тип задачи: <span class="font-medium text-slate-900">{{ editingTask.task_type_name }}</span>
        </p>
        <a-spin :spinning="editTaskSaving">
          <CartridgeTaskForm
            :key="editingTask.id"
            :client-id="order?.client?.id || ''"
            :task-type-id="editingTask.task_type_id || ''"
            :initial-task="editTaskPayload"
            :engineers="engineers"
            lock-equipment
            submit-label="Сохранить"
            @saved="saveEditedTask"
            @cancel="closeEditTask"
          />
        </a-spin>
        <p v-if="editTaskError" class="text-sm text-red-600">{{ editTaskError }}</p>
      </div>
    </a-modal>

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
        <p v-if="productError" class="text-sm text-red-600">{{ productError }}</p>
        <a-space class="flex justify-end">
          <a-button @click="showProductModal = false">Отмена</a-button>
          <a-button type="primary" :loading="productSaving" @click="saveProduct">
            Добавить
          </a-button>
        </a-space>
      </a-form>
    </a-modal>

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
          placeholder="Укажите причину возврата"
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
        <p class="text-xs text-slate-500">
          Если возврат не окончательный, товар можно заменить — сумма из заказа не вычитается.
        </p>
        <p v-if="returnError" class="text-sm text-red-600">{{ returnError }}</p>
        <a-space class="flex justify-end">
          <a-button @click="showReturnModal = false">Отмена</a-button>
          <a-button type="primary" :loading="returnSaving" @click="saveProductReturn">
            Оформить возврат
          </a-button>
        </a-space>
      </div>
    </a-modal>

    <a-modal
      :open="showEquipmentModal"
      title="Добавить оборудование"
      :footer="null"
      @cancel="showEquipmentModal = false"
    >
      <a-form layout="vertical">
        <a-form-item label="Оборудование">
          <a-select
            v-model:value="selectedEquipmentId"
            :options="equipmentSaleOptions"
            :loading="equipmentLoading"
            placeholder="Выберите оборудование"
            show-search
            option-filter-prop="label"
          />
        </a-form-item>
        <p
          v-if="!equipmentLoading && equipmentSaleOptions.length === 0"
          class="text-sm text-slate-500"
        >
          Нет оборудования компании с ценой продажи.
        </p>
        <p v-if="equipmentError" class="text-sm text-red-600">{{ equipmentError }}</p>
        <a-space class="flex justify-end">
          <a-button @click="showEquipmentModal = false">Отмена</a-button>
          <a-button
            type="primary"
            :loading="equipmentSaving"
            :disabled="!selectedEquipmentId"
            @click="saveEquipment"
          >
            Добавить
          </a-button>
        </a-space>
      </a-form>
    </a-modal>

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
          <AppBadge :tone="TASK_STATUS_META[detailsTask.status].tone">
            {{ TASK_STATUS_META[detailsTask.status].label }}
          </AppBadge>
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
              <span class="text-slate-700">{{ product.product_name }} × {{ product.quantity }}</span>
              <span class="font-medium tabular-nums text-slate-900">
                {{ formatPrice(product.total_price ?? (product.unit_price ?? 0) * product.quantity, order?.currency) }}
              </span>
            </div>
          </div>
        </div>

        <div v-if="detailsTask.client_comment || detailsTask.work_done || detailsTask.postpone_reason" class="space-y-2">
          <div v-if="detailsTask.client_comment">
            <h3 class="text-sm font-semibold text-slate-900">
              {{ detailsTask.task_type_name === 'Общая' ? 'Описание задачи' : 'Комментарий' }}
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
          <p
            v-if="canManage && !(orderPaidAndCompleted && detailsTask.status === 'done')"
            class="mr-auto text-xs text-slate-500"
          >
            Возврат доступен после выполнения задачи, оплаты и завершения заказа.
          </p>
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
          placeholder="Укажите причину возврата"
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
        <p class="text-xs text-slate-500">
          <template v-if="orderPaidAndCompleted">
            Если возврат не окончательный, задача вернётся в «Возвращен» и сумму
            можно не вычитать. Окончательный возврат переводит задачу в «Отказ».
          </template>
          <template v-else>
            Окончательный отказ доступен только после оплаты и завершения заказа.
          </template>
        </p>
        <p v-if="taskReturnError" class="text-sm text-red-600">{{ taskReturnError }}</p>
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
          placeholder="Например: ожидаем запчасти"
        />
        <AppTextarea
          v-if="taskStatusTarget === 'done'"
          v-model="taskStatusWorkDone"
          label="Что сделано"
          :rows="4"
          :maxlength="2000"
          placeholder="Опишите результат работы"
        />
        <AppTextarea
          v-if="taskStatusTarget === 'refused'"
          v-model="taskStatusReason"
          label="Причина отказа"
          :rows="3"
          :maxlength="2000"
          placeholder="Укажите причину отказа"
        />
        <p v-if="taskStatusError" class="text-sm text-red-600">{{ taskStatusError }}</p>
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
