<script setup lang="ts">
definePage({
  name: 'equipment',
  meta: {
    layout: 'app',
    requiresAuth: true,
    roles: ['manager', 'admin', 'engineer'],
    title: 'Оборудование',
  },
})

import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { message } from 'antdv-next'

import { clientEquipmentApi } from '@/api/clientEquipment'
import { useBarcodeContext } from '@/composables/barcodeContext'
import { barcodesApi } from '@/api/barcodes'
import { equipmentApi } from '@/api/equipment'
import { usersApi } from '@/api/users'
import AppButton from '@/components/ui/AppButton.vue'
import BarcodeField from '@/components/ui/BarcodeField.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import EntitySelect, { type EntitySelectOption } from '@/components/ui/EntitySelect.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import type {
  ClientEquipment,
  EquipmentFieldOption,
  EquipmentItem,
  EquipmentType,
  EquipmentTypeField,
  User,
} from '@/types'
import { apiErrorText, showApiError } from '@/utils/errors'
import { formatPersonName } from '@/utils/format'

const types = ref<EquipmentType[]>([])
const items = ref<EquipmentItem[]>([])
const total = ref(0)
const route = useRoute()
const router = useRouter()
const page = ref(1)
const limit = 20
const search = ref('')
const typeFilter = ref('')
const loading = ref(false)
const saving = ref(false)
const barcodeValid = ref(true)
const error = ref('')
const formError = ref('')
const showForm = ref(false)
const editingId = ref<number | null>(null)
const linkId = ref<number | null>(null)
const clients = ref<User[]>([])
const clientSearchLoading = ref(false)
const selectedClientOption = ref<EntitySelectOption>()
const showClientModal = ref(false)
const clientSaving = ref(false)
const clientError = ref('')
const clientForm = reactive({
  last_name: '',
  first_name: '',
  middle_name: '',
  phone: '',
})

const form = reactive({
  type_id: '',
  name: '',
  barcode: '',
  owner_type: 'company' as 'client' | 'company',
  sale_price: '',
  client_id: '',
  attributes: {} as Record<string, unknown>,
})

const ownerOptions = [
  { value: 'client', label: 'У клиента' },
  { value: 'company', label: 'В компании' },
]

const barcodeType = computed<'cartridge' | 'equipment'>(() =>
  selectedType.value?.code === 'cartridge' ? 'cartridge' : 'equipment',
)

const typeOptions = computed(() => types.value.map((item) => ({ value: String(item.id), label: item.name })))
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
const selectedType = computed(() => types.value.find((item) => String(item.id) === form.type_id) ?? null)
const fields = computed(() =>
  (selectedType.value?.fields ?? []).filter((field) => field.is_active).sort((a, b) => a.sort_order - b.sort_order),
)

function parentField(field: EquipmentTypeField): EquipmentTypeField | null {
  if (!field.depends_on_field_id) return null
  return (selectedType.value?.fields ?? []).find((item) => item.id === field.depends_on_field_id) ?? null
}

function isFieldEnabled(field: EquipmentTypeField, seen = new Set<number>()): boolean {
  const parent = parentField(field)
  if (!parent) return true
  if (seen.has(parent.id)) return true
  seen.add(parent.id)
  if (!parent.is_active) return false
  const parentValue = form.attributes[parent.field_key]
  if (parentValue === undefined || parentValue === null || String(parentValue).trim() === '') {
    return false
  }
  return isFieldEnabled(parent, seen)
}

async function loadTypes(): Promise<void> {
  types.value = await equipmentApi.listTypes()
}

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const data = await equipmentApi.list({
      page: page.value,
      limit,
      ...(search.value.trim() ? { search: search.value.trim() } : {}),
      ...(typeFilter.value ? { type_id: Number(typeFilter.value) } : {}),
    })
    items.value = data.items
    total.value = data.total
  } catch (caught) {
    error.value = apiErrorText(caught, 'Не удалось загрузить оборудование')
    showApiError(caught, 'Не удалось загрузить оборудование')
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  try {
    await loadTypes()
  } catch (caught) {
    showApiError(caught, 'Не удалось загрузить типы оборудования')
  }
  await load()
  await openEditFromQuery()
})

function openDetails(item: EquipmentItem): void {
  const href = router.resolve({
    name: 'equipment-detail',
    params: { id: String(item.id) },
  }).href
  window.open(href, '_blank')
}

