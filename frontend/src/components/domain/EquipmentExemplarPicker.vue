<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { message } from 'antdv-next'

import { equipmentApi } from '@/api/equipment'
import EquipmentCommonFields from '@/components/domain/EquipmentCommonFields.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import EntitySelect, { type EntitySelectOption } from '@/components/ui/EntitySelect.vue'
import type { EquipmentExemplar, EquipmentTypeField } from '@/types'
import { apiErrorText, showErrors } from '@/utils/errors'
import { fieldScope } from '@/utils/equipmentFields'

const props = defineProps<{
  typeId: number | null
  fields: EquipmentTypeField[]
}>()

const emit = defineEmits<{
  apply: [attributes: Record<string, unknown>]
}>()

const value = ref('')
const items = ref<EquipmentExemplar[]>([])
const loading = ref(false)
const showCreate = ref(false)
const saving = ref(false)
const exemplarName = ref('')
const exemplarAttributes = ref<Record<string, unknown>>({})
let searchTimer: ReturnType<typeof setTimeout> | undefined

const createFields = computed(() =>
  props.fields
    .filter((field) => field.is_active && fieldScope(field) === 'both')
    .sort((left, right) => left.sort_order - right.sort_order),
)
const options = computed<EntitySelectOption[]>(() =>
  items.value.map((item) => ({ value: String(item.id), label: item.name })),
)

async function load(query = ''): Promise<void> {
  if (!props.typeId) {
    items.value = []
    return
  }
  loading.value = true
  try {
    const data = await equipmentApi.listExemplars({
      type_id: props.typeId,
      limit: 50,
      ...(query ? { search: query } : {}),
    })
    items.value = data
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

function onSearch(query: string): void {
  if (searchTimer) clearTimeout(searchTimer)
  const value = query.trim()
  if (!value) {
    void load()
    return
  }
  searchTimer = setTimeout(() => {
    void load(value)
  }, 300)
}

function onSelect(option: EntitySelectOption | undefined): void {
  if (!option) return
  const item = items.value.find((entry) => String(entry.id) === option.value)
  if (item) emit('apply', item.attributes ?? {})
}

function openCreate(): void {
  if (!props.typeId) return
  exemplarName.value = ''
  exemplarAttributes.value = {}
  showCreate.value = true
}

async function createExemplar(): Promise<void> {
  if (!props.typeId) {
    message.error('Сначала выберите тип оборудования')
    return
  }
  const name = exemplarName.value.trim()
  if (!name) {
    showErrors(['Укажите название экземпляра'])
    return
  }
  saving.value = true
  try {
    const created = await equipmentApi.createExemplar({
      type_id: props.typeId,
      name,
      attributes: { ...exemplarAttributes.value },
    })
    items.value = [...items.value.filter((item) => item.id !== created.id), created]
    value.value = String(created.id)
    emit('apply', created.attributes ?? {})
    showCreate.value = false
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось сохранить экземпляр'))
  } finally {
    saving.value = false
  }
}

watch(
  () => props.typeId,
  () => {
    value.value = ''
    showCreate.value = false
    items.value = []
    void load()
  },
)

onMounted(() => {
  void load()
})
</script>

<template>
  <div>
    <div class="flex flex-wrap items-end gap-2">
      <div class="min-w-0 flex-1">
        <EntitySelect
          v-model="value"
          label="Экземпляр"
          :options="options"
          :loading="loading"
          :disabled="!typeId"
          :createable="false"
          remote
          allow-clear
          placeholder="Выберите экземпляр"
          :list-height="200"
          @search="onSearch"
          @select="onSelect"
        />
      </div>
      <AppButton variant="secondary" :disabled="!typeId" @click="openCreate">
        Создать экземпляр
      </AppButton>
    </div>

    <AppModal
      v-if="showCreate"
      title="Новый экземпляр"
      :priority="20"
      @close="showCreate = false"
    >
      <div class="space-y-4">
        <AppInput
          v-model="exemplarName"
          label="Название экземпляра"
          required
        />
        <EquipmentCommonFields
          v-model="exemplarAttributes"
          :fields="createFields"
        />
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showCreate = false">Отмена</AppButton>
        <AppButton :loading="saving" @click="createExemplar">Сохранить</AppButton>
      </template>
    </AppModal>
  </div>
</template>
