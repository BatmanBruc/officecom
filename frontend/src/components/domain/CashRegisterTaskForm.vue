<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { message } from 'antdv-next'

import { clientEquipmentApi } from '@/api/clientEquipment'
import { equipmentApi } from '@/api/equipment'
import { productsApi } from '@/api/products'
import { listAllActiveServices } from '@/api/services'
import ClientEquipmentField from '@/components/domain/ClientEquipmentField.vue'
import { useBarcodeContext } from '@/composables/barcodeContext'
import AppButton from '@/components/ui/AppButton.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import ServiceOptionsFields from '@/components/domain/ServiceOptionsFields.vue'
import TaskFreeServicesField from '@/components/domain/TaskFreeServicesField.vue'
import TaskFieldInputs from '@/components/domain/TaskFieldInputs.vue'
import TaskServiceFields from '@/components/domain/TaskServiceFields.vue'
import type {
  ClientEquipment,
  OrderTaskPayload,
  Product,
  Service,
  TaskType,
} from '@/types'
import { apiErrorText, showErrors } from '@/utils/errors'
import {
  serviceOptionErrors,
  servicePriceWithOptions,
} from '@/utils/serviceOptions'
import {
  activeTaskFields,
  initTaskFieldValues,
  parseCashRegisterWorkflow,
  validateTaskFieldValuesAll,
  workflowModeLabel,
  type CashRegisterWorkflow,
  type TaskWorkflowSelection,
  type TaskWorkflowStep,
} from '@/utils/taskFields'

type StepNumber = 1 | 2 | 3 | 4

interface CatalogItem {
  key: string
  kind: 'product' | 'client_equipment'
  id: string
  name: string
  label: string
  cashRegister?: boolean
  fn?: boolean
  equipment?: boolean
  model?: string
  fnTerm?: string
  productTypeId?: number | null
  productTypeCode?: string
  registered?: boolean
  price?: number
}

interface SavedTaskDraft {
  payload: OrderTaskPayload
  label: string
  total: number
  equipmentName: string
  equipmentId: number
  serviceNames: string[]
  productNames: string[]
}

const props = defineProps<{
  taskType: TaskType
  clientId: string
  clientPhone?: string
  initialTask?: OrderTaskPayload
  submitLabel?: string
}>()

const emit = defineEmits<{
  saved: [value: { tasks: SavedTaskDraft[]; total: number }]
  cancel: []
}>()

const initialWorkflow = parseCashRegisterWorkflow(props.initialTask?.attributes?.workflow_steps)
const fields = computed(() => activeTaskFields(props.taskType.fields))
const visibleFields = computed(() =>
  fields.value.filter(
    (field) =>
      field.field_key !== 'ffd' &&
      field.field_key !== 'registratsionnyy_nomer',
  ),
)
const fieldValues = ref<Record<string, unknown>>(
  initTaskFieldValues(props.taskType.fields, props.initialTask?.attributes),
)
const automaticServiceItems = computed(() =>
  props.taskType.services.filter((item) => !item.group_id),
)
const selectedServices = ref<Record<string, string[]>>({})
const selectedFreeServiceIds = ref<string[]>([])
const serviceQuantities = reactive<Record<string, number>>({})
const serviceOptionValues = reactive<Record<string, Record<string, string>>>({})
const catalogServices = ref<Service[]>([])
const catalogServicesLoading = ref(false)
const availableServiceGroups = computed(() =>
  props.taskType.service_groups.filter((group) =>
    props.taskType.services.some((item) => item.group_id === group.id),
  ),
)
const freeServiceMode = computed(() => props.taskType.services.length === 0)
const freeServiceOptions = computed(() =>
  catalogServices.value.map((service) => ({ value: service.id, label: service.name })),
)
const selectedFreeServices = computed(() =>
  selectedFreeServiceIds.value
    .map((id) => catalogServices.value.find((service) => service.id === id))
    .filter((service): service is Service => Boolean(service)),
)
const selectedGroupServiceItems = computed(() =>
  props.taskType.services.filter(
    (item) =>
      item.group_id &&
      (selectedServices.value[item.group_id] ?? []).includes(item.id),
  ),
)
const selectedServiceItems = computed(() => [
  ...automaticServiceItems.value,
  ...selectedGroupServiceItems.value,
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
  ...selectedGroupServiceItems.value.map((item) => ({
    key: templateOptionKey(item.id),
    item,
  })),
  ...selectedFreeServices.value.map((service) => ({
    key: freeOptionKey(service.id),
    item: { service },
  })),
])

