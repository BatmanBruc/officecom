<script setup lang="ts">
definePage({
  name: 'task-types',
  meta: {
    layout: 'app',
    requiresAuth: true,
    roles: ['manager', 'admin'],
    title: 'Типы задач',
  },
})

import { computed, onMounted, reactive, ref } from 'vue'
import { message } from 'antdv-next'

import { equipmentApi } from '@/api/equipment'
import { productsApi } from '@/api/products'
import { servicesApi } from '@/api/services'
import { taskTypesApi } from '@/api/taskTypes'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import AppTextarea from '@/components/ui/AppTextarea.vue'
import EntitySelect from '@/components/ui/EntitySelect.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import type {
  EquipmentType,
  TaskFieldDataType,
  TaskType,
  TaskTypeEquipment,
  TaskTypeField,
  TaskTypeProduct,
  TaskTypeService,
} from '@/types'
import { apiErrorText, showApiError, showErrors } from '@/utils/errors'

interface FieldDraft {
  key: string
  label: string
  dataType: TaskFieldDataType
  required: boolean
  optionsText: string
}

const dataTypeOptions: { value: TaskFieldDataType; label: string }[] = [
  { value: 'text', label: 'Строка' },
  { value: 'select', label: 'Выбор' },
  { value: 'cash_register_model', label: 'Модель кассы' },
  { value: 'phone', label: 'Телефон' },
  { value: 'bool', label: 'Галочка' },
  { value: 'number', label: 'Число' },
  { value: 'date', label: 'Дата' },
]

const types = ref<TaskType[]>([])
const loading = ref(false)

const showCreate = ref(false)
const createForm = reactive({ name: '', description: '' })
const fieldDrafts = ref<FieldDraft[]>([])
const createSaving = ref(false)

const editType = ref<TaskType | null>(null)
const editForm = reactive({ name: '', description: '', isActive: true })
const showEdit = ref(false)
const editSaving = ref(false)
const deletingTypeId = ref('')

const fieldType = ref<TaskType | null>(null)
const fieldForm = reactive({
  label: '',
  dataType: 'text' as TaskFieldDataType,
  required: false,
  optionsText: '',
})
const showField = ref(false)
const fieldSaving = ref(false)

const optionTarget = ref<{ type: TaskType; field: TaskTypeField } | null>(null)
const optionForm = reactive({ label: '' })
const showOption = ref(false)
const optionSaving = ref(false)

const serviceTarget = ref<TaskType | null>(null)
const serviceGroupId = ref('')
const showService = ref(false)
const serviceForm = reactive({ serviceId: '' })
const serviceSaving = ref(false)
const serviceOptions = ref<{ value: string; label: string }[]>([])
const serviceSearchLoading = ref(false)
let serviceSearchTimer: number | undefined

const productTarget = ref<TaskType | null>(null)
const showProduct = ref(false)
const productSaving = ref(false)
const productForm = reactive({ productId: '' })
const productOptions = ref<{ value: string; label: string }[]>([])
const productSearchLoading = ref(false)
let productSearchTimer: number | undefined

const equipmentTarget = ref<TaskType | null>(null)
const showEquipment = ref(false)
const equipmentSaving = ref(false)
const equipmentTypes = ref<EquipmentType[]>([])
const equipmentForm = reactive({
  equipmentTypeId: '',
  minQuantity: 1,
  maxQuantity: 1,
})
const equipmentTypeOptions = computed(() =>
  equipmentTypes.value.map((type) => ({ value: String(type.id), label: type.name })),
)

const fieldTypeLabels = new Map(dataTypeOptions.map((item) => [item.value, item.label]))
const translit: Record<string, string> = {
  а: 'a', б: 'b', в: 'v', г: 'g', д: 'd', е: 'e', ё: 'e', ж: 'zh', з: 'z',
  и: 'i', й: 'y', к: 'k', л: 'l', м: 'm', н: 'n', о: 'o', п: 'p', р: 'r',
  с: 's', т: 't', у: 'u', ф: 'f', х: 'h', ц: 'ts', ч: 'ch', ш: 'sh', щ: 'sch',
  ъ: '', ы: 'y', ь: '', э: 'e', ю: 'yu', я: 'ya',
}

