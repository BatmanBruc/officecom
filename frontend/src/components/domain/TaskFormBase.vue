<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { message } from 'antdv-next'

import { clientEquipmentApi } from '@/api/clientEquipment'
import { productsApi } from '@/api/products'
import { listAllActiveServices } from '@/api/services'
import { taskTypesApi } from '@/api/taskTypes'
import { useBarcodeContext } from '@/composables/barcodeContext'
import ClientEquipmentField from '@/components/domain/ClientEquipmentField.vue'
import ServiceOptionsFields from '@/components/domain/ServiceOptionsFields.vue'
import TaskFreeServicesField from '@/components/domain/TaskFreeServicesField.vue'
import TaskFieldInputs from '@/components/domain/TaskFieldInputs.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import { useAuthStore } from '@/stores/auth'
import type {
  ClientEquipment,
  OrderTaskPayload,
  Product,
  Service,
  TaskType,
  TaskTypeProduct,
  TaskTypeService,
  User,
} from '@/types'
import { apiErrorText, showErrors } from '@/utils/errors'
import { formatPersonName, formatPrice } from '@/utils/format'
import {
  serviceOptionErrors,
  servicePriceWithOptions,
} from '@/utils/serviceOptions'
import { initTaskFieldValues, validateTaskFieldValuesAll } from '@/utils/taskFields'

const props = defineProps<{
  kind: 'cartridge' | 'ordinary'
  clientId: string
  clientPhone?: string
  taskTypeId: string
  preloadedTaskType?: TaskType | null
  initialTask?: OrderTaskPayload
  engineers?: User[]
  defaultEngineerId?: string
  lockEquipment?: boolean
  submitLabel?: string
}>()

interface TaskDraftValue {
  payload: OrderTaskPayload
  label: string
  total: number
  equipmentName: string
  equipmentId: number
  serviceNames: string[]
  productNames: string[]
}

const emit = defineEmits<{
  saved: [value: { tasks: TaskDraftValue[]; total: number }]
  cancel: []
}>()

const auth = useAuthStore()

const loading = ref(false)
const error = ref('')
const taskType = ref<TaskType | null>(null)
const useRowTaskForm = computed(
  () => props.kind === 'ordinary',
)
const requiresEquipment = computed(() => Boolean(taskType.value))
const equipmentRequired = computed(() =>
  (taskType.value?.equipment ?? []).some((item) => item.min_quantity > 0),
)
const isOrdinary = computed(() => props.kind === 'ordinary')
const fieldValues = ref<Record<string, unknown>>({})
const equipmentCache = ref(new Map<number, ClientEquipment>())
const products = ref<Product[]>([])
const equipmentToAdd = ref('')
const equipmentFieldRef = ref<{ openCreate: (barcode?: string) => void } | null>(null)
const selectedEquipmentIds = ref<string[]>([])
const selectedServices = reactive<Record<string, string[]>>({})
const selectedFreeServiceIds = ref<string[]>([])
const excludedAutomaticServiceIds = ref<string[]>([])
const serviceQuantities = reactive<Record<string, number>>({})
const serviceOptionValues = reactive<Record<string, Record<string, string>>>({})
const catalogServices = ref<Service[]>([])
const catalogServicesLoading = ref(false)
const selectedProducts = reactive<Record<string, string>>({})
const productQuantities = reactive<Record<string, number>>({})
const showServicePicker = ref(false)
const servicePickerGroups = reactive<Record<string, string[]>>({})
const servicePickerFreeServiceIds = ref<string[]>([])
const showProductPicker = ref(false)
const productPickerChoice = ref('')
const productPickerQuantity = ref(1)
const comment = ref('')
const engineerId = ref(props.initialTask?.engineer_id ?? props.defaultEngineerId ?? '')
const engineerOptions = computed(() => [
  { value: '', label: 'Не назначен' },
  ...(props.engineers ?? []).map((engineer) => ({
    value: engineer.id,
    label: formatPersonName(engineer),
  })),
])

const requiredEquipmentTypeId = computed(
  () => taskType.value?.equipment[0]?.equipment_type_id ?? null,
)
const requiredEquipmentTypes = computed(() =>
  (taskType.value?.equipment ?? []).filter((item) => item.min_quantity > 0),
)
const equipmentFilterTypeId = computed(() =>
  requiredEquipmentTypes.value.length === 1
    ? requiredEquipmentTypes.value[0].equipment_type_id
    : null,
)
const equipmentFilterTypeName = computed(
  () =>
    requiredEquipmentTypes.value.length === 1
      ? requiredEquipmentTypes.value[0].equipment_type?.name ?? ''
      : '',
)
const taskFields = computed(() => taskType.value?.fields ?? [])
const availableServiceGroups = computed(() =>
  (taskType.value?.service_groups ?? []).filter((group) =>
    (taskType.value?.services ?? []).some((item) => item.group_id === group.id),
  ),
)

const selectedEquipment = computed(() =>
  selectedEquipmentIds.value
    .map((id) => equipmentCache.value.get(Number(id)))
    .filter((item): item is ClientEquipment => Boolean(item)),
)

