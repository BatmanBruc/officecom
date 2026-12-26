<script setup lang="ts">
definePage({
  name: 'equipment-exemplars',
  meta: {
    layout: 'app',
    requiresAuth: true,
    roles: ['engineer', 'manager', 'admin'],
    title: 'Экземпляры',
  },
})

import { computed, onMounted, reactive, ref } from 'vue'
import { message } from 'antdv-next'

import { equipmentApi } from '@/api/equipment'
import EquipmentCommonFields from '@/components/domain/EquipmentCommonFields.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import type { EquipmentExemplar, EquipmentType } from '@/types'
import { apiErrorText, showErrors } from '@/utils/errors'
import { fieldScope } from '@/utils/equipmentFields'

const types = ref<EquipmentType[]>([])
const items = ref<EquipmentExemplar[]>([])
const loading = ref(false)
const search = ref('')
const typeFilter = ref('')
const showForm = ref(false)
const editing = ref<EquipmentExemplar | null>(null)
const saving = ref(false)
const deletingId = ref<number | null>(null)
const form = reactive({
  type_id: '',
  name: '',
})
const formAttributes = ref<Record<string, unknown>>({})

const typeOptions = computed(() =>
  [...types.value]
    .sort((left, right) => left.id - right.id)
    .map((type) => ({ value: String(type.id), label: type.name })),
)

const formFields = computed(() => {
  const type = types.value.find((item) => String(item.id) === form.type_id)
  return (type?.fields ?? [])
    .filter((field) => field.is_active && fieldScope(field) === 'both')
    .sort((left, right) => left.sort_order - right.sort_order)
})

async function loadTypes(): Promise<void> {
  try {
    types.value = await equipmentApi.listTypes()
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось загрузить типы оборудования'))
  }
}

async function load(): Promise<void> {
  loading.value = true
  try {
    items.value = await equipmentApi.listExemplars({
      limit: 100,
      ...(typeFilter.value ? { type_id: Number(typeFilter.value) } : {}),
      ...(search.value.trim() ? { search: search.value.trim() } : {}),
    })
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось загрузить экземпляры'))
  } finally {
    loading.value = false
  }
}

function openCreate(): void {
  editing.value = null
  form.type_id = typeFilter.value || (types.value.length === 1 ? String(types.value[0].id) : '')
  form.name = ''
  formAttributes.value = {}
  showForm.value = true
}

function openEdit(item: EquipmentExemplar): void {
  editing.value = item
  form.type_id = String(item.type_id)
  form.name = item.name
  formAttributes.value = { ...(item.attributes ?? {}) }
  showForm.value = true
}

function changeFormType(value: string | undefined): void {
  form.type_id = value ?? ''
  formAttributes.value = {}
}

async function save(): Promise<void> {
  if (!form.type_id) {
    showErrors(['Выберите тип оборудования'])
    return
  }
  const name = form.name.trim()
  if (!name) {
    showErrors(['Укажите название экземпляра'])
    return
  }
  saving.value = true
  try {
    const payload = {
      type_id: Number(form.type_id),
      name,
      attributes: { ...formAttributes.value },
    }
    if (editing.value) {
      await equipmentApi.updateExemplar(editing.value.id, payload)
    } else {
      await equipmentApi.createExemplar(payload)
    }
    await load()
    showForm.value = false
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось сохранить экземпляр'))
  } finally {
    saving.value = false
  }
}

async function remove(item: EquipmentExemplar): Promise<void> {
  if (!window.confirm(`Удалить экземпляр «${item.name}»?`)) return
  deletingId.value = item.id
  try {
    await equipmentApi.deleteExemplar(item.id)
    await load()
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось удалить экземпляр'))
  } finally {
    deletingId.value = null
  }
}

function typeName(typeId: number): string {
  return types.value.find((type) => type.id === typeId)?.name ?? '—'
}

function displayValue(value: unknown): string {
  if (typeof value === 'boolean') return value ? 'Да' : 'Нет'
  return String(value)
}

function attributeSummary(item: EquipmentExemplar): string {
  const type = types.value.find((entry) => entry.id === item.type_id)
  const fields = (type?.fields ?? [])
    .filter((field) => field.is_active && fieldScope(field) === 'both')
    .sort((left, right) => left.sort_order - right.sort_order)
  const values = fields
    .filter((field) => {
      const value = item.attributes?.[field.field_key]
      return value !== undefined && value !== null && String(value).trim() !== ''
    })
    .map((field) => `${field.label}: ${displayValue(item.attributes[field.field_key])}`)
  return values.length ? values.join(' · ') : 'Нет заполненных полей'
}

onMounted(async () => {
  await loadTypes()
  await load()
})
</script>

<template>
  <div>
    <PageHeader title="Экземпляры">
      <template #actions>
        <AppButton @click="openCreate">
          <template #icon><AppIcon name="plus" class="size-4" /></template>
          Добавить экземпляр
        </AppButton>
      </template>
    </PageHeader>

    <div class="space-y-5">
      <AppCard>
        <div class="grid gap-3 p-5 sm:grid-cols-[1fr_220px]">
          <AppInput v-model="search" type="search" label="Поиск" @keyup.enter="load" />
          <AppSelect
            v-model="typeFilter"
            label="Тип"
            :options="[{ value: '', label: 'Все типы' }, ...typeOptions]"
            show-search
            option-filter-prop="label"
          />
        </div>
        <div class="flex justify-end border-t border-slate-100 px-5 py-3">
          <AppButton variant="secondary" size="sm" @click="load">Применить</AppButton>
        </div>
      </AppCard>

      <div v-if="loading" class="rounded-2xl border border-slate-200 bg-white px-5 py-10 text-center text-sm text-slate-500">
        Загрузка…
      </div>
      <div v-else-if="items.length === 0" class="rounded-2xl border border-slate-200 bg-white px-5 py-8">
        <AppEmptyState title="Экземпляров пока нет" />
      </div>
      <div v-else class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        <AppCard v-for="item in items" :key="item.id" class="p-5">
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <p class="font-medium text-slate-900">{{ item.name }}</p>
              <p class="mt-1 text-xs text-slate-500">{{ typeName(item.type_id) }}</p>
            </div>
            <div class="flex gap-2">
              <AppButton variant="secondary" size="sm" @click="openEdit(item)">
                Изменить
              </AppButton>
              <AppButton
                variant="danger"
                size="sm"
                :loading="deletingId === item.id"
                @click="remove(item)"
              >
                Удалить
              </AppButton>
            </div>
          </div>
          <p class="mt-3 text-xs text-slate-500">{{ attributeSummary(item) }}</p>
        </AppCard>
      </div>
    </div>

    <AppModal
      v-if="showForm"
      :title="editing ? 'Экземпляр' : 'Новый экземпляр'"
      @close="showForm = false"
    >
      <div class="space-y-4">
        <AppSelect
          :model-value="form.type_id"
          label="Тип оборудования"
          :options="typeOptions"
          show-search
          option-filter-prop="label"
          required
          @update:model-value="changeFormType"
        />
        <AppInput v-model="form.name" label="Название экземпляра" required />
        <EquipmentCommonFields
          v-model="formAttributes"
          :fields="formFields"
        />
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showForm = false">Отмена</AppButton>
        <AppButton :loading="saving" @click="save">Сохранить</AppButton>
      </template>
    </AppModal>
  </div>
</template>
