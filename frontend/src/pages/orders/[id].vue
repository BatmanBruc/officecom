<script setup lang="ts">
definePage({
  name: 'order-detail',
  props: true,
  meta: { layout: 'app', requiresAuth: true, title: 'Заказ' },
})

import { computed, onMounted, ref, watch } from 'vue'
import { message } from 'antdv-next'
import { useRouter } from 'vue-router'

import { ordersApi } from '@/api/orders'
import { clientEquipmentApi } from '@/api/clientEquipment'
import { equipmentApi } from '@/api/equipment'
import { productsApi } from '@/api/products'
import { servicesApi } from '@/api/services'
import { tasksApi } from '@/api/tasks'
import { taskTypesApi } from '@/api/taskTypes'
import { usersApi } from '@/api/users'
import { useBarcodeContext } from '@/composables/barcodeContext'
import CartridgeTaskForm from '@/components/domain/CartridgeTaskForm.vue'
import DetailRow from '@/components/domain/DetailRow.vue'
import OrderComposition, { type OrderCompositionTask } from '@/components/domain/OrderComposition.vue'
import ServiceOptionsFields from '@/components/domain/ServiceOptionsFields.vue'
import StatusBadge from '@/components/domain/StatusBadge.vue'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import AppTextarea from '@/components/ui/AppTextarea.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import {
  FULFILLMENT_LABELS,
  ORDER_STATUS_META,
  ORDER_STATUS_OPTIONS,
  PAYMENT_METHOD_LABELS,
  PAYMENT_STATUS_META,
} from '@/constants/orders'
import { useAuthStore } from '@/stores/auth'
import type {
  Order,
  OrderItem,
  OrderProduct,
  OrderStatus,
  OrderTask,
  OrderTaskPayload,
  Product,
  Service,
  TaskStatus,
  TaskType,
  User,
} from '@/types'
import { errorText } from '@/utils/errors'
import { formatDate, formatDateTime, formatPersonName, formatPrice, shortId } from '@/utils/format'

const props = defineProps<{ id: string }>()
const auth = useAuthStore()
const router = useRouter()

const order = ref<Order | null>(null)
const services = ref<Service[]>([])
const products = ref<Product[]>([])
const engineers = ref<User[]>([])
const loading = ref(true)
const actionLoading = ref(false)
const error = ref('')

const showProductModal = ref(false)
const selectedProductId = ref('')
const productQuantity = ref(1)
const productSaving = ref(false)
const productError = ref('')

const showTaskModal = ref(false)
const taskTypes = ref<TaskType[]>([])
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

const TASK_STATUS_LABELS: Record<TaskStatus, string> = {
  new: 'Новая',
  assigned: 'Назначена',
  in_progress: 'В работе',
  waiting: 'В ожидании',
  done: 'Выполнена',
  canceled: 'Отменена',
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
}

function eventLabel(type?: string): string {
  return (type && EVENT_LABELS[type]) || 'Событие'
}

const TASK_STATUS_TONES: Record<TaskStatus, 'neutral' | 'success' | 'warning' | 'danger' | 'info'> = {
  new: 'info',
  assigned: 'info',
  in_progress: 'warning',
  waiting: 'warning',
  done: 'success',
  canceled: 'danger',
}

const STATUS_TIMELINE_COLORS: Record<OrderStatus, string> = {
  new: '#3b82f6',
  ready_for_work: '#0ea5e9',
  waiting: '#f59e0b',
  return_to_client: '#94a3b8',
  issued: '#10b981',
  ready: '#22c55e',
  return_from_client: '#ef4444',
  in_work: '#f97316',
}

