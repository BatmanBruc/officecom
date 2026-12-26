<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { message } from 'antdv-next'

import { equipmentApi } from '@/api/equipment'
import EquipmentExemplarPicker from '@/components/domain/EquipmentExemplarPicker.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import BarcodeField from '@/components/ui/BarcodeField.vue'
import type { EquipmentItem, EquipmentType, EquipmentTypeField } from '@/types'
import { apiErrorText, showErrors } from '@/utils/errors'
import { fieldAppliesTo, fieldScope } from '@/utils/equipmentFields'

const props = defineProps<{
  open: boolean
  defaultTypeId?: number | null
  initialBarcode?: string
}>()

const emit = defineEmits<{
  close: []
  created: [item: EquipmentItem]
}>()

const types = ref<EquipmentType[]>([])
const typesLoading = ref(false)
const typeId = ref('')
const selectedType = ref<EquipmentType | null>(null)
const name = ref('')
const barcode = ref('')
const barcodeValid = ref(true)
const salePrice = ref<string | number>('')
const attributes = reactive<Record<string, unknown>>({})
const saving = ref(false)

const typeOptions = computed(() =>
  [...types.value]
    .sort((left, right) => left.id - right.id)
    .map((type) => ({ value: String(type.id), label: type.name })),
)

const fields = computed(() =>
  (selectedType.value?.fields ?? [])
    .filter((field) => field.is_active && fieldAppliesTo(field, 'equipment'))
    .sort((left, right) => left.sort_order - right.sort_order),
)

const barcodeType = computed<'cartridge' | 'equipment'>(() =>
  selectedType.value?.code === 'cartridge' ? 'cartridge' : 'equipment',
)

async function loadTypes(): Promise<void> {
  typesLoading.value = true
  try {
    types.value = await equipmentApi.listTypes()
    if (props.open && !typeId.value) {
      if (props.defaultTypeId) {
        typeId.value = String(props.defaultTypeId)
      } else if (types.value.length === 1) {
        typeId.value = String(types.value[0].id)
      }
    }
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось загрузить типы оборудования'))
  } finally {
    typesLoading.value = false
  }
}

onMounted(() => {
  void loadTypes()
})

watch(typeId, async (value) => {
  if (!value) {
    selectedType.value = null
    return
  }
  if (selectedType.value?.id === Number(value)) return
  try {
    selectedType.value = await equipmentApi.getType(Number(value))
  } catch (caught) {
    selectedType.value = null
    message.error(apiErrorText(caught, 'Не удалось загрузить тип оборудования'))
  }
})

watch(
  () => props.open,
  (open) => {
    if (!open) return
    name.value = ''
    barcode.value = props.initialBarcode ?? ''
    barcodeValid.value = true
    salePrice.value = ''
    for (const key of Object.keys(attributes)) delete attributes[key]
    if (props.defaultTypeId) {
      typeId.value = String(props.defaultTypeId)
    } else if (!typeId.value && types.value.length === 1) {
      typeId.value = String(types.value[0].id)
    }
  },
)

function fieldValue(field: EquipmentTypeField): string {
  const value = attributes[field.field_key]
  return value == null ? '' : String(value)
}

function setField(field: EquipmentTypeField, value: unknown): void {
  if (value === '' || value === undefined || value === null) {
    delete attributes[field.field_key]
    return
  }
  attributes[field.field_key] = value
}

function fieldOptions(field: EquipmentTypeField) {
  return (field.options ?? [])
    .filter((option) => option.is_active)
    .map((option) => ({ value: option.value, label: option.label }))
}

function applyExemplarAttributes(attrs: Record<string, unknown>): void {
  for (const field of fields.value) {
    if (fieldScope(field) !== 'both') continue
    if (Object.prototype.hasOwnProperty.call(attrs, field.field_key)) {
      attributes[field.field_key] = attrs[field.field_key]
    } else {
      delete attributes[field.field_key]
    }
  }
}

async function submit(): Promise<void> {
  const errors: string[] = []
  const equipmentTypeID = Number(typeId.value)
  if (!equipmentTypeID) errors.push('Выберите тип оборудования')
  if (!barcode.value.trim()) {
    errors.push('Укажите штрихкод')
  } else if (!barcodeValid.value) {
    errors.push('Введите корректный EAN-13 или сгенерируйте новый')
  }
  const price = Number(String(salePrice.value ?? '').replace(',', '.'))
  if (!Number.isFinite(price) || price <= 0) {
    errors.push('Укажите цену продажи')
  }
  if (errors.length) {
    showErrors(errors)
    return
  }

  const code = barcode.value.trim()
  const itemName = name.value.trim()
  saving.value = true
  try {
    const created = await equipmentApi.create({
      type_id: equipmentTypeID,
      ...(itemName ? { name: itemName } : {}),
      barcode: code,
      owner_type: 'company',
      sale_price: price,
      attributes: { ...attributes },
    })
    emit('created', created)
    emit('close')
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось добавить оборудование'))
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <AppModal
    v-if="open"
    title="Новое оборудование"
    :priority="10"
    @close="emit('close')"
  >
    <div class="space-y-4">
      <AppSelect
        v-if="typesLoading || types.length > 1"
        v-model="typeId"
        label="Тип оборудования"
        :options="typeOptions"
        :disabled="typesLoading"
        show-search
        option-filter-prop="label"
        required
      />
      <div class="grid gap-4 sm:grid-cols-2">
        <AppInput v-model="name" label="Наименование" />
        <BarcodeField
          v-model="barcode"
          :barcode-type="barcodeType"
          required
          @validity="barcodeValid = $event"
        />
      </div>
      <AppInput
        v-model="salePrice"
        label="Цена продажи, ₽"
        type="number"
        required
      />
      <EquipmentExemplarPicker
        :type-id="Number(typeId) || null"
        :fields="fields"
        @apply="applyExemplarAttributes"
      />
      <div v-if="fields.length" class="grid gap-4 sm:grid-cols-2">
        <div v-for="field in fields" :key="field.id">
          <AppSelect
            v-if="field.options?.length"
            :model-value="fieldValue(field)"
            :label="field.label"
            :options="fieldOptions(field)"
            @update:model-value="setField(field, $event)"
          />
          <AppCheckbox
            v-else-if="field.data_type === 'bool'"
            :model-value="Boolean(attributes[field.field_key])"
            :label="field.label"
            @update:model-value="setField(field, $event)"
          />
          <AppInput
            v-else
            :model-value="fieldValue(field)"
            :label="field.label"
            :type="field.data_type === 'date' ? 'date' : field.data_type === 'text' ? 'text' : 'number'"
            @update:model-value="setField(field, $event)"
          />
        </div>
      </div>
    </div>
    <template #footer>
      <AppButton variant="secondary" @click="emit('close')">Отмена</AppButton>
      <AppButton :loading="saving" @click="submit">Создать и добавить</AppButton>
    </template>
  </AppModal>
</template>