function makeTypeCode(name: string): string {
  const base = name
    .toLowerCase()
    .split('')
    .map((char) => translit[char] ?? (/[a-z0-9]/.test(char) ? char : '_'))
    .join('')
    .replace(/_+/g, '_')
    .replace(/^_+|_+$/g, '')
  const normalized = /^[a-z]/.test(base) ? base : `task_${base || 'type'}`
  const used = new Set(types.value.map((item) => item.code))
  if (!used.has(normalized)) return normalized
  let index = 2
  while (used.has(`${normalized}_${index}`)) index += 1
  return `${normalized}_${index}`
}

function nextFieldKey(type?: TaskType): string {
  let max = 0
  for (const field of type?.fields ?? []) {
    const match = /^field_(\d+)$/.exec(field.field_key)
    if (match) max = Math.max(max, Number(match[1]))
  }
  return `field_${max + 1}`
}

function parseOptions(text: string): string[] {
  const seen = new Set<string>()
  const result: string[] = []
  for (const part of text.split(/[\n,;]+/)) {
    const value = part.trim()
    if (!value || seen.has(value)) continue
    seen.add(value)
    result.push(value)
  }
  return result
}

function blankFieldDraft(): FieldDraft {
  return {
    key: `draft-${Date.now()}-${Math.random()}`,
    label: '',
    dataType: 'text',
    required: false,
    optionsText: '',
  }
}

async function load(): Promise<void> {
  loading.value = true
  try {
    types.value = (await taskTypesApi.list(true)).map((type) => ({
      ...type,
      fields: type.fields ?? [],
    }))
  } catch (caught) {
    showApiError(caught, 'Не удалось загрузить типы задач')
  } finally {
    loading.value = false
  }
}

async function searchServices(query = ''): Promise<void> {
  if (!serviceTarget.value) {
    serviceOptions.value = []
    return
  }
  serviceSearchLoading.value = true
  try {
    const list = await servicesApi.list({
      search: query.trim() || undefined,
      limit: 20,
    })
    const used = new Set(serviceTarget.value.services.map((item) => item.service_id))
    serviceOptions.value = list
      .filter((service) => service.is_active && !used.has(service.id))
      .map((service) => ({ value: service.id, label: service.name }))
  } catch {
    serviceOptions.value = []
  } finally {
    serviceSearchLoading.value = false
  }
}

async function searchProducts(query = ''): Promise<void> {
  if (!productTarget.value) {
    productOptions.value = []
    return
  }
  productSearchLoading.value = true
  try {
    const page = await productsApi.list({
      search: query.trim() || undefined,
      limit: 20,
    })
    const used = new Set(
      productTarget.value.products
        .map((item) => item.product_id)
        .filter((id): id is string => Boolean(id)),
    )
    productOptions.value = page.items
      .filter((product) => !used.has(product.id))
      .map((product) => ({
        value: product.id,
        label: `${product.name}${product.barcode ? ` · ${product.barcode}` : ''}`,
      }))
  } catch {
    productOptions.value = []
  } finally {
    productSearchLoading.value = false
  }
}

async function loadEquipmentTypes(): Promise<void> {
  try {
    equipmentTypes.value = await equipmentApi.listTypes()
  } catch {
    equipmentTypes.value = []
  }
}

onMounted(() => {
  void load()
  void loadEquipmentTypes()
})

function openCreate(): void {
  createForm.name = ''
  createForm.description = ''
  fieldDrafts.value = []
  showCreate.value = true
}

function addFieldDraft(): void {
  fieldDrafts.value.push(blankFieldDraft())
}

function removeFieldDraft(key: string): void {
  fieldDrafts.value = fieldDrafts.value.filter((item) => item.key !== key)
}

