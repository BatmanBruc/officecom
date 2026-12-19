<script setup lang="ts">
definePage({
  name: 'equipment-types',
  meta: {
    layout: 'app',
    requiresAuth: true,
    roles: ['manager', 'admin'],
    title: 'Типы оборудования и товаров',
  },
})

import { onMounted, reactive, ref } from 'vue'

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
import type { EquipmentDataType, EquipmentType, EquipmentTypeField } from '@/types'
import { apiErrorText, showApiError } from '@/utils/errors'

interface FieldDraft {
  key: string
  fieldKey: string
  label: string
  dataType: EquipmentDataType
  allowCustom: boolean
  sortOrder: number
  dependsOnKey: string
}

const dataTypeOptions: { value: EquipmentDataType; label: string }[] = [
  { value: 'text', label: 'Текст' },
  { value: 'int', label: 'Целое число' },
  { value: 'number', label: 'Число' },
  { value: 'date', label: 'Дата' },
  { value: 'bool', label: 'Да / нет' },
]

const types = ref<EquipmentType[]>([])
const loading = ref(false)
const error = ref('')
const showCreate = ref(false)
const saving = ref(false)
const formError = ref('')

const typeForm = reactive({
  code: '',
  name: '',
  description: '',
})
const fieldDrafts = ref<FieldDraft[]>([])

const showFieldForm = ref(false)
const fieldTarget = ref<EquipmentType | null>(null)
const fieldForm = reactive({
  fieldKey: '',
  label: '',
  dataType: 'text' as EquipmentDataType,
  allowCustom: true,
  sortOrder: 0,
  dependsOnFieldID: '',
})

function blankFieldDraft(): FieldDraft {
  return {
    key: `field-${Date.now()}-${Math.random()}`,
    fieldKey: '',
    label: '',
    dataType: 'text',
    allowCustom: true,
    sortOrder: 0,
    dependsOnKey: '',
  }
}

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    types.value = await equipmentApi.listTypes()
  } catch (caught) {
    error.value = apiErrorText(caught, 'Не удалось загрузить типы оборудования')
    showApiError(caught, 'Не удалось загрузить типы оборудования')
  } finally {
    loading.value = false
  }
}

onMounted(load)

function openCreate(): void {
  typeForm.code = ''
  typeForm.name = ''
  typeForm.description = ''
  fieldDrafts.value = []
  formError.value = ''
  showCreate.value = true
}

function addDraft(): void {
  fieldDrafts.value.push(blankFieldDraft())
}

function removeDraft(key: string): void {
  fieldDrafts.value = fieldDrafts.value.filter((field) => field.key !== key)
}

async function saveType(): Promise<void> {
  if (!typeForm.code.trim() || !typeForm.name.trim()) {
    formError.value = 'Укажите код и название типа'
    return
  }

  saving.value = true
  formError.value = ''
  try {
    const created = await equipmentApi.createType({
      code: typeForm.code.trim(),
      name: typeForm.name.trim(),
      description: typeForm.description.trim(),
    })

    const createdIDs = new Map<string, number>()
    for (const [index, field] of fieldDrafts.value.entries()) {
      if (!field.fieldKey.trim() || !field.label.trim()) continue
      const parentID = field.dependsOnKey ? createdIDs.get(field.dependsOnKey) : undefined
      const createdField = await equipmentApi.createField(created.id, {
        field_key: field.fieldKey.trim(),
        label: field.label.trim(),
        data_type: field.dataType,
        allow_custom: field.allowCustom,
        sort_order: field.sortOrder || index * 10,
        ...(parentID ? { depends_on_field_id: parentID } : {}),
      })
      createdIDs.set(field.key, createdField.id)
    }

    showCreate.value = false
    await load()
  } catch (caught) {
    formError.value = apiErrorText(caught, 'Не удалось сохранить тип оборудования')
  } finally {
    saving.value = false
  }
}

function openField(type: EquipmentType): void {
  fieldTarget.value = type
  fieldForm.fieldKey = ''
  fieldForm.label = ''
  fieldForm.dataType = 'text'
  fieldForm.allowCustom = true
  fieldForm.sortOrder = (type.fields?.length ?? 0) * 10
  fieldForm.dependsOnFieldID = ''
  formError.value = ''
  showFieldForm.value = true
}

