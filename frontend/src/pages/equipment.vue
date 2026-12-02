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

import { equipmentApi } from '@/api/equipment'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import type {
  EquipmentFieldOption,
  EquipmentItem,
  EquipmentType,
  EquipmentTypeField,
} from '@/types'
import { apiErrorText, showApiError } from '@/utils/errors'

const types = ref<EquipmentType[]>([])
const items = ref<EquipmentItem[]>([])
const total = ref(0)
const page = ref(1)
const limit = 20
const search = ref('')
const typeFilter = ref('')
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const formError = ref('')
const showForm = ref(false)
const editingId = ref<number | null>(null)

const form = reactive({
  type_id: '',
  barcode: '',
  attributes: {} as Record<string, unknown>,
})

const typeOptions = computed(() => types.value.map((item) => ({ value: String(item.id), label: item.name })))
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
})

function openCreate(): void {
  editingId.value = null
  form.type_id = types.value[0] ? String(types.value[0].id) : ''
  form.barcode = ''
  form.attributes = {}
  formError.value = ''
  showForm.value = true
}

function openEdit(item: EquipmentItem): void {
  editingId.value = item.id
  form.type_id = String(item.type_id)
  form.barcode = item.barcode ?? ''
  form.attributes = { ...(item.attributes ?? {}) }
  formError.value = ''
  showForm.value = true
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
  saving.value = true
  formError.value = ''
  try {
    const payload = {
      type_id: Number(form.type_id),
      ...(form.barcode.trim() ? { barcode: form.barcode.trim() } : {}),
      attributes: { ...form.attributes },
    }
    if (editingId.value) {
      await equipmentApi.update(editingId.value, payload)
    } else {
      await equipmentApi.create(payload)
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
          @click="openEdit(item)"
          @keydown.enter="openEdit(item)"
        >
          <p class="font-mono text-sm font-semibold text-slate-900">{{ item.barcode || 'Без штрихкода' }}</p>
          <p class="mt-1 text-xs text-slate-500">{{ item.type?.name || '—' }}</p>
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
          <AppInput v-model="form.barcode" label="Штрихкод" />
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
  </div>
</template>