async function saveCreate(): Promise<void> {
  const name = createForm.name.trim()
  const errors: string[] = []
  if (!name) {
    errors.push('Укажите название типа задачи')
  }
  for (const field of fieldDrafts.value) {
    if (!field.label.trim()) {
      errors.push('Укажите название поля')
    }
    if (field.dataType === 'select' && parseOptions(field.optionsText).length === 0) {
      errors.push(`Добавьте варианты для поля «${field.label.trim()}»`)
    }
  }
  if (errors.length) {
    showErrors(errors)
    return
  }
  createSaving.value = true
  let created: TaskType | null = null
  try {
    created = await taskTypesApi.create({
      code: makeTypeCode(name),
      name,
      description: createForm.description.trim(),
      is_active: true,
    })
    for (const [index, field] of fieldDrafts.value.entries()) {
      const options = parseOptions(field.optionsText).map((label, optionIndex) => ({
        value: label,
        label,
        sort_order: optionIndex * 10,
      }))
      await taskTypesApi.createField(created.id, {
        field_key: `field_${index + 1}`,
        label: field.label.trim(),
        data_type: field.dataType,
        required: field.required,
        sort_order: index * 10,
        ...(field.dataType === 'select' ? { options } : {}),
      })
    }
    showCreate.value = false
    await load()
  } catch (caught) {
    if (created) {
      showCreate.value = false
      await load()
      message.error(apiErrorText(caught, 'Не удалось сохранить поля типа задачи'))
    } else {
      message.error(apiErrorText(caught, 'Не удалось сохранить тип задачи'))
    }
  } finally {
    createSaving.value = false
  }
}

function openEditType(type: TaskType): void {
  editType.value = type
  editForm.name = type.name
  editForm.description = type.description
  editForm.isActive = type.is_active
  showEdit.value = true
}

async function saveEditType(): Promise<void> {
  const type = editType.value
  if (!type) return
  if (!editForm.name.trim()) {
    message.error('Укажите название типа задачи')
    return
  }
  editSaving.value = true
  try {
    await taskTypesApi.updateMeta(type.id, {
      code: type.code,
      name: editForm.name.trim(),
      description: editForm.description.trim(),
      is_active: editForm.isActive,
    })
    showEdit.value = false
    await load()
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось сохранить тип задачи'))
  } finally {
    editSaving.value = false
  }
}

async function removeType(type: TaskType): Promise<void> {
  if (!window.confirm(`Удалить тип задачи «${type.name}»? Действие необратимо.`)) return
  deletingTypeId.value = type.id
  try {
    await taskTypesApi.remove(type.id)
    await load()
    message.success('Тип задачи удалён')
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось удалить тип задачи'))
  } finally {
    deletingTypeId.value = ''
  }
}

function openAddField(type: TaskType): void {
  fieldType.value = type
  fieldForm.label = ''
  fieldForm.dataType = 'text'
  fieldForm.required = false
  fieldForm.optionsText = ''
  showField.value = true
}

async function saveField(): Promise<void> {
  const type = fieldType.value
  if (!type) return
  const label = fieldForm.label.trim()
  if (!label) {
    message.error('Укажите название поля')
    return
  }
  const options = parseOptions(fieldForm.optionsText).map((value, index) => ({
    value,
    label: value,
    sort_order: index * 10,
  }))
  if (fieldForm.dataType === 'select' && options.length === 0) {
    message.error('Добавьте варианты выбора')
    return
  }
  fieldSaving.value = true
  try {
    const maxSort = Math.max(
      -10,
      ...(type.fields ?? []).map((field) => field.sort_order),
    )
    await taskTypesApi.createField(type.id, {
      field_key: nextFieldKey(type),
      label,
      data_type: fieldForm.dataType,
      required: fieldForm.required,
      sort_order: maxSort + 10,
      ...(fieldForm.dataType === 'select' ? { options } : {}),
    })
    showField.value = false
    await load()
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось добавить поле'))
  } finally {
    fieldSaving.value = false
  }
}

