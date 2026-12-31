<script setup lang="ts">
definePage({
  name: 'order-new',
  meta: { layout: 'app', requiresAuth: true, roles: ['client', 'manager', 'admin'], title: 'Новый заказ' },
})

import { message } from 'antdv-next'
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { ordersApi } from '@/api/orders'
import { clientEquipmentApi } from '@/api/clientEquipment'
import { equipmentApi } from '@/api/equipment'
import { productsApi } from '@/api/products'
import { servicesApi } from '@/api/services'
import { taskTypesApi } from '@/api/taskTypes'
import { usersApi } from '@/api/users'
import { useBarcodeContext } from '@/composables/barcodeContext'
import TaskTypeForm from '@/components/domain/TaskTypeForm.vue'
import NewCompanyEquipmentModal from '@/components/domain/NewCompanyEquipmentModal.vue'
import ServiceOptionsFields from '@/components/domain/ServiceOptionsFields.vue'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import BaseModal from '@/components/ui/BaseModal.vue'
import AppPhoneInput from '@/components/ui/AppPhoneInput.vue'
import BarcodeField from '@/components/ui/BarcodeField.vue'
import EntitySelect, { type EntitySelectOption } from '@/components/ui/EntitySelect.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import AppTextarea from '@/components/ui/AppTextarea.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { PAYMENT_STATUS_META } from '@/constants/orders'
import { useAuthStore } from '@/stores/auth'
import type {
  ClientType,
  CreateOrderPayload,
  CreateOrderItemPayload,
  EquipmentItem,
  EquipmentType,
  FulfillmentType,
  Order,
  OrderTaskPayload,
  PaymentMethod,
  Product,
  Service,
  TaskType,
  User,
} from '@/types'
import { errorText, showErrors } from '@/utils/errors'
import { isPhoneComplete } from '@/utils/phone'
import { printQrLabel, qrCodePngDataUrl } from '@/utils/barcode'
import { formatPersonName, formatPrice, shortId } from '@/utils/format'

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
  unit: string
  isToner?: boolean
}

interface ManualEquipmentDraft {
  key: string
  typeId: string
  typeName: string
  name: string
  model: string
  barcode: string
  serialNumber: string
  comment: string
}

const auth = useAuthStore()
const route = useRoute()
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
const manualEquipment = ref<ManualEquipmentDraft[]>([])
const products = ref<Product[]>([])
const saleEquipment = ref<EquipmentItem[]>([])
const showProductModal = ref(false)
const selectedProductId = ref('')
const productQuantity = ref(1)
const productsLoading = ref(false)
const showEquipmentModal = ref(false)
const showNewEquipmentModal = ref(false)
const selectedEquipmentId = ref('')
const equipmentSaleLoading = ref(false)
const equipmentTypes = ref<EquipmentType[]>([])
const equipmentTypesLoading = ref(false)
const loading = ref(false)
const loadingDraft = ref(false)
const saving = ref(false)
const ticketOrderId = ref('')
const ticketOrderNumber = ref('')
const ticketSaving = ref(false)
const showManualEquipmentModal = ref(false)
const manualEquipmentBarcodeValid = ref(true)
const manualEquipmentForm = reactive({
  typeId: '',
  name: '',
  model: '',
  barcode: '',
  serialNumber: '',
  comment: '',
})
const ticketQrPng = computed(() =>
  ticketOrderNumber.value ? qrCodePngDataUrl(ticketOrderNumber.value) : '',
)
const manualEquipmentTypeOptions = computed(() =>
  equipmentTypes.value.map((type) => ({ value: String(type.id), label: type.name })),
)
const manualEquipmentBarcodeType = computed<'cartridge' | 'equipment'>(() => {
  const type = equipmentTypes.value.find(
    (item) => String(item.id) === manualEquipmentForm.typeId,
  )
  return type?.code === 'cartridge' ? 'cartridge' : 'equipment'
})

