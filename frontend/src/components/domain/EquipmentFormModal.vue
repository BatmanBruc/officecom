<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { message } from 'antdv-next'

import { barcodesApi } from '@/api/barcodes'
import { clientEquipmentApi } from '@/api/clientEquipment'
import { equipmentApi } from '@/api/equipment'
import { usersApi } from '@/api/users'
import EquipmentExemplarPicker from '@/components/domain/EquipmentExemplarPicker.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppPhoneInput from '@/components/ui/AppPhoneInput.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import BarcodeField from '@/components/ui/BarcodeField.vue'
import EntitySelect, { type EntitySelectOption } from '@/components/ui/EntitySelect.vue'
import type {
  ClientEquipment,
  ClientType,
  EquipmentFieldOption,
  EquipmentItem,
  EquipmentType,
  EquipmentTypeField,
  User,
} from '@/types'
import { apiErrorText, showErrors } from '@/utils/errors'
import { fieldAppliesTo, fieldScope } from '@/utils/equipmentFields'
import { formatPersonName } from '@/utils/format'
import { isPhoneComplete } from '@/utils/phone'

const props = defineProps<{
  equipment: EquipmentItem
  types: EquipmentType[]
}>()

const emit = defineEmits<{
  close: []
  saved: [equipment: EquipmentItem]
}>()

const saving = ref(false)
const barcodeValid = ref(true)
const linkId = ref<number | null>(null)
const clients = ref<User[]>([])
const clientSearchLoading = ref(false)
const selectedClientOption = ref<EntitySelectOption>()
const showClientModal = ref(false)
const clientSaving = ref(false)
const clientForm = reactive({
  clientType: 'individual' as ClientType,
  organizationName: '',
  inn: '',
  last_name: '',
  first_name: '',
  middle_name: '',
  phone: '',
})
const clientTypeOptions = [
  { value: 'individual', label: 'Физическое лицо' },
  { value: 'organization', label: 'Организация' },
]
const ownerOptions = [
  { value: 'client', label: 'У клиента' },
  { value: 'company', label: 'В компании' },
]
const form = reactive({
  type_id: String(props.equipment.type_id),
  name: props.equipment.name ?? '',
  barcode: props.equipment.barcode ?? '',
  owner_type: props.equipment.owner_type ?? 'company',
  sale_price: props.equipment.sale_price ? String(props.equipment.sale_price) : '',
  client_id: '',
  attributes: { ...(props.equipment.attributes ?? {}) } as Record<string, unknown>,
})