function initSelectedServices(): void {
  for (const template of props.taskType.services) {
    ensureServiceQuantity(templateOptionKey(template.id), template.quantity || 1)
  }
  for (const group of availableServiceGroups.value) {
    const options = props.taskType.services
      .filter((item) => item.group_id === group.id)
      .sort((left, right) => left.sort_order - right.sort_order)
    const defaultOption = options.find((item) => item.is_default)
    const fallback = group.min_select > 0 ? (options[0]?.id ?? '') : ''
    const selected = defaultOption?.id ?? fallback
    selectedServices.value[group.id] = selected ? [selected] : []
  }
  for (const group of availableServiceGroups.value) {
    const selected = (props.initialTask?.service_selections ?? [])
      .filter((selection) => {
        const template = props.taskType.services.find(
          (item) => item.id === selection.task_type_service_id,
        )
        return template?.group_id === group.id
      })
      .map((selection) => selection.task_type_service_id)
      .filter((id): id is string => Boolean(id))
    if (selected.length > 0) {
      selectedServices.value[group.id] = selected
    }
  }
  selectedFreeServiceIds.value = (props.initialTask?.service_selections ?? [])
    .filter((selection) => !selection.task_type_service_id)
    .map((selection) => selection.service_id)
  for (const selection of props.initialTask?.service_selections ?? []) {
    const key = selection.task_type_service_id
      ? templateOptionKey(selection.task_type_service_id)
      : freeOptionKey(selection.service_id)
    ensureServiceQuantity(key, selection.quantity || 1)
    serviceQuantities[key] = selection.quantity || 1
    serviceOptionValues[key] = { ...(selection.options ?? {}) }
  }
}

initSelectedServices()

