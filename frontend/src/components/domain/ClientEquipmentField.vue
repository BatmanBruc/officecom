<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'

import { clientEquipmentApi } from '@/api/clientEquipment'
import NewClientEquipmentModal from '@/components/domain/NewClientEquipmentModal.vue'
import EntitySelect, {
  type EntitySelectOption,
} from '@/components/ui/EntitySelect.vue'
import type { ClientEquipment } from '@/types'

const props = withDefaults(
  defineProps<{
    clientId: string
    modelValue?: string
    label?: string
    createLabel?: string
    defaultTypeId?: number | null
    equipmentTypeId?: number | null
    listHeight?: number
    required?: boolean
    disabled?: boolean
    clearOnSelect?: boolean
    requireClient?: boolean
  }>(),
  {
    modelValue: '',
    createLabel: 'Добавить оборудование',
    listHeight: 144,
    required: false,
    disabled: false,
    clearOnSelect: false,
    requireClient: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  select: [item: ClientEquipment | undefined]
  created: [item: ClientEquipment]
}>()

const equipment = ref<ClientEquipment[]>([])
const cache = ref(new Map<number, ClientEquipment>())
const loading = ref(false)
const showCreate = ref(false)
const createBarcode = ref('')
let searchTimer: ReturnType<typeof setTimeout> | undefined

function hasClientContext(): boolean {
  return Boolean(props.clientId) || !props.requireClient
}

function matchesEquipment(item: ClientEquipment): boolean {
  if (item.equipment?.owner_type === 'company') return false
  if (props.equipmentTypeId && item.equipment?.type_id !== props.equipmentTypeId) {
    return false
  }
  return true
}

const options = computed<EntitySelectOption[]>(() => {
  const items = [...equipment.value]
  if (props.modelValue) {
    const selected = cache.value.get(Number(props.modelValue))
    if (selected && !items.some((item) => item.id === selected.id)) {
      items.push(selected)
    }
  }
  return items
    .filter(matchesEquipment)
    .map((item) => ({
      value: String(item.id),
      label: item.equipment?.name || item.name,
      description: item.equipment?.barcode ?? item.barcode,
    }))
})

function remember(items: ClientEquipment[]): void {
  const next = new Map(cache.value)
  for (const item of items) next.set(item.id, item)
  cache.value = next
}

async function loadSelected(value: string | undefined): Promise<void> {
  if (!value) return
  if (!hasClientContext()) return
  const id = Number(value)
  if (!Number.isFinite(id) || cache.value.has(id)) return
  try {
    const item = await clientEquipmentApi.get(id)
    if (matchesEquipment(item)) {
      remember([item])
    }
  } catch {
    // Выбранное оборудование могло быть удалено.
  }
}

async function loadInitial(): Promise<void> {
  if (!hasClientContext()) {
    equipment.value = []
    cache.value = new Map()
    loading.value = false
    return
  }
  loading.value = true
  try {
    const page = await clientEquipmentApi.list({
      ...(props.clientId ? { client_id: props.clientId } : {}),
      limit: props.equipmentTypeId ? 100 : 4,
    })
    const items = page.items.filter(matchesEquipment).slice(0, 4)
    equipment.value = items
    remember(items)
  } catch {
    equipment.value = []
  } finally {
    loading.value = false
  }
}

function onSearch(query: string): void {
  if (searchTimer) clearTimeout(searchTimer)
  if (!hasClientContext()) {
    equipment.value = []
    return
  }
  const value = query.trim()
  if (!value) {
    void loadInitial()
    return
  }
  searchTimer = setTimeout(async () => {
    loading.value = true
    try {
      const page = await clientEquipmentApi.list({
        ...(props.clientId ? { client_id: props.clientId } : {}),
        search: value,
        limit: props.equipmentTypeId ? 100 : 5,
      })
      const items = page.items.filter(matchesEquipment).slice(0, 5)
      equipment.value = items
      remember(items)
    } catch {
      equipment.value = []
    } finally {
      loading.value = false
    }
  }, 300)
}

function onValueChange(value: string | undefined): void {
  emit('update:modelValue', value ?? '')
  if (!value) emit('select', undefined)
}

function clearAfterSelection(): void {
  if (!props.clearOnSelect) return
  void nextTick(() => emit('update:modelValue', ''))
}

function onSelect(option: EntitySelectOption | undefined): void {
  if (!option) {
    emit('select', undefined)
    return
  }
  const item =
    cache.value.get(Number(option.value)) ??
    equipment.value.find((entry) => String(entry.id) === option.value)
  if (item) emit('select', item)
  clearAfterSelection()
}

function openCreate(barcode = ''): void {
  createBarcode.value = barcode
  showCreate.value = true
}

defineExpose({ openCreate })

function onCreated(item: ClientEquipment): void {
  remember([item])
  equipment.value = [...equipment.value, item]
  emit('created', item)
  emit('select', item)
  emit('update:modelValue', String(item.id))
  clearAfterSelection()
}

onMounted(() => {
  void loadInitial()
  void loadSelected(props.modelValue)
})

watch(
  () => props.modelValue,
  (value) => {
    void loadSelected(value)
  },
)

watch(
  () => props.clientId,
  () => {
    cache.value = new Map()
    void loadInitial()
    void loadSelected(props.modelValue)
  },
)

watch(
  () => props.equipmentTypeId,
  () => {
    cache.value = new Map()
    void loadInitial()
    void loadSelected(props.modelValue)
  },
)

onUnmounted(() => {
  if (searchTimer) clearTimeout(searchTimer)
})
</script>

<template>
  <div>
    <EntitySelect
      :model-value="modelValue"
      :label="label"
      :options="options"
      :loading="loading"
      :disabled="disabled"
      :required="required"
      :list-height="listHeight"
      :create-label="createLabel"
      remote
      @update:model-value="onValueChange"
      @search="onSearch"
      @select="onSelect"
      @create="openCreate"
    />
    <NewClientEquipmentModal
      :open="showCreate"
      :client-id="clientId"
      :default-type-id="defaultTypeId"
      :only-type-id="equipmentTypeId"
      :initial-barcode="createBarcode"
      @close="showCreate = false"
      @created="onCreated"
    />
  </div>
</template>