const typeOptions = computed(() =>
  props.types.map((item) => ({ value: String(item.id), label: item.name })),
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
const selectedType = computed(
  () => props.types.find((item) => String(item.id) === form.type_id) ?? null,
)
const fields = computed(() =>
  (selectedType.value?.fields ?? [])
    .filter((field) => field.is_active && fieldAppliesTo(field, 'equipment'))
    .sort((a, b) => a.sort_order - b.sort_order),
)
const barcodeType = computed<'cartridge' | 'equipment'>(() =>
  selectedType.value?.code === 'cartridge' ? 'cartridge' : 'equipment',
)

function parentField(field: EquipmentTypeField): EquipmentTypeField | null {
  if (!field.depends_on_field_id) return null
  return fields.value.find((item) => item.id === field.depends_on_field_id) ?? null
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

function optionsFor(field: EquipmentTypeField): { value: string; label: string }[] {
  const all = fields.value.flatMap((item) => item.options ?? [])
  const optionFields = new Map<number, EquipmentTypeField>()
  for (const item of fields.value) {
    for (const option of item.options ?? []) optionFields.set(option.id, item)
  }

  return (field.options ?? [])
    .filter((option) => {
      if (!option.is_active) return false
      if (!option.parent_id) return true
      const parentOption = all.find((item: EquipmentFieldOption) => item.id === option.parent_id)
      if (!parentOption) return false
      const parentField = optionFields.get(parentOption.field_id)
      if (!parentField) return false
      const current = String(form.attributes[parentField.field_key] ?? '')
      return current === parentOption.value || current === parentOption.label
    })
    .map((option) => ({ value: option.value, label: option.label }))
}

function applyExemplarAttributes(attributes: Record<string, unknown>): void {
  for (const field of fields.value) {
    if (fieldScope(field) !== 'both') continue
    if (Object.prototype.hasOwnProperty.call(attributes, field.field_key)) {
      form.attributes[field.field_key] = attributes[field.field_key]
    } else {
      delete form.attributes[field.field_key]
    }
  }
}

async function loadInitialClients(): Promise<void> {
  clientSearchLoading.value = true
  try {
    const data = await usersApi.list({ role: 'client', limit: 4 })
    clients.value = data.items
  } catch {
    clients.value = []
  } finally {
    clientSearchLoading.value = false
  }
}

let clientSearchTimer: ReturnType<typeof setTimeout> | undefined

async function searchClients(query: string): Promise<void> {
  if (clientSearchTimer) clearTimeout(clientSearchTimer)
  const value = query.trim()
  if (!value) {
    await loadInitialClients()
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
  clientForm.clientType = 'individual'
  clientForm.organizationName = ''
  clientForm.inn = ''
  clientForm.last_name = ''
  clientForm.first_name = ''
  clientForm.middle_name = ''
  clientForm.phone = ''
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
    message.error(apiErrorText(caught, 'Не удалось создать клиента'))
  } finally {
    clientSaving.value = false
  }
}

async function save(): Promise<void> {
  const errors: string[] = []
  if (!form.type_id) {
    errors.push('Выберите тип оборудования')
  }
  if (form.barcode.trim() && !barcodeValid.value) {
    errors.push('Исправьте штрихкод или сгенерируйте новый')
  }
  if (errors.length) {
    showErrors(errors)
    return
  }
  saving.value = true
  try {
    const payload = {
      type_id: Number(form.type_id),
      ...(form.name.trim() ? { name: form.name.trim() } : {}),
      ...(form.barcode.trim() ? { barcode: form.barcode.trim() } : {}),
      owner_type: form.owner_type,
      ...(form.sale_price !== '' ? { sale_price: Number(form.sale_price) } : {}),
      attributes: { ...form.attributes },
    }
    const equipment = await equipmentApi.update(props.equipment.id, payload)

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

    emit('saved', equipment)
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось сохранить оборудование'))
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  void loadInitialClients()
  try {
    const page = await clientEquipmentApi.list({ equipment_id: props.equipment.id, limit: 1 })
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
})
</script>

<template>
  <AppModal
    title="Оборудование"
    wide
    @close="emit('close')"
  >
    <div class="space-y-4">
      <div class="grid gap-4 sm:grid-cols-2">
        <AppSelect
          v-model="form.type_id"
          label="Тип оборудования"
          :options="typeOptions"
          show-search
          option-filter-prop="label"
        />
        <AppInput v-model="form.name" label="Наименование" />
        <BarcodeField
          v-model="form.barcode"
          :barcode-type="barcodeType"
          @validity="barcodeValid = $event"
        />
        <AppSelect v-model="form.owner_type" label="Владелец" :options="ownerOptions" />
        <AppInput
          v-if="form.owner_type === 'company'"
          v-model="form.sale_price"
          label="Цена продажи, ₽"
          type="number"
        />
        <EntitySelect
          v-if="form.owner_type === 'client'"
          v-model="form.client_id"
          label="Клиент"
          :options="clientOptions"
          :list-height="144"
          :loading="clientSearchLoading"
          remote
          create-label="Добавить клиента"
          @search="searchClients"
          @select="selectedClientOption = $event"
          @create="openClientModal"
        />
      </div>

      <EquipmentExemplarPicker
        :type-id="Number(form.type_id) || null"
        :fields="fields"
        @apply="applyExemplarAttributes"
      />

      <div v-if="selectedType" class="grid gap-4 sm:grid-cols-2">
        <div v-for="field in fields" :key="field.id">
          <label class="mb-1.5 block text-sm font-medium text-slate-700">{{ field.label }}</label>

          <a-auto-complete
            v-if="field.options?.length"
            :value="valueOf(field)"
            :options="optionsFor(field)"
            :disabled="!isFieldEnabled(field)"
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
        </div>
      </div>

      <p v-if="fields.length === 0" class="text-sm text-slate-500">Полей нет.</p>
    </div>

    <template #footer>
      <AppButton variant="secondary" @click="emit('close')">Отмена</AppButton>
      <AppButton :loading="saving" @click="save">Сохранить</AppButton>
    </template>
  </AppModal>

  <AppModal
    v-if="showClientModal"
    title="Новый клиент"
    @close="showClientModal = false"
  >
    <div class="space-y-4">
      <AppSelect
        v-model="clientForm.clientType"
        label="Тип клиента"
        :options="clientTypeOptions"
      />
      <AppInput
        v-if="clientForm.clientType === 'organization'"
        v-model="clientForm.organizationName"
        label="Название организации"
        required
      />
      <AppInput
        v-if="clientForm.clientType === 'organization'"
        v-model="clientForm.inn"
        label="ИНН"
      />
      <div v-else class="grid gap-4 sm:grid-cols-2">
        <AppInput v-model="clientForm.last_name" label="Фамилия" required />
        <AppInput v-model="clientForm.first_name" label="Имя" required />
        <AppInput v-model="clientForm.middle_name" label="Отчество" />
      </div>
      <AppPhoneInput v-model="clientForm.phone" label="Телефон" />
    </div>

    <template #footer>
      <AppButton variant="secondary" @click="showClientModal = false">Отмена</AppButton>
      <AppButton :loading="clientSaving" @click="createClient">Создать клиента</AppButton>
    </template>
  </AppModal>
</template>