const showAddService = ref(false)
const showTaskTypePicker = ref(false)
const showTaskForm = ref(false)
const showClientModal = ref(false)
const clientSaving = ref(false)
const clientSearchLoading = ref(false)
const selectedClientOption = ref<EntitySelectOption>()
const clientForm = reactive({
  clientType: 'individual' as ClientType,
  organizationName: '',
  inn: '',
  last_name: '',
  first_name: '',
  middle_name: '',
  phone: '',
  email: '',
})
const clientTypeOptions = [
  { value: 'individual', label: 'Физическое лицо' },
  { value: 'organization', label: 'Организация' },
]
const selectedTaskTypeId = ref('')
const editingTaskKey = ref('')
const taskTypes = ref<TaskType[]>([])
const defaultTaskTypeId = computed(
  () =>
    taskTypes.value.find((type) => type.code === 'ordinary')?.id ??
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
  workStartDate: '',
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
  draftProducts.value.reduce(
    (total, item) => total + (item.isToner ? 0 : item.quantity * item.price),
    0,
  ),
)
const cartCurrency = computed(() => cartItems.value[0]?.service.currency ?? 'RUB')
const productOptions = computed(() =>
  products.value.map((product) => ({
    value: product.id,
    label: `${product.name} · ${formatPrice(product.price)} / ${product.unit || 'шт'}`,
  })),
)
const saleEquipmentOptions = computed(() =>
  saleEquipment.value.map((item) => ({
    value: String(item.id),
    label: `${item.name}${item.barcode ? ` · ${item.barcode}` : ''} · ${formatPrice(item.sale_price)}`,
  })),
)
const fulfillmentOptions: { value: FulfillmentType; label: string }[] = [
  { value: 'pickup', label: 'Самовывоз' },
  { value: 'remote', label: 'Удалённо' },
  { value: 'delivery', label: 'Выезд' },
]

const fulfillmentSelectOptions = computed(() =>
  fulfillmentOptions.map(({ value, label }) => ({ value, label })),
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
    taskTypes.value.find((type) => type.code === 'ordinary') ??
    taskTypes.value.find((type) => type.equipment.length > 0) ??
    taskTypes.value[0]
  )
}

async function load(): Promise<void> {
  loading.value = true
  try {
    services.value = await servicesApi.list({ limit: 100 })
    if (canManageOrders.value) {
      const [engineerPage, types, clientPage] = await Promise.all([
        usersApi.list({ role: 'engineer', limit: 100 }),
        taskTypesApi.list(),
        usersApi.list({ role: 'client', limit: 4 }),
      ])
      engineers.value = engineerPage.items
      taskTypes.value = types
      clients.value = clientPage.items
    }
  } catch (e) {
    showError(errorText(e, 'Не удалось загрузить каталог и участников'))
  } finally {
    loading.value = false
  }
}

function toDateTimeLocal(value?: string | null): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  const local = new Date(date.getTime() - date.getTimezoneOffset() * 60000)
  return local.toISOString().slice(0, 16)
}

