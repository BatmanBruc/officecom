<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { message } from 'antdv-next'

import { clientEquipmentApi } from '@/api/clientEquipment'
import { productsApi } from '@/api/products'
import { listAllActiveServices } from '@/api/services'
import { taskTypesApi } from '@/api/taskTypes'
import { useBarcodeContext } from '@/composables/barcodeContext'
import ClientEquipmentField from '@/components/domain/ClientEquipmentField.vue'
import TaskFreeServicesField from '@/components/domain/TaskFreeServicesField.vue'
import TaskFieldInputs from '@/components/domain/TaskFieldInputs.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import { useAuthStore } from '@/stores/auth'
import type {
  ClientEquipment,
  OrderTaskPayload,
  Product,
  Service,
  TaskType,
  TaskTypeService,
  User,
} from '@/types'
import { apiErrorText, showErrors } from '@/utils/errors'
import { formatPersonName } from '@/utils/format'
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
const catalogServices = ref<Service[]>([])
const catalogServicesLoading = ref(false)
const selectedProducts = reactive<Record<string, string>>({})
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
  (taskType.value?.services ?? []).filter((item) => !item.group_id),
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

const totalPerTask = computed(() => {
  const serviceTotal = selectedServiceItems.value.reduce(
    (sum, item) => sum + (item.service?.base_price ?? 0) * item.quantity,
    0,
  )
  if (!taskType.value) return serviceTotal
  const productTotal = taskType.value.products.reduce((sum, group) => {
    const productId = selectedProducts[group.id]
    if (!productId) return sum
    const product = products.value.find((item) => item.id === productId)
    if (product?.product_type?.code === 'toner') return sum
    return sum + (product?.price ?? 0) * group.quantity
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

function setSingleService(groupId: string, serviceId?: string): void {
  selectedServices[groupId] = serviceId ? [serviceId] : []
}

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
    fieldValues.value = initTaskFieldValues(type.fields, props.initialTask?.attributes)
    const productPage = await productsApi.list({ limit: 100 })
    products.value = productPage.items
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
    const group = taskType.value.products.find(
      (item) => item.product_type_id === product.product_type_id,
    ) ?? taskType.value.products.find(
      (item) => item.product_type?.code === 'other',
    )
    if (!group) {
      message.error('Для этого товара нет группы в задаче')
      return
    }
    selectedProducts[group.id] = product.id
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
    if (isOrdinary.value) return false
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
  if (isOrdinary.value && !comment.value.trim()) {
    errors.push('Укажите описание задачи')
  }
  errors.push(...validateTaskFieldValuesAll(taskFields.value, fieldValues.value))
  if (errors.length) {
    showErrors(errors)
    return
  }
  const serviceSelections = [
    ...groupServiceItems.value.map((item) => ({
      task_type_service_id: item.id,
      service_id: item.service_id,
    })),
    ...selectedFreeServiceIds.value.map((serviceId) => ({ service_id: serviceId })),
  ]
  const productSelections = taskType.value.products
    .filter((group) => selectedProducts[group.id])
    .map((group) => ({
      task_type_product_id: group.id,
      product_id: selectedProducts[group.id],
    }))
  const productNames = taskType.value.products
    .filter((group) => selectedProducts[group.id])
    .map((group) => {
      const product = products.value.find((item) => item.id === selectedProducts[group.id])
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
          @update:value="(value: string | undefined) => setSingleService(group.id, value)"
        />
      </a-form-item>

      <TaskFreeServicesField
        v-if="freeServiceMode"
        v-model="selectedFreeServiceIds"
        :options="freeServiceOptions"
        :loading="catalogServicesLoading"
      />

      <a-form-item v-if="automaticServiceItems.length" label="Услуги в заказе">
        <div class="flex flex-wrap gap-2">
          <a-tag
            v-for="item in automaticServiceItems"
            :key="item.id"
            color="blue"
          >
            {{ item.service?.name ?? 'Услуга' }}
          </a-tag>
        </div>
      </a-form-item>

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
    </template>
  </a-form>
</template>