async function toggleField(type: TaskType, field: TaskTypeField): Promise<void> {
  try {
    await taskTypesApi.setFieldActive(type.id, field.id, !field.is_active)
    await load()
  } catch (caught) {
    showApiError(caught, 'Не удалось изменить поле')
  }
}

function openAddOption(type: TaskType, field: TaskTypeField): void {
  optionTarget.value = { type, field }
  optionForm.label = ''
  showOption.value = true
}

async function saveOption(): Promise<void> {
  const target = optionTarget.value
  if (!target) return
  const label = optionForm.label.trim()
  if (!label) {
    message.error('Укажите вариант')
    return
  }
  optionSaving.value = true
  try {
    const maxSort = Math.max(
      -10,
      ...(target.field.options ?? []).map((option) => option.sort_order),
    )
    await taskTypesApi.createOption(target.type.id, target.field.id, {
      value: label,
      label,
      sort_order: maxSort + 10,
    })
    showOption.value = false
    await load()
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось добавить вариант'))
  } finally {
    optionSaving.value = false
  }
}

function optionsSummary(field: TaskTypeField): string {
  return (field.options ?? [])
    .filter((option) => option.is_active)
    .sort((left, right) => left.sort_order - right.sort_order)
    .map((option) => option.label)
    .join(', ')
}

function serviceGroups(type: TaskType) {
  return [...type.service_groups].sort((left, right) => left.sort_order - right.sort_order)
}

function serviceItems(type: TaskType, groupId: string): TaskTypeService[] {
  return type.services
    .filter((item) => item.group_id === groupId)
    .sort((left, right) => left.sort_order - right.sort_order)
}

function productItems(type: TaskType): TaskTypeProduct[] {
  return type.products
    .filter((item) => Boolean(item.product_id))
    .sort((left, right) => left.sort_order - right.sort_order)
}

function openAddService(type: TaskType, groupId = ''): void {
  serviceTarget.value = type
  serviceGroupId.value = groupId
  serviceForm.serviceId = ''
  showService.value = true
  serviceOptions.value = []
  void searchServices()
}

function onSearchServices(query: string): void {
  window.clearTimeout(serviceSearchTimer)
  serviceSearchTimer = window.setTimeout(() => {
    void searchServices(query)
  }, 300)
}

async function saveService(): Promise<void> {
  const type = serviceTarget.value
  if (!type) return
  if (!serviceForm.serviceId) {
    message.error('Выберите услугу')
    return
  }
  serviceSaving.value = true
  try {
    await taskTypesApi.attachService(type.id, serviceForm.serviceId, serviceGroupId.value || undefined)
    showService.value = false
    await load()
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось прикрепить услугу'))
  } finally {
    serviceSaving.value = false
  }
}

async function removeService(type: TaskType, item: TaskTypeService): Promise<void> {
  const name = item.service?.name ?? 'Услуга'
  if (!window.confirm(`Убрать услугу «${name}» из типа задачи?`)) return
  try {
    await taskTypesApi.detachService(type.id, item.id)
    await load()
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось убрать услугу'))
  }
}

function openAddProduct(type: TaskType): void {
  productTarget.value = type
  productForm.productId = ''
  showProduct.value = true
  productOptions.value = []
  void searchProducts()
}

function onSearchProducts(query: string): void {
  window.clearTimeout(productSearchTimer)
  productSearchTimer = window.setTimeout(() => {
    void searchProducts(query)
  }, 300)
}

async function saveProduct(): Promise<void> {
  const type = productTarget.value
  if (!type) return
  if (!productForm.productId) {
    message.error('Выберите товар')
    return
  }
  productSaving.value = true
  try {
    await taskTypesApi.attachProduct(type.id, productForm.productId)
    showProduct.value = false
    await load()
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось привязать товар'))
  } finally {
    productSaving.value = false
  }
}