const groupServiceItems = computed(() => {
  if (!taskType.value) return []
  return taskType.value.services.filter((item) =>
    Boolean(item.group_id) &&
    (selectedServices[item.group_id ?? ''] ?? []).includes(item.id),
  )
})
const automaticServiceItems = computed(() =>
  (taskType.value?.services ?? []).filter(
    (item) =>
      !item.group_id && !excludedAutomaticServiceIds.value.includes(item.id),
  ),
)
const freeServiceMode = computed(
  () => Boolean(taskType.value) && (taskType.value?.services.length ?? 0) === 0,
)
const freeServiceOptions = computed(() =>
  catalogServices.value.map((service) => ({ value: service.id, label: service.name })),
)
const freeServiceItems = computed<TaskTypeService[]>(() =>
  selectedFreeServiceIds.value
    .map((id) => catalogServices.value.find((service) => service.id === id))
    .filter((service): service is Service => Boolean(service))
    .map((service) => ({
      id: service.id,
      task_type_id: '',
      service_id: service.id,
      service,
      quantity: 1,
      is_default: false,
      sort_order: 0,
    })),
)
const selectedServiceItems = computed(() => [
  ...automaticServiceItems.value,
  ...groupServiceItems.value,
  ...freeServiceItems.value,
])

function templateOptionKey(templateId: string): string {
  return `template:${templateId}`
}

function freeOptionKey(serviceId: string): string {
  return `service:${serviceId}`
}

function ensureServiceQuantity(key: string, initial = 1): void {
  if (serviceQuantities[key] === undefined) {
    serviceQuantities[key] = initial
  }
}

function visibleServiceOptions(service?: Service) {
  return (service?.options ?? []).filter((option) => option.type !== 'quantity')
}

function boundServiceOptionValues(
  service: Service | undefined,
  key: string,
  quantity: number,
): Record<string, string> {
  const values = { ...(serviceOptionValues[key] ?? {}) }
  for (const option of service?.options ?? []) {
    if (option.type === 'quantity') values[option.key] = String(quantity)
  }
  return values
}

const selectedServiceRows = computed(() => [
  ...automaticServiceItems.value.map((item) => ({
    key: templateOptionKey(item.id),
    item,
  })),
  ...groupServiceItems.value.map((item) => ({
    key: templateOptionKey(item.id),
    item,
  })),
  ...freeServiceItems.value.map((item) => ({
    key: freeOptionKey(item.service_id),
    item,
  })),
])

const specificProductItems = computed(() =>
  (taskType.value?.products ?? []).filter((item) => Boolean(item.product_id)),
)
const hasSpecificProducts = computed(() => specificProductItems.value.length > 0)
const legacyProductGroups = computed(() =>
  (taskType.value?.products ?? []).filter((item) => !item.product_id),
)
const productTemplatesInUse = computed(() =>
  hasSpecificProducts.value ? specificProductItems.value : legacyProductGroups.value,
)
const allowedProductOptions = computed(() =>
  specificProductItems.value.map((item) => ({
    value: item.id,
    label: productSelectionLabel(item),
  })),
)
const selectedSpecificProductIds = computed({
  get: () =>
    specificProductItems.value
      .filter((item) => Boolean(selectedProducts[item.id]))
      .map((item) => item.id),
  set: (ids: string[]) => {
    const selected = new Set(ids)
    for (const item of specificProductItems.value) {
      if (selected.has(item.id)) {
        if (item.product_id) selectedProducts[item.id] = item.product_id
      } else {
        delete selectedProducts[item.id]
      }
    }
  },
})
interface ProductChoice {
  key: string
  template: TaskTypeProduct
  product: Product
  defaultQuantity: number
}

interface SelectedProductRow {
  key: string
  template: TaskTypeProduct
  product: Product
  quantity: number
}

const allowedProductChoices = computed<ProductChoice[]>(() => {
  if (!taskType.value) return []
  if (hasSpecificProducts.value) {
    return specificProductItems.value.flatMap((template) => {
      const product =
        template.product ??
        products.value.find((item) => item.id === template.product_id)
      if (!product) return []
      return [
        {
          key: `${template.id}:${product.id}`,
          template,
          product,
          defaultQuantity: template.quantity || 1,
        },
      ]
    })
  }
  return legacyProductGroups.value.flatMap((template) =>
    products.value
      .filter((product) => product.product_type_id === template.product_type_id)
      .map((product) => ({
        key: `${template.id}:${product.id}`,
        template,
        product,
        defaultQuantity: template.quantity || 1,
      })),
  )
})

const availableProductChoices = computed(() =>
  allowedProductChoices.value.filter(
    (choice) => !selectedProducts[choice.template.id],
  ),
)

const selectedProductRows = computed<SelectedProductRow[]>(() =>
  productTemplatesInUse.value.flatMap((template) => {
    if (!selectedProducts[template.id]) return []
    const product =
      template.product ??
      products.value.find((item) => item.id === selectedProducts[template.id])
    if (!product) return []
    return [
      {
        key: template.id,
        template,
        product,
        quantity: productQuantities[template.id] ?? template.quantity ?? 1,
      },
    ]
  }),
)

const canAddServices = computed(
  () => availableServiceGroups.value.length > 0 || freeServiceMode.value,
)

const totalPerTask = computed(() => {
  const serviceTotal = selectedServiceRows.value.reduce(
    (sum, row) =>
      sum +
      (row.item.service
        ? servicePriceWithOptions(row.item.service, serviceOptionValues[row.key] ?? {})
        : 0) * (serviceQuantities[row.key] ?? row.item.quantity),
    0,
  )
  if (!taskType.value) return serviceTotal
  const productTotal = productTemplatesInUse.value.reduce((sum, group) => {
    const productId = selectedProducts[group.id]
    if (!productId) return sum
    const product =
      group.product ??
      products.value.find((item) => item.id === productId)
    if (product?.product_type?.code === 'toner') return sum
    return (
      sum +
      (product?.price ?? 0) *
        (productQuantities[group.id] ?? group.quantity ?? 1)
    )
  }, 0)
  return serviceTotal + productTotal
})

