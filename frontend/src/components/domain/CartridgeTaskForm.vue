<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { message } from 'antdv-next'

import { clientEquipmentApi } from '@/api/clientEquipment'
import { equipmentApi } from '@/api/equipment'
import { productsApi } from '@/api/products'
import { taskTypesApi } from '@/api/taskTypes'
import { useBarcodeContext } from '@/composables/barcodeContext'
import EntitySelect from '@/components/ui/EntitySelect.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import BarcodeField from '@/components/ui/BarcodeField.vue'
import { useAuthStore } from '@/stores/auth'
import type {
  ClientEquipment,
  EquipmentType,
  EquipmentTypeField,
  OrderTaskPayload,
  Product,
  TaskType,
  User,
} from '@/types'
import { apiErrorText } from '@/utils/errors'
import { formatPersonName } from '@/utils/format'

const props = defineProps<{
  clientId: string
  taskTypeId: string
  initialTask?: OrderTaskPayload
  engineers?: User[]
  lockEquipment?: boolean
  submitLabel?: string
}>()

interface TaskDraftValue {
  payload: OrderTaskPayload
  label: string
  total: number
  equipmentName: string
  equipmentId: number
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
const equipmentType = ref<EquipmentType | null>(null)
const equipment = ref<ClientEquipment[]>([])
const equipmentCache = ref(new Map<number, ClientEquipment>())
const equipmentSearchLoading = ref(false)
const products = ref<Product[]>([])
const equipmentToAdd = ref<string | undefined>()
const selectedEquipmentIds = ref<string[]>([])
const selectedServices = reactive<Record<string, string>>({})
const selectedProducts = reactive<Record<string, string>>({})
const comment = ref('')
const engineerId = ref(props.initialTask?.engineer_id ?? '')
const engineerOptions = computed(() => [
  { value: '', label: 'Не назначен' },
  ...(props.engineers ?? []).map((engineer) => ({
    value: engineer.id,
    label: formatPersonName(engineer),
  })),
])

const showAddEquipment = ref(false)
const newName = ref('')
const newBarcode = ref('')
const newAttributes = reactive<Record<string, unknown>>({})
const newError = ref('')
const newSaving = ref(false)
const newBarcodeValid = ref(true)

const requiredEquipmentTypeId = computed(
  () => taskType.value?.equipment[0]?.equipment_type_id ?? null,
)

const equipmentFields = computed(() =>
  (equipmentType.value?.fields ?? [])
    .filter((field) => field.is_active)
    .sort((a, b) => a.sort_order - b.sort_order),
)

const equipmentOptions = computed(() => {
  const items = [...equipment.value]
  for (const id of selectedEquipmentIds.value) {
    const cached = equipmentCache.value.get(Number(id))
    if (cached && !items.some((item) => item.id === cached.id)) {
      items.push(cached)
    }
  }
  return items
    .filter((item) => !requiredEquipmentTypeId.value || item.equipment?.type_id === requiredEquipmentTypeId.value)
    .filter((item) => item.equipment?.owner_type !== 'company')
    .map((item) => ({
      value: String(item.id),
      label: item.equipment?.name || item.name,
    }))
})

const selectedEquipment = computed(() =>
  selectedEquipmentIds.value
    .map((id) => equipmentCache.value.get(Number(id)))
    .filter((item): item is ClientEquipment => Boolean(item)),
)

const selectedServiceItems = computed(() => {
  if (!taskType.value) return []
  return taskType.value.services.filter((item) => selectedServices[item.group_id ?? ''] === item.id)
})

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
    return sum + (product?.price ?? 0) * group.quantity
  }, 0)
  return serviceTotal + productTotal
})

const total = computed(() => totalPerTask.value * selectedEquipmentIds.value.length)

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

function productsForGroup(productTypeId: number) {
  return products.value
    .filter((item) => item.product_type_id === productTypeId)
    .map((item) => ({ value: item.id, label: item.name }))
}

const availableProductGroups = computed(() =>
  (taskType.value?.products ?? []).filter(
    (group) => productsForGroup(group.product_type_id).length > 0,
  ),
)

function fieldValue(field: EquipmentTypeField): string {
  const value = newAttributes[field.field_key]
  return value == null ? '' : String(value)
}

function setField(field: EquipmentTypeField, value: unknown): void {
  if (value === '' || value === undefined || value === null) {
    delete newAttributes[field.field_key]
    return
  }
  newAttributes[field.field_key] = value
}

function fieldOptions(field: EquipmentTypeField) {
  return (field.options ?? [])
    .filter((option) => option.is_active)
    .map((option) => ({ value: option.value, label: option.label }))
}

function openAddEquipment(barcode = ''): void {
  newName.value = ''
  newBarcode.value = barcode
  newBarcodeValid.value = true
  for (const key of Object.keys(newAttributes)) delete newAttributes[key]
  newError.value = ''
  showAddEquipment.value = true
}

