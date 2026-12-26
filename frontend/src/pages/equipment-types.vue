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

import { computed, onMounted, reactive, ref } from 'vue'
import { message } from 'antdv-next'

import { dictionariesApi } from '@/api/dictionaries'
import { equipmentApi } from '@/api/equipment'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import AppTextarea from '@/components/ui/AppTextarea.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import type {
  EquipmentDataType,
  EquipmentFieldScope,
  EquipmentType,
  EquipmentTypeField,
  DictionaryKind,
} from '@/types'
import { apiErrorText, showApiError, showErrors } from '@/utils/errors'
import {
  equipmentFieldScopeOptions,
  fieldScope,
  fieldScopeAllowsParent,
} from '@/utils/equipmentFields'
import { transliterateToCode, transliterateToFieldKey } from '@/utils/transliterate'

interface FieldDraft {
  key: string
  fieldKey: string
  fieldKeyTouched: boolean
  label: string
  dataType: EquipmentDataType
  scope: EquipmentFieldScope
  allowCustom: boolean
  optionsKind: string
  optionsText: string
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
const showCreate = ref(false)
const saving = ref(false)
const typeCodeTouched = ref(false)

const typeForm = reactive({
  code: '',
  name: '',
  description: '',
  externalId: '',
})
const editingType = ref<EquipmentType | null>(null)
const showEdit = ref(false)
const editForm = reactive({
  name: '',
  description: '',
  externalId: '',
})
const fieldDrafts = ref<FieldDraft[]>([])

const showFieldForm = ref(false)
const fieldTarget = ref<EquipmentType | null>(null)
const fieldForm = reactive({
  fieldKey: '',
  fieldKeyTouched: false,
  label: '',
  dataType: 'text' as EquipmentDataType,
  scope: 'both' as EquipmentFieldScope,
  allowCustom: true,
  optionsKind: '',
  optionsText: '',
  sortOrder: 0,
  dependsOnFieldID: '',
})
const showOption = ref(false)
const optionTarget = ref<{ type: EquipmentType; field: EquipmentTypeField } | null>(null)
const optionForm = reactive({ label: '' })
const optionSaving = ref(false)
const showDeleteField = ref(false)
const deleteFieldTarget = ref<{ type: EquipmentType; field: EquipmentTypeField } | null>(null)
const fieldDeleting = ref(false)
const dictionaryKinds = ref<DictionaryKind[]>([])

const dictionaryOptions = computed(() => [
  { value: '', label: 'Без справочника' },
  ...dictionaryKinds.value.map((kind) => ({
    value: kind.slug,
    label: `${kind.name} (${kind.slug})`,
  })),
])

function blankFieldDraft(): FieldDraft {
  return {
    key: `field-${Date.now()}-${Math.random()}`,
    fieldKey: '',
    fieldKeyTouched: false,
    label: '',
    dataType: 'text',
    scope: 'both',
    allowCustom: true,
    optionsKind: '',
    optionsText: '',
    sortOrder: 0,
    dependsOnKey: '',
  }
}

async function load(): Promise<void> {
  loading.value = true
  try {
    const [loadedTypes, loadedKinds] = await Promise.all([
      equipmentApi.listTypes(),
      dictionariesApi.listKinds(),
    ])
    types.value = loadedTypes
    dictionaryKinds.value = loadedKinds
  } catch (caught) {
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
  typeForm.externalId = ''
  typeCodeTouched.value = false
  fieldDrafts.value = []
  showCreate.value = true
}

function updateTypeName(value: string | number | undefined): void {
  typeForm.name = String(value ?? '')
  if (!typeCodeTouched.value) {
    typeForm.code = transliterateToCode(typeForm.name)
  }
}

function updateTypeCode(value: string | number | undefined): void {
  typeForm.code = String(value ?? '')
  typeCodeTouched.value = typeForm.code.trim() !== ''
}

function addDraft(): void {
  fieldDrafts.value.push(blankFieldDraft())
}

function removeDraft(key: string): void {
  fieldDrafts.value = fieldDrafts.value.filter((field) => field.key !== key)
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

async function saveType(): Promise<void> {
  const errors: string[] = []
  if (!typeForm.code.trim()) errors.push('Заполните поле «Код»')
  if (!typeForm.name.trim()) errors.push('Заполните поле «Название»')
  for (const field of fieldDrafts.value) {
    if (!field.dependsOnKey) continue
    const parent = fieldDrafts.value.find((item) => item.key === field.dependsOnKey)
    if (parent && !fieldScopeAllowsParent(parent.scope, field.scope)) {
      errors.push('Зависимое поле несовместимо с выбранным назначением')
      break
    }
  }
  if (errors.length) {
    showErrors(errors)
    return
  }

  saving.value = true
  try {
    const created = await equipmentApi.createType({
      code: typeForm.code.trim(),
      name: typeForm.name.trim(),
      description: typeForm.description.trim(),
      external_id: typeForm.externalId.trim(),
    })

    const createdIDs = new Map<string, number>()
    for (const [index, field] of fieldDrafts.value.entries()) {
      if (!field.fieldKey.trim() || !field.label.trim()) continue
      const parentID = field.dependsOnKey ? createdIDs.get(field.dependsOnKey) : undefined
      const createdField = await equipmentApi.createField(created.id, {
        field_key: field.fieldKey.trim(),
        label: field.label.trim(),
        data_type: field.dataType,
        scope: field.scope,
        options_kind: field.optionsKind,
        allow_custom: field.allowCustom,
        sort_order: field.sortOrder || index * 10,
        ...(parentID ? { depends_on_field_id: parentID } : {}),
      })
      createdIDs.set(field.key, createdField.id)
      if (!field.optionsKind) {
        for (const [optionIndex, option] of parseOptions(field.optionsText).entries()) {
          await equipmentApi.createOption(created.id, createdField.id, {
            value: option,
            label: option,
            sort_order: optionIndex * 10,
          })
        }
      }
    }

    showCreate.value = false
    await load()
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось сохранить тип оборудования'))
  } finally {
    saving.value = false
  }
}

function openEdit(type: EquipmentType): void {
  editingType.value = type
  editForm.name = type.name
  editForm.description = type.description ?? ''
  editForm.externalId = type.external_id ?? ''
  showEdit.value = true
}

async function saveEdit(): Promise<void> {
  if (!editingType.value) return
  if (!editForm.name.trim()) {
    message.error('Заполните поле «Название»')
    return
  }
  saving.value = true
  try {
    await equipmentApi.updateType(editingType.value.id, {
      name: editForm.name.trim(),
      description: editForm.description.trim(),
      external_id: editForm.externalId.trim(),
    })
    showEdit.value = false
    editingType.value = null
    await load()
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось сохранить тип оборудования'))
  } finally {
    saving.value = false
  }
}

function openField(type: EquipmentType): void {
  fieldTarget.value = type
  fieldForm.fieldKey = ''
  fieldForm.fieldKeyTouched = false
  fieldForm.label = ''
  fieldForm.dataType = 'text'
  fieldForm.scope = 'both'
  fieldForm.allowCustom = true
  fieldForm.optionsKind = ''
  fieldForm.optionsText = ''
  fieldForm.sortOrder = (type.fields?.length ?? 0) * 10
  fieldForm.dependsOnFieldID = ''
  showFieldForm.value = true
}

function updateDraftLabel(field: FieldDraft, value: string | number | undefined): void {
  field.label = String(value ?? '')
  if (!field.fieldKeyTouched) {
    field.fieldKey = transliterateToFieldKey(field.label)
  }
}

function updateDraftFieldKey(field: FieldDraft, value: string | number | undefined): void {
  field.fieldKey = String(value ?? '')
  field.fieldKeyTouched = field.fieldKey.trim() !== ''
}

function updateFieldLabel(value: string | number | undefined): void {
  fieldForm.label = String(value ?? '')
  if (!fieldForm.fieldKeyTouched) {
    fieldForm.fieldKey = transliterateToFieldKey(fieldForm.label)
  }
}

function updateFieldKey(value: string | number | undefined): void {
  fieldForm.fieldKey = String(value ?? '')
  fieldForm.fieldKeyTouched = fieldForm.fieldKey.trim() !== ''
}

async function saveField(): Promise<void> {
  if (!fieldTarget.value) return
  const errors: string[] = []
  if (!fieldForm.fieldKey.trim()) errors.push('Заполните поле «Ключ поля»')
  if (!fieldForm.label.trim()) errors.push('Заполните поле «Название поля»')
  if (fieldForm.dependsOnFieldID) {
    const parent = (fieldTarget.value.fields ?? []).find(
      (field) => String(field.id) === fieldForm.dependsOnFieldID,
    )
    if (parent && !fieldScopeAllowsParent(fieldScope(parent), fieldForm.scope)) {
      errors.push('Зависимое поле несовместимо с выбранным назначением')
    }
  }
  if (errors.length) {
    showErrors(errors)
    return
  }

  saving.value = true
  try {
    const createdField = await equipmentApi.createField(fieldTarget.value.id, {
      field_key: fieldForm.fieldKey.trim(),
      label: fieldForm.label.trim(),
      data_type: fieldForm.dataType,
      scope: fieldForm.scope,
      options_kind: fieldForm.optionsKind,
      allow_custom: fieldForm.allowCustom,
      sort_order: fieldForm.sortOrder || 0,
      ...(fieldForm.dependsOnFieldID
        ? { depends_on_field_id: Number(fieldForm.dependsOnFieldID) }
        : {}),
    })
    if (!fieldForm.optionsKind) {
      for (const [optionIndex, option] of parseOptions(fieldForm.optionsText).entries()) {
        await equipmentApi.createOption(fieldTarget.value.id, createdField.id, {
          value: option,
          label: option,
          sort_order: optionIndex * 10,
        })
      }
    }
    showFieldForm.value = false
    await load()
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось создать поле'))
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

async function changeFieldScope(
  type: EquipmentType,
  field: EquipmentTypeField,
  scope: string,
): Promise<void> {
  if (scope === fieldScope(field)) return
  try {
    await equipmentApi.updateField(type.id, field.id, {
      scope: scope as EquipmentFieldScope,
    })
    await load()
  } catch (caught) {
    showApiError(caught, 'Не удалось изменить назначение поля')
  }
}

async function changeFieldDictionary(
  type: EquipmentType,
  field: EquipmentTypeField,
  optionsKind: string,
): Promise<void> {
  if (optionsKind === (field.options_kind ?? '')) return
  try {
    await equipmentApi.updateField(type.id, field.id, {
      options_kind: optionsKind,
    })
    await load()
  } catch (caught) {
    showApiError(caught, 'Не удалось изменить справочник поля')
  }
}

function openDeleteField(type: EquipmentType, field: EquipmentTypeField): void {
  deleteFieldTarget.value = { type, field }
  showDeleteField.value = true
}

async function confirmDeleteField(): Promise<void> {
  const target = deleteFieldTarget.value
  if (!target || fieldDeleting.value) return
  fieldDeleting.value = true
  try {
    await equipmentApi.deleteField(target.type.id, target.field.id)
    showDeleteField.value = false
    deleteFieldTarget.value = null
    await load()
    message.success('Поле удалено')
  } catch (caught) {
    showApiError(caught, 'Не удалось удалить поле')
  } finally {
    fieldDeleting.value = false
  }
}

function openAddOption(type: EquipmentType, field: EquipmentTypeField): void {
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
    await equipmentApi.createOption(target.type.id, target.field.id, {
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

function activeFields(type: EquipmentType): EquipmentTypeField[] {
  return (type.fields ?? []).filter((field) => field.is_active)
}

function fieldOptionsSummary(field: EquipmentTypeField): string {
  return (field.options ?? []).map((option) => option.label).join(', ')
}

function dictionaryName(slug: string): string {
  return dictionaryKinds.value.find((kind) => kind.slug === slug)?.name ?? slug
}

function draftParentOptions(current: FieldDraft): { value: string; label: string }[] {
  return [
    { value: '', label: 'Без зависимости' },
    ...fieldDrafts.value
      .filter(
        (field) =>
          field.key !== current.key &&
          (field.label || field.fieldKey) &&
          fieldScopeAllowsParent(field.scope, current.scope),
      )
      .map((field) => ({ value: field.key, label: field.label || field.fieldKey })),
  ]
}

function fieldParentOptions(): { value: string; label: string }[] {
  return [
    { value: '', label: 'Без зависимости' },
    ...(fieldTarget.value?.fields ?? [])
      .filter((field) => fieldScopeAllowsParent(fieldScope(field), fieldForm.scope))
      .map((field) => ({
        value: String(field.id),
        label: `${field.label} (${field.field_key})`,
      })),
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
    >
      <template #actions>
        <AppButton @click="openCreate">
          <template #icon><AppIcon name="plus" class="size-4" /></template>
          Добавить тип
        </AppButton>
      </template>
    </PageHeader>

    <div class="space-y-5">

      <div v-if="loading" class="rounded-2xl border border-slate-200 bg-white px-5 py-10 text-center text-sm text-slate-500">
        Загрузка…
      </div>

      <div v-else-if="types.length === 0" class="rounded-2xl border border-slate-200 bg-white px-5 py-8">
        <AppEmptyState title="Типов пока нет" />
      </div>

      <div v-else class="grid gap-4 lg:grid-cols-2">
        <AppCard v-for="type in types" :key="type.id">
          <div class="border-b border-slate-100 px-5 py-4">
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0">
                <h2 class="text-base font-semibold text-slate-900">{{ type.name }}</h2>
                <p class="mt-0.5 font-mono text-xs text-slate-400">{{ type.code }}</p>
                <p v-if="type.external_id" class="mt-0.5 text-xs text-slate-500">
                  Внешний ID: {{ type.external_id }}
                </p>
              </div>
              <div class="flex gap-2">
                <AppButton variant="secondary" size="sm" @click="openEdit(type)">
                  Изменить
                </AppButton>
                <AppButton variant="secondary" size="sm" @click="openField(type)">
                  <template #icon><AppIcon name="plus" class="size-4" /></template>
                  Поле
                </AppButton>
              </div>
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
                    <span v-if="field.options_kind"> · справочник: {{ dictionaryName(field.options_kind) }}</span>
                    <span v-else-if="(field.options ?? []).length"> · {{ fieldOptionsSummary(field) }}</span>
                    <span v-if="fieldParentLabel(type, field)"> · после: {{ fieldParentLabel(type, field) }}</span>
                  </p>
                </div>
                <div class="flex flex-wrap items-center justify-end gap-2">
                  <AppButton
                    v-if="!field.options_kind"
                    size="sm"
                    variant="ghost"
                    @click="openAddOption(type, field)"
                  >
                    Вариант
                  </AppButton>
                  <a-select
                    :value="field.options_kind ?? ''"
                    :options="dictionaryOptions"
                    size="small"
                    class="w-52"
                    @update:value="(value: string) => changeFieldDictionary(type, field, value)"
                  />
                  <a-select
                    :value="fieldScope(field)"
                    :options="equipmentFieldScopeOptions"
                    size="small"
                    class="w-48"
                    @update:value="(value: string) => changeFieldScope(type, field, value)"
                  />
                  <a-button
                    type="text"
                    size="small"
                    :class="field.is_active ? '!text-red-500' : '!text-emerald-600'"
                    @click="toggleField(type, field)"
                  >
                    {{ field.is_active ? 'Отключить' : 'Вернуть' }}
                  </a-button>
                  <a-button
                    type="text"
                    danger
                    size="small"
                    @click="openDeleteField(type, field)"
                  >
                    Удалить
                  </a-button>
                </div>
              </div>
            </div>
          </div>
        </AppCard>
      </div>
    </div>

    <AppModal
      v-if="showCreate"
      title="Новый тип оборудования"
      wide
      @close="showCreate = false"
    >
      <div class="space-y-4">
        <div class="grid gap-4 sm:grid-cols-2">
          <AppInput
            :model-value="typeForm.name"
            label="Название"
            required
            @update:model-value="updateTypeName"
          />
          <AppInput
            :model-value="typeForm.code"
            label="Код"
            required
            @update:model-value="updateTypeCode"
          />
        </div>
        <AppInput v-model="typeForm.description" label="Описание" />
        <AppInput v-model="typeForm.externalId" label="Внешний ID" />

        <div class="rounded-xl border border-slate-200 p-3">
          <div class="flex items-center justify-between gap-3">
            <div>
              <p class="text-sm font-medium text-slate-800">Поля типа</p>
            </div>
            <AppButton variant="secondary" size="sm" @click="addDraft">
              <template #icon><AppIcon name="plus" class="size-4" /></template>
              Поле
            </AppButton>
          </div>


          <div v-for="field in fieldDrafts" :key="field.key" class="mt-3 rounded-lg border border-slate-100 p-3">
            <div class="grid gap-3 sm:grid-cols-2">
              <AppInput
                :model-value="field.label"
                label="Название"
                @update:model-value="updateDraftLabel(field, $event)"
              />
              <AppInput
                :model-value="field.fieldKey"
                label="field_key"
                @update:model-value="updateDraftFieldKey(field, $event)"
              />
            </div>
            <div class="mt-3 grid gap-3 sm:grid-cols-[1fr_1fr_auto] sm:items-end">
              <AppSelect v-model="field.dataType" label="Тип значения" :options="dataTypeOptions" />
              <AppInput v-model="field.sortOrder" label="Порядок" type="number" />
              <div class="flex items-center gap-3 pb-2.5">
                <AppCheckbox v-model="field.allowCustom" label="Разрешить ручной ввод" />
                <a-button type="text" danger size="small" @click="removeDraft(field.key)">Удалить</a-button>
              </div>
            </div>
            <div class="mt-3 grid gap-3 sm:grid-cols-3">
              <AppSelect
                v-model="field.scope"
                label="Назначение"
                :options="equipmentFieldScopeOptions"
              />
              <AppSelect
                v-model="field.optionsKind"
                label="Справочник"
                :options="dictionaryOptions"
              />
              <AppSelect
                v-model="field.dependsOnKey"
                label="Зависит от поля"
                :options="draftParentOptions(field)"
              />
            </div>
            <div v-if="!field.optionsKind" class="mt-3">
              <AppTextarea v-model="field.optionsText" label="Варианты" :rows="2" />
            </div>
          </div>
        </div>

      </div>

      <template #footer>
        <AppButton variant="secondary" @click="showCreate = false">Отмена</AppButton>
        <AppButton :loading="saving" @click="saveType">Создать тип</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showEdit && editingType"
      title="Изменить тип оборудования"
      wide
      @close="showEdit = false"
    >
      <div class="space-y-4">
        <AppInput v-model="editForm.name" label="Название" required />
        <AppInput v-model="editForm.description" label="Описание" />
        <AppInput v-model="editForm.externalId" label="Внешний ID" />
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showEdit = false">Отмена</AppButton>
        <AppButton :loading="saving" @click="saveEdit">Сохранить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showFieldForm && fieldTarget"
      :title="`Добавить поле · ${fieldTarget.name}`"
      @close="showFieldForm = false"
    >
      <div class="space-y-4">
        <div class="grid gap-4 sm:grid-cols-2">
          <AppInput
            :model-value="fieldForm.label"
            label="Название"
            required
            @update:model-value="updateFieldLabel"
          />
          <AppInput
            :model-value="fieldForm.fieldKey"
            label="field_key"
            required
            @update:model-value="updateFieldKey"
          />
        </div>
        <div class="grid gap-4 sm:grid-cols-2">
          <AppSelect v-model="fieldForm.dataType" label="Тип значения" :options="dataTypeOptions" />
          <AppInput v-model="fieldForm.sortOrder" label="Порядок" type="number" />
        </div>
        <AppSelect
          v-model="fieldForm.scope"
          label="Назначение"
          :options="equipmentFieldScopeOptions"
        />
        <AppSelect
          v-model="fieldForm.optionsKind"
          label="Справочник"
          :options="dictionaryOptions"
        />
        <AppCheckbox v-model="fieldForm.allowCustom" label="Разрешить ручной ввод" />
        <AppTextarea
          v-if="!fieldForm.optionsKind"
          v-model="fieldForm.optionsText"
          label="Варианты"
          :rows="2"
        />
        <AppSelect
          v-model="fieldForm.dependsOnFieldID"
          label="Зависит от поля"
          :options="fieldParentOptions()"
        />
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showFieldForm = false">Отмена</AppButton>
        <AppButton :loading="saving" @click="saveField">Добавить поле</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showOption && optionTarget"
      :title="`Новый вариант · ${optionTarget.field.label}`"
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
      v-if="showDeleteField && deleteFieldTarget"
      title="Удалить поле"
      @close="showDeleteField = false"
    >
      <p class="text-sm text-slate-600">
        Поле «{{ deleteFieldTarget.field.label }}» будет удалено.
      </p>
      <template #footer>
        <AppButton variant="secondary" @click="showDeleteField = false">Отмена</AppButton>
        <AppButton variant="danger" :loading="fieldDeleting" @click="confirmDeleteField">
          Удалить
        </AppButton>
      </template>
    </AppModal>
  </div>
</template>