async function openEquipmentByBarcode(code: string): Promise<void> {
  try {
    let equipment: EquipmentItem | undefined
    const page = await equipmentApi.list({ search: code, limit: 10 })
    equipment = page.items.find((item) => item.barcode === code)
    if (!equipment) {
      const links = await clientEquipmentApi.list({ search: code, limit: 10 })
      const link = links.items.find(
        (item) => item.barcode === code || item.equipment?.barcode === code,
      )
      equipment = link?.equipment ?? undefined
    }
    if (!equipment) {
      message.info(`Оборудование со штрихкодом ${code} не найдено`)
      return
    }
    await router.push({
      name: 'equipment-detail',
      params: { id: String(equipment.id) },
    })
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось найти оборудование по штрихкоду'))
  }
}

useBarcodeContext({
  id: 'equipment-list.barcode',
  routes: ['equipment'],
  priority: 80,
  isActive: () => !showForm.value && !showClientModal.value,
  handle: (code) => {
    if (!code.startsWith('24')) return false
    void openEquipmentByBarcode(code)
    return true
  },
})

async function openEditFromQuery(): Promise<void> {
  const raw = route.query.edit
  const id = Number(Array.isArray(raw) ? raw[0] : raw)
  if (!id) return
  let item = items.value.find((entry) => entry.id === id)
  if (!item) {
    try {
      item = await equipmentApi.get(id)
    } catch {
      return
    }
  }
  openEdit(item)
  const query = { ...route.query }
  delete query.edit
  void router.replace({ query })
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
    form.client_id = client.id
    showClientModal.value = false
    message.success('Клиент создан')
  } catch (caught) {
    clientError.value = apiErrorText(caught, 'Не удалось создать клиента')
  } finally {
    clientSaving.value = false
  }
}

function openCreate(): void {
  editingId.value = null
  linkId.value = null
  form.type_id = types.value[0] ? String(types.value[0].id) : ''
  form.name = ''
  form.barcode = ''
  form.owner_type = 'company'
  form.sale_price = ''
  form.client_id = ''
  selectedClientOption.value = undefined
  form.attributes = {}
  formError.value = ''
  showForm.value = true
}

async function openEdit(item: EquipmentItem): Promise<void> {
  editingId.value = item.id
  form.type_id = String(item.type_id)
  form.name = item.name ?? ''
  form.barcode = item.barcode ?? ''
  form.owner_type = item.owner_type ?? 'company'
  form.sale_price = item.sale_price ? String(item.sale_price) : ''
  form.client_id = ''
  selectedClientOption.value = undefined
  linkId.value = null
  form.attributes = { ...(item.attributes ?? {}) }
  formError.value = ''
  showForm.value = true
  try {
    const page = await clientEquipmentApi.list({ equipment_id: item.id, limit: 1 })
    const link: ClientEquipment | undefined = page.items[0]
    if (link) {
      linkId.value = link.id
      form.client_id = link.client_id ?? ''
      selectedClientOption.value = {
        value: link.client_id ?? '',
        label: link.client ? formatPersonName(link.client) : link.client_name || 'Клиент',
        description: link.client?.phone ?? link.client_phone ?? '',
      }
    }
  } catch {
    // оборудование можно редактировать и без загруженной привязки
  }
}

function valueOf(field: EquipmentTypeField): string {
  const value = form.attributes[field.field_key]
  return value == null ? '' : String(value)
}

function setValue(field: EquipmentTypeField, value: unknown): void {
  if (value === '' || value === undefined || value === null) {
    delete form.attributes[field.field_key]
    return
  }
  form.attributes[field.field_key] = value
}

function allOptions(): EquipmentFieldOption[] {
  return (selectedType.value?.fields ?? []).flatMap((field) => field.options ?? [])
}

function optionsFor(field: EquipmentTypeField): { value: string; label: string }[] {
  const all = allOptions()
  const optionFields = new Map<number, EquipmentTypeField>()
  for (const item of selectedType.value?.fields ?? []) {
    for (const option of item.options ?? []) optionFields.set(option.id, item)
  }

  return (field.options ?? [])
    .filter((option) => {
      if (!option.is_active) return false
      if (!option.parent_id) return true
      const parentOption = all.find((item) => item.id === option.parent_id)
      if (!parentOption) return false
      const parentField = optionFields.get(parentOption.field_id)
      if (!parentField) return false
      const current = String(form.attributes[parentField.field_key] ?? '')
      return current === parentOption.value || current === parentOption.label
    })
    .map((option) => ({ value: option.value, label: option.label }))
}