let equipmentSearchTimer: ReturnType<typeof setTimeout> | undefined

async function searchEquipment(query: string): Promise<void> {
  if (equipmentSearchTimer) clearTimeout(equipmentSearchTimer)
  const value = query.trim()
  if (!value) {
    equipment.value = []
    equipmentSearchLoading.value = false
    return
  }
  equipmentSearchTimer = setTimeout(async () => {
    equipmentSearchLoading.value = true
    try {
      const page = await clientEquipmentApi.list({
        client_id: props.clientId,
        search: value,
        limit: 5,
      })
      equipment.value = page.items
      const next = new Map(equipmentCache.value)
      for (const item of page.items) next.set(item.id, item)
      equipmentCache.value = next
    } catch {
      equipment.value = []
    } finally {
      equipmentSearchLoading.value = false
    }
  }, 300)
}

watch(equipmentToAdd, (value) => {
  if (!value) return
  if (!selectedEquipmentIds.value.includes(value)) {
    selectedEquipmentIds.value = [...selectedEquipmentIds.value, value]
  }
  equipmentToAdd.value = undefined
})

onUnmounted(() => {
  if (equipmentSearchTimer) clearTimeout(equipmentSearchTimer)
})

watch(error, (value) => {
  if (value) message.error(value)
})

watch(newError, (value) => {
  if (value) message.error(value)
})

function removeEquipment(id: string): void {
  selectedEquipmentIds.value = selectedEquipmentIds.value.filter((item) => item !== id)
}

async function attachEquipment(): Promise<void> {
  newError.value = ''
  if (!requiredEquipmentTypeId.value) {
    newError.value = 'У типа задачи не задан тип оборудования'
    return
  }
  if (!newBarcode.value.trim()) {
    newError.value = 'Укажите штрихкод'
    return
  }
  if (!newBarcodeValid.value) {
    newError.value = 'Введите корректный EAN-13 или сгенерируйте новый'
    return
  }
  const barcode = newBarcode.value.trim()
  const attributes = { ...newAttributes }
  const name = newName.value.trim()
  newSaving.value = true
  try {
    const existing = await clientEquipmentApi.list({ search: barcode, limit: 1 })
    if (existing.total > 0) {
      newError.value = `Штрихкод ${barcode} уже используется`
      return
    }
    const createdEquipment = await equipmentApi.create({
      type_id: requiredEquipmentTypeId.value,
      ...(name ? { name } : {}),
      barcode,
      attributes,
    })
    const created = await clientEquipmentApi.create({
      name,
      barcode,
      equipment_id: createdEquipment.id,
      client_id: props.clientId,
    })
    equipment.value = [...equipment.value, created]
    const next = new Map(equipmentCache.value)
    next.set(created.id, created)
    equipmentCache.value = next
    selectedEquipmentIds.value = [...selectedEquipmentIds.value, String(created.id)]
    showAddEquipment.value = false
  } catch (caught) {
    newError.value = apiErrorText(caught, 'Не удалось добавить оборудование')
  } finally {
    newSaving.value = false
  }
}

async function load(): Promise<void> {
  if (!props.clientId) {
    error.value = 'Сначала выберите клиента'
    return
  }
  if (!props.taskTypeId) {
    error.value = 'Сначала выберите тип задачи'
    return
  }
  loading.value = true
  error.value = ''
  try {
    const type = await taskTypesApi.get(props.taskTypeId)
    taskType.value = type
    const equipmentTypeID = type.equipment[0]?.equipment_type_id
    const [typeDetails, productPage] = await Promise.all([
      equipmentTypeID ? equipmentApi.getType(equipmentTypeID) : Promise.resolve(null),
      productsApi.list({ limit: 100 }),
    ])
    equipmentType.value = typeDetails
    products.value = productPage.items
    for (const group of type.service_groups) {
      const options = serviceOptions(group.id)
      const defaultOption = type.services.find(
        (item) => item.group_id === group.id && item.is_default,
      )
      selectedServices[group.id] = defaultOption?.id ?? options[0]?.value ?? ''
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
      for (const group of type.service_groups) {
        const selected = props.initialTask.service_selections.find((selection) => {
          const template = type.services.find((item) => item.id === selection.task_type_service_id)
          return template?.group_id === group.id
        })
        if (selected) {
          selectedServices[group.id] = selected.task_type_service_id
        }
      }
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
      openAddEquipment(code)
      return
    }
    if (found.equipment?.owner_type === 'company') {
      message.error('Оборудование компании продаётся как товар, а не как задача')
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
    if (code.startsWith('20')) {
      if (auth.role !== 'engineer') return false
      void addProductToTask(code)
      return true
    }
    if (!code.startsWith('24')) return false
    void selectScannedCartridge(code)
    return true
  },
})