const total = computed(() =>
  isOrdinary.value ? totalPerTask.value : totalPerTask.value * selectedEquipmentIds.value.length,
)

function serviceOptions(groupId: string) {
  if (!taskType.value) return []
  return taskType.value.services
    .filter((item) => item.group_id === groupId)
    .sort((a, b) => a.sort_order - b.sort_order)
    .map((item) => ({
      value: item.id,
      label: `${item.service?.name ?? 'Услуга'}${item.is_default ? ' · по умолчанию' : ''}`,
    }))
}

function productChoiceLabel(choice: ProductChoice): string {
  const unit = choice.product.unit ? ` / ${choice.product.unit}` : ''
  return `${choice.product.name} · ${formatPrice(choice.product.price)}${unit}`
}

function productGroupLabel(group: TaskTypeProduct): string {
  const name = group.product_type?.name ?? 'Товар'
  return group.quantity > 1 ? `${name} × ${group.quantity}` : name
}

function productSelectionLabel(item: TaskTypeProduct): string {
  const name = item.product?.name ?? 'Товар'
  const price = item.product?.price
  const unit = item.product?.unit ? ` / ${item.product.unit}` : ''
  return price !== undefined ? `${name} · ${formatPrice(price)}${unit}` : name
}

function productOptionsFor(group: TaskTypeProduct): { value: string; label: string }[] {
  return products.value
    .filter((product) => product.product_type_id === group.product_type_id)
    .map((product) => ({
      value: product.id,
      label: productChoiceLabel({
        key: product.id,
        template: group,
        product,
        defaultQuantity: group.quantity || 1,
      }),
    }))
}

function setSelectedProduct(groupId: string, value?: string): void {
  if (value) {
    selectedProducts[groupId] = value
  } else {
    delete selectedProducts[groupId]
  }
}

function setSingleService(groupId: string, serviceId?: string): void {
  selectedServices[groupId] = serviceId ? [serviceId] : []
}

function changeServiceQuantity(key: string, delta: number): void {
  const current = serviceQuantities[key] ?? 1
  serviceQuantities[key] = Math.min(100000, Math.max(1, current + delta))
}

function removeSelectedService(row: { key: string; item: TaskTypeService }): void {
  if (row.key.startsWith('service:')) {
    selectedFreeServiceIds.value = selectedFreeServiceIds.value.filter(
      (id) => id !== row.item.service_id,
    )
  } else if (row.item.group_id) {
    selectedServices[row.item.group_id] = (
      selectedServices[row.item.group_id] ?? []
    ).filter((id) => id !== row.item.id)
  } else {
    excludedAutomaticServiceIds.value = [
      ...new Set([...excludedAutomaticServiceIds.value, row.item.id]),
    ]
  }
}

function changeProductQuantity(templateId: string, delta: number): void {
  const current = productQuantities[templateId] ?? 1
  productQuantities[templateId] = Math.min(100000, Math.max(1, current + delta))
}

function removeSelectedProduct(templateId: string): void {
  delete selectedProducts[templateId]
  delete productQuantities[templateId]
}

function openServicePicker(): void {
  for (const group of availableServiceGroups.value) {
    servicePickerGroups[group.id] = [...(selectedServices[group.id] ?? [])]
  }
  servicePickerFreeServiceIds.value = [...selectedFreeServiceIds.value]
  showServicePicker.value = true
}

function setPickerSingleService(groupId: string, serviceId?: string): void {
  servicePickerGroups[groupId] = serviceId ? [serviceId] : []
}

function applyServicePicker(): void {
  for (const group of availableServiceGroups.value) {
    selectedServices[group.id] = [...(servicePickerGroups[group.id] ?? [])]
  }
  if (freeServiceMode.value) {
    selectedFreeServiceIds.value = [...servicePickerFreeServiceIds.value]
  }
  showServicePicker.value = false
}

function openProductPicker(): void {
  const first = availableProductChoices.value[0]
  if (!first) return
  productPickerChoice.value = first.key
  productPickerQuantity.value = first.defaultQuantity
  showProductPicker.value = true
}

function applyProductPicker(): void {
  const choice = availableProductChoices.value.find(
    (item) => item.key === productPickerChoice.value,
  )
  if (!choice) {
    message.error('Выберите товар')
    return
  }
  if (!Number.isInteger(productPickerQuantity.value) || productPickerQuantity.value < 1) {
    message.error('Укажите количество товара')
    return
  }
  selectedProducts[choice.template.id] = choice.product.id
  productQuantities[choice.template.id] = productPickerQuantity.value
  showProductPicker.value = false
}

watch(
  [selectedFreeServiceIds, catalogServices],
  () => {
    for (const serviceId of selectedFreeServiceIds.value) {
      ensureServiceQuantity(freeOptionKey(serviceId))
    }
  },
  { deep: true },
)

watch(productPickerChoice, (key) => {
  const choice = availableProductChoices.value.find((item) => item.key === key)
  if (choice) productPickerQuantity.value = choice.defaultQuantity
})

watch(error, (value) => {
  if (value) message.error(value)
})

function removeEquipment(id: string): void {
  selectedEquipmentIds.value = selectedEquipmentIds.value.filter((item) => item !== id)
}