async function save(): Promise<void> {
  if (!form.type_id) {
    formError.value = 'Выберите тип оборудования'
    return
  }
  if (form.barcode.trim() && !barcodeValid.value) {
    formError.value = 'Исправьте штрихкод или сгенерируйте новый'
    return
  }
  saving.value = true
  formError.value = ''
  try {
    const payload = {
      type_id: Number(form.type_id),
      ...(form.name.trim() ? { name: form.name.trim() } : {}),
      ...(form.barcode.trim() ? { barcode: form.barcode.trim() } : {}),
      owner_type: form.owner_type,
      ...(form.sale_price !== '' ? { sale_price: Number(form.sale_price) } : {}),
      attributes: { ...form.attributes },
    }
    const equipment = editingId.value
      ? await equipmentApi.update(editingId.value, payload)
      : await equipmentApi.create(payload)

    if (form.owner_type === 'client' && form.client_id) {
      if (linkId.value) {
        await clientEquipmentApi.update(linkId.value, form.client_id)
      } else {
        const barcode =
          equipment.barcode ||
          (await barcodesApi.generate('cartridge')).barcode
        const link = await clientEquipmentApi.create({
          name: equipment.name || `Оборудование#${equipment.id}`,
          barcode,
          equipment_id: equipment.id,
          client_id: form.client_id,
        })
        linkId.value = link.id
      }
    } else if (form.owner_type === 'company' && linkId.value) {
      await clientEquipmentApi.remove(linkId.value)
      linkId.value = null
    }

    showForm.value = false
    await load()
  } catch (caught) {
    formError.value = apiErrorText(caught, 'Не удалось сохранить оборудование')
  } finally {
    saving.value = false
  }
}

function onPageChange(next: number): void {
  page.value = next
  void load()
}

function attributeSummary(item: EquipmentItem): string {
  const values = Object.values(item.attributes ?? {}).filter((value) => value !== null && value !== '')
  return values.length ? values.slice(0, 3).map(String).join(' · ') : 'Нет заполненных полей'
}
</script>