function save(): void {
  if (!taskType.value) return
  if (selectedEquipmentIds.value.length === 0) {
    error.value = 'Добавьте хотя бы один картридж'
    return
  }
  for (const group of taskType.value.service_groups) {
    if (group.min_select > 0 && !selectedServices[group.id]) {
      error.value = `Выберите услугу: ${group.name}`
      return
    }
  }
  const serviceSelections = selectedServiceItems.value.map((item) => ({
    task_type_service_id: item.id,
    service_id: item.service_id,
  }))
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
  const tasks = selectedEquipment.value.map((item) => ({
    payload: {
      task_type_id: taskType.value!.id,
      ...(engineerId.value ? { engineer_id: engineerId.value } : {}),
      equipment_ids: [item.id],
      service_selections: serviceSelections,
      product_selections: productSelections,
      ...(comment.value.trim() ? { comment: comment.value.trim() } : {}),
    },
    label: `${taskType.value!.name}: ${item.name} · ${serviceNames.join(', ')}`,
    total: totalPerTask.value,
    equipmentName: item.equipment?.name || item.name,
    equipmentId: item.equipment_id,
    productNames,
  }))
  emit('saved', { tasks, total: total.value })
}
</script>

<template>
  <a-form layout="vertical" class="space-y-4">
    <a-spin v-if="loading" class="block w-full py-8 text-center" />

    <template v-else-if="taskType">
      <EntitySelect
        v-if="!lockEquipment"
        v-model="equipmentToAdd"
        label="Картридж клиента"
        :options="equipmentOptions"
        :loading="equipmentSearchLoading"
        remote
        placeholder="Начните вводить название или штрихкод"
        empty-text="Введите название или штрихкод"
        create-label="Добавить картридж"
        @search="searchEquipment"
        @create="openAddEquipment"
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
        Картриджи пока не добавлены
      </p>

      <a-form-item
        v-for="group in taskType.service_groups"
        :key="group.id"
        :label="group.name === 'Что делаем с картриджем' ? 'Услуга' : group.name"
      >
        <a-select
          v-model:value="selectedServices[group.id]"
          :options="serviceOptions(group.id)"
          size="large"
        />
      </a-form-item>

      <AppSelect
        v-if="engineers?.length"
        v-model="engineerId"
        label="Инженер"
        :options="engineerOptions"
        placeholder="Не назначен"
      />

      <a-form-item label="Комментарий">
        <a-textarea v-model:value="comment" :rows="3" placeholder="Например: не печатает" />
      </a-form-item>

      <div class="flex justify-end gap-2 border-t border-slate-100 pt-4">
        <a-button @click="emit('cancel')">Отмена</a-button>
        <a-button type="primary" :disabled="selectedEquipment.length === 0" @click="save">
          {{ submitLabel || 'Добавить задачи' }}
        </a-button>
      </div>
    </template>
  </a-form>

  <a-modal
    :open="showAddEquipment"
    title="Новое оборудование"
    width="620px"
    centered
    :mask-closable="false"
    @cancel="showAddEquipment = false"
  >
    <a-form layout="vertical">
      <p class="mb-4 text-sm text-slate-500">
        Поля из типа «{{ equipmentType?.name || 'Картридж' }}». Обязателен только штрихкод.
      </p>

      <a-row :gutter="12">
        <a-col :xs="24" :sm="12">
          <a-form-item label="Наименование">
            <a-input v-model:value="newName" placeholder="Оставьте пустым для автоматического" />
          </a-form-item>
        </a-col>
        <a-col :xs="24" :sm="12">
          <BarcodeField
            v-model="newBarcode"
            barcode-type="cartridge"
            hint="13 цифр EAN-13 или сгенерируйте новый"
            @validity="newBarcodeValid = $event"
          />
        </a-col>
      </a-row>

      <a-row v-if="equipmentFields.length" :gutter="12">
        <a-col v-for="field in equipmentFields" :key="field.id" :xs="24" :sm="12">
          <a-form-item :label="field.label">
            <a-select
              v-if="field.options?.length"
              :value="fieldValue(field) || undefined"
              :options="fieldOptions(field)"
              allow-clear
              @update:value="(value: string) => setField(field, value)"
            />
            <a-input
              v-else
              :value="fieldValue(field)"
              :type="field.data_type === 'date' ? 'date' : field.data_type === 'text' ? 'text' : 'number'"
              @update:value="(value: string) => setField(field, value)"
            />
          </a-form-item>
        </a-col>
      </a-row>
    </a-form>

    <template #footer>
      <a-space>
        <a-button @click="showAddEquipment = false">Отмена</a-button>
        <a-button type="primary" :loading="newSaving" @click="attachEquipment">
          Создать и привязать
        </a-button>
      </a-space>
    </template>
  </a-modal>
</template>