function handleEquipmentSelected(item: ClientEquipment | undefined): void {
  if (!item) return
  const next = new Map(equipmentCache.value)
  next.set(item.id, item)
  equipmentCache.value = next
  const id = String(item.id)
  if (!selectedEquipmentIds.value.includes(id)) {
    selectedEquipmentIds.value = [...selectedEquipmentIds.value, id]
  }
}

function matchesRequiredEquipmentType(item: ClientEquipment): boolean {
  return (
    equipmentFilterTypeId.value === null ||
    item.equipment?.type_id === equipmentFilterTypeId.value
  )
}

function equipmentTypeMismatchMessage(): string {
  return equipmentFilterTypeName.value
    ? `Оборудование не относится к типу «${equipmentFilterTypeName.value}»`
    : 'Оборудование не относится к нужному типу'
}

async function load(): Promise<void> {
  if (!props.preloadedTaskType && !props.taskTypeId) {
    error.value = 'Сначала выберите тип задачи'
    return
  }
  error.value = ''
  loading.value = true
  try {
    const type = props.preloadedTaskType ?? (await taskTypesApi.get(props.taskTypeId))
    taskType.value = type
    for (const template of type.services) {
      ensureServiceQuantity(templateOptionKey(template.id), template.quantity || 1)
    }
    fieldValues.value = initTaskFieldValues(type.fields, props.initialTask?.attributes)
    const specificProducts = type.products.filter((item) => Boolean(item.product_id))
    if (specificProducts.length > 0) {
      products.value = specificProducts
        .map((item) => item.product)
        .filter((product): product is Product => Boolean(product))
    } else if (type.products.length > 0) {
      const typeIDs = [...new Set(type.products.map((group) => group.product_type_id))]
      const loaded = new Map<string, Product>()
      await Promise.all(
        typeIDs.map(async (typeID) => {
          for (let page = 1; page <= 100; page += 1) {
            const result = await productsApi.list({
              product_type_id: typeID,
              page,
              limit: 100,
            })
            for (const product of result.items) loaded.set(product.id, product)
            if (result.items.length < 100) break
          }
        }),
      )
      products.value = [...loaded.values()]
    } else {
      const productPage = await productsApi.list({ limit: 100 })
      products.value = productPage.items
    }
    if (type.services.length === 0) {
      catalogServicesLoading.value = true
      try {
        catalogServices.value = await listAllActiveServices()
      } finally {
        catalogServicesLoading.value = false
      }
    }
    for (const group of availableServiceGroups.value) {
      const options = serviceOptions(group.id)
      const defaultOption = type.services.find(
        (item) => item.group_id === group.id && item.is_default,
      )
      const fallback = group.min_select > 0 ? (options[0]?.value ?? '') : ''
      const selected = defaultOption?.id ?? fallback
      selectedServices[group.id] = selected ? [selected] : []
    }
    if (props.initialTask) {
      selectedEquipmentIds.value = props.initialTask.equipment_ids.map(String)
      const loaded = await Promise.allSettled(
        props.initialTask.equipment_ids.map((id) => clientEquipmentApi.get(id)),
      )
      const next = new Map(equipmentCache.value)
      for (const result of loaded) {
        if (result.status === 'fulfilled') next.set(result.value.id, result.value)
      }
      equipmentCache.value = next
      comment.value = props.initialTask.comment ?? ''
      for (const selection of props.initialTask.service_selections) {
        if (selection.task_type_service_id) {
          const key = templateOptionKey(selection.task_type_service_id)
          ensureServiceQuantity(key, selection.quantity || 1)
          serviceQuantities[key] = selection.quantity || 1
          serviceOptionValues[key] = { ...(selection.options ?? {}) }
        } else if (selection.service_id) {
          const key = freeOptionKey(selection.service_id)
          ensureServiceQuantity(key, selection.quantity || 1)
          serviceQuantities[key] = selection.quantity || 1
          serviceOptionValues[key] = { ...(selection.options ?? {}) }
        }
      }
      for (const group of availableServiceGroups.value) {
        const selected = props.initialTask.service_selections
          .filter((selection) => {
            const template = type.services.find(
              (item) => item.id === selection.task_type_service_id,
            )
            return template?.group_id === group.id
          })
          .map((selection) => selection.task_type_service_id)
          .filter((id): id is string => Boolean(id))
        if (selected.length > 0) {
          selectedServices[group.id] = selected
        }
      }
      selectedFreeServiceIds.value = props.initialTask.service_selections
        .filter((selection) => !selection.task_type_service_id)
        .map((selection) => selection.service_id)
      for (const selection of props.initialTask.product_selections) {
        selectedProducts[selection.task_type_product_id] = selection.product_id
        const template = type.products.find(
          (item) => item.id === selection.task_type_product_id,
        )
        productQuantities[selection.task_type_product_id] =
          selection.quantity || template?.quantity || 1
      }
    }
  } catch (caught) {
    error.value = apiErrorText(caught, 'Не удалось загрузить форму задачи')
  } finally {
    loading.value = false
  }
}

onMounted(load)