const canManage = computed(() => auth.role === 'manager' || auth.role === 'admin')
const isEngineer = computed(() => auth.role === 'engineer')
const isClient = computed(() => auth.role === 'client')
const isOwner = computed(() => order.value?.client?.id === auth.user?.id)
const isAssignedEngineer = computed(
  () => order.value?.engineer?.id === auth.user?.id,
)
const canMarkItems = computed(
  () =>
    order.value?.status === 'in_work' &&
    (canManage.value || (isEngineer.value && isAssignedEngineer.value)),
)
const completedItemsCount = computed(
  () => order.value?.items.filter((item) => item.completed_at).length ?? 0,
)
const progressTasks = computed(
  () => (order.value?.tasks ?? []).filter((task) => task.status !== 'canceled'),
)
const progressTotal = computed(() => {
  if (!order.value) return 0
  if (progressTasks.value.length > 0) return progressTasks.value.length
  return order.value.items.length
})
const completedProgress = computed(() => {
  if (!order.value) return 0
  if (progressTasks.value.length > 0) {
    return progressTasks.value.filter((task) => task.status === 'done').length
  }
  return completedItemsCount.value
})
const allTasksDone = computed(() =>
  (order.value?.tasks ?? [])
    .filter((task) => task.status !== 'canceled')
    .every((task) => task.status === 'done'),
)
const compositionItems = computed<OrderCompositionTask[]>(() =>
  (order.value?.tasks ?? []).map((task) => {
    const equipmentNames = task.equipment
      .map((item) => item.equipment_name || item.equipment_barcode)
      .filter(Boolean)
    const serviceNames = task.services.map((item) => item.service_name).filter(Boolean)
    const details = [...equipmentNames, ...serviceNames]
    const serviceTotal = task.services.reduce(
      (sum, item) => sum + (item.unit_price ?? 0) * item.quantity,
      0,
    )
    const productTotal = task.products.reduce(
      (sum, item) => sum + (item.unit_price ?? 0) * item.quantity,
      0,
    )
    return {
      key: task.id,
      title: `${task.task_type_name || 'Задача'}: ${details.join(' · ') || 'без оборудования'}`,
      subtitle: 'Задача по оборудованию клиента',
      price: serviceTotal + productTotal,
      products: task.products.map((item) => item.product_name),
      equipment: task.equipment.map((item) => ({
        id: item.client_equipment_id ?? undefined,
        name: item.equipment_name || item.equipment_barcode,
      })),
      statusLabel: TASK_STATUS_LABELS[task.status],
      statusTone: TASK_STATUS_TONES[task.status],
    }
  }),
)

async function openTaskEquipment(clientEquipmentId: number): Promise<void> {
  try {
    const link = await clientEquipmentApi.get(clientEquipmentId)
    const equipmentId = link.equipment_id ?? link.equipment?.id
    if (!equipmentId) {
      message.error('У оборудования не указан тип в каталоге')
      return
    }
    void router.push({ name: 'equipment-detail', params: { id: String(equipmentId) } })
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось открыть оборудование'))
  }
}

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

const displayProducts = computed<DisplayProduct[]>(() => {
  if (!order.value) return []
  const items: DisplayProduct[] = (order.value.products ?? []).map((item: OrderProduct) => ({
    id: item.id,
    key: `order-${item.id}`,
    name: item.product_name,
    quantity: item.quantity,
    unitPrice: item.unit_price,
    totalPrice: item.total_price,
    source: 'order',
  }))
  for (const task of order.value.tasks ?? []) {
    for (const item of task.products) {
      items.push({
        id: item.id,
        key: `task-${item.id}`,
        name: item.product_name,
        quantity: item.quantity,
        unitPrice: item.unit_price,
        totalPrice: item.total_price,
        source: 'task',
      })
    }
  }
  return items
})