async function removeProduct(type: TaskType, item: TaskTypeProduct): Promise<void> {
  const name = item.product?.name ?? 'Товар'
  if (!window.confirm(`Убрать товар «${name}» из типа задачи?`)) return
  try {
    await taskTypesApi.detachProduct(type.id, item.id)
    await load()
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось убрать товар'))
  }
}

function openAddEquipment(type: TaskType): void {
  equipmentTarget.value = type
  equipmentForm.equipmentTypeId = ''
  equipmentForm.minQuantity = 1
  equipmentForm.maxQuantity = 1
  showEquipment.value = true
  if (equipmentTypes.value.length === 0) void loadEquipmentTypes()
}

async function saveEquipment(): Promise<void> {
  const type = equipmentTarget.value
  if (!type) return
  if (!equipmentForm.equipmentTypeId) {
    message.error('Выберите тип оборудования')
    return
  }
  if (
    equipmentForm.minQuantity < 0 ||
    equipmentForm.maxQuantity < 1 ||
    equipmentForm.minQuantity > equipmentForm.maxQuantity
  ) {
    message.error('Некорректное количество оборудования')
    return
  }
  equipmentSaving.value = true
  try {
    await taskTypesApi.attachEquipment(type.id, {
      equipment_type_id: Number(equipmentForm.equipmentTypeId),
      min_quantity: equipmentForm.minQuantity,
      max_quantity: equipmentForm.maxQuantity,
    })
    showEquipment.value = false
    await load()
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось привязать оборудование'))
  } finally {
    equipmentSaving.value = false
  }
}

async function removeEquipment(type: TaskType, item: TaskTypeEquipment): Promise<void> {
  const name = item.equipment_type?.name ?? `Тип #${item.equipment_type_id}`
  if (!window.confirm(`Убрать оборудование «${name}» из типа задачи?`)) return
  try {
    await taskTypesApi.detachEquipment(type.id, item.id)
    await load()
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось убрать оборудование'))
  }
}
</script>