async function selectScannedCartridge(code: string): Promise<void> {
  if (!requiresEquipment.value) return
  const cached = equipmentCache.value.get(
    [...equipmentCache.value.values()].find(
      (item) => item.barcode === code || item.equipment?.barcode === code,
    )?.id ?? 0,
  )
  if (cached) {
    if (cached.equipment?.owner_type === 'company') {
      message.error('Оборудование компании продаётся как товар, а не как задача')
      return
    }
    if (!matchesRequiredEquipmentType(cached)) {
      message.error(equipmentTypeMismatchMessage())
      return
    }
    if (!selectedEquipmentIds.value.includes(String(cached.id))) {
      selectedEquipmentIds.value = [...selectedEquipmentIds.value, String(cached.id)]
    }
    return
  }
  if (!props.clientId) {
    message.error('Сначала выберите клиента')
    return
  }
  try {
    const page = await clientEquipmentApi.list({
      client_id: props.clientId,
      search: code,
      limit: 5,
    })
    const found = page.items.find(
      (item) => item.barcode === code || item.equipment?.barcode === code,
    )
    if (!found) {
      const globalPage = await clientEquipmentApi.list({ search: code, limit: 5 })
      const foreign = globalPage.items.find(
        (item) => item.barcode === code || item.equipment?.barcode === code,
      )
      if (foreign?.equipment?.owner_type === 'company') {
        message.error('Оборудование компании продаётся как товар, а не как задача')
        return
      }
      if (foreign && !matchesRequiredEquipmentType(foreign)) {
        message.error(equipmentTypeMismatchMessage())
        return
      }
      if (foreign?.client_id && foreign.client_id !== props.clientId) {
        const ownerName = foreign.client
          ? formatPersonName(foreign.client)
          : foreign.client_name || 'другому клиенту'
        message.error(`Оборудование принадлежит клиенту: ${ownerName}`)
        return
      }
      if (foreign && !foreign.client_id) {
        message.error('Картридж не привязан к клиенту')
        return
      }
      equipmentFieldRef.value?.openCreate(code)
      return
    }
    if (found.equipment?.owner_type === 'company') {
      message.error('Оборудование компании продаётся как товар, а не как задача')
      return
    }
    if (!matchesRequiredEquipmentType(found)) {
      message.error(equipmentTypeMismatchMessage())
      return
    }
    const next = new Map(equipmentCache.value)
    next.set(found.id, found)
    equipmentCache.value = next
    if (!selectedEquipmentIds.value.includes(String(found.id))) {
      selectedEquipmentIds.value = [...selectedEquipmentIds.value, String(found.id)]
    }
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось найти картридж по штрихкоду'))
  }
}

async function addProductToTask(code: string): Promise<void> {
  if (auth.role !== 'engineer') {
    return
  }
  if (!taskType.value) return
  try {
    const page = await productsApi.list({ search: code, limit: 5 })
    const product = page.items.find((item) => item.barcode === code)
    if (!product) {
      message.error(`Товар со штрихкодом ${code} не найден`)
      return
    }
    const group = hasSpecificProducts.value
      ? specificProductItems.value.find((item) => item.product_id === product.id)
      : taskType.value.products.find(
          (item) => item.product_type_id === product.product_type_id,
        ) ??
        taskType.value.products.find(
          (item) => item.product_type?.code === 'other',
        )
    if (!group) {
      message.error('Для этого товара нет группы в задаче')
      return
    }
    if (selectedProducts[group.id] === product.id) {
      productQuantities[group.id] = Math.min(
        100000,
        (productQuantities[group.id] ?? group.quantity ?? 1) + 1,
      )
    } else {
      selectedProducts[group.id] = product.id
      productQuantities[group.id] = group.quantity ?? 1
    }
    if (!products.value.some((item) => item.id === product.id)) {
      products.value = [...products.value, product]
    }
    message.success(`В задачу добавлен товар: ${product.name}`)
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось добавить товар в задачу'))
  }
}

useBarcodeContext({
  id: 'order-new.task-form-cartridge',
  routes: ['order-new'],
  priority: 100,
  handle: (code) => {
    if (!taskType.value) return false
    if (code.startsWith('20')) {
    if (taskType.value.products.length === 0) return false
    if (auth.role !== 'engineer') return false
      void addProductToTask(code)
      return true
    }
    if (!code.startsWith('24')) return false
    if (!requiresEquipment.value) return false
    void selectScannedCartridge(code)
    return true
  },
})