async function loadDraft(orderId: string): Promise<void> {
  loadingDraft.value = true
  try {
    const order: Order = await ordersApi.get(orderId)
    if (order.status !== 'new') {
      await router.replace({ name: 'order-detail', params: { id: order.id } })
      return
    }

    ticketOrderId.value = order.id
    ticketOrderNumber.value = order.number || order.external_id || shortId(order.id)
    form.clientId = order.client?.id ?? ''
    selectedClientOption.value = order.client
      ? {
          value: order.client.id,
          label: formatPersonName(order.client),
          description: order.client.phone ?? '',
        }
      : undefined
    form.contactName = order.contact_name ?? ''
    form.contactPhone = order.contact_phone ?? ''
    form.fulfillment = order.fulfillment_type
    form.address = order.address ?? ''
    form.comment = order.comment ?? ''
    form.isAsap = order.is_asap
    form.workStartDate = toDateTimeLocal(order.work_start_date)
    form.dueDate = toDateTimeLocal(order.due_date)
    form.paymentMethod = order.payment_method
    form.engineerId = order.engineer_id ?? ''

    cartItems.value = order.items.map((item) => {
      const catalogService = services.value.find((entry) => entry.id === item.service_id)
      const service =
        catalogService ??
        item.service ??
        ({
          id: item.service_id,
          slug: '',
          name: item.service_name,
          description: '',
          technical_doc_url: item.technical_doc_url ?? '',
          external_id: '',
          base_price: item.unit_price ?? 0,
          without_price: false,
          currency: 'RUB',
          is_active: true,
          sort_order: 0,
          options: [],
        } satisfies Service)
      return {
        key: `loaded-item-${item.id}`,
        service,
        options: Object.fromEntries(
          (item.options ?? []).map((option) => [option.key, option.value]),
        ),
        comment: item.comment ?? '',
        quantity: item.quantity,
        unitPrice: item.unit_price ?? 0,
      }
    })

    taskItems.value = (order.tasks ?? []).map((task) => {
      const equipmentIds = task.equipment
        .map((entry) => entry.client_equipment_id)
        .filter((id): id is number => typeof id === 'number')
      const equipmentName = task.equipment
        .map((entry) => entry.equipment_name || entry.equipment_barcode)
        .filter(Boolean)
        .join(', ')
      const serviceNames = task.services.map((entry) => entry.service_name)
      const productNames = task.products.map((entry) => entry.product_name)
      const total =
        task.services.reduce(
          (sum, entry) =>
            sum + (entry.total_price ?? (entry.unit_price ?? 0) * entry.quantity),
          0,
        ) +
        task.products.reduce(
          (sum, entry) => {
            if (entry.product_type?.code === 'toner') return sum
            return sum + (entry.total_price ?? (entry.unit_price ?? 0) * entry.quantity)
          },
          0,
        )
      const payload: OrderTaskPayload = {
        task_type_id: task.task_type_id ?? '',
        ...(task.engineer_id ? { engineer_id: task.engineer_id } : {}),
        equipment_ids: equipmentIds,
        service_selections: task.services.map((entry) => ({
          ...(entry.task_type_service_id
            ? { task_type_service_id: entry.task_type_service_id }
            : {}),
          service_id: entry.service_id,
          quantity: entry.quantity,
        })),
        product_selections: task.products
          .filter((entry) => Boolean(entry.task_type_product_id))
          .map((entry) => ({
            task_type_product_id: entry.task_type_product_id as string,
            product_id: entry.product_id,
            quantity: entry.quantity,
          })),
        ...(task.client_comment ? { comment: task.client_comment } : {}),
        ...(task.due_date ? { due_date: task.due_date } : {}),
        ...(task.attributes ? { attributes: { ...task.attributes } } : {}),
      }
      return {
        key: `loaded-task-${task.id}`,
        payload,
        label: `${task.task_type_name}: ${equipmentName}`,
        total,
        equipmentName,
        equipmentId: equipmentIds[0] ?? 0,
        serviceNames,
        productNames,
      }
    })

    draftProducts.value = (order.products ?? []).map((product) => ({
      key: `loaded-product-${product.id}`,
      name: product.product_name,
      price: product.unit_price ?? 0,
      ...(product.product_id ? { productId: product.product_id } : {}),
      ...(product.equipment_id ? { equipmentId: product.equipment_id } : {}),
      quantity: product.quantity,
      unit: product.unit || product.product?.unit || 'шт',
      isToner: product.product?.product_type?.code === 'toner',
    }))
    const taskBarcodes = new Set(
      (order.tasks ?? []).flatMap((task) =>
        task.equipment.map((item) => item.equipment_barcode),
      ),
    )
    manualEquipment.value = (order.equipment ?? [])
      .filter((item) => !taskBarcodes.has(item.barcode))
      .map((item) => ({
        key: `loaded-equipment-${item.id}`,
        typeId: item.type_id ? String(item.type_id) : '',
        typeName: item.type?.name ?? '',
        name: item.name,
        model: item.model,
        barcode: item.barcode,
        serialNumber: item.serial_number,
        comment: item.comment,
      }))
  } catch (caught) {
    showError(errorText(caught, 'Не удалось загрузить заказ'))
  } finally {
    await nextTick()
    loadingDraft.value = false
  }
}

onMounted(async () => {
  await load()
  const rawDraft = route.query.draft
  const draftId = Array.isArray(rawDraft) ? rawDraft[0] : rawDraft
  if (typeof draftId === 'string' && draftId) {
    await loadDraft(draftId)
  }
})

watch(
  () => form.isAsap,
  (value) => {
    if (loadingDraft.value) return
    if (value) form.dueDate = ''
  },
)