<template>
  <div>
    <PageHeader title="Типы задач">
      <template #actions>
        <AppButton @click="openCreate">
          <template #icon><AppIcon name="plus" class="size-4" /></template>
          Добавить тип
        </AppButton>
        <AppButton variant="secondary" :loading="loading" @click="load">
          <template #icon><AppIcon name="refresh" class="size-4" /></template>
          Обновить
        </AppButton>
      </template>
    </PageHeader>

    <div class="space-y-5">
      <div v-if="loading" class="rounded-2xl border border-slate-200 bg-white px-5 py-10 text-center text-sm text-slate-500">
        Загрузка…
      </div>

      <AppEmptyState v-else-if="types.length === 0" title="Типов задач нет" />

      <div v-else class="space-y-4">
        <AppCard v-for="type in types" :key="type.id">
          <div class="p-5" :class="type.is_active ? '' : 'opacity-60'">
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div class="min-w-0">
                <h2 class="text-base font-semibold text-slate-900">{{ type.name }}</h2>
                <p class="mt-1 text-xs text-slate-500">{{ type.code }}</p>
                <p v-if="type.description" class="mt-2 text-sm text-slate-600">
                  {{ type.description }}
                </p>
                <p v-if="!type.is_active" class="mt-2 text-xs font-medium text-amber-600">
                  Неактивен
                </p>
              </div>
              <div class="flex flex-wrap items-center gap-2">
                <AppButton size="sm" variant="secondary" @click="openEditType(type)">
                  Изменить
                </AppButton>
                <AppButton size="sm" variant="secondary" @click="openAddField(type)">
                  <template #icon><AppIcon name="plus" class="size-4" /></template>
                  Поле
                </AppButton>
                <a-button
                  type="text"
                  danger
                  size="small"
                  :loading="deletingTypeId === type.id"
                  @click="removeType(type)"
                >
                  Удалить
                </a-button>
              </div>
            </div>

            <div class="mt-4 border-t border-slate-100 pt-4">
              <div v-if="type.fields.length === 0" class="text-sm text-slate-500">
                Полей нет.
              </div>
              <div v-else class="space-y-2">
                <div
                  v-for="field in type.fields"
                  :key="field.id"
                  class="rounded-xl border border-slate-200 px-3 py-2.5"
                  :class="field.is_active ? '' : 'opacity-50'"
                >
                  <div class="flex flex-wrap items-start justify-between gap-2">
                    <div class="min-w-0">
                      <p class="text-sm font-medium text-slate-900">
                        {{ field.label }}
                        <span v-if="field.required" class="text-red-500">*</span>
                      </p>
                      <p class="mt-0.5 text-xs text-slate-500">
                        {{ fieldTypeLabels.get(field.data_type) || field.data_type }}
                        <template v-if="field.data_type === 'select' && optionsSummary(field)">
                          · {{ optionsSummary(field) }}
                        </template>
                      </p>
                    </div>
                    <div class="flex flex-wrap items-center gap-2">
                      <AppButton
                        v-if="field.data_type === 'select'"
                        size="sm"
                        variant="ghost"
                        @click="openAddOption(type, field)"
                      >
                        Вариант
                      </AppButton>
                      <AppButton size="sm" variant="ghost" @click="toggleField(type, field)">
                        {{ field.is_active ? 'Отключить' : 'Включить' }}
                      </AppButton>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <div class="mt-4 border-t border-slate-100 pt-4">
              <div class="flex items-center justify-between gap-2">
                <p class="text-xs font-medium uppercase tracking-wide text-slate-400">
                  Оборудование
                </p>
                <AppButton
                  size="sm"
                  variant="secondary"
                  @click="openAddEquipment(type)"
                >
                  <template #icon><AppIcon name="plus" class="size-4" /></template>
                  Оборудование
                </AppButton>
              </div>
              <div v-if="type.equipment.length === 0" class="mt-2 text-sm text-slate-500">
                Оборудование не привязано.
              </div>
              <div v-else class="mt-2 space-y-2">
                <div
                  v-for="item in type.equipment"
                  :key="item.id"
                  class="flex items-center justify-between gap-3 rounded-xl border border-slate-200 px-3 py-2.5"
                >
                  <div class="min-w-0">
                    <p class="truncate text-sm font-medium text-slate-900">
                      {{ item.equipment_type?.name ?? `Тип #${item.equipment_type_id}` }}
                    </p>
                    <p class="mt-0.5 text-xs text-slate-500">
                      от {{ item.min_quantity }} до {{ item.max_quantity }}
                    </p>
                  </div>
                  <a-button
                    type="text"
                    danger
                    size="small"
                    @click="removeEquipment(type, item)"
                  >
                    Убрать
                  </a-button>
                </div>
              </div>
            </div>

            <div class="mt-4 border-t border-slate-100 pt-4">
              <div class="flex items-center justify-between gap-2">
                <p class="text-xs font-medium uppercase tracking-wide text-slate-400">
                  Варианты услуг
                </p>
                <AppButton
                  v-if="serviceGroups(type).length === 0"
                  size="sm"
                  variant="secondary"
                  @click="openAddService(type)"
                >
                  <template #icon><AppIcon name="plus" class="size-4" /></template>
                  Услуга
                </AppButton>
              </div>
              <div v-if="serviceGroups(type).length === 0" class="mt-2 text-sm text-slate-500">
                Варианты услуг не добавлены.
              </div>
              <div v-else class="mt-2 space-y-2">
                <div
                  v-for="group in serviceGroups(type)"
                  :key="group.id"
                  class="rounded-xl border border-slate-200"
                >
                  <div class="flex items-center justify-between gap-2 px-3 py-2">
                    <p class="text-sm font-medium text-slate-900">{{ group.name }}</p>
                    <AppButton
                      size="sm"
                      variant="ghost"
                      @click="openAddService(type, group.id)"
                    >
                      <template #icon><AppIcon name="plus" class="size-4" /></template>
                      Услуга
                    </AppButton>
                  </div>
                  <div
                    v-if="serviceItems(type, group.id).length"
                    class="max-h-40 overflow-y-auto border-t border-slate-100 px-3 py-1"
                  >
                    <div
                      v-for="item in serviceItems(type, group.id)"
                      :key="item.id"
                      class="flex items-center justify-between gap-2 py-1"
                    >
                      <p class="truncate text-sm text-slate-700">
                        {{ item.service?.name ?? 'Услуга' }}
                      </p>
                      <a-button
                        type="text"
                        danger
                        size="small"
                        @click="removeService(type, item)"
                      >
                        Убрать
                      </a-button>
                    </div>
                  </div>
                  <p v-else class="border-t border-slate-100 px-3 py-2 text-sm text-slate-500">
                    Нет услуг
                  </p>
                </div>
              </div>
            </div>

            <div class="mt-4 border-t border-slate-100 pt-4">
              <div class="flex items-center justify-between gap-2">
                <p class="text-xs font-medium uppercase tracking-wide text-slate-400">
                  Товары
                </p>
                <AppButton
                  size="sm"
                  variant="secondary"
                  @click="openAddProduct(type)"
                >
                  <template #icon><AppIcon name="plus" class="size-4" /></template>
                  Товар
                </AppButton>
              </div>
              <div v-if="productItems(type).length === 0" class="mt-2 text-sm text-slate-500">
                Товары не добавлены.
              </div>
              <div v-else class="mt-2 space-y-2">
                <div
                  v-for="item in productItems(type)"
                  :key="item.id"
                  class="flex items-center justify-between gap-3 rounded-xl border border-slate-200 px-3 py-2.5"
                >
                  <div class="min-w-0">
                    <p class="truncate text-sm font-medium text-slate-900">
                      {{ item.product?.name ?? 'Товар' }}
                    </p>
                    <p v-if="item.product?.barcode" class="mt-0.5 font-mono text-xs text-slate-400">
                      {{ item.product.barcode }}
                    </p>
                  </div>
                  <a-button
                    type="text"
                    danger
                    size="small"
                    @click="removeProduct(type, item)"
                  >
                    Убрать
                  </a-button>
                </div>
              </div>
            </div>
          </div>
        </AppCard>
      </div>
    </div>

    <AppModal v-if="showCreate" wide title="Новый тип задачи" @close="showCreate = false">
      <div class="space-y-4">
        <AppInput v-model="createForm.name" label="Название" required />
        <AppTextarea v-model="createForm.description" label="Описание" :rows="2" />

        <div class="flex items-center justify-between gap-2">
          <p class="text-sm font-medium text-slate-800">Поля</p>
          <AppButton size="sm" variant="secondary" @click="addFieldDraft">
            <template #icon><AppIcon name="plus" class="size-4" /></template>
            Поле
          </AppButton>
        </div>

        <div v-if="fieldDrafts.length === 0" class="text-sm text-slate-500">
          Полей нет.
        </div>
        <div v-else class="space-y-3">
          <div
            v-for="field in fieldDrafts"
            :key="field.key"
            class="rounded-xl border border-slate-200 p-3"
          >
            <div class="flex items-start gap-2">
              <div class="min-w-0 flex-1 space-y-3">
                <AppInput v-model="field.label" label="Название поля" />
                <div class="grid gap-3 sm:grid-cols-2">
                  <AppSelect
                    v-model="field.dataType"
                    label="Тип поля"
                    :options="dataTypeOptions"
                  />
                  <div class="flex items-end pb-2.5">
                    <AppCheckbox v-model="field.required" label="Обязательное" />
                  </div>
                </div>
                <AppTextarea
                  v-if="field.dataType === 'select'"
                  v-model="field.optionsText"
                  label="Варианты"
                  :rows="2"
                />
              </div>
              <a-button
                type="text"
                danger
                shape="circle"
                size="small"
                aria-label="Удалить поле"
                @click="removeFieldDraft(field.key)"
              >
                <template #icon><AppIcon name="close" class="size-4" /></template>
              </a-button>
            </div>
          </div>
        </div>

      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showCreate = false">Отмена</AppButton>
        <AppButton :loading="createSaving" @click="saveCreate">Сохранить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showEdit && editType"
      title="Изменить тип задачи"
      @close="showEdit = false"
    >
      <div class="space-y-4">
        <AppInput v-model="editForm.name" label="Название" required />
        <AppTextarea v-model="editForm.description" label="Описание" :rows="2" />
        <AppCheckbox v-model="editForm.isActive" label="Активен" />
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showEdit = false">Отмена</AppButton>
        <AppButton :loading="editSaving" @click="saveEditType">Сохранить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showField && fieldType"
      title="Новое поле"
      @close="showField = false"
    >
      <div class="space-y-4">
        <AppInput v-model="fieldForm.label" label="Название поля" required />
        <AppSelect
          v-model="fieldForm.dataType"
          label="Тип поля"
          :options="dataTypeOptions"
        />
        <AppCheckbox v-model="fieldForm.required" label="Обязательное" />
        <AppTextarea
          v-if="fieldForm.dataType === 'select'"
          v-model="fieldForm.optionsText"
          label="Варианты"
          :rows="3"
        />
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showField = false">Отмена</AppButton>
        <AppButton :loading="fieldSaving" @click="saveField">Сохранить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showOption && optionTarget"
      title="Новый вариант"
      @close="showOption = false"
    >
      <div class="space-y-4">
        <AppInput v-model="optionForm.label" label="Вариант" required />
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showOption = false">Отмена</AppButton>
        <AppButton :loading="optionSaving" @click="saveOption">Сохранить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showService && serviceTarget"
      title="Вариант услуги"
      @close="showService = false"
    >
      <div class="space-y-4">
        <EntitySelect
          v-model="serviceForm.serviceId"
          label="Услуга"
          :options="serviceOptions"
          :loading="serviceSearchLoading"
          :createable="false"
          remote
          allow-clear
          placeholder="Начните вводить название услуги"
          :list-height="200"
          required
          @search="onSearchServices"
        />
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showService = false">Отмена</AppButton>
        <AppButton :loading="serviceSaving" @click="saveService">Добавить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showEquipment && equipmentTarget"
      title="Оборудование в типе задачи"
      @close="showEquipment = false"
    >
      <div class="space-y-4">
        <AppSelect
          v-model="equipmentForm.equipmentTypeId"
          label="Тип оборудования"
          :options="equipmentTypeOptions"
          show-search
          option-filter-prop="label"
        />
        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <label class="mb-1.5 block text-sm font-medium text-slate-700">Минимум</label>
            <a-input-number
              v-model:value="equipmentForm.minQuantity"
              :min="0"
              class="w-full"
            />
          </div>
          <div>
            <label class="mb-1.5 block text-sm font-medium text-slate-700">Максимум</label>
            <a-input-number
              v-model:value="equipmentForm.maxQuantity"
              :min="1"
              class="w-full"
            />
          </div>
        </div>
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showEquipment = false">Отмена</AppButton>
        <AppButton :loading="equipmentSaving" @click="saveEquipment">Добавить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showProduct && productTarget"
      title="Товар в типе задачи"
      @close="showProduct = false"
    >
      <div class="space-y-4">
        <EntitySelect
          v-model="productForm.productId"
          label="Товар"
          :options="productOptions"
          :loading="productSearchLoading"
          :createable="false"
          remote
          allow-clear
          placeholder="Начните вводить название товара"
          :list-height="200"
          required
          @search="onSearchProducts"
        />
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showProduct = false">Отмена</AppButton>
        <AppButton :loading="productSaving" @click="saveProduct">Добавить</AppButton>
      </template>
    </AppModal>
  </div>
</template>