<template>
  <div>
    <PageHeader title="Оборудование" description="Единицы оборудования и их характеристики.">
      <template #actions>
        <AppButton @click="openCreate">
          <template #icon><AppIcon name="plus" class="size-4" /></template>
          Добавить оборудование
        </AppButton>
      </template>
    </PageHeader>

    <div class="space-y-5">
      <AppCard>
        <div class="grid gap-3 p-5 sm:grid-cols-[1fr_220px]">
          <AppInput v-model="search" type="search" label="Поиск" placeholder="Штрихкод или тип оборудования" @keyup.enter="load" />
          <AppSelect
            v-model="typeFilter"
            label="Тип"
            :options="[{ value: '', label: 'Все типы' }, ...typeOptions]"
          />
        </div>
        <div class="flex justify-end border-t border-slate-100 px-5 py-3">
          <AppButton variant="secondary" size="sm" @click="load">Применить</AppButton>
        </div>
      </AppCard>

      <p v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700">{{ error }}</p>

      <div v-if="loading" class="rounded-2xl border border-slate-200 bg-white px-5 py-10 text-center text-sm text-slate-500">
        Загрузка…
      </div>
      <div v-else-if="items.length === 0" class="rounded-2xl border border-slate-200 bg-white px-5 py-8">
        <AppEmptyState title="Оборудование не найдено" description="Добавьте первую единицу оборудования." />
      </div>
      <div v-else class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        <AppCard
          v-for="item in items"
          :key="item.id"
          class="cursor-pointer p-5 transition hover:border-brand-300"
          role="button"
          tabindex="0"
          @click="openDetails(item)"
          @keydown.enter="openDetails(item)"
        >
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <p class="font-mono text-sm font-semibold text-slate-900">{{ item.name || 'Без наименования' }}</p>
              <p class="mt-1 text-xs text-slate-500">{{ item.type?.name || '—' }}</p>
            </div>
            <AppButton variant="secondary" size="sm" @click.stop="openEdit(item)">
              Изменить
            </AppButton>
          </div>
          <p class="mt-3 line-clamp-2 text-xs text-slate-500">{{ attributeSummary(item) }}</p>
        </AppCard>
      </div>

      <div v-if="total > limit" class="flex items-center justify-between gap-3">
        <span class="text-sm text-slate-500">Всего: {{ total }}</span>
        <a-pagination :current="page" :page-size="limit" :total="total" :disabled="loading" @change="onPageChange" />
      </div>
    </div>

    <AppModal
      v-if="showForm"
      :title="editingId ? 'Оборудование' : 'Новое оборудование'"
      description="Заполните доступные поля выбранного типа. Все поля необязательны."
      wide
      @close="showForm = false"
    >
      <div class="space-y-4">
        <div class="grid gap-4 sm:grid-cols-2">
          <AppSelect v-model="form.type_id" label="Тип оборудования" :options="typeOptions" />
          <AppInput v-model="form.name" label="Наименование" placeholder="Оставьте пустым для автоматического" />
          <BarcodeField
            v-model="form.barcode"
            :barcode-type="barcodeType"
            hint="Введите 13 цифр или сгенерируйте новый код"
            @validity="barcodeValid = $event"
          />
          <AppSelect v-model="form.owner_type" label="Владелец" :options="ownerOptions" />
          <AppInput
            v-if="form.owner_type === 'company'"
            v-model="form.sale_price"
            label="Цена продажи, ₽"
            type="number"
            placeholder="Например, 1500"
          />
          <EntitySelect
            v-if="form.owner_type === 'client'"
            v-model="form.client_id"
            label="Клиент"
            :options="clientOptions"
            :loading="clientSearchLoading"
            remote
            placeholder="Начните вводить имя или телефон"
            empty-text="Введите ФИО или телефон"
            create-label="Добавить клиента"
            @search="searchClients"
            @select="selectedClientOption = $event"
            @create="openClientModal"
          />
        </div>

        <div v-if="selectedType" class="grid gap-4 sm:grid-cols-2">
          <div v-for="field in fields" :key="field.id">
            <label class="mb-1.5 block text-sm font-medium text-slate-700">{{ field.label }}</label>

            <a-auto-complete
              v-if="field.options?.length"
              :value="valueOf(field)"
              :options="optionsFor(field)"
              :disabled="!isFieldEnabled(field)"
              :placeholder="field.allow_custom ? 'Выберите или введите значение' : 'Выберите значение'"
              class="w-full"
              @update:value="(value: string) => setValue(field, value)"
            />
            <AppCheckbox
              v-else-if="field.data_type === 'bool'"
              :model-value="Boolean(form.attributes[field.field_key])"
              :disabled="!isFieldEnabled(field)"
              @update:model-value="(value: boolean) => setValue(field, value)"
            />
            <AppInput
              v-else
              :model-value="valueOf(field)"
              :disabled="!isFieldEnabled(field)"
              :type="field.data_type === 'date' ? 'date' : field.data_type === 'text' ? 'text' : 'number'"
              @update:model-value="(value) => setValue(field, value)"
            />
            <p v-if="!isFieldEnabled(field) && parentField(field)" class="mt-1 text-xs text-amber-600">
              Сначала заполните «{{ parentField(field)?.label }}»
            </p>
          </div>
        </div>

        <p v-if="fields.length === 0" class="text-sm text-slate-500">У выбранного типа нет активных полей.</p>
        <p v-if="formError" class="text-sm text-red-600">{{ formError }}</p>
      </div>

      <template #footer>
        <AppButton variant="secondary" @click="showForm = false">Отмена</AppButton>
        <AppButton :loading="saving" @click="save">Сохранить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showClientModal"
      title="Новый клиент"
      description="Укажите ФИО и телефон. Клиент сразу будет выбран для оборудования."
      @close="showClientModal = false"
    >
      <div class="space-y-4">
        <div class="grid gap-4 sm:grid-cols-2">
          <AppInput v-model="clientForm.last_name" label="Фамилия" required />
          <AppInput v-model="clientForm.first_name" label="Имя" required />
          <AppInput v-model="clientForm.middle_name" label="Отчество" />
          <AppInput v-model="clientForm.phone" label="Телефон" type="tel" required />
        </div>
        <p v-if="clientError" class="text-sm text-red-600">{{ clientError }}</p>
      </div>

      <template #footer>
        <AppButton variant="secondary" @click="showClientModal = false">Отмена</AppButton>
        <AppButton :loading="clientSaving" @click="createClient">Создать клиента</AppButton>
      </template>
    </AppModal>
  </div>
</template>
