<script setup lang="ts">
definePage({
  name: 'order-new',
  meta: { layout: 'app', requiresAuth: true, roles: ['client', 'manager', 'admin'], title: 'Новый заказ' },
})

import { message } from 'antdv-next'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import { ordersApi } from '@/api/orders'
import { clientEquipmentApi } from '@/api/clientEquipment'
import { equipmentApi } from '@/api/equipment'
import { productsApi } from '@/api/products'
import { servicesApi } from '@/api/services'
import { taskTypesApi } from '@/api/taskTypes'
import { usersApi } from '@/api/users'
import { useBarcodeContext } from '@/composables/barcodeContext'
import CartridgeTaskForm from '@/components/domain/CartridgeTaskForm.vue'
import ServiceOptionsFields from '@/components/domain/ServiceOptionsFields.vue'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import EntitySelect, { type EntitySelectOption } from '@/components/ui/EntitySelect.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import AppTextarea from '@/components/ui/AppTextarea.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { PAYMENT_STATUS_META } from '@/constants/orders'
import { useAuthStore } from '@/stores/auth'
import type {
  CreateOrderItemPayload,
  EquipmentItem,
  FulfillmentType,
  OrderTaskPayload,
  PaymentMethod,
  Product,
  Service,
  TaskType,
  User,
} from '@/types'
import { errorText } from '@/utils/errors'
import { formatPersonName, formatPrice } from '@/utils/format'

interface CartItem {
  key: string
  service: Service
  options: Record<string, string>
  comment: string
  quantity: number
  unitPrice: number
}

interface TaskDraft {
  key: string
  payload: OrderTaskPayload
  label: string
  total: number
  equipmentName: string
  equipmentId: number
  serviceNames: string[]
  productNames: string[]
}

interface SaleDraft {
  key: string
  name: string
  price: number
  productId?: string
  equipmentId?: number
  quantity: number
}

const auth = useAuthStore()
const router = useRouter()

const canManageOrders = computed(
  () => auth.role === 'manager' || auth.role === 'admin',
)
const isDelivery = computed(() => form.fulfillment === 'delivery')

const services = ref<Service[]>([])
const clients = ref<User[]>([])
const engineers = ref<User[]>([])
const cartItems = ref<CartItem[]>([])
const taskItems = ref<TaskDraft[]>([])
const draftProducts = ref<SaleDraft[]>([])
const products = ref<Product[]>([])
const saleEquipment = ref<EquipmentItem[]>([])
const showProductModal = ref(false)
const selectedProductId = ref('')
const productQuantity = ref(1)
const productsLoading = ref(false)
const productError = ref('')
const showEquipmentModal = ref(false)
const selectedEquipmentId = ref('')
const equipmentSaleLoading = ref(false)
const equipmentError = ref('')
const loading = ref(false)
const saving = ref(false)

const showAddService = ref(false)
const showTaskTypePicker = ref(false)
const showTaskForm = ref(false)
const showClientModal = ref(false)
const clientSaving = ref(false)
const clientError = ref('')
const clientSearchLoading = ref(false)
const selectedClientOption = ref<EntitySelectOption>()
const clientForm = reactive({
  last_name: '',
  first_name: '',
  middle_name: '',
  phone: '',
})
const selectedTaskTypeId = ref('')
const editingTaskKey = ref('')
const taskTypes = ref<TaskType[]>([])
const defaultTaskTypeId = computed(
  () =>
    taskTypes.value.find((type) => type.code === 'cartridge_work')?.id ??
    taskTypes.value[0]?.id ??
    '',
)
const selectedServiceId = ref('')
const selectedOptions = ref<Record<string, string>>({})
const quantity = ref(1)
const addError = ref('')
const serviceComment = ref('')

const form = reactive({
  clientId: '',
  engineerId: '',
  contactName: '',
  contactPhone: '',
  fulfillment: 'pickup' as FulfillmentType,
  address: '',
  comment: '',
  isAsap: false,
  dueDate: '',
  paymentMethod: 'cash' as PaymentMethod,
})

const selectedService = computed(
  () => services.value.find((service) => service.id === selectedServiceId.value) ?? null,
)

const clientOptions = computed<EntitySelectOption[]>(() => {
  const options: EntitySelectOption[] = clients.value.map((client) => ({
    value: client.id,
    label: formatPersonName(client),
    description: client.phone ?? '',
  }))
  if (
    selectedClientOption.value &&
    !options.some((option) => option.value === selectedClientOption.value?.value)
  ) {
    options.unshift(selectedClientOption.value)
  }
  return options
})

const taskTypeOptions = computed(() =>
  taskTypes.value.map((type) => ({ value: type.id, label: type.name })),
)
const engineerOptions = computed(() =>
  engineers.value.map((engineer) => ({
    value: engineer.id,
    label: formatPersonName(engineer),
  })),
)

const selectedTaskType = computed(
  () => taskTypes.value.find((type) => type.id === selectedTaskTypeId.value) ?? null,
)

const editingTask = computed(
  () => taskItems.value.find((item) => item.key === editingTaskKey.value) ?? null,
)