const canAddProducts = computed(
  () => canManage.value || (isEngineer.value && isAssignedEngineer.value),
)
async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    order.value = await ordersApi.get(props.id)
  } catch (e) {
    error.value = errorText(e, 'Не удалось загрузить заказ')
  } finally {
    loading.value = false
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

async function loadProducts(): Promise<void> {
  if (!canManage.value && !isEngineer.value) return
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

function openTaskModal(): void {
  if (!order.value?.client) {
    message.error('Для задачи нужен клиент заказа')
    return
  }
  if (!canManage.value) {
    message.error('Добавлять задачи может менеджер или администратор')
    return
  }
  selectedTaskTypeId.value = taskTypes.value[0]?.id ?? ''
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
    equipment_ids: task.equipment.map((item) => item.client_equipment_id),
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

function removeProduct(item: DisplayProduct): void {
  if (!order.value || item.source !== 'order') return
  void runAction(() => ordersApi.removeProduct(order.value!.id, item.id))
}

onMounted(() => {
  void load()
  void loadEngineers()
  void loadServices()
  void loadProducts()
  void loadTaskTypes()
})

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

function claim(): void {
  if (!order.value) return
  void runAction(() => ordersApi.claim(order.value!.id))
}

function complete(): void {
  if (!order.value) return
  void runAction(() => ordersApi.complete(order.value!.id))
}

function openStatusModal(): void {
  if (!order.value) return
  statusValue.value = order.value.status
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

function take(): void {
  if (!order.value) return
  void runAction(() => ordersApi.take(order.value!.id))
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

function cancel(): void {
  if (!order.value) return
  void runAction(() => ordersApi.cancel(order.value!.id))
}

function confirmPayment(): void {
  if (!order.value) return
  void runAction(() => ordersApi.confirmPayment(order.value!.id))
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

const canCancel = computed(() => {
  if (!order.value) return false
  if (order.value.payment_status === 'paid') return false
  if (order.value.status !== 'new' && order.value.status !== 'in_work') return false
  if (canManage.value) return true
  return isClient.value && isOwner.value && order.value.status === 'new'
})

const canComplete = computed(() => {
  if (!order.value || order.value.status !== 'in_work') return false
  return canManage.value || (isEngineer.value && isAssignedEngineer.value)
})

const canTake = computed(() => {
  if (!order.value || order.value.status !== 'new') return false
  return isEngineer.value && isAssignedEngineer.value
})
</script>

<template>
  <div>
    <PageHeader
      :title="order ? `Заказ #${order.number || order.external_id || shortId(order.id)}` : `Заказ #${shortId(props.id)}`"
      description="Состав заказа, оборудование, оплата и история."
      eyebrow="Заказ"
    >
      <template #actions>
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

      <a-row :gutter="[24, 24]" class="items-start">
        <a-col :xs="24" :lg="15" :xl="16">
          <a-form layout="vertical" class="space-y-5">
            <section class="space-y-4 border-b border-slate-100 pb-5">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <h2 class="text-base font-semibold text-slate-900">Параметры заказа</h2>
                <div class="flex flex-wrap items-center gap-2">
                  <button
                    v-if="canManage"
                    type="button"
                    class="rounded-full transition hover:ring-2 hover:ring-brand-200 focus:outline-none focus-visible:ring-2 focus-visible:ring-brand-400"
                    title="Изменить статус"
                    @click="openStatusModal"
                  >
                    <StatusBadge :status="order.status" />
                  </button>
                  <StatusBadge v-else :status="order.status" />
                  <AppBadge v-if="order.is_asap" tone="danger">Срочно</AppBadge>
                </div>
              </div>

              <a-row :gutter="[16, 12]">
                <a-col :xs="24" :sm="12">
                  <p class="text-xs text-slate-500">Клиент</p>
                  <p class="mt-1 text-sm font-medium text-slate-900">
                    {{ order.client ? formatPersonName(order.client) : order.contact_name || 'Не указан' }}
                  </p>
                </a-col>
                <a-col :xs="24" :sm="12">
                  <p class="text-xs text-slate-500">Создан</p>
                  <p class="mt-1 text-sm font-medium text-slate-900">{{ formatDateTime(order.created_at) }}</p>
                </a-col>
                <a-col :xs="24" :sm="12">
                  <p class="text-xs text-slate-500">Выполнение</p>
                  <p class="mt-1 text-sm font-medium text-slate-900">
                    {{ order.is_asap ? 'Как можно скорее' : formatDateTime(order.due_date) }}
                  </p>
                </a-col>
              </a-row>
            </section>

            <OrderComposition
              :items="compositionItems"
              :count="order.tasks?.length ?? 0"
              :currency="order.currency"
              :can-add="canManage"
              :editable="canManage"
              add-label="Добавить задачу"
              empty-text="В заказе пока нет задач"
              @add="openTaskModal"
              @edit="openEditTask"
              @open-equipment="openTaskEquipment"
            />

            <section v-if="order.items.length" class="space-y-3 border-b border-slate-100 pb-5">
              <div class="flex items-center justify-between gap-3">
                <div>
                  <h2 class="text-base font-semibold text-slate-900">Услуги</h2>
                  <p class="mt-0.5 text-xs text-slate-500">Отдельные услуги из старых заказов</p>
                </div>
                <a-tag>{{ order.items.length }}</a-tag>
              </div>

              <div class="space-y-3">
                <div
                  v-for="item in order.items"
                  :key="item.id"
                  class="rounded-xl border border-slate-200 p-3.5"
                >
                  <div class="flex items-start justify-between gap-4">
                    <div class="min-w-0">
                      <div class="flex flex-wrap items-center gap-2">
                        <p class="text-sm font-medium text-slate-900">{{ item.service_name }}</p>
                        <AppBadge v-if="item.completed_at" tone="success">Выполнено</AppBadge>
                      </div>
                      <p v-if="item.options.length" class="mt-0.5 text-xs text-slate-500">
                        {{ item.options.map((option) => `${option.label}: ${option.value_label ?? option.value}`).join(' · ') }}
                      </p>
                      <p v-if="item.comment" class="mt-1 whitespace-pre-line text-xs text-slate-600">
                        Комментарий: {{ item.comment }}
                      </p>
                      <p class="mt-1 text-xs text-slate-500">
                        {{ item.quantity }} × {{ formatPrice(item.unit_price, order.currency) }}
                      </p>
                      <p
                        v-if="item.initial_unit_price && item.initial_unit_price !== item.unit_price"
                        class="mt-0.5 text-xs text-slate-400"
                      >
                        Начальная цена: {{ formatPrice(item.initial_unit_price, order.currency) }}
                      </p>
                      <p v-if="item.price_adjustment_comment" class="mt-1 text-xs text-amber-700">
                        Изменение цены: {{ item.price_adjustment_comment }}
                      </p>
                    </div>
                    <span class="shrink-0 text-sm font-semibold tabular-nums text-slate-900">
                      {{ formatPrice(item.total_price, order.currency) }}
                    </span>
                  </div>

                  <div v-if="item.completed_at" class="mt-2 rounded-lg border border-emerald-100 bg-emerald-50/60 px-3 py-2">
                    <p class="text-xs font-medium text-emerald-800">Что сделано</p>
                    <p class="mt-0.5 whitespace-pre-line text-xs text-emerald-900">{{ item.work_done }}</p>
                    <p class="mt-1 text-xs text-emerald-700">{{ formatDate(item.completed_at) }}</p>
                  </div>

                  <div v-if="canMarkItems" class="mt-2 flex flex-wrap gap-2">
                    <AppButton v-if="!item.completed_at" size="sm" variant="secondary" @click="openCompleteItem(item)">
                      Отметить выполненной
                    </AppButton>
                    <AppButton size="sm" variant="ghost" @click="openPriceItem(item)">
                      Изменить цену
                    </AppButton>
                  </div>
                </div>
              </div>
            </section>

            <section class="space-y-3 border-b border-slate-100 pb-5">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <div>
                  <h2 class="text-base font-semibold text-slate-900">Товары</h2>
                  <p class="mt-0.5 text-xs text-slate-500">Добавлены отдельно и использованы в задачах</p>
                </div>
                <div class="flex items-center gap-2">
                  <a-button v-if="canAddProducts" @click="openProductModal">
                    <template #icon><AppIcon name="plus" class="size-4" /></template>
                    Добавить товар
                  </a-button>
                  <a-tag>{{ displayProducts.length }}</a-tag>
                </div>
              </div>

              <div v-if="displayProducts.length" class="space-y-2">
                <div
                  v-for="item in displayProducts"
                  :key="item.key"
                  class="flex items-start justify-between gap-3 rounded-xl border border-slate-200 p-3.5"
                >
                  <div class="min-w-0">
                    <p class="text-sm font-medium text-slate-900">{{ item.name }}</p>
                    <p class="mt-0.5 text-xs text-slate-500">
                      {{ item.quantity }} шт.
                      <span v-if="item.source === 'task'"> · из задачи</span>
                      <span v-else> · добавлен отдельно</span>
                    </p>
                  </div>
                  <div class="flex shrink-0 items-center gap-2">
                    <span v-if="item.totalPrice !== undefined" class="text-sm font-semibold tabular-nums text-slate-900">
                      {{ formatPrice(item.totalPrice, order.currency) }}
                    </span>
                    <a-button
                      v-if="canAddProducts && item.source === 'order'"
                      type="text"
                      danger
                      size="small"
                      @click="removeProduct(item)"
                    >
                      Удалить
                    </a-button>
                  </div>
                </div>
              </div>
              <p v-else class="text-sm text-slate-500">Товары пока не добавлены.</p>
            </section>

            <section v-if="manualEquipment.length" class="space-y-3 border-b border-slate-100 pb-5">
              <div class="flex items-center justify-between gap-3">
                <h2 class="text-base font-semibold text-slate-900">Оборудование клиента</h2>
                <a-tag>{{ manualEquipment.length }}</a-tag>
              </div>
              <div class="grid gap-3 sm:grid-cols-2">
                <div
                  v-for="item in manualEquipment"
                  :key="item.key"
                  class="rounded-xl border border-slate-200 p-3.5"
                >
                  <p class="text-sm font-medium text-slate-900">{{ item.name }}</p>
                  <p v-if="item.model" class="mt-0.5 text-xs text-slate-500">Модель: {{ item.model }}</p>
                  <p v-if="item.serial_number" class="mt-0.5 text-xs text-slate-500">Серийный номер: {{ item.serial_number }}</p>
                  <p v-if="item.barcode" class="mt-0.5 font-mono text-xs text-slate-400">{{ item.barcode }}</p>
                  <p v-if="item.comment" class="mt-1 text-xs text-slate-600">{{ item.comment }}</p>
                </div>
              </div>
            </section>

            <section class="space-y-4 border-b border-slate-100 pb-5">
              <h2 class="text-base font-semibold text-slate-900">Дополнительно</h2>
              <div>
                <p class="mb-1.5 text-sm font-medium text-slate-700">Комментарий к заказу</p>
                <p class="whitespace-pre-line rounded-xl border border-slate-200 bg-slate-50/60 px-3.5 py-3 text-sm text-slate-700">
                  {{ order.comment || 'Комментарий не указан' }}
                </p>
              </div>
              <div class="grid gap-x-6 gap-y-2 sm:grid-cols-2">
                <DetailRow label="Способ получения">{{ FULFILLMENT_LABELS[order.fulfillment_type] }}</DetailRow>
                <DetailRow label="Адрес">{{ order.address || '—' }}</DetailRow>
                <DetailRow label="Контактное лицо">{{ order.contact_name || '—' }}</DetailRow>
                <DetailRow label="Телефон">{{ order.contact_phone || '—' }}</DetailRow>
                <DetailRow label="Менеджер">{{ order.manager ? formatPersonName(order.manager) : '—' }}</DetailRow>
                <DetailRow v-if="order.master" label="Мастер">{{ order.master }}</DetailRow>
              </div>
            </section>

            <section class="space-y-4">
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
          </a-form>
        </a-col>

        <a-col :xs="24" :lg="9" :xl="8">
          <div class="space-y-5 lg:sticky lg:top-6">
            <section class="space-y-4 rounded-2xl border border-slate-200 bg-slate-50/70 p-4">
              <div class="flex items-center justify-between gap-3">
                <h2 class="text-base font-semibold text-slate-900">Цена и оплата</h2>
                <AppBadge :tone="PAYMENT_STATUS_META[order.payment_status].tone">
                  {{ PAYMENT_STATUS_META[order.payment_status].label }}
                </AppBadge>
              </div>

              <div>
                <p class="text-xs text-slate-500">Начальная стоимость</p>
                <p class="mt-1 text-3xl font-semibold tracking-tight tabular-nums text-slate-900">
                  {{ formatPrice(order.total_price, order.currency) }}
                </p>
              </div>

              <dl class="divide-y divide-slate-200/70">
                <DetailRow label="Способ">{{ PAYMENT_METHOD_LABELS[order.payment_method] }}</DetailRow>
                <DetailRow label="Сумма">{{ formatPrice(order.total_price, order.currency) }}</DetailRow>
                <DetailRow label="Оплачено">{{ formatDate(order.paid_at) }}</DetailRow>
              </dl>

              <AppButton
                v-if="canManage && order.payment_status === 'unpaid' && order.status !== 'return_to_client'"
                block
                variant="success"
                :loading="actionLoading"
                :disabled="!allTasksDone"
                @click="confirmPayment"
              >
                Подтвердить оплату
              </AppButton>
              <p v-if="canManage && order.payment_status === 'unpaid' && !allTasksDone" class="text-xs text-slate-500">
                Подтверждение оплаты станет доступно после выполнения всех задач.
              </p>
            </section>
          </div>
        </a-col>
      </a-row>
    </div>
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
          :options="ORDER_STATUS_OPTIONS"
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
      <div v-if="!order?.client" class="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800">
        Для задачи нужен клиент заказа.
      </div>
      <div v-else class="space-y-4">
        <AppSelect
          v-model="selectedTaskTypeId"
          label="Тип задачи"
          :options="taskTypes.map((type) => ({ value: type.id, label: type.name }))"
          placeholder="Выберите тип задачи"
        />
        <CartridgeTaskForm
          v-if="selectedTaskTypeId"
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
  </div>
</template>