watch(
  () => form.clientId,
  (value, previous) => {
    if (loadingDraft.value) return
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
    if (loadingDraft.value) return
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

function optionSummary(service: Service, values: Record<string, string>): string {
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
    clientSearchLoading.value = true
    try {
      const data = await usersApi.list({ role: 'client', limit: 4 })
      clients.value = data.items
    } catch {
      clients.value = []
    } finally {
      clientSearchLoading.value = false
    }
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
  clientForm.clientType = 'individual'
  clientForm.organizationName = ''
  clientForm.inn = ''
  clientForm.last_name = ''
  clientForm.first_name = ''
  clientForm.middle_name = ''
  clientForm.phone = ''
  clientForm.email = ''
  showClientModal.value = true
}

async function createClient(): Promise<void> {
  const errors: string[] = []
  if (clientForm.clientType === 'individual') {
    if (!clientForm.last_name.trim()) errors.push('Заполните поле «Фамилия»')
    if (!clientForm.first_name.trim()) errors.push('Заполните поле «Имя»')
  }
  if (clientForm.clientType === 'organization' && !clientForm.organizationName.trim()) {
    errors.push('Заполните поле «Название организации»')
  }
  if (clientForm.phone.trim() && !isPhoneComplete(clientForm.phone)) {
    errors.push('Телефон должен содержать 11 цифр в формате +7')
  }
  if (errors.length) {
    showErrors(errors)
    return
  }
  clientSaving.value = true
  try {
    const stamp = Date.now()
    const client = await usersApi.create({
      client_type: clientForm.clientType,
      organization_name:
        clientForm.clientType === 'organization' ? clientForm.organizationName.trim() : '',
      inn: clientForm.clientType === 'organization' ? clientForm.inn.trim() : '',
      last_name: clientForm.clientType === 'individual' ? clientForm.last_name.trim() : '',
      first_name: clientForm.clientType === 'individual' ? clientForm.first_name.trim() : '',
      middle_name: clientForm.clientType === 'individual' ? clientForm.middle_name.trim() : '',
      phone: clientForm.phone.trim(),
      email: clientForm.email.trim() || `client-${stamp}@officecom.local`,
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
    message.error(errorText(caught, 'Не удалось создать клиента'))
  } finally {
    clientSaving.value = false
  }
}

function openTaskForm(): void {
  if (!form.clientId) return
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
  if (!form.clientId) return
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
      unit: product.unit,
      isToner: product.product_type?.code === 'toner',
    })
  } catch (caught) {
    showError(errorText(caught, 'Не удалось добавить товар в заказ'))
  }
}

async function loadProductsCatalog(): Promise<void> {
  productsLoading.value = true
  try {
    const page = await productsApi.list({ limit: 100 })
    products.value = page.items
  } catch (caught) {
    products.value = []
    message.error(errorText(caught, 'Не удалось загрузить товары'))
  } finally {
    productsLoading.value = false
  }
}

function openProductModal(): void {
  if (!canManageOrders.value) return
  selectedProductId.value = ''
  productQuantity.value = 1
  showProductModal.value = true
  if (products.value.length === 0) void loadProductsCatalog()
}

function addSelectedProduct(): void {
  const product = products.value.find((item) => item.id === selectedProductId.value)
  if (!product) {
    message.error('Выберите товар')
    return
  }
  addDraftProduct({
    name: product.name,
    price: product.price,
    productId: product.id,
    quantity: productQuantity.value,
    unit: product.unit,
    isToner: product.product_type?.code === 'toner',
  })
  showProductModal.value = false
}

async function loadSaleEquipment(): Promise<void> {
  equipmentSaleLoading.value = true
  try {
    const page = await equipmentApi.list({ limit: 100 })
    saleEquipment.value = page.items.filter(
      (item) => item.owner_type === 'company' && item.sale_price > 0,
    )
  } catch (caught) {
    saleEquipment.value = []
    message.error(errorText(caught, 'Не удалось загрузить оборудование'))
  } finally {
    equipmentSaleLoading.value = false
  }
}

function openEquipmentModal(): void {
  if (!canManageOrders.value) return
  selectedEquipmentId.value = ''
  showEquipmentModal.value = true
  void loadSaleEquipment()
}

function addSelectedEquipment(): void {
  const equipment = saleEquipment.value.find(
    (item) => String(item.id) === selectedEquipmentId.value,
  )
  if (!equipment) {
    message.error('Выберите оборудование')
    return
  }
  addDraftProduct({
    name: equipment.name,
    price: equipment.sale_price,
    equipmentId: equipment.id,
    unit: 'шт',
  })
  showEquipmentModal.value = false
}

function onCompanyEquipmentCreated(equipment: EquipmentItem): void {
  saleEquipment.value = [...saleEquipment.value, equipment]
  selectedEquipmentId.value = String(equipment.id)
  showNewEquipmentModal.value = false
  addSelectedEquipment()
}

function addDraftProduct(input: {
  name: string
  price: number
  productId?: string
  equipmentId?: number
  quantity?: number
  unit?: string
  isToner?: boolean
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
      unit: input.unit || 'шт',
      isToner: input.isToner,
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
    unit: 'шт',
  })
}