const cartTotal = computed(() =>
  cartItems.value.reduce((total, item) => total + item.quantity * item.unitPrice, 0) +
  taskItems.value.reduce((total, item) => total + item.total, 0) +
  draftProducts.value.reduce((total, item) => total + item.quantity * item.price, 0),
)
const cartCurrency = computed(() => cartItems.value[0]?.service.currency ?? 'RUB')
const productOptions = computed(() =>
  products.value.map((product) => ({
    value: product.id,
    label: `${product.name} · ${formatPrice(product.price)}`,
  })),
)
const saleEquipmentOptions = computed(() =>
  saleEquipment.value.map((item) => ({
    value: String(item.id),
    label: `${item.name}${item.barcode ? ` · ${item.barcode}` : ''} · ${formatPrice(item.sale_price)}`,
  })),
)
const fulfillmentOptions: { value: FulfillmentType; label: string; hint: string }[] = [
  { value: 'pickup', label: 'Самовывоз', hint: 'Клиент привезёт оборудование сам' },
  { value: 'remote', label: 'Удалённо', hint: 'Работа выполняется без выезда' },
  { value: 'delivery', label: 'Выезд', hint: 'Нужен адрес и выезд инженера' },
]

const fulfillmentSelectOptions = computed(() =>
  fulfillmentOptions.map(({ value, label }) => ({ value, label })),
)
const fulfillmentHint = computed(
  () =>
    fulfillmentOptions.find((option) => option.value === form.fulfillment)?.hint ?? '',
)

function taskTitle(task: TaskDraft): string {
  return task.label.split(':')[0] || task.label
}

function taskEngineerName(task: TaskDraft): string {
  if (!task.payload.engineer_id) return 'Не назначен'
  const engineer = engineers.value.find((item) => item.id === task.payload.engineer_id)
  return engineer ? formatPersonName(engineer) : 'Инженер'
}

function taskTypeForEquipment(equipmentTypeId?: number): TaskType | undefined {
  if (equipmentTypeId) {
    const matched = taskTypes.value.filter((type) =>
      type.equipment.some((item) => item.equipment_type_id === equipmentTypeId),
    )
    const specialized = matched.find((type) => type.code !== 'ordinary')
    if (specialized) return specialized
    if (matched.length > 0) return matched[0]
  }
  return (
    taskTypes.value.find((type) => type.code === 'cartridge_work') ??
    taskTypes.value.find((type) => type.equipment.length > 0) ??
    taskTypes.value[0]
  )
}

async function load(): Promise<void> {
  loading.value = true
  try {
    services.value = await servicesApi.list({ limit: 100 })
    if (canManageOrders.value) {
      const [engineerPage, types] = await Promise.all([
        usersApi.list({ role: 'engineer', limit: 100 }),
        taskTypesApi.list(),
      ])
      engineers.value = engineerPage.items
      taskTypes.value = types
    }
  } catch (e) {
    showError(errorText(e, 'Не удалось загрузить каталог и участников'))
  } finally {
    loading.value = false
  }
}

onMounted(load)

watch(
  () => form.isAsap,
  (value) => {
    if (value) form.dueDate = ''
  },
)

watch(
  () => form.clientId,
  (value, previous) => {
    if (!previous || value === previous) return
    taskItems.value = []
    draftProducts.value = draftProducts.value.filter((item) => !item.equipmentId)
    editingTaskKey.value = ''
    showTaskForm.value = false
    showTaskTypePicker.value = false
    message.info('Клиент изменён — задачи и оборудование очищены')
  },
)

watch(
  () => form.engineerId,
  (value, previous) => {
    if (value) {
      applyOrderEngineerToTasks()
      return
    }
    if (!previous) return
    for (const task of taskItems.value) {
      if (task.payload.engineer_id === previous) {
        delete task.payload.engineer_id
      }
    }
  },
)

watch(addError, (value) => {
  if (value) message.error(value)
})

watch(selectedServiceId, () => {
  selectedOptions.value = {}
  addError.value = ''
  serviceComment.value = ''
})


function openAddService(): void {
  selectedServiceId.value = services.value[0]?.id ?? ''
  selectedOptions.value = {}
  serviceComment.value = ''
  quantity.value = 1
  addError.value = ''
  showAddService.value = true
}

function choiceDelta(service: Service, key: string, value: string): number {
  const option = service.options.find((item) => item.key === key)
  if (!option || option.type !== 'select') return 0
  return option.choices?.find((choice) => choice.value === value)?.price_delta ?? 0
}

function unitPrice(service: Service, values: Record<string, string>): number {
  return service.options.reduce(
    (price, option) => price + choiceDelta(service, option.key, values[option.key] ?? ''),
    service.base_price,
  )
}