function save(): void {
  if (!taskType.value) return
  const errors: string[] = []
  if (equipmentRequired.value && selectedEquipmentIds.value.length === 0) {
    errors.push(isOrdinary.value ? 'Добавьте оборудование' : 'Добавьте хотя бы один картридж')
  }
  if (
    equipmentFilterTypeId.value !== null &&
    selectedEquipment.value.some((item) => !matchesRequiredEquipmentType(item))
  ) {
    errors.push(
      equipmentFilterTypeName.value
        ? `Выберите оборудование типа «${equipmentFilterTypeName.value}»`
        : 'Выберите оборудование нужного типа',
    )
  }
  for (const group of availableServiceGroups.value) {
    const selectedCount = selectedServices[group.id]?.length ?? 0
    if (selectedCount < group.min_select) {
      errors.push(
        group.min_select === 1
          ? `Выберите услугу: ${group.name}`
          : `Выберите не менее ${group.min_select} услуг: ${group.name}`,
      )
    }
    if (selectedCount > group.max_select) {
      errors.push(`Можно выбрать не более ${group.max_select} услуг: ${group.name}`)
    }
  }
  for (const group of productTemplatesInUse.value) {
    if (group.required && !selectedProducts[group.id]) {
      errors.push(
        `Выберите товар: ${
          group.product?.name ?? group.product_type?.name ?? 'Товар'
        }`,
      )
    }
  }
  if (useRowTaskForm.value) {
    for (const row of selectedProductRows.value) {
      const quantity = productQuantities[row.template.id]
      if (!Number.isInteger(quantity) || quantity < 1) {
        errors.push(`Укажите количество товара: ${row.product.name}`)
      }
    }
  }
  for (const row of selectedServiceRows.value) {
    const quantity = serviceQuantities[row.key] ?? row.item.quantity ?? 1
    if (!Number.isInteger(quantity) || quantity < 1) {
      errors.push(`Укажите количество услуги: ${row.item.service?.name ?? 'Услуга'}`)
    }
    const service = row.item.service
    if (service?.options?.length) {
      errors.push(
        ...serviceOptionErrors(
          service,
          boundServiceOptionValues(service, row.key, quantity),
        ).map(
          (error) => `${service.name}: ${error}`,
        ),
      )
    }
  }
  if (isOrdinary.value && !comment.value.trim()) {
    errors.push('Укажите описание задачи')
  }
  errors.push(...validateTaskFieldValuesAll(taskFields.value, fieldValues.value))
  if (errors.length) {
    showErrors(errors)
    return
  }
  const serviceSelections = [
    ...automaticServiceItems.value.map((item) => {
      const key = templateOptionKey(item.id)
      const quantity = serviceQuantities[key] ?? item.quantity
      return {
        task_type_service_id: item.id,
        service_id: item.service_id,
        quantity,
        options: boundServiceOptionValues(item.service, key, quantity),
      }
    }),
    ...groupServiceItems.value.map((item) => {
      const key = templateOptionKey(item.id)
      const quantity = serviceQuantities[key] ?? item.quantity
      return {
        task_type_service_id: item.id,
        service_id: item.service_id,
        quantity,
        options: boundServiceOptionValues(item.service, key, quantity),
      }
    }),
    ...selectedFreeServiceIds.value.map((serviceId) => {
      const key = freeOptionKey(serviceId)
      const quantity = serviceQuantities[key] ?? 1
      const service = catalogServices.value.find((item) => item.id === serviceId)
      return {
        service_id: serviceId,
        quantity,
        options: boundServiceOptionValues(service, key, quantity),
      }
    }),
  ]
  const productSelections = productTemplatesInUse.value
    .filter((group) => selectedProducts[group.id])
    .map((group) => ({
      task_type_product_id: group.id,
      product_id: selectedProducts[group.id],
      quantity: productQuantities[group.id] ?? group.quantity ?? 1,
    }))
  const productNames = productTemplatesInUse.value
    .filter((group) => selectedProducts[group.id])
    .map((group) => {
      const product =
        group.product ??
        products.value.find((item) => item.id === selectedProducts[group.id])
      return product?.name ?? group.product_type?.name ?? 'Товар'
    })
  const serviceNames = selectedServiceItems.value.map((item) => item.service?.name ?? 'Услуга')
  const basePayload: Omit<OrderTaskPayload, 'equipment_ids'> = {
    task_type_id: taskType.value.id,
    ...(engineerId.value ? { engineer_id: engineerId.value } : {}),
    service_selections: serviceSelections,
    product_selections: productSelections,
    ...(comment.value.trim() ? { comment: comment.value.trim() } : {}),
    ...(taskFields.value.length ? { attributes: { ...fieldValues.value } } : {}),
  }
  const equipmentNames = selectedEquipment.value
    .map((item) => item.equipment?.name || item.name)
    .filter(Boolean)
  const tasks = isOrdinary.value
    ? [
        {
          payload: {
            ...basePayload,
            equipment_ids: selectedEquipment.value.map((item) => item.id),
          },
          label: `${taskType.value.name}${comment.value.trim() ? `: ${comment.value.trim()}` : ''}`,
          total: totalPerTask.value,
          equipmentName: equipmentNames.join(', '),
          equipmentId: selectedEquipment.value[0]?.equipment_id ?? 0,
          serviceNames,
          productNames,
        },
      ]
    : selectedEquipment.value.map((item) => ({
        payload: {
          ...basePayload,
          equipment_ids: [item.id],
        },
        label: `${taskType.value!.name}: ${item.name} · ${serviceNames.join(', ')}`,
        total: totalPerTask.value,
        equipmentName: item.equipment?.name || item.name,
        equipmentId: item.equipment_id,
        serviceNames,
        productNames,
      }))
  emit('saved', { tasks, total: total.value })
}
</script>