async function saveField(): Promise<void> {
  if (!fieldTarget.value) return
  if (!fieldForm.fieldKey.trim() || !fieldForm.label.trim()) {
    formError.value = 'Укажите field_key и название поля'
    return
  }

  saving.value = true
  formError.value = ''
  try {
    await equipmentApi.createField(fieldTarget.value.id, {
      field_key: fieldForm.fieldKey.trim(),
      label: fieldForm.label.trim(),
      data_type: fieldForm.dataType,
      allow_custom: fieldForm.allowCustom,
      sort_order: fieldForm.sortOrder || 0,
      ...(fieldForm.dependsOnFieldID
        ? { depends_on_field_id: Number(fieldForm.dependsOnFieldID) }
        : {}),
    })
    showFieldForm.value = false
    await load()
  } catch (caught) {
    formError.value = apiErrorText(caught, 'Не удалось создать поле')
  } finally {
    saving.value = false
  }
}

async function toggleField(type: EquipmentType, field: EquipmentTypeField): Promise<void> {
  try {
    await equipmentApi.setFieldActive(type.id, field.id, !field.is_active)
    await load()
  } catch (caught) {
    showApiError(caught, 'Не удалось изменить поле')
  }
}

function activeFields(type: EquipmentType): EquipmentTypeField[] {
  return (type.fields ?? []).filter((field) => field.is_active)
}

function draftParentOptions(current: FieldDraft): { value: string; label: string }[] {
  return [
    { value: '', label: 'Без зависимости' },
    ...fieldDrafts.value
      .filter((field) => field.key !== current.key && (field.label || field.fieldKey))
      .map((field) => ({ value: field.key, label: field.label || field.fieldKey })),
  ]
}

function fieldParentLabel(type: EquipmentType, field: EquipmentTypeField): string {
  if (!field.depends_on_field_id) return ''
  return (type.fields ?? []).find((item) => item.id === field.depends_on_field_id)?.label ?? ''
}
</script>

