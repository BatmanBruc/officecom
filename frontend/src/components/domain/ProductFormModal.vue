<script setup lang="ts">
import { message } from 'antdv-next'
import { computed, onMounted, reactive, ref, watch } from 'vue'

import { equipmentApi } from '@/api/equipment'
import { productsApi } from '@/api/products'
import AppButton from '@/components/ui/AppButton.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import BarcodeField from '@/components/ui/BarcodeField.vue'
import type { EquipmentFieldOption, EquipmentTypeField, Product, ProductType } from '@/types'
import { errorText } from '@/utils/errors'

const props = defineProps<{
  product?: Product | null
}>()

const emit = defineEmits<{
  saved: [product: Product]
  close: []
}>()

const productTypes = ref<ProductType[]>([])
const barcodeValid = ref(true)
const saving = ref(false)
const error = ref('')

const form = reactive({
  barcode: props.product?.barcode ?? '',
  name: props.product?.name ?? '',
  price: props.product?.price ?? 0,
  manufacturer: props.product?.manufacturer ?? '',
  vendor: props.product?.vendor ?? '',
  productTypeId: props.product?.product_type_id ? String(props.product.product_type_id) : '',
  attributes: { ...(props.product?.attributes ?? {}) } as Record<string, unknown>,
})

onMounted(async () => {
  try {
    productTypes.value = await equipmentApi.listTypes()
  } catch (caught) {
    error.value = errorText(caught, 'Не удалось загрузить типы товаров')
  }
})

const selectedType = computed(
  () => productTypes.value.find((item) => String(item.id) === form.productTypeId) ?? null,
)
const fields = computed(() =>
  (selectedType.value?.fields ?? [])
    .filter((field) => field.is_active)
    .sort((left, right) => left.sort_order - right.sort_order),
)

function parentField(field: EquipmentTypeField): EquipmentTypeField | null {
  if (!field.depends_on_field_id) return null
  return (
    selectedType.value?.fields?.find((item) => item.id === field.depends_on_field_id) ?? null
  )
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

watch(
  () => form.productTypeId,
  (value, previous) => {
    if (previous && value !== previous) {
      form.attributes = {}
    }
  },
)

async function save(): Promise<void> {
  error.value = ''
  if (!form.barcode || !barcodeValid.value) {
    error.value = 'Укажите корректный штрихкод EAN-13'
    return
  }
  if (!form.name.trim()) {
    error.value = 'Укажите название товара'
    return
  }
  if (!form.productTypeId) {
    error.value = 'Выберите тип товара'
    return
  }
  const price = Number(form.price)
  if (!Number.isFinite(price) || price < 0) {
    error.value = 'Укажите корректную цену'
    return
  }
  saving.value = true
  try {
    const payload = {
      barcode: form.barcode.trim(),
      name: form.name.trim(),
      price,
      manufacturer: form.manufacturer.trim(),
      vendor: form.vendor.trim(),
      product_type_id: Number(form.productTypeId),
      attributes: { ...form.attributes },
    }
    const saved = props.product
      ? await productsApi.update(props.product.id, payload)
      : await productsApi.create(payload)
    message.success(props.product ? 'Товар сохранён' : 'Товар добавлен')
    emit('saved', saved)
  } catch (caught) {
    error.value = errorText(caught, 'Не удалось сохранить товар')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <AppModal
    :title="product ? 'Редактировать товар' : 'Добавить товар'"
    :description="product ? product.name : 'Заполните данные товара из справочника.'"
    @close="emit('close')"
  >
    <form class="space-y-4" @submit.prevent="save">
      <BarcodeField
        v-model="form.barcode"
        label="Штрихкод"
        barcode-type="product"
        hint="13 цифр EAN-13 с префиксом 20; можно сгенерировать"
        required
        @validity="barcodeValid = $event"
      />
      <AppInput v-model="form.name" label="Название" required />
      <div>
        <label class="mb-1.5 block text-sm font-medium text-slate-700">Цена</label>
        <a-input-number
          v-model:value="form.price"
          :min="0"
          :step="0.01"
          size="large"
          class="w-full"
        />
      </div>
      <AppSelect
        v-model="form.productTypeId"
        label="Тип товара"
        :options="
          productTypes.map((type) => ({
            value: String(type.id),
            label: type.name,
          }))
        "
        placeholder="Выберите тип"
        required
      />
      <div v-if="selectedType && fields.length" class="grid gap-4 sm:grid-cols-2">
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
      <AppInput v-model="form.manufacturer" label="Производитель" />
      <AppInput v-model="form.vendor" label="Вендор" />
      <p v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
        {{ error }}
      </p>
      <div class="flex justify-end gap-2 border-t border-slate-100 pt-4">
        <AppButton variant="secondary" @click="emit('close')">Отмена</AppButton>
        <AppButton type="submit" :loading="saving">Сохранить</AppButton>
      </div>
    </form>
  </AppModal>
</template>