<template>
  <a-form layout="vertical" class="space-y-4">
    <a-spin v-if="loading" class="block w-full py-8 text-center" />

    <template v-else-if="taskType">
      <section v-if="taskFields.length" class="space-y-3">
        <h3 class="text-sm font-semibold text-slate-900">Реквизиты</h3>
        <TaskFieldInputs v-model="fieldValues" :fields="taskFields" />
      </section>

      <template v-if="requiresEquipment">
        <ClientEquipmentField
          v-if="!lockEquipment"
          v-model="equipmentToAdd"
          ref="equipmentFieldRef"
          :client-id="clientId"
          :label="isOrdinary ? 'Оборудование' : 'Картридж клиента'"
          :default-type-id="requiredEquipmentTypeId"
          :equipment-type-id="equipmentFilterTypeId"
          :list-height="144"
          :create-label="isOrdinary ? 'Добавить оборудование' : 'Добавить картридж'"
          clear-on-select
          @select="handleEquipmentSelected"
        />

        <div v-if="selectedEquipment.length" class="flex flex-wrap gap-2">
          <a-tag
            v-for="item in selectedEquipment"
            :key="item.id"
            :closable="!lockEquipment"
            color="blue"
            @close="removeEquipment(String(item.id))"
          >
            {{ item.equipment?.name || item.name }}
          </a-tag>
        </div>
        <p v-else class="text-xs text-slate-400">
          {{ isOrdinary ? 'Оборудование пока не добавлено' : 'Картриджи пока не добавлены' }}
        </p>
      </template>

      <template v-if="useRowTaskForm">
      <AppSelect
        v-if="engineers?.length"
        v-model="engineerId"
        label="Инженер"
        :options="engineerOptions"
        placeholder="Не назначен"
      />

      <a-form-item :label="isOrdinary ? 'Описание задачи' : 'Комментарий'">
        <a-textarea
          v-model:value="comment"
          :rows="isOrdinary ? 5 : 3"
        />
      </a-form-item>

      <section
        v-if="selectedServiceRows.length || canAddServices"
        class="space-y-3"
      >
        <h3 class="text-sm font-semibold text-slate-900">Услуги</h3>
        <div v-if="selectedServiceRows.length" class="space-y-5">
          <div
            v-for="row in selectedServiceRows"
            :key="row.key"
            class="space-y-2"
          >
            <p class="text-sm font-medium text-slate-800">
              {{ row.item.service?.name ?? 'Услуга' }} - количество
            </p>
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <a-button
                  shape="circle"
                  size="large"
                  aria-label="Уменьшить количество"
                  :disabled="(serviceQuantities[row.key] ?? 1) <= 1"
                  @click="changeServiceQuantity(row.key, -1)"
                >
                  <template #icon><AppIcon name="minus" class="size-4" /></template>
                </a-button>
                <a-input-number
                  v-model:value="serviceQuantities[row.key]"
                  :controls="false"
                  :min="1"
                  :max="100000"
                  :precision="0"
                  size="large"
                  class="quantity-input w-24 !h-12 !text-lg"
                />
                <a-button
                  shape="circle"
                  size="large"
                  aria-label="Увеличить количество"
                  @click="changeServiceQuantity(row.key, 1)"
                >
                  <template #icon><AppIcon name="plus" class="size-4" /></template>
                </a-button>
              </div>
              <button
                type="button"
                class="text-sm font-medium !text-red-500 hover:!text-red-600"
                @click="removeSelectedService(row)"
              >
                Удалить
              </button>
            </div>
            <ServiceOptionsFields
              v-if="visibleServiceOptions(row.item.service).length"
              :model-value="serviceOptionValues[row.key] ?? {}"
              :options="visibleServiceOptions(row.item.service)"
              @update:model-value="serviceOptionValues[row.key] = $event"
            />
          </div>
        </div>
        <div v-if="canAddServices">
          <button
            type="button"
            class="w-full rounded-xl border border-slate-300 px-4 py-3 text-sm font-medium text-slate-800 transition-colors hover:bg-slate-50"
            @click="openServicePicker"
          >
            Добавить +
          </button>
        </div>
      </section>

      <section v-if="productTemplatesInUse.length" class="space-y-4">
        <h3 class="text-sm font-semibold text-slate-900">Товар</h3>
        <div v-if="selectedProductRows.length" class="space-y-5">
          <div
            v-for="row in selectedProductRows"
            :key="row.key"
            class="space-y-2"
          >
            <p class="text-sm font-medium text-slate-800">
              {{ row.product.name }}
              <span class="text-xs font-normal text-slate-400">
                · {{ row.product.unit || 'шт' }}
              </span>
            </p>
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <a-button
                  shape="circle"
                  size="large"
                  aria-label="Уменьшить количество"
                  :disabled="row.quantity <= 1"
                  @click="changeProductQuantity(row.template.id, -1)"
                >
                  <template #icon><AppIcon name="minus" class="size-4" /></template>
                </a-button>
                <a-input-number
                  v-model:value="productQuantities[row.template.id]"
                  :controls="false"
                  :min="1"
                  :max="100000"
                  :precision="0"
                  size="large"
                  class="quantity-input w-24 !h-12 !text-lg"
                />
                <a-button
                  shape="circle"
                  size="large"
                  aria-label="Увеличить количество"
                  @click="changeProductQuantity(row.template.id, 1)"
                >
                  <template #icon><AppIcon name="plus" class="size-4" /></template>
                </a-button>
              </div>
              <button
                type="button"
                class="text-sm font-medium !text-red-500 hover:!text-red-600"
                @click="removeSelectedProduct(row.template.id)"
              >
                Удалить
              </button>
            </div>
          </div>
        </div>
        <div v-if="availableProductChoices.length">
          <button
            type="button"
            class="w-full rounded-xl border border-slate-300 px-4 py-3 text-sm font-medium text-slate-800 transition-colors hover:bg-slate-50"
            @click="openProductPicker"
          >
            Добавить +
          </button>
        </div>
      </section>
      </template>
      <template v-else>
        <a-form-item
          v-for="group in availableServiceGroups"
          :key="group.id"
          :label="group.name === 'Что делаем с картриджем' ? 'Услуга' : group.name"
        >
          <a-select
            v-if="group.max_select > 1"
            v-model:value="selectedServices[group.id]"
            :options="serviceOptions(group.id)"
            mode="multiple"
            size="large"
            show-search
            option-filter-prop="label"
            :allow-clear="group.min_select === 0"
            placeholder="Выберите услуги"
            class="w-full"
          />
          <a-select
            v-else
            :value="selectedServices[group.id]?.[0]"
            :options="serviceOptions(group.id)"
            size="large"
            show-search
            option-filter-prop="label"
            :allow-clear="group.min_select === 0"
            :placeholder="group.min_select === 0 ? 'Не выбрано' : undefined"
            class="w-full"
            @update:value="(value: string | undefined) => setSingleService(group.id, value)"
          />
        </a-form-item>

        <TaskFreeServicesField
          v-if="freeServiceMode"
          v-model="selectedFreeServiceIds"
          :options="freeServiceOptions"
          :loading="catalogServicesLoading"
        />

        <a-form-item
          v-for="row in selectedServiceRows"
          :key="`quantity-${row.key}`"
          :label="`${row.item.service?.name ?? 'Услуга'} — количество`"
        >
          <a-input-number
            v-model:value="serviceQuantities[row.key]"
            :min="1"
            :max="100000"
            :precision="0"
            size="large"
            class="w-full"
          />
          <ServiceOptionsFields
            v-if="visibleServiceOptions(row.item.service).length"
            :model-value="serviceOptionValues[row.key] ?? {}"
            :options="visibleServiceOptions(row.item.service)"
            @update:model-value="serviceOptionValues[row.key] = $event"
          />
        </a-form-item>

        <section v-if="productTemplatesInUse.length" class="space-y-3">
          <h3 class="text-sm font-semibold text-slate-900">Товары</h3>
          <a-form-item v-if="hasSpecificProducts" label="Товары">
            <a-select
              v-model:value="selectedSpecificProductIds"
              :options="allowedProductOptions"
              mode="multiple"
              size="large"
              show-search
              option-filter-prop="label"
              allow-clear
              placeholder="Выберите товары"
              class="w-full"
            />
          </a-form-item>
          <template v-else>
            <a-form-item
              v-for="group in productTemplatesInUse"
              :key="group.id"
              :label="productGroupLabel(group)"
              :required="group.required"
            >
              <a-select
                :value="selectedProducts[group.id]"
                :options="productOptionsFor(group)"
                size="large"
                show-search
                option-filter-prop="label"
                allow-clear
                placeholder="Выберите товар"
                class="w-full"
                @update:value="(value: string | undefined) => setSelectedProduct(group.id, value)"
              />
            </a-form-item>
          </template>
        </section>

        <AppSelect
          v-if="engineers?.length"
          v-model="engineerId"
          label="Инженер"
          :options="engineerOptions"
          placeholder="Не назначен"
        />

        <a-form-item :label="isOrdinary ? 'Описание задачи' : 'Комментарий'">
          <a-textarea
            v-model:value="comment"
            :rows="isOrdinary ? 5 : 3"
          />
        </a-form-item>
      </template>

      <div class="flex justify-end gap-2 border-t border-slate-100 pt-4">
        <a-button @click="emit('cancel')">Отмена</a-button>
        <a-button
          type="primary"
          :disabled="equipmentRequired && selectedEquipment.length === 0"
          @click="save"
        >
          {{ submitLabel || 'Добавить задачи' }}
        </a-button>
      </div>

      <AppModal
        v-if="showServicePicker"
        title="Добавить услуги"
        @close="showServicePicker = false"
      >
        <div class="space-y-4">
          <template v-if="!freeServiceMode">
            <div
              v-for="group in availableServiceGroups"
              :key="group.id"
              class="space-y-2"
            >
              <label class="block text-sm font-medium text-slate-700">
                {{ group.name === 'Что делаем с картриджем' ? 'Услуга' : group.name }}
              </label>
              <a-select
                v-if="group.max_select > 1"
                v-model:value="servicePickerGroups[group.id]"
                :options="serviceOptions(group.id)"
                mode="multiple"
                size="large"
                show-search
                option-filter-prop="label"
                :allow-clear="group.min_select === 0"
                placeholder="Выберите услуги"
                class="w-full"
              />
              <a-select
                v-else
                :value="servicePickerGroups[group.id]?.[0]"
                :options="serviceOptions(group.id)"
                size="large"
                show-search
                option-filter-prop="label"
                :allow-clear="group.min_select === 0"
                :placeholder="group.min_select === 0 ? 'Не выбрано' : undefined"
                class="w-full"
                @update:value="
                  (value: string | undefined) =>
                    setPickerSingleService(group.id, value)
                "
              />
            </div>
          </template>
          <TaskFreeServicesField
            v-else
            v-model="servicePickerFreeServiceIds"
            :options="freeServiceOptions"
            :loading="catalogServicesLoading"
          />
        </div>
        <template #footer>
          <AppButton variant="secondary" @click="showServicePicker = false">
            Отмена
          </AppButton>
          <AppButton @click="applyServicePicker">Добавить</AppButton>
        </template>
      </AppModal>

      <AppModal
        v-if="showProductPicker"
        title="Добавить товар"
        @close="showProductPicker = false"
      >
        <div class="space-y-4">
          <AppSelect
            v-model="productPickerChoice"
            label="Товар"
            :options="
              availableProductChoices.map((choice) => ({
                value: choice.key,
                label: productChoiceLabel(choice),
              }))
            "
            show-search
            option-filter-prop="label"
          />
          <div>
            <label class="mb-1.5 block text-sm font-medium text-slate-700">
              Количество
            </label>
            <a-input-number
              v-model:value="productPickerQuantity"
              :min="1"
              :max="100000"
              :precision="0"
              size="large"
              class="w-full"
            />
          </div>
        </div>
        <template #footer>
          <AppButton variant="secondary" @click="showProductPicker = false">
            Отмена
          </AppButton>
          <AppButton @click="applyProductPicker">Добавить</AppButton>
        </template>
      </AppModal>
    </template>
  </a-form>
</template>

<style scoped>
.quantity-input :deep(input) {
  text-align: center;
  font-weight: 600;
}
</style>