<template>
  <div>
    <PageHeader
      title="Типы оборудования и товаров"
      description="Единый справочник типов и их полей для оборудования и товаров."
    >
      <template #actions>
        <AppButton @click="openCreate">
          <template #icon><AppIcon name="plus" class="size-4" /></template>
          Добавить тип
        </AppButton>
      </template>
    </PageHeader>

    <div class="space-y-5">
      <p v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700">
        {{ error }}
      </p>

      <div v-if="loading" class="rounded-2xl border border-slate-200 bg-white px-5 py-10 text-center text-sm text-slate-500">
        Загрузка…
      </div>

      <div v-else-if="types.length === 0" class="rounded-2xl border border-slate-200 bg-white px-5 py-8">
        <AppEmptyState title="Типов пока нет" description="Добавьте первый тип оборудования и его поля." />
      </div>

      <div v-else class="grid gap-4 lg:grid-cols-2">
        <AppCard v-for="type in types" :key="type.id">
          <div class="border-b border-slate-100 px-5 py-4">
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0">
                <h2 class="text-base font-semibold text-slate-900">{{ type.name }}</h2>
                <p class="mt-0.5 font-mono text-xs text-slate-400">{{ type.code }}</p>
              </div>
              <AppButton variant="secondary" size="sm" @click="openField(type)">
                <template #icon><AppIcon name="plus" class="size-4" /></template>
                Поле
              </AppButton>
            </div>
            <p v-if="type.description" class="mt-2 text-xs text-slate-500">{{ type.description }}</p>
          </div>

          <div class="px-5 py-4">
            <p class="text-xs font-medium uppercase tracking-wide text-slate-400">
              Поля · {{ activeFields(type).length }}
            </p>
            <div v-if="activeFields(type).length === 0" class="mt-2 text-sm text-slate-500">
              Полей пока нет.
            </div>
            <div v-else class="mt-2 space-y-2">
              <div
                v-for="field in type.fields"
                :key="field.id"
                class="flex items-center justify-between gap-3 rounded-lg border border-slate-100 px-3 py-2"
                :class="field.is_active ? '' : 'opacity-50'"
              >
                <div class="min-w-0 text-sm">
                  <p class="truncate font-medium text-slate-800">
                    {{ field.label }}
                    <span class="font-normal text-slate-400">({{ field.field_key }})</span>
                  </p>
                  <p class="text-xs text-slate-500">
                    {{ field.data_type }}
                    <span v-if="(field.options ?? []).length"> · вариантов: {{ field.options.length }}</span>
                    <span v-if="fieldParentLabel(type, field)"> · после: {{ fieldParentLabel(type, field) }}</span>
                  </p>
                </div>
                <a-button
                  type="text"
                  size="small"
                  :class="field.is_active ? '!text-red-500' : '!text-emerald-600'"
                  @click="toggleField(type, field)"
                >
                  {{ field.is_active ? 'Отключить' : 'Вернуть' }}
                </a-button>
              </div>
            </div>
          </div>
        </AppCard>
      </div>
    </div>

    <AppModal
      v-if="showCreate"
      title="Новый тип оборудования"
      description="Создайте тип и добавьте его поля. Поля можно добавить сразу."
      wide
      @close="showCreate = false"
    >
      <div class="space-y-4">
        <div class="grid gap-4 sm:grid-cols-2">
          <AppInput v-model="typeForm.name" label="Название" placeholder="Принтер" required />
          <AppInput v-model="typeForm.code" label="Код" placeholder="printer" required />
        </div>
        <AppInput v-model="typeForm.description" label="Описание" />

        <div class="rounded-xl border border-slate-200 p-3">
          <div class="flex items-center justify-between gap-3">
            <div>
              <p class="text-sm font-medium text-slate-800">Поля типа</p>
              <p class="text-xs text-slate-500">Каждое поле — отдельная характеристика экземпляра.</p>
            </div>
            <AppButton variant="secondary" size="sm" @click="addDraft">
              <template #icon><AppIcon name="plus" class="size-4" /></template>
              Поле
            </AppButton>
          </div>

          <div v-if="fieldDrafts.length === 0" class="mt-3 text-xs text-slate-500">
            Можно сохранить тип без полей и добавить их позже.
          </div>

          <div v-for="field in fieldDrafts" :key="field.key" class="mt-3 rounded-lg border border-slate-100 p-3">
            <div class="grid gap-3 sm:grid-cols-2">
              <AppInput v-model="field.label" label="Название" placeholder="Производитель" />
              <AppInput v-model="field.fieldKey" label="field_key" placeholder="manufacturer" />
            </div>
            <div class="mt-3 grid gap-3 sm:grid-cols-[1fr_1fr_auto] sm:items-end">
              <AppSelect v-model="field.dataType" label="Тип значения" :options="dataTypeOptions" />
              <AppInput v-model="field.sortOrder" label="Порядок" type="number" />
              <div class="flex items-center gap-3 pb-2.5">
                <AppCheckbox v-model="field.allowCustom" label="Разрешить ручной ввод" />
                <a-button type="text" danger size="small" @click="removeDraft(field.key)">Удалить</a-button>
              </div>
            </div>
            <div class="mt-3">
              <AppSelect
                v-model="field.dependsOnKey"
                label="Зависит от поля"
                :options="draftParentOptions(field)"
                hint="Дочернее поле будет недоступно, пока родительское пустое"
              />
            </div>
          </div>
        </div>

        <p v-if="formError" class="text-sm text-red-600">{{ formError }}</p>
      </div>

      <template #footer>
        <AppButton variant="secondary" @click="showCreate = false">Отмена</AppButton>
        <AppButton :loading="saving" @click="saveType">Создать тип</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showFieldForm && fieldTarget"
      :title="`Добавить поле · ${fieldTarget.name}`"
      description="После создания field_key и тип значения изменить нельзя."
      @close="showFieldForm = false"
    >
      <div class="space-y-4">
        <div class="grid gap-4 sm:grid-cols-2">
          <AppInput v-model="fieldForm.label" label="Название" required />
          <AppInput v-model="fieldForm.fieldKey" label="field_key" placeholder="manufacturer" required />
        </div>
        <div class="grid gap-4 sm:grid-cols-2">
          <AppSelect v-model="fieldForm.dataType" label="Тип значения" :options="dataTypeOptions" />
          <AppInput v-model="fieldForm.sortOrder" label="Порядок" type="number" />
        </div>
        <AppCheckbox v-model="fieldForm.allowCustom" label="Разрешить ручной ввод" />
        <AppSelect
          v-model="fieldForm.dependsOnFieldID"
          label="Зависит от поля"
          :options="[
            { value: '', label: 'Без зависимости' },
            ...(fieldTarget.fields ?? []).map((field) => ({
              value: String(field.id),
              label: `${field.label} (${field.field_key})`,
            })),
          ]"
          hint="Поле будет недоступно, пока родительское поле не заполнено"
        />
        <p v-if="formError" class="text-sm text-red-600">{{ formError }}</p>
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showFieldForm = false">Отмена</AppButton>
        <AppButton :loading="saving" @click="saveField">Добавить поле</AppButton>
      </template>
    </AppModal>
  </div>
</template>