if (freeServiceMode.value) {
  catalogServicesLoading.value = true
  void listAllActiveServices()
    .then((services) => {
      catalogServices.value = services
    })
    .finally(() => {
      catalogServicesLoading.value = false
    })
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
if (fields.value.some((field) => field.field_key === 'ffd')) {
  fieldValues.value = { ...fieldValues.value, ffd: '1.2' }
}

function attributeText(
  attributes: Record<string, unknown> | undefined,
  keys: string[],
): string {
  for (const key of keys) {
    const value = attributes?.[key]
    if (typeof value === 'string' && value.trim()) return value.trim()
    if (typeof value === 'number') return String(value)
  }
  return ''
}

function cashRegisterModelFromAttributes(
  attributes: Record<string, unknown> | undefined,
): string {
  return attributeText(attributes, [
    'model_kassy',
    'model_kassa',
    'model',
    'cash_register_model',
  ])
}

function normalizeFnTerm(value: unknown): string {
  const match = String(value ?? '').match(/(\d+)/)
  if (!match) return ''
  const months = Number(match[1])
  return months === 15 || months === 36 ? `${months} месяцев` : ''
}

function fnTermFromAttributes(
  attributes: Record<string, unknown> | undefined,
): string {
  if (!attributes) return ''
  const preferredKeys = [
    'srok',
    'srok_fn',
    'fn_term',
    'fiscal_drive_term',
    'srok_fiskalnogo_nakopitelya',
  ]
  for (const key of preferredKeys) {
    const term = normalizeFnTerm(attributes[key])
    if (term) return term
  }
  for (const [key, value] of Object.entries(attributes)) {
    if (/srok|term|fiscal|fn|срок|фискальн/i.test(key)) {
      const term = normalizeFnTerm(value)
      if (term) return term
    }
  }
  return ''
}

function taskFieldHasOption(fieldKey: string, value: string): boolean {
  const field = fields.value.find((item) => item.field_key === fieldKey)
  if (!field) return false
  return (field.options ?? []).some(
    (option) => option.is_active && (option.value === value || option.label === value),
  )
}

function setTaskFieldValue(fieldKey: string, value: string | boolean): void {
  if (!fields.value.some((field) => field.field_key === fieldKey)) return
  fieldValues.value = { ...fieldValues.value, [fieldKey]: value }
}

function applyCashRegisterModel(attributes: Record<string, unknown> | undefined): void {
  const model = cashRegisterModelFromAttributes(attributes)
  if (model) setTaskFieldValue('model', model)
}

function applyFnTerm(term: string): void {
  if (!term) return
  if (taskFieldHasOption('fn_term', term)) setTaskFieldValue('fn_term', term)
  if (taskFieldHasOption('ofd_term', term)) setTaskFieldValue('ofd_term', term)
}

const lastClientPhone = ref<string | null>(null)
watch(
  () => props.clientPhone,
  (phone) => {
    const value = phone ?? ''
    const phoneField = fields.value.find((field) => field.field_key === 'phone')
    if (!phoneField) return
    const current = String(fieldValues.value[phoneField.field_key] ?? '').trim()
    const canFill = !current || (lastClientPhone.value !== null && current === lastClientPhone.value)
    if (canFill) {
      fieldValues.value = { ...fieldValues.value, [phoneField.field_key]: value }
    }
    lastClientPhone.value = value
  },
  { immediate: true },
)

const products = ref<Product[]>([])
const equipmentCategoryId = ref<number | null>(null)
const catalogsLoading = ref(false)

function productItems(): CatalogItem[] {
  return products.value.map((item) => ({
    key: `product:${item.id}`,
    kind: 'product',
    id: item.id,
    name: item.name,
    label: `Товар: ${item.name}${item.barcode ? ` · ${item.barcode}` : ''}`,
    cashRegister: isCashRegisterProduct(item),
    fn: isFnProduct(item),
    equipment: isEquipmentProduct(item),
    model: cashRegisterModelFromAttributes(item.attributes),
    fnTerm: fnTermFromAttributes(item.attributes),
    productTypeId: item.product_type_id,
    productTypeCode: item.product_type?.code,
    registered: hasCashRegisterRegistrationNumber(item.attributes),
    price: item.price,
  }))
}

function productTypeMatches(
  product: Product,
  codes: string[],
  nameMatches: (name: string) => boolean,
): boolean {
  const type = product.product_type
  if (!type) return false
  return codes.includes(type.code.toLowerCase()) || nameMatches(type.name.toLowerCase())
}

function isCashRegisterProduct(product: Product): boolean {
  const name = product.name.toLowerCase()
  if (
    name.includes('фискальный накопитель') ||
    name.includes('офд') ||
    name.includes('эцп')
  ) {
    return false
  }
  return productTypeMatches(
    product,
    ['cash_register', 'kassa'],
    (typeName) =>
      typeName.trim() === 'касса' ||
      typeName.trim() === 'кассы',
  )
}

function hasCashRegisterRegistrationNumber(
  attributes: Record<string, unknown> | undefined,
): boolean {
  if (!attributes) return false
  return ['registratsionnyy_nomer', 'registration_number', 'reg_number'].some(
    (key) => String(attributes[key] ?? '').trim() !== '',
  )
}

function isFnProduct(product: Product): boolean {
  const type = product.product_type
  if (!type) return false
  return (
    type.code.toLowerCase() === 'fiskalnyy_nakopitel' ||
    type.name.trim().toLowerCase() === 'фискальный накопитель'
  )
}

function isEquipmentProduct(product: Product): boolean {
  return productTypeMatches(
    product,
    ['equipment'],
    (name) => name.includes('оборудован'),
  )
}

async function loadCatalogs(): Promise<void> {
  catalogsLoading.value = true
  try {
    const [types, productPage, fnProductPage, kktProductPage] = await Promise.all([
      equipmentApi.listTypes(),
      productsApi.list({ limit: 100 }),
      productsApi.list({ search: 'фискальн', limit: 100 }),
      productsApi.list({ search: 'ККТ', limit: 100 }),
    ])
    const cashRegisterType =
      types.find((type) => {
        const code = type.code.toLowerCase()
        return code === 'cash_register' || code === 'kassa'
      }) ??
      types.find((type) => {
        const name = type.name.trim().toLowerCase()
        return name === 'касса' || name.includes('касс')
      })
    equipmentCategoryId.value = cashRegisterType?.id ?? null

    const uniqueProducts = new Map<string, Product>()
    for (const page of [productPage, fnProductPage, kktProductPage]) {
      for (const product of page.items) {
        uniqueProducts.set(product.id, product)
      }
    }
    products.value = [...uniqueProducts.values()]
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось загрузить справочники'))
  } finally {
    catalogsLoading.value = false
  }
}

onMounted(() => {
  void loadCatalogs()
})

const legacyCashMode = initialWorkflow.step2?.mode === 'cash'
const step2Mode = ref(
  legacyCashMode
    ? 'product'
    : initialWorkflow.step2?.mode ?? (props.clientId ? 'client_equipment' : 'product'),
)
const step2Selection = ref<TaskWorkflowSelection | undefined>(
  legacyCashMode && initialWorkflow.step2?.selection?.kind !== 'product'
    ? undefined
    : initialWorkflow.step2?.selection,
)
const step2Key = ref(selectionKey(step2Selection.value))
const step2EquipmentId = ref(
  initialWorkflow.step2?.mode === 'client_equipment' &&
    initialWorkflow.step2.selection?.kind === 'client_equipment'
    ? initialWorkflow.step2.selection.id ?? ''
    : '',
)

const step3OwnFn = ref(initialWorkflow.step3?.mode === 'own_fn')
const step3Selection = ref<TaskWorkflowSelection | undefined>(
  initialWorkflow.step3?.mode === 'own_fn' ||
    initialWorkflow.step3?.selection?.kind !== 'product'
    ? undefined
    : initialWorkflow.step3.selection,
)
const step3Key = ref(selectionKey(step3Selection.value))

const step4Remote = ref(
  Boolean(
    initialWorkflow.step4?.remote ||
      initialWorkflow.step4?.mode === 'remote_connection',
  ),
)
const step4Selection = ref<TaskWorkflowSelection | undefined>(
  initialWorkflow.step4?.selection?.kind === 'product'
    ? initialWorkflow.step4.selection
    : undefined,
)
const step4Key = ref(selectionKey(step4Selection.value))

const step2Modes = [
  { value: 'product', label: 'Товар' },
  { value: 'client_equipment', label: 'Оборудование клиента' },
]

const productCatalog = computed(() => productItems())
const step2Options = computed(() => {
  if (step2Mode.value === 'product') {
    return productCatalog.value.filter((item) => item.cashRegister && !item.registered)
  }
  return []
})

const step3Options = computed(() => {
  if (step3OwnFn.value) return []
  return productCatalog.value.filter((item) => item.fn)
})
const step4Options = computed(() =>
  productCatalog.value.filter((item) => item.equipment),
)

const step2SelectOptions = computed(() =>
  step2Options.value.map((item) => ({ value: item.key, label: item.label })),
)
const step3SelectOptions = computed(() =>
  step3Options.value.map((item) => ({ value: item.key, label: item.label })),
)
const selectedFnProduct = computed(() => {
  if (step3OwnFn.value || step3Selection.value?.kind !== 'product') return undefined
  return productCatalog.value.find(
    (item) => item.kind === 'product' && item.id === step3Selection.value?.id,
  )
})
const selectedCashRegisterProduct = computed(() => {
  if (step2Mode.value !== 'product' || step2Selection.value?.kind !== 'product') {
    return undefined
  }
  return productCatalog.value.find(
    (item) => item.kind === 'product' && item.id === step2Selection.value?.id,
  )
})
const selectedStep4Product = computed(() => {
  if (step4Remote.value || step4Selection.value?.kind !== 'product') return undefined
  return productCatalog.value.find(
    (item) => item.kind === 'product' && item.id === step4Selection.value?.id,
  )
})
function productTemplate(item: CatalogItem | undefined) {
  const productTypeId = item?.productTypeId
  if (!productTypeId) return undefined
  return (props.taskType.products ?? []).find(
    (template) => template.product_type_id === productTypeId,
  )
}
const selectedFnTemplate = computed(() => productTemplate(selectedFnProduct.value))
const selectedCashRegisterTemplate = computed(() =>
  productTemplate(selectedCashRegisterProduct.value),
)
const selectedStep4Template = computed(() =>
  productTemplate(selectedStep4Product.value),
)
const step4SelectOptions = computed(() =>
  step4Options.value.map((item) => ({ value: item.key, label: item.label })),
)
const step2AutoSelectPending = ref(
  !initialWorkflow.step2?.selection && step2Mode.value === 'product',
)
const step3AutoSelectPending = ref(
  !initialWorkflow.step3?.selection && !step3OwnFn.value,
)

watch(
  () => [step2Mode.value, step2Options.value.length] as const,
  ([mode, count]) => {
    if (
      !step2AutoSelectPending.value ||
      mode !== 'product' ||
      count !== 1 ||
      step2Selection.value
    ) {
      return
    }
    step2AutoSelectPending.value = false
    setStep2Selection(step2Options.value[0].key)
  },
  { immediate: true },
)
watch(
  () => [step3OwnFn.value, step3Options.value.length] as const,
  ([ownFn, count]) => {
    if (
      !step3AutoSelectPending.value ||
      ownFn ||
      count !== 1 ||
      step3Selection.value
    ) {
      return
    }
    step3AutoSelectPending.value = false
    setStep3Selection(step3Options.value[0].key)
  },
  { immediate: true },
)
const dataSummary = computed(() => {
  const organization = String(fieldValues.value.organization ?? '').trim()
  const phone = String(fieldValues.value.phone ?? '').trim()
  return [organization, phone].filter(Boolean).join(' · ')
})

const steps: { number: StepNumber; title: string }[] = [
  { number: 1, title: 'Касса' },
  { number: 2, title: 'ФН' },
  { number: 3, title: 'Данные' },
  { number: 4, title: 'ЭЦП' },
]

const activeStep = ref<StepNumber>(1)
const maxStep = ref<StepNumber>(props.initialTask ? 4 : 1)

function selectionKey(selection?: TaskWorkflowSelection): string {
  if (!selection?.kind || !selection.id) return ''
  return `${selection.kind}:${selection.id}`
}

function setStep2Mode(mode: string): void {
  if (step2Mode.value === mode) return
  step2Mode.value = mode
  step2Key.value = ''
  step2Selection.value = undefined
  step2EquipmentId.value = ''
  if (mode === 'product') step2AutoSelectPending.value = true
}

function setStep2Selection(value: string | undefined): void {
  step2AutoSelectPending.value = false
  step2Key.value = value ?? ''
  const item = step2Options.value.find((entry) => entry.key === value)
  step2Selection.value = item
    ? { kind: item.kind, id: item.id, name: item.name }
    : undefined
  if (item?.model) setTaskFieldValue('model', item.model)
}

function setStep3OwnFn(value: boolean): void {
  step3OwnFn.value = value
  if (value) {
    step3Key.value = ''
    step3Selection.value = undefined
    step3AutoSelectPending.value = false
  } else {
    step3AutoSelectPending.value = true
  }
}

function setStep3Selection(value: string | undefined): void {
  step3AutoSelectPending.value = false
  step3Key.value = value ?? ''
  const item = step3Options.value.find((entry) => entry.key === value)
  step3Selection.value = item
    ? { kind: item.kind, id: item.id, name: item.name }
    : undefined
  if (item?.fnTerm) applyFnTerm(item.fnTerm)
}

function onStep2EquipmentSelected(item: ClientEquipment | undefined): void {
  if (!item) {
    step2Key.value = ''
    step2Selection.value = undefined
    return
  }
  step2Key.value = `client_equipment:${item.id}`
  step2Selection.value = {
    kind: 'client_equipment',
    id: String(item.id),
    name: item.name,
  }
  applyCashRegisterModel(item.equipment?.attributes)
}

function setStep4Selection(value: string | undefined): void {
  step4Key.value = value ?? ''
  const item = step4Options.value.find((entry) => entry.key === value)
  step4Selection.value = item
    ? { kind: item.kind, id: item.id, name: item.name }
    : undefined
}

function setStep4Remote(value: boolean): void {
  step4Remote.value = value
}

function stepSummary(step: StepNumber): string {
  if (step === 1) {
    if (!step2Mode.value) return ''
    return step2Selection.value?.name
      ? `${workflowModeLabel(step2Mode.value)}: ${step2Selection.value.name}`
      : workflowModeLabel(step2Mode.value)
  }
  if (step === 2) {
    if (step3OwnFn.value) return 'Свой ФН'
    return step3Selection.value?.name
      ? `${workflowModeLabel('product')}: ${step3Selection.value.name}`
      : ''
  }
  if (step === 3) return dataSummary.value
  if (step === 4) {
    if (step4Remote.value) return workflowModeLabel('remote_connection')
    return step4Selection.value?.name
      ? `${workflowModeLabel('product')}: ${step4Selection.value.name}`
      : ''
  }
  return ''
}

function selectPlaceholder(step: StepNumber): string {
  if (step === 1) {
    if (step2Mode.value === 'product') return 'Товар (Касса)'
    if (step2Mode.value === 'client_equipment') return 'Оборудование клиента'
  }
  if (step === 2) {
    return 'Товар (ФН)'
  }
  if (step === 4) return 'Товар'
  return 'Выбор'
}

function validationErrors(step: StepNumber): string[] {
  if (step === 1) {
    const errors: string[] = []
    if (!step2Mode.value) {
      errors.push('Выберите товар или оборудование клиента')
    }
    if (!step2Selection.value) {
      errors.push(
        step2Mode.value === 'client_equipment'
          ? 'Выберите оборудование клиента'
          : 'Выберите товар (Касса)',
      )
    } else if (
      step2Mode.value === 'product' &&
      (!selectedCashRegisterProduct.value || !selectedCashRegisterTemplate.value)
    ) {
      errors.push('Для выбранного товара-кассы не настроена группа товара в типе задачи')
    }
    for (const group of availableServiceGroups.value) {
      const count = selectedServices.value[group.id]?.length ?? 0
      if (count < group.min_select) {
        errors.push(
          group.min_select === 1
            ? `Выберите услугу: ${group.name}`
            : `Выберите не менее ${group.min_select} услуг: ${group.name}`,
        )
      }
    }
    for (const row of selectedServiceRows.value) {
      const service = row.item.service
      const quantity =
        serviceQuantities[row.key] ??
        (('quantity' in row.item ? row.item.quantity : 1) ?? 1)
      if (service?.options?.length) {
        errors.push(
          ...serviceOptionErrors(
            service,
            boundServiceOptionValues(service, row.key, quantity),
          ).map((error) => `${service.name}: ${error}`),
        )
      }
    }
    return errors
  }
  if (step === 2) {
    if (step3OwnFn.value) return []
    if (!step3Selection.value) return ['Выберите товар (ФН)']
    if (!selectedFnProduct.value) return ['Выберите товар (ФН)']
    if (!selectedFnTemplate.value) {
      return ['Для выбранного ФН не настроена группа товара в типе задачи']
    }
    return []
  }
  if (step === 3) {
    return validateTaskFieldValuesAll(fields.value, fieldValues.value)
  }
  if (step4Remote.value) return []
  if (!step4Selection.value) return ['Выберите товар (ЭЦП)']
  if (!selectedStep4Product.value) return ['Выберите товар (ЭЦП)']
  if (!selectedStep4Template.value) {
    return ['Для выбранного товара ЭЦП не настроена группа товара в типе задачи']
  }
  return []
}

function openStep(step: StepNumber): void {
  if (step > maxStep.value) return
  activeStep.value = step
}

function goBack(): void {
  if (activeStep.value > 1) {
    activeStep.value = (activeStep.value - 1) as StepNumber
    }
}

async function handleScannedCode(rawCode: string): Promise<void> {
  const code = rawCode.trim()
  if (!code) return
  try {
    const productPage = await productsApi.list({ search: code, limit: 5 })
    const product = productPage.items.find((item) => item.barcode === code)
    if (product) {
      if (!isCashRegisterProduct(product)) {
        message.error('Товар не относится к типу «Касса»')
        return
      }
      if (hasCashRegisterRegistrationNumber(product.attributes)) {
        message.error('Касса уже зарегистрирована')
        return
      }
      if (!products.value.some((item) => item.id === product.id)) {
        products.value = [...products.value, product]
      }
      if (step2Mode.value !== 'product') setStep2Mode('product')
      const entry = productCatalog.value.find((item) => item.id === product.id)
      if (entry) {
        setStep2Selection(entry.key)
      } else {
        step2Key.value = `product:${product.id}`
        step2Selection.value = {
          kind: 'product',
          id: product.id,
          name: product.name,
        }
        applyCashRegisterModel(product.attributes)
      }
      return
    }
    if (props.clientId) {
      const page = await clientEquipmentApi.list({
        client_id: props.clientId,
        search: code,
        limit: 5,
      })
      const item = page.items.find(
        (entry) =>
          (entry.barcode === code || entry.equipment?.barcode === code) &&
          (equipmentCategoryId.value === null ||
            entry.equipment?.type_id === equipmentCategoryId.value),
      )
      if (item) {
        if (step2Mode.value !== 'client_equipment') {
          setStep2Mode('client_equipment')
        }
        step2EquipmentId.value = String(item.id)
        onStep2EquipmentSelected(item)
        return
      }
    }
    message.error('Товар или оборудование клиента не найдены')
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось обработать штрихкод'))
  }
}

function workflowStep(
  mode: string,
  selection: TaskWorkflowSelection | undefined,
): TaskWorkflowStep | undefined {
  if (!mode) return undefined
  return {
    mode,
    ...(selection ? { selection } : {}),
  }
}

function submitStep(): void {
  const currentErrors = validationErrors(activeStep.value)
  if (currentErrors.length) {
    showErrors(currentErrors)
    return
  }

  if (activeStep.value < 4) {
    const next = (activeStep.value + 1) as StepNumber
    if (next > maxStep.value) maxStep.value = next
    activeStep.value = next
    return
  }

  const stepErrors = ([1, 2, 3, 4] as StepNumber[]).map((step) => ({
    step,
    errors: validationErrors(step),
  }))
  const allErrors = stepErrors.flatMap((item) => item.errors)
  if (allErrors.length) {
    const firstInvalidStep = stepErrors.find((item) => item.errors.length)
    if (firstInvalidStep) activeStep.value = firstInvalidStep.step
    showErrors(allErrors)
    return
  }

  const workflow: CashRegisterWorkflow = {
    ...(workflowStep(
      step2Mode.value,
      step2Selection.value,
    )
      ? { step2: workflowStep(step2Mode.value, step2Selection.value) }
      : {}),
    ...(step3OwnFn.value
      ? { step3: { mode: 'own_fn' } }
      : step3Selection.value
        ? {
            step3: {
              mode: 'product',
              selection: step3Selection.value,
            },
          }
        : {}),
    ...(step4Remote.value
      ? { step4: { mode: 'remote_connection', remote: true } }
      : step4Selection.value
      ? {
          step4: {
            mode: 'product',
            selection: step4Selection.value,
          },
        }
      : {}),
  }
  const attributes = {
    ...fieldValues.value,
    workflow_steps: JSON.stringify(workflow),
  }
  const chosenProducts: {
    product: CatalogItem
    template: TaskType['products'][number]
  }[] = []
  if (
    step2Mode.value === 'product' &&
    selectedCashRegisterProduct.value &&
    selectedCashRegisterTemplate.value
  ) {
    chosenProducts.push({
      product: selectedCashRegisterProduct.value,
      template: selectedCashRegisterTemplate.value,
    })
  }
  if (
    !step3OwnFn.value &&
    selectedFnProduct.value &&
    selectedFnTemplate.value
  ) {
    chosenProducts.push({
      product: selectedFnProduct.value,
      template: selectedFnTemplate.value,
    })
  }
  if (
    !step4Remote.value &&
    selectedStep4Product.value &&
    selectedStep4Template.value
  ) {
    chosenProducts.push({
      product: selectedStep4Product.value,
      template: selectedStep4Template.value,
    })
  }
  const productSelections: OrderTaskPayload['product_selections'] =
    chosenProducts.map(({ product, template }) => ({
      task_type_product_id: template.id,
      product_id: product.id,
    }))
  const productNames = chosenProducts.map(({ product }) => product.name)
  const total = chosenProducts.reduce(
    (sum, { product, template }) => {
      if (product.productTypeCode === 'toner') return sum
      return sum + (product.price ?? 0) * template.quantity
    },
    0,
  )
  const serviceTotal = selectedServiceRows.value.reduce(
    (sum, row) =>
      sum +
      (row.item.service
        ? servicePriceWithOptions(row.item.service, serviceOptionValues[row.key] ?? {})
        : 0) *
        (serviceQuantities[row.key] ??
          (('quantity' in row.item ? row.item.quantity : 1) ?? 1)),
    0,
  )
  const totalWithServices = total + serviceTotal
  const clientEquipmentIDs = [step2Selection.value]
    .filter((selection) => selection?.kind === 'client_equipment' && selection.id)
    .map((selection) => Number(selection?.id))
    .filter((id) => Number.isFinite(id) && id > 0)
  const clientEquipmentID = clientEquipmentIDs[0] ?? 0
  const payload: OrderTaskPayload = {
    task_type_id: props.taskType.id,
    equipment_ids: [...new Set(clientEquipmentIDs)],
    service_selections: [
      ...selectedServiceItems.value
        .map((item) => {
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
    ],
    product_selections: productSelections,
    attributes,
  }
  const equipmentName = [2, 3, 4]
    .map((step) => stepSummary(step as StepNumber))
    .filter(Boolean)
    .join('; ')
  emit('saved', {
    tasks: [
      {
        payload,
        label: props.taskType.name,
        total: totalWithServices,
        equipmentName,
        equipmentId: clientEquipmentID,
        serviceNames: [
          ...selectedServiceItems.value.map((item) => item.service?.name ?? 'Услуга'),
          ...selectedFreeServices.value.map((service) => service.name),
        ],
        productNames,
      },
    ],
    total: totalWithServices,
  })
}

useBarcodeContext({
  id: 'task.cash-register-cash-register',
  priority: 200,
  isActive: () => activeStep.value === 1,
  handle: (code) => {
    void handleScannedCode(code)
    return true
  },
})
</script>

<template>
  <div class="space-y-3">
    <TaskServiceFields
      v-if="availableServiceGroups.length"
      v-model="selectedServices"
      :task-type="props.taskType"
    />
    <TaskFreeServicesField
      v-else-if="freeServiceMode"
      v-model="selectedFreeServiceIds"
      :options="freeServiceOptions"
      :loading="catalogServicesLoading"
    />
    <div
      v-for="row in selectedServiceRows"
      :key="`quantity-${row.key}`"
      class="rounded-xl border border-slate-200 p-3"
    >
      <p class="mb-3 text-sm font-semibold text-slate-900">
        {{ row.item.service?.name ?? 'Услуга' }}
      </p>
      <label class="mb-1.5 block text-sm font-medium text-slate-700">Количество</label>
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
    </div>
    <section
      v-for="step in steps"
      :key="step.number"
      class="overflow-hidden rounded-2xl border border-slate-200"
    >
      <button
        type="button"
        class="flex w-full items-center justify-between gap-3 px-4 py-3 text-left transition"
        :class="
          step.number > maxStep
            ? 'cursor-not-allowed bg-slate-50 text-slate-400'
            : 'bg-white hover:bg-slate-50'
        "
        :disabled="step.number > maxStep"
        @click="openStep(step.number)"
      >
        <span class="flex min-w-0 items-center gap-2.5">
          <span
            class="flex size-6 shrink-0 items-center justify-center rounded-full text-xs font-semibold"
            :class="
              activeStep === step.number
                ? 'bg-brand-600 text-white'
                : step.number <= maxStep
                  ? 'bg-brand-50 text-brand-700'
                  : 'bg-slate-100 text-slate-400'
            "
          >
            {{ step.number }}
          </span>
          <span class="min-w-0">
            <span class="block text-sm font-semibold text-slate-900">{{ step.title }}</span>
            <span
              v-if="activeStep !== step.number && stepSummary(step.number)"
              class="mt-0.5 block truncate text-xs text-slate-500"
            >
              {{ stepSummary(step.number) }}
            </span>
          </span>
        </span>
        <AppIcon
          :name="activeStep === step.number ? 'chevron-up' : 'chevron-down'"
          class="size-4 shrink-0 text-slate-400"
        />
      </button>

      <div v-if="activeStep === step.number" class="border-t border-slate-100 p-4">
        <template v-if="step.number === 3">
          <TaskFieldInputs v-model="fieldValues" :fields="visibleFields" />
        </template>

        <template v-else-if="step.number === 1">
          <div class="flex flex-wrap gap-2">
            <AppButton
              v-for="option in step2Modes"
              :key="option.value"
              size="sm"
              :variant="step2Mode === option.value ? 'primary' : 'secondary'"
              :disabled="option.value === 'client_equipment' && !clientId"
              @click="setStep2Mode(option.value)"
            >
              {{ option.label }}
            </AppButton>
          </div>
          <div class="mt-4">
            <ClientEquipmentField
              v-if="step2Mode === 'client_equipment'"
              v-model="step2EquipmentId"
              :client-id="clientId"
              :equipment-type-id="equipmentCategoryId"
              :disabled="!clientId"
              require-client
              label="Оборудование клиента"
              create-label="Добавить оборудование"
              :list-height="220"
              @select="onStep2EquipmentSelected"
            />
            <template v-else>
              <AppSelect
                :model-value="step2Key"
                :label="selectPlaceholder(1)"
                :options="step2SelectOptions"
                :disabled="catalogsLoading || step2Options.length === 0"
                show-search
                option-filter-prop="label"
                :list-height="220"
                @update:model-value="setStep2Selection"
              />
              <p v-if="catalogsLoading" class="mt-2 text-sm text-slate-500">Загрузка…</p>
              <p v-else-if="step2Mode && step2Options.length === 0" class="mt-2 text-sm text-slate-500">
                Нет данных.
              </p>
            </template>
          </div>
        </template>

        <template v-else-if="step.number === 2">
          <AppCheckbox
            :model-value="step3OwnFn"
            label="У клиента свой ФН"
            @update:model-value="setStep3OwnFn"
          />
          <template v-if="!step3OwnFn">
            <div class="mt-4">
              <AppSelect
                :model-value="step3Key"
                :label="selectPlaceholder(2)"
                :options="step3SelectOptions"
                :disabled="catalogsLoading || step3Options.length === 0"
                show-search
                option-filter-prop="label"
                :list-height="220"
                @update:model-value="setStep3Selection"
              />
              <p v-if="catalogsLoading" class="mt-2 text-sm text-slate-500">Загрузка…</p>
              <p v-else-if="step3Options.length === 0" class="mt-2 text-sm text-slate-500">
                Нет данных.
              </p>
            </div>
          </template>
        </template>

        <template v-else>
          <AppCheckbox
            :model-value="step4Remote"
            label="Удалённое подключение"
            @update:model-value="setStep4Remote"
          />
          <div v-if="!step4Remote" class="mt-4">
            <AppSelect
              :model-value="step4Key"
              :label="selectPlaceholder(4)"
              :options="step4SelectOptions"
              :disabled="catalogsLoading || step4Options.length === 0"
              show-search
              option-filter-prop="label"
              :list-height="220"
              @update:model-value="setStep4Selection"
            />
            <p v-if="catalogsLoading" class="mt-2 text-sm text-slate-500">Загрузка…</p>
            <p v-else-if="step4Options.length === 0" class="mt-2 text-sm text-slate-500">
              Нет данных.
            </p>
          </div>
        </template>

        <div class="mt-4 flex flex-wrap justify-end gap-2 border-t border-slate-100 pt-4">
          <AppButton variant="secondary" @click="emit('cancel')">Отмена</AppButton>
          <AppButton v-if="step.number > 1" variant="secondary" @click="goBack">Назад</AppButton>
          <AppButton @click="submitStep">
            {{ step.number === 4 ? submitLabel || 'Создать задачу' : 'Далее' }}
          </AppButton>
        </div>
      </div>
    </section>
  </div>
</template>