function removeDraftProduct(key: string): void {
  draftProducts.value = draftProducts.value.filter((item) => item.key !== key)
}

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

function saveManualEquipment(): void {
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
  if (
    manualEquipment.value.some((item) => item.barcode.trim() === barcode)
  ) {
    errors.push('Оборудование с таким штрихкодом уже добавлено')
  }
  if (errors.length) {
    showErrors(errors)
    return
  }
  manualEquipment.value.push({
    key: `equipment-${Date.now()}-${manualEquipment.value.length}`,
    typeId: manualEquipmentForm.typeId,
    typeName:
      equipmentTypes.value.find(
        (type) => String(type.id) === manualEquipmentForm.typeId,
      )?.name ?? '',
    name,
    model: manualEquipmentForm.model.trim(),
    barcode,
    serialNumber: manualEquipmentForm.serialNumber.trim(),
    comment: manualEquipmentForm.comment.trim(),
  })
  showManualEquipmentModal.value = false
}

function removeManualEquipment(key: string): void {
  manualEquipment.value = manualEquipment.value.filter((item) => item.key !== key)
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

async function generateTicket(): Promise<void> {
  if (!canManageOrders.value) {
    showError('Талон может сгенерировать менеджер или администратор')
    return
  }
  if (!form.clientId) {
    showError('Сначала выберите клиента')
    return
  }
  if (ticketOrderId.value || ticketSaving.value) return
  if (cartItems.value.length > 0 && taskItems.value.length > 0) {
    showError('Нельзя одновременно добавлять услуги и задачи')
    return
  }
  if (isDelivery.value && !form.address.trim()) {
    showError('Для выезда нужен адрес')
    return
  }
  ticketSaving.value = true
  try {
    const order = await ordersApi.create({
      ...buildOrderPayload(),
      draft: true,
    })
    ticketOrderId.value = order.id
    ticketOrderNumber.value = order.number || order.external_id || shortId(order.id)
    await router.replace({ query: { ...route.query, draft: order.id } })
    message.success('Талон сгенерирован')
  } catch (caught) {
    showError(errorText(caught, 'Не удалось сгенерировать талон'))
  } finally {
    ticketSaving.value = false
  }
}

function printTicketQr(): void {
  if (!ticketOrderNumber.value) return
  if (!printQrLabel(ticketOrderNumber.value, `Заказ № ${ticketOrderNumber.value}`)) {
    message.error('Разрешите всплывающие окна для печати QR-кода')
  }
}

function showError(text: string): void {
  message.error(text)
}

function buildOrderPayload(): CreateOrderPayload {
  const items: CreateOrderItemPayload[] = cartItems.value.map((item) => ({
    service_id: item.service.id,
    ...(item.comment ? { comment: item.comment } : {}),
    options: item.options,
    quantity: item.quantity,
  }))
  const tasks = taskItems.value.map((item) => item.payload)
  const orderItems = tasks.length > 0
    ? { tasks }
    : cartItems.value.length > 0
      ? { items }
      : {}
  return {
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
    ...(manualEquipment.value.length
      ? {
          equipment: manualEquipment.value.map((item) => ({
            name: item.name,
            model: item.model,
            barcode: item.barcode,
            serial_number: item.serialNumber,
            comment: item.comment,
            ...(item.typeId ? { type_id: Number(item.typeId) } : {}),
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
    work_start_date: form.workStartDate
      ? new Date(form.workStartDate).toISOString()
      : null,
    due_date: form.dueDate ? new Date(form.dueDate).toISOString() : null,
    payment_method: form.paymentMethod,
  }
}

async function submit(): Promise<void> {
  const errors: string[] = []
  if (
    cartItems.value.length === 0 &&
    taskItems.value.length === 0 &&
    draftProducts.value.length === 0
  ) {
    errors.push('Добавьте услугу, задачу или товар')
  }
  if (cartItems.value.length > 0 && taskItems.value.length > 0) {
    errors.push('Нельзя одновременно добавлять услуги и задачи')
  }
  if (isDelivery.value && !form.address.trim()) {
    errors.push('Для выезда нужен адрес')
  }
  if (form.contactPhone.trim() && !isPhoneComplete(form.contactPhone)) {
    errors.push('Телефон должен содержать 11 цифр в формате +7')
  }
  if (errors.length) {
    showErrors(errors)
    return
  }

  saving.value = true
  try {
    const order = await ordersApi.create({
      ...buildOrderPayload(),
      ...(ticketOrderId.value ? { draft_id: ticketOrderId.value } : {}),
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
    >
      <template #actions>
        <AppButton
          v-if="canManageOrders && !ticketOrderId"
          variant="secondary"
          :loading="ticketSaving"
          :disabled="!form.clientId"
          @click="generateTicket"
        >
          Сгенерировать талон
        </AppButton>
        <a-button @click="router.push('/orders')">
          <template #icon><AppIcon name="arrow-left" class="size-4" /></template>
          К списку
        </a-button>
      </template>
    </PageHeader>

    <div
      v-if="ticketOrderId"
      class="flex flex-wrap items-center gap-4 rounded-2xl border border-slate-200 bg-white p-5"
    >
      <div
        v-if="ticketQrPng"
        class="w-28 shrink-0"
      >
        <img :src="ticketQrPng" alt="QR-код заказа" class="block h-auto w-full" />
      </div>
      <div class="min-w-0 flex-1">
        <p class="text-xs uppercase tracking-wide text-slate-400">Номер заказа</p>
        <p class="mt-0.5 font-mono text-2xl font-semibold text-slate-900">
          {{ ticketOrderNumber }}
        </p>
        <AppButton class="mt-3" variant="secondary" @click="printTicketQr">
          <template #icon><AppIcon name="printer" class="size-4" /></template>
          Печать QR
        </AppButton>
      </div>
    </div>

    <a-form layout="vertical" @submit.prevent="submit">
      <div class="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-card">
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 p-5">
          <div>
            <h2 class="text-sm font-semibold text-slate-900">Заказ</h2>
          </div>
          <AppBadge tone="info">{{ ticketOrderId ? 'Новый' : 'Черновик' }}</AppBadge>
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
                  :list-height="144"
                  :loading="clientSearchLoading"
                  remote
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
              </section>

              <section>
                <h2 class="mb-2 text-sm font-semibold text-slate-900">Контактные данные</h2>
                <div class="space-y-4">
                  <AppInput v-model="form.contactName" placeholder="Контактное лицо" size="middle" />
                  <AppPhoneInput
                    v-model="form.contactPhone"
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
                </div>
              </section>

              <section>
                <div class="space-y-4">
                  <AppTextarea
                    v-model="form.comment"
                    label="Комментарий к заказу"
                    :rows="2"
                  />
                  <div>
                    <label class="mb-1.5 block text-sm font-medium text-slate-900">
                      Дата и время начала работ
                    </label>
                    <a-input
                      v-model:value="form.workStartDate"
                      type="datetime-local"
                      class="w-full"
                    />
                  </div>
                  <div>
                  <a-checkbox v-model:checked="form.isAsap">Как можно скорее</a-checkbox>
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
                  :disabled="!form.clientId"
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
                      {{ item.quantity }} {{ item.unit || 'шт' }}
                      <template v-if="!item.isToner">
                        · {{ formatPrice(item.price) }}
                      </template>
                    </p>
                  </div>
                  <div class="flex shrink-0 items-center gap-2">
                    <span
                      v-if="!item.isToner"
                      class="text-sm font-semibold tabular-nums text-slate-900"
                    >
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
              <p v-else class="mt-2 text-sm text-slate-400">Товаров нет</p>
            </section>

            <section v-if="canManageOrders || manualEquipment.length">
              <div class="flex items-center justify-between gap-3">
                <h2 class="text-sm font-semibold text-slate-900">Оборудование вне задач</h2>
                <AppButton
                  v-if="canManageOrders"
                  size="sm"
                  variant="secondary"
                  @click="openManualEquipmentModal"
                >
                  <template #icon><AppIcon name="plus" class="size-4" /></template>
                  Добавить
                </AppButton>
              </div>
              <div v-if="manualEquipment.length" class="mt-2 space-y-2">
                <div
                  v-for="item in manualEquipment"
                  :key="item.key"
                  class="flex items-start justify-between gap-3 rounded-xl border border-slate-200 p-3"
                >
                  <div class="min-w-0">
                    <p class="text-sm font-medium text-slate-900">{{ item.name }}</p>
                    <p v-if="item.typeName" class="mt-0.5 text-xs text-slate-500">
                      Тип: {{ item.typeName }}
                    </p>
                    <p v-if="item.model" class="mt-0.5 text-xs text-slate-500">
                      Модель: {{ item.model }}
                    </p>
                    <p v-if="item.serialNumber" class="mt-0.5 text-xs text-slate-500">
                      Серийный номер: {{ item.serialNumber }}
                    </p>
                    <p class="mt-0.5 font-mono text-xs text-slate-400">{{ item.barcode }}</p>
                    <p v-if="item.comment" class="mt-1 text-xs text-slate-600">
                      {{ item.comment }}
                    </p>
                  </div>
                  <a-button
                    type="text"
                    danger
                    shape="circle"
                    size="small"
                    aria-label="Удалить оборудование"
                    @click="removeManualEquipment(item.key)"
                  >
                    <template #icon><AppIcon name="close" class="size-4" /></template>
                  </a-button>
                </div>
              </div>
              <p v-else class="mt-2 text-sm text-slate-400">Оборудования вне задач нет</p>
            </section>
          </div>
        </div>
      </div>

    </a-form>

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
        <AppButton @click="saveManualEquipment">Добавить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showAddService"
      title="Добавить услугу"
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

    <BaseModal
      v-if="showTaskForm"
      :title="editingTaskKey ? 'Изменить задачу' : (selectedTaskType?.name || 'Задача')"
      width="760px"
      :mask-closable="false"
      @close="closeTaskForm"
    >
      <TaskTypeForm
        :client-id="form.clientId"
        :client-phone="form.contactPhone"
        :task-type-id="selectedTaskTypeId"
        :initial-task="editingTask?.payload"
        :engineers="engineers"
        :default-engineer-id="form.engineerId"
        @saved="addTask"
        @cancel="closeTaskForm"
      />
    </BaseModal>

    <a-modal
      :open="showClientModal"
      title="Новый клиент"
      :footer="null"
      centered
      :mask-closable="false"
      @cancel="showClientModal = false"
    >
      <a-form layout="vertical">
        <a-form-item label="Тип клиента">
          <a-select v-model:value="clientForm.clientType" :options="clientTypeOptions" />
        </a-form-item>
        <a-form-item
          v-if="clientForm.clientType === 'organization'"
          label="Название организации"
          required
        >
          <a-input v-model:value="clientForm.organizationName" />
        </a-form-item>
        <a-form-item
          v-if="clientForm.clientType === 'organization'"
          label="ИНН"
        >
          <a-input v-model:value="clientForm.inn" />
        </a-form-item>
        <a-row v-else :gutter="12">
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
        </a-row>
        <a-form-item label="Телефон">
          <AppPhoneInput v-model="clientForm.phone" />
        </a-form-item>
        <a-form-item label="Email">
          <a-input v-model:value="clientForm.email" type="email" />
        </a-form-item>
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
      @close="showEquipmentModal = false"
    >
      <EntitySelect
        v-model="selectedEquipmentId"
        label="Оборудование"
        :options="saleEquipmentOptions"
        :loading="equipmentSaleLoading"
        :disabled="equipmentSaleLoading"
        placeholder="Выберите оборудование"
        create-label="Создать оборудование"
        @create="showNewEquipmentModal = true"
      />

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

    <NewCompanyEquipmentModal
      :open="showNewEquipmentModal"
      @close="showNewEquipmentModal = false"
      @created="onCompanyEquipmentCreated"
    />
  </div>
</template>