function optionSummary(service: Service, values: Record<string, string>): string {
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

function validateOptions(service: Service): boolean {
  for (const option of service.options) {
    const value = selectedOptions.value[option.key]?.trim() ?? ''
    if (option.required && !value) {
      addError.value = `Заполните опцию «${option.label}»`
      return false
    }
    if (option.type === 'select' && value && !option.choices?.some((choice) => choice.value === value)) {
      addError.value = `Недопустимое значение опции «${option.label}»`
      return false
    }
  }
  return true
}

async function addToCart(): Promise<void> {
  addError.value = ''
  const service = selectedService.value
  if (!service) {
    addError.value = 'Выберите услугу'
    return
  }
  if (!validateOptions(service)) return

  const count = Number(quantity.value)
  if (!Number.isInteger(count) || count < 1 || count > 1000) {
    addError.value = 'Количество должно быть от 1 до 1000'
    return
  }

  cartItems.value.push({
    key: `${service.id}-${Date.now()}-${cartItems.value.length}`,
    service,
    options: { ...selectedOptions.value },
    comment: serviceComment.value.trim(),
    quantity: count,
    unitPrice: unitPrice(service, selectedOptions.value),
  })
  showAddService.value = false
}

function removeItem(key: string): void {
  cartItems.value = cartItems.value.filter((item) => item.key !== key)
}

let clientSearchTimer: ReturnType<typeof setTimeout> | undefined

async function searchClients(query: string): Promise<void> {
  if (clientSearchTimer) clearTimeout(clientSearchTimer)
  const value = query.trim()
  if (!value) {
    clients.value = []
    clientSearchLoading.value = false
    return
  }
  clientSearchTimer = setTimeout(async () => {
    clientSearchLoading.value = true
    try {
      const data = await usersApi.list({ role: 'client', search: value, limit: 5 })
      clients.value = data.items
    } catch {
      clients.value = []
    } finally {
      clientSearchLoading.value = false
    }
  }, 300)
}

function selectClient(option: EntitySelectOption | undefined): void {
  selectedClientOption.value = option
  if (!option) return
  const client = clients.value.find((item) => item.id === option.value)
  if (!client) return
  // Подставляем контактные данные из профиля, не затирая уже введённые.
  if (!form.contactName.trim()) form.contactName = formatPersonName(client)
  if (!form.contactPhone.trim()) form.contactPhone = client.phone ?? ''
}

function openClientModal(): void {
  clientForm.last_name = ''
  clientForm.first_name = ''
  clientForm.middle_name = ''
  clientForm.phone = ''
  clientError.value = ''
  showClientModal.value = true
}

async function createClient(): Promise<void> {
  clientError.value = ''
  if (!clientForm.last_name.trim() || !clientForm.first_name.trim()) {
    clientError.value = 'Укажите фамилию и имя'
    return
  }
  if (!clientForm.phone.trim()) {
    clientError.value = 'Укажите телефон'
    return
  }
  clientSaving.value = true
  try {
    const stamp = Date.now()
    const client = await usersApi.create({
      last_name: clientForm.last_name.trim(),
      first_name: clientForm.first_name.trim(),
      middle_name: clientForm.middle_name.trim(),
      phone: clientForm.phone.trim(),
      email: `client-${stamp}@officecom.local`,
      password: `Client-${stamp}!`,
      role: 'client',
    })
    clients.value = [...clients.value, client]
    selectedClientOption.value = {
      value: client.id,
      label: formatPersonName(client),
      description: client.phone ?? '',
    }
    form.clientId = client.id
    showClientModal.value = false
    message.success('Клиент создан')
  } catch (caught) {
    clientError.value = errorText(caught, 'Не удалось создать клиента')
  } finally {
    clientSaving.value = false
  }
}

function openTaskForm(): void {
  editingTaskKey.value = ''
  selectedTaskTypeId.value = defaultTaskTypeId.value
  showTaskTypePicker.value = true
}

function editTask(item: TaskDraft): void {
  editingTaskKey.value = item.key
  selectedTaskTypeId.value = item.payload.task_type_id
  showTaskForm.value = true
}

function closeTaskForm(): void {
  showTaskForm.value = false
  editingTaskKey.value = ''
}

function continueTaskForm(): void {
  if (!selectedTaskTypeId.value) {
    showError('Выберите тип задачи')
    return
  }
  showTaskTypePicker.value = false
  showTaskForm.value = true
}

function addTask(value: {
  tasks: {
    payload: OrderTaskPayload
    label: string
    total: number
    equipmentName: string
    equipmentId: number
    serviceNames: string[]
    productNames: string[]
  }[]
  total: number
}): void {
  if (editingTaskKey.value) {
    const index = taskItems.value.findIndex((item) => item.key === editingTaskKey.value)
    if (index >= 0 && value.tasks.length > 0) {
      const [first, ...rest] = value.tasks
      taskItems.value[index] = {
        key: editingTaskKey.value,
        ...first,
      }
      for (const task of rest) {
        taskItems.value.push({
          key: `task-${Date.now()}-${taskItems.value.length}`,
          ...task,
        })
      }
    }
  } else {
    for (const task of value.tasks) {
      taskItems.value.push({
        key: `task-${Date.now()}-${taskItems.value.length}`,
        ...task,
      })
    }
  }
  closeTaskForm()
}

function applyOrderEngineerToTasks(): void {
  if (!form.engineerId) return
  for (const task of taskItems.value) {
    task.payload.engineer_id = form.engineerId
  }
}

function removeTask(key: string): void {
  taskItems.value = taskItems.value.filter((item) => item.key !== key)
}

function openEquipmentPage(equipmentId: number): void {
  if (!equipmentId) return
  const href = router.resolve({
    name: 'equipment-detail',
    params: { id: String(equipmentId) },
  }).href
  window.open(href, '_blank')
}

async function addProductToOrderDraft(code: string): Promise<void> {
  if (!canManageOrders.value) return
  try {
    const page = await productsApi.list({ search: code, limit: 5 })
    const product = page.items.find((item) => item.barcode === code)
    if (!product) {
      message.error(`Товар со штрихкодом ${code} не найден`)
      return
    }
    addDraftProduct({
      name: product.name,
      price: product.price,
      productId: product.id,
    })
  } catch (caught) {
    showError(errorText(caught, 'Не удалось добавить товар в заказ'))
  }
}

async function loadProductsCatalog(): Promise<void> {
  productsLoading.value = true
  productError.value = ''
  try {
    const page = await productsApi.list({ limit: 100 })
    products.value = page.items
  } catch (caught) {
    products.value = []
    productError.value = errorText(caught, 'Не удалось загрузить товары')
  } finally {
    productsLoading.value = false
  }
}

function openProductModal(): void {
  if (!canManageOrders.value) return
  selectedProductId.value = ''
  productQuantity.value = 1
  productError.value = ''
  showProductModal.value = true
  if (products.value.length === 0) void loadProductsCatalog()
}

function addSelectedProduct(): void {
  const product = products.value.find((item) => item.id === selectedProductId.value)
  if (!product) {
    productError.value = 'Выберите товар'
    return
  }
  addDraftProduct({
    name: product.name,
    price: product.price,
    productId: product.id,
    quantity: productQuantity.value,
  })
  showProductModal.value = false
}

async function loadSaleEquipment(): Promise<void> {
  equipmentSaleLoading.value = true
  equipmentError.value = ''
  try {
    const page = await equipmentApi.list({ limit: 100 })
    saleEquipment.value = page.items.filter(
      (item) => item.owner_type === 'company' && item.sale_price > 0,
    )
  } catch (caught) {
    saleEquipment.value = []
    equipmentError.value = errorText(caught, 'Не удалось загрузить оборудование')
  } finally {
    equipmentSaleLoading.value = false
  }
}

function openEquipmentModal(): void {
  if (!canManageOrders.value) return
  selectedEquipmentId.value = ''
  equipmentError.value = ''
  showEquipmentModal.value = true
  void loadSaleEquipment()
}

function addSelectedEquipment(): void {
  const equipment = saleEquipment.value.find(
    (item) => String(item.id) === selectedEquipmentId.value,
  )
  if (!equipment) {
    equipmentError.value = 'Выберите оборудование'
    return
  }
  addDraftProduct({
    name: equipment.name,
    price: equipment.sale_price,
    equipmentId: equipment.id,
  })
  showEquipmentModal.value = false
}

function addDraftProduct(input: {
  name: string
  price: number
  productId?: string
  equipmentId?: number
  quantity?: number
}): void {
  if (input.equipmentId) {
    const sameEquipment = draftProducts.value.find((item) => item.equipmentId === input.equipmentId)
    if (sameEquipment) {
      message.info('Это оборудование уже добавлено в заказ')
      return
    }
  }
  const existing = input.productId && !input.equipmentId
    ? draftProducts.value.find((item) => item.productId === input.productId && !item.equipmentId)
    : undefined
  const quantity = Math.max(1, input.quantity ?? 1)
  if (existing) {
    existing.quantity += quantity
  } else {
    draftProducts.value.push({
      key: `sale-${Date.now()}-${draftProducts.value.length}`,
      name: input.name,
      price: input.price,
      productId: input.productId,
      equipmentId: input.equipmentId,
      quantity,
    })
  }
  message.success(`В заказ добавлено: ${input.name}`)
}

async function addCompanyEquipmentToDraft(code: string): Promise<void> {
  const page = await equipmentApi.list({ search: code, limit: 5 })
  const equipment = page.items.find((item) => item.barcode === code)
  if (!equipment) {
    message.error('Оборудование не найдено')
    return
  }
  if (equipment.owner_type !== 'company') {
    message.error('Оборудование принадлежит клиенту')
    return
  }
  if (equipment.sale_price <= 0) {
    message.error('У оборудования не указана цена продажи')
    return
  }
  addDraftProduct({
    name: equipment.name,
    price: equipment.sale_price,
    equipmentId: equipment.id,
  })
}

function removeDraftProduct(key: string): void {
  draftProducts.value = draftProducts.value.filter((item) => item.key !== key)
}

useBarcodeContext({
  id: 'order-new.product-draft',
  routes: ['order-new'],
  priority: 50,
  handle: (code) => {
    if (!code.startsWith('20') || !canManageOrders.value) return false
    void addProductToOrderDraft(code)
    return true
  },
})

async function addTaskByCartridgeBarcode(code: string): Promise<void> {
  if (!code.startsWith('24')) return
  try {
    const page = await clientEquipmentApi.list({ search: code, limit: 5 })
    const equipmentItem = page.items.find(
      (item) => item.barcode === code || item.equipment?.barcode === code,
    )
    if (!equipmentItem) {
      const companyPage = await equipmentApi.list({ search: code, limit: 5 })
      const companyEquipment = companyPage.items.find((item) => item.barcode === code)
      if (companyEquipment?.owner_type === 'company') {
        await addCompanyEquipmentToDraft(code)
        return
      }
      message.error(`Картридж со штрихкодом ${code} не найден`)
      return
    }
    if (equipmentItem.equipment?.owner_type === 'company') {
      await addCompanyEquipmentToDraft(code)
      return
    }
    if (
      form.clientId &&
      equipmentItem.client_id &&
      equipmentItem.client_id !== form.clientId
    ) {
      const ownerName = equipmentItem.client
        ? formatPersonName(equipmentItem.client)
        : equipmentItem.client_name || 'другому клиенту'
      message.error(`Оборудование принадлежит клиенту: ${ownerName}`)
      return
    }
    if (!equipmentItem.client_id) {
      message.error('Картридж не привязан к клиенту')
      return
    }
    if (!form.clientId) {
      form.clientId = equipmentItem.client_id
    }
    selectedClientOption.value = {
      value: equipmentItem.client_id,
      label: equipmentItem.client
        ? formatPersonName(equipmentItem.client)
        : equipmentItem.client_name || 'Клиент',
      description: equipmentItem.client?.phone ?? equipmentItem.client_phone ?? '',
    }
    if (taskItems.value.some((item) => item.payload.equipment_ids.includes(equipmentItem.id))) {
      message.info('Задача для этого картриджа уже добавлена')
      return
    }
    if (taskTypes.value.length === 0) {
      message.error('Нет доступного типа задачи')
      return
    }
    const type = taskTypeForEquipment(equipmentItem.equipment?.type_id)
    if (!type) {
      message.error('Нет подходящего типа задачи')
      return
    }
    const defaultService =
      type.services.find((item) => item.is_default) ?? type.services[0]
    if (!defaultService) {
      message.error('В типе задачи не настроена услуга')
      return
    }
    const serviceName = defaultService.service?.name ?? 'Услуга'
    taskItems.value.push({
      key: `task-${Date.now()}-${taskItems.value.length}`,
      payload: {
        task_type_id: type.id,
        ...(form.engineerId ? { engineer_id: form.engineerId } : {}),
        equipment_ids: [equipmentItem.id],
        service_selections: [
          {
            task_type_service_id: defaultService.id,
            service_id: defaultService.service_id,
          },
        ],
        product_selections: [],
      },
      label: `${type.name}: ${equipmentItem.name} · ${serviceName}`,
      total: defaultService.service?.base_price ?? 0,
      equipmentName: equipmentItem.equipment?.name || equipmentItem.name,
      equipmentId: equipmentItem.equipment_id,
      serviceNames: [serviceName],
      productNames: [],
    })
    message.success(`Добавлена задача для картриджа ${equipmentItem.name}`)
  } catch (caught) {
    showError(errorText(caught, 'Не удалось найти картридж по штрихкоду'))
  }
}

useBarcodeContext({
  id: 'order-new.cartridge-task',
  routes: ['order-new'],
  priority: 20,
  isActive: () => !showTaskForm.value && !showTaskTypePicker.value,
  handle: (code) => {
    if (!code.startsWith('24')) return false
    void addTaskByCartridgeBarcode(code)
    return true
  },
})

function showError(text: string): void {
  message.error(text)
}

async function submit(): Promise<void> {
  if (
    cartItems.value.length === 0 &&
    taskItems.value.length === 0 &&
    draftProducts.value.length === 0
  ) {
    showError('Добавьте услугу, задачу или товар')
    return
  }
  if (cartItems.value.length > 0 && taskItems.value.length > 0) {
    showError('Нельзя одновременно добавлять услуги и задачи')
    return
  }
  if (isDelivery.value && !form.address.trim()) {
    showError('Для выезда нужен адрес')
    return
  }

  const items: CreateOrderItemPayload[] = cartItems.value.map((item) => ({
    service_id: item.service.id,
    ...(item.comment ? { comment: item.comment } : {}),
    options: item.options,
    quantity: item.quantity,
  }))
  const tasks = taskItems.value.map((item) => item.payload)
  const useTasks = tasks.length > 0
  const orderItems = useTasks
    ? { tasks }
    : cartItems.value.length > 0
      ? { items }
      : {}

  saving.value = true
  try {
    const order = await ordersApi.create({
      ...orderItems,
      ...(draftProducts.value.length
        ? {
            products: draftProducts.value.map((item) => ({
              ...(item.productId ? { product_id: item.productId } : {}),
              ...(item.equipmentId ? { equipment_id: item.equipmentId } : {}),
              quantity: item.quantity,
            })),
          }
        : {}),
      ...(canManageOrders.value && form.clientId ? { client_id: form.clientId } : {}),
      ...(canManageOrders.value && form.engineerId ? { engineer_id: form.engineerId } : {}),
      contact_name: form.contactName.trim(),
      contact_phone: form.contactPhone.trim(),
      fulfillment_type: form.fulfillment,
      address: isDelivery.value ? form.address.trim() : '',
      comment: form.comment.trim(),
      is_asap: form.isAsap,
      due_date: form.dueDate ? new Date(form.dueDate).toISOString() : null,
      payment_method: form.paymentMethod,
    })
    await router.push({ name: 'order-detail', params: { id: order.id } })
  } catch (e) {
    showError(errorText(e, 'Не удалось создать заказ'))
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="space-y-6">
    <PageHeader
      title="Новый заказ"
      description="Выберите клиента, добавьте задачи, услуги или товары и оформите заказ."
    >
      <template #actions>
        <a-button @click="router.push('/orders')">
          <template #icon><AppIcon name="arrow-left" class="size-4" /></template>
          К списку
        </a-button>
      </template>
    </PageHeader>

    <a-form layout="vertical" @submit.prevent="submit">
      <div class="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-card">
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 p-5">
          <div>
            <h2 class="text-sm font-semibold text-slate-900">Заказ</h2>
          </div>
          <AppBadge tone="info">Черновик</AppBadge>
        </div>

        <div class="grid lg:grid-cols-[minmax(230px,0.85fr)_1.55fr]">
          <div class="flex h-full flex-col border-b border-slate-100 p-5 lg:border-b-0 lg:border-r">
            <div class="space-y-5">
              <section>
                <h2 class="mb-2 text-sm font-semibold text-slate-900">Клиент</h2>
                <EntitySelect
                  v-if="canManageOrders"
                  v-model="form.clientId"
                  label=""
                  :options="clientOptions"
                  :loading="clientSearchLoading"
                  remote
                  placeholder="Начните вводить имя или телефон"
                  empty-text="Введите ФИО или телефон"
                  create-label="Добавить клиента"
                  @search="searchClients"
                  @select="selectClient"
                  @create="openClientModal"
                />
                <p v-else class="text-sm font-medium text-slate-900">{{ auth.displayName }}</p>
              </section>

              <section v-if="canManageOrders">
                <h2 class="mb-2 text-sm font-semibold text-slate-900">Ответственный за заказ</h2>
                <a-select
                  v-model:value="form.engineerId"
                  :options="engineerOptions"
                  allow-clear
                  placeholder="Не назначен"
                  size="middle"
                  class="w-full"
                />
                <p class="mt-1.5 text-xs text-slate-500">
                  Выбранный инженер будет назначен на все задачи заказа.
                </p>
              </section>

              <section>
                <h2 class="mb-2 text-sm font-semibold text-slate-900">Контактные данные</h2>
                <div class="space-y-4">
                  <AppInput v-model="form.contactName" placeholder="Контактное лицо" size="middle" />
                  <AppInput
                    v-model="form.contactPhone"
                    type="tel"
                    placeholder="+7 900 000-00-00"
                    size="middle"
                  />
                </div>
              </section>

              <section>
                <h2 class="mb-2 text-sm font-semibold text-slate-900">Выезд? — Адрес</h2>
                <div>
                  <a-select
                    v-model:value="form.fulfillment"
                    :options="fulfillmentSelectOptions"
                    size="middle"
                    class="w-full"
                  />
                  <div v-if="isDelivery" class="mt-4">
                    <AppInput
                      v-model="form.address"
                      placeholder="Адрес выезда"
                      size="middle"
                    />
                  </div>
                  <p v-if="fulfillmentHint" class="mt-2 text-xs text-slate-400">{{ fulfillmentHint }}</p>
                </div>
              </section>

              <section>
                <div class="space-y-4">
                  <AppTextarea
                    v-model="form.comment"
                    label="Комментарий к заказу"
                    :rows="2"
                    placeholder="Опишите проблему или пожелания"
                  />
                  <div>
                    <a-checkbox v-model:checked="form.isAsap">Как можно скорее</a-checkbox>
                    <p class="mt-1 pl-6 text-xs text-slate-500">
                      Заказ будет помечен как срочный
                    </p>
                  </div>
                  <div v-if="!form.isAsap">
                    <label class="mb-1.5 block text-sm font-medium text-slate-900">
                      Дата и время выполнения
                    </label>
                    <a-input
                      v-model:value="form.dueDate"
                      type="datetime-local"
                      class="w-full"
                    />
                  </div>
                </div>
              </section>
            </div>

            <div class="mt-6 border-t border-slate-100 pt-4">
              <h2 class="mb-2 text-sm font-semibold text-slate-900">Начальная цена</h2>
              <p class="mt-1 text-2xl font-semibold tracking-tight tabular-nums text-slate-900">
                {{ cartItems.length || taskItems.length || draftProducts.length ? formatPrice(cartTotal, cartCurrency) : '—' }}
              </p>
              <AppBadge class="mt-2" :tone="PAYMENT_STATUS_META.unpaid.tone">
                {{ PAYMENT_STATUS_META.unpaid.label }}
              </AppBadge>
              <div class="mt-5">
                <AppButton
                  block
                  :loading="saving"
                  :disabled="cartItems.length === 0 && taskItems.length === 0 && draftProducts.length === 0"
                  @click="submit"
                >
                  Оформить заказ
                </AppButton>
              </div>
              <p
                v-if="cartItems.length === 0 && taskItems.length === 0 && draftProducts.length === 0"
                class="mt-2 text-center text-xs text-slate-400"
              >
                {{ canManageOrders ? 'Добавьте задачу, услугу или товар' : 'Добавьте хотя бы одну услугу' }}
              </p>
            </div>
          </div>

          <div class="space-y-5 p-5">
            <section v-if="canManageOrders || taskItems.length">
              <div class="flex items-center justify-between gap-3">
                <h2 class="text-sm font-semibold text-slate-900">Задачи</h2>
                <AppButton
                  v-if="canManageOrders"
                  size="sm"
                  variant="secondary"
                  @click="openTaskForm"
                >
                  <template #icon><AppIcon name="plus" class="size-4" /></template>
                  Задача
                </AppButton>
              </div>

              <div v-if="taskItems.length" class="mt-3 space-y-2">
                <div
                  v-for="item in taskItems"
                  :key="item.key"
                  class="rounded-xl border border-slate-200 bg-slate-50/40 p-3"
                >
                  <div class="flex items-start justify-between gap-3">
                    <div class="min-w-0">
                      <p class="truncate text-sm font-medium text-slate-900">{{ taskTitle(item) }}</p>
                      <dl class="mt-1.5 grid gap-x-3 gap-y-0.5 text-xs text-slate-500 sm:grid-cols-2">
                        <div class="min-w-0">
                          <dt class="inline text-slate-400">Услуги: </dt>
                          <dd class="inline">{{ item.serviceNames.join(', ') || '—' }}</dd>
                        </div>
                        <div class="min-w-0">
                          <dt class="inline text-slate-400">Оборудование: </dt>
                          <dd class="inline">{{ item.equipmentName || '—' }}</dd>
                        </div>
                        <div class="min-w-0">
                          <dt class="inline text-slate-400">Инженер: </dt>
                          <dd class="inline">{{ taskEngineerName(item) }}</dd>
                        </div>
                        <div v-if="item.productNames.length" class="min-w-0">
                          <dt class="inline text-slate-400">Товары: </dt>
                          <dd class="inline">{{ item.productNames.join(', ') }}</dd>
                        </div>
                        <div v-if="item.payload.comment" class="min-w-0 sm:col-span-2">
                          <dt class="inline text-slate-400">Описание: </dt>
                          <dd class="inline whitespace-pre-line">{{ item.payload.comment }}</dd>
                        </div>
                      </dl>
                    </div>
                    <div class="shrink-0 text-right">
                      <p class="text-xs text-slate-400">Цена</p>
                      <p class="text-sm font-semibold tabular-nums text-slate-900">
                        {{ formatPrice(item.total, cartCurrency) }}
                      </p>
                      <div class="mt-2 flex justify-end gap-1">
                        <AppButton size="sm" variant="ghost" @click="editTask(item)">Изменить</AppButton>
                        <a-button
                          type="text"
                          danger
                          shape="circle"
                          size="small"
                          aria-label="Удалить задачу"
                          @click="removeTask(item.key)"
                        >
                          <template #icon><AppIcon name="close" class="size-4" /></template>
                        </a-button>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
              <p v-else class="mt-2 text-sm text-slate-400">Задач пока нет</p>
            </section>

            <section v-if="!canManageOrders || cartItems.length">
              <div class="flex items-center justify-between gap-3">
                <h2 class="text-sm font-semibold text-slate-900">Услуги</h2>
                <AppButton
                  v-if="!canManageOrders"
                  size="sm"
                  variant="secondary"
                  @click="openAddService"
                >
                  <template #icon><AppIcon name="plus" class="size-4" /></template>
                  Услуга
                </AppButton>
              </div>

              <div v-if="cartItems.length" class="mt-3 space-y-2">
                <div
                  v-for="item in cartItems"
                  :key="item.key"
                  class="rounded-xl border border-slate-200 bg-slate-50/40 p-3"
                >
                  <div class="flex items-start justify-between gap-3">
                    <div class="min-w-0">
                      <p class="truncate text-sm font-medium text-slate-900">{{ item.service.name }}</p>
                      <p v-if="optionSummary(item.service, item.options)" class="mt-1 text-xs text-slate-500">
                        {{ optionSummary(item.service, item.options) }}
                      </p>
                      <p v-if="item.comment" class="mt-1 whitespace-pre-line text-xs text-slate-500">
                        Комментарий: {{ item.comment }}
                      </p>
                      <p class="mt-1 text-xs text-slate-400">
                        {{ item.quantity }} × {{ formatPrice(item.unitPrice, item.service.currency) }}
                      </p>
                    </div>
                    <div class="shrink-0 text-right">
                      <p class="text-sm font-semibold tabular-nums text-slate-900">
                        {{ formatPrice(item.quantity * item.unitPrice, item.service.currency) }}
                      </p>
                      <a-button
                        type="text"
                        danger
                        shape="circle"
                        size="small"
                        aria-label="Удалить услугу"
                        @click="removeItem(item.key)"
                      >
                        <template #icon><AppIcon name="close" class="size-4" /></template>
                      </a-button>
                    </div>
                  </div>
                </div>
              </div>
              <p v-else class="mt-2 text-sm text-slate-400">Услуг пока нет</p>
            </section>

            <section v-if="canManageOrders || draftProducts.length">
              <div class="flex items-center justify-between gap-3">
                <h2 class="text-sm font-semibold text-slate-900">Товары</h2>
                <div v-if="canManageOrders" class="flex flex-wrap items-center gap-2">
                  <AppButton size="sm" variant="secondary" @click="openProductModal">
                    <template #icon><AppIcon name="plus" class="size-4" /></template>
                    Товар
                  </AppButton>
                  <AppButton size="sm" variant="secondary" @click="openEquipmentModal">
                    <template #icon><AppIcon name="plus" class="size-4" /></template>
                    Оборудование
                  </AppButton>
                </div>
              </div>
              <div v-if="draftProducts.length" class="mt-2 divide-y divide-slate-100">
                <div
                  v-for="item in draftProducts"
                  :key="item.key"
                  class="flex items-center justify-between gap-3 py-2.5"
                >
                  <div class="min-w-0">
                    <p class="truncate text-sm text-slate-900">{{ item.name }}</p>
                    <p class="text-xs text-slate-400">
                      {{ item.quantity }} шт. · {{ formatPrice(item.price) }}
                    </p>
                  </div>
                  <div class="flex shrink-0 items-center gap-2">
                    <span class="text-sm font-semibold tabular-nums text-slate-900">
                      {{ formatPrice(item.quantity * item.price) }}
                    </span>
                    <a-button
                      type="text"
                      danger
                      shape="circle"
                      size="small"
                      aria-label="Удалить товар"
                      @click="removeDraftProduct(item.key)"
                    >
                      <template #icon><AppIcon name="close" class="size-4" /></template>
                    </a-button>
                  </div>
                </div>
              </div>
              <p v-else class="mt-2 text-sm text-slate-400">
                {{
                  canManageOrders
                    ? 'Добавьте товар или оборудование сканированием штрихкода либо кнопкой'
                    : 'Товаров нет'
                }}
              </p>
            </section>
          </div>
        </div>
      </div>

    </a-form>
    <AppModal
      v-if="showAddService"
      title="Добавить услугу"
      description="Выберите услугу, значения опций и количество."
      @close="showAddService = false"
    >
      <div v-if="loading" class="py-6 text-center text-sm text-slate-500">Загрузка…</div>
      <div v-else-if="services.length === 0" class="rounded-xl border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500">
        В каталоге пока нет активных услуг.
      </div>
      <div v-else class="space-y-4">
        <AppSelect
          v-model="selectedServiceId"
          label="Услуга"
          :options="services.map((service) => ({ value: service.id, label: service.name }))"
        />

        <div v-if="selectedService" class="rounded-xl border border-slate-200 p-3">
          <div class="flex items-center justify-between gap-3">
            <p class="text-sm font-medium text-slate-900">{{ selectedService.name }}</p>
            <span class="text-sm font-semibold text-slate-900">
              {{ formatPrice(unitPrice(selectedService, selectedOptions), selectedService.currency) }}
            </span>
          </div>
          <p v-if="selectedService.description" class="mt-1 text-xs text-slate-500">
            {{ selectedService.description }}
          </p>

          <div class="mt-3">
            <ServiceOptionsFields
              v-model="selectedOptions"
              :options="selectedService.options"
            />
          </div>
        </div>

        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Количество</label>
          <a-input-number
            v-model:value="quantity"
            :min="1"
            :max="1000"
            class="w-full"
          />
        </div>

        <AppTextarea
          v-model="serviceComment"
          label="Комментарий к услуге"
          :rows="2"
          placeholder="Общий комментарий клиента к этой услуге"
        />

        <p v-if="addError" class="hidden">{{ addError }}</p>
      </div>

      <template #footer>
        <AppButton variant="secondary" @click="showAddService = false">Отмена</AppButton>
        <AppButton :disabled="!selectedService" @click="addToCart">Добавить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showTaskTypePicker"
      title="Выберите тип задачи"
      description="Сначала выберите шаблон, затем заполните параметры задачи."
      @close="showTaskTypePicker = false"
    >
      <div class="space-y-4">
        <AppSelect
          v-model="selectedTaskTypeId"
          label="Тип задачи"
          :options="taskTypeOptions"
          placeholder="Выберите тип задачи"
        />
        <p v-if="taskTypes.length === 0" class="text-sm text-amber-600">
          Нет активных типов задач. Создайте тип задачи в настройках.
        </p>
        <div class="flex justify-end gap-2">
          <AppButton variant="secondary" @click="showTaskTypePicker = false">Отмена</AppButton>
          <AppButton :disabled="!selectedTaskTypeId" @click="continueTaskForm">Далее</AppButton>
        </div>
      </div>
    </AppModal>

    <a-modal
      :open="showTaskForm"
      :title="editingTaskKey ? 'Изменить задачу' : (selectedTaskType?.name || 'Задача')"
      width="760px"
      :footer="null"
      centered
      destroy-on-close
      :mask-closable="false"
      @cancel="closeTaskForm"
    >
      <CartridgeTaskForm
        :client-id="form.clientId"
        :task-type-id="selectedTaskTypeId"
        :initial-task="editingTask?.payload"
        :engineers="engineers"
        :default-engineer-id="form.engineerId"
        @saved="addTask"
        @cancel="closeTaskForm"
      />
    </a-modal>

    <a-modal
      :open="showClientModal"
      title="Новый клиент"
      :footer="null"
      centered
      :mask-closable="false"
      @cancel="showClientModal = false"
    >
      <a-form layout="vertical">
        <a-row :gutter="12">
          <a-col :xs="24" :sm="12">
            <a-form-item label="Фамилия" required>
              <a-input v-model:value="clientForm.last_name" />
            </a-form-item>
          </a-col>
          <a-col :xs="24" :sm="12">
            <a-form-item label="Имя" required>
              <a-input v-model:value="clientForm.first_name" />
            </a-form-item>
          </a-col>
          <a-col :xs="24" :sm="12">
            <a-form-item label="Отчество">
              <a-input v-model:value="clientForm.middle_name" />
            </a-form-item>
          </a-col>
          <a-col :xs="24" :sm="12">
            <a-form-item label="Телефон" required>
              <a-input v-model:value="clientForm.phone" type="tel" />
            </a-form-item>
          </a-col>
        </a-row>
        <p v-if="clientError" class="text-sm text-red-600">{{ clientError }}</p>
        <a-space class="flex justify-end">
          <a-button @click="showClientModal = false">Отмена</a-button>
          <a-button type="primary" :loading="clientSaving" @click="createClient">
            Создать клиента
          </a-button>
        </a-space>
      </a-form>
    </a-modal>

    <AppModal
      v-if="showProductModal"
      title="Добавить товар"
      description="Выберите товар из каталога и укажите количество."
      @close="showProductModal = false"
    >
      <div v-if="productsLoading" class="py-6 text-center text-sm text-slate-500">Загрузка…</div>
      <div
        v-else-if="products.length === 0"
        class="rounded-xl border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500"
      >
        В каталоге пока нет товаров.
      </div>
      <a-form v-else layout="vertical">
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
      </a-form>
      <p v-if="productError" class="mt-3 text-sm text-red-600">{{ productError }}</p>

      <template #footer>
        <AppButton variant="secondary" @click="showProductModal = false">Отмена</AppButton>
        <AppButton
          :disabled="productsLoading || products.length === 0 || !selectedProductId"
          @click="addSelectedProduct"
        >
          Добавить
        </AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showEquipmentModal"
      title="Добавить оборудование"
      description="Выберите оборудование компании с ценой продажи."
      @close="showEquipmentModal = false"
    >
      <div v-if="equipmentSaleLoading" class="py-6 text-center text-sm text-slate-500">
        Загрузка…
      </div>
      <div
        v-else-if="saleEquipment.length === 0"
        class="rounded-xl border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500"
      >
        Нет оборудования компании с указанной ценой продажи.
      </div>
      <a-form v-else layout="vertical">
        <a-form-item label="Оборудование">
          <a-select
            v-model:value="selectedEquipmentId"
            :options="saleEquipmentOptions"
            placeholder="Выберите оборудование"
            show-search
            option-filter-prop="label"
          />
        </a-form-item>
      </a-form>
      <p v-if="equipmentError" class="mt-3 text-sm text-red-600">{{ equipmentError }}</p>

      <template #footer>
        <AppButton variant="secondary" @click="showEquipmentModal = false">Отмена</AppButton>
        <AppButton
          :disabled="equipmentSaleLoading || saleEquipment.length === 0 || !selectedEquipmentId"
          @click="addSelectedEquipment"
        >
          Добавить
        </AppButton>
      </template>
    </AppModal>
  </div>
</template>
