<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { message } from 'antdv-next'

import { cashRegisterModelsApi } from '@/api/cashRegisterModels'
import EntitySelect, {
  type EntitySelectOption,
} from '@/components/ui/EntitySelect.vue'
import type { CashRegisterModel } from '@/types'
import { apiErrorText } from '@/utils/errors'

withDefaults(
  defineProps<{
    label?: string
    required?: boolean
    disabled?: boolean
    listHeight?: number
  }>(),
  {
    label: 'Модель кассы',
    required: false,
    disabled: false,
    listHeight: 220,
  },
)

const model = defineModel<string>({ default: '' })
const options = ref<EntitySelectOption[]>([])
const loading = ref(false)
let searchTimer: ReturnType<typeof setTimeout> | undefined

function toOption(item: CashRegisterModel): EntitySelectOption {
  return {
    value: item.name,
    label: item.name,
    description: item.manufacturer,
  }
}

async function load(search = ''): Promise<void> {
  loading.value = true
  try {
    const page = await cashRegisterModelsApi.list({ search, limit: 4 })
    options.value = page.items.map(toOption)
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось загрузить модели касс'))
  } finally {
    loading.value = false
  }
}

async function ensureSelected(): Promise<void> {
  const value = model.value.trim()
  if (!value || options.value.some((option) => option.value === value)) return
  try {
    const page = await cashRegisterModelsApi.list({ search: value, limit: 5 })
    const selected = page.items.find((item) => item.name === value)
    if (selected) {
      options.value = [toOption(selected), ...options.value]
    }
  } catch {
    // Если модель не загрузилась, поле останется с текущим значением.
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

onMounted(() => {
  void load().then(() => ensureSelected())
})

watch(
  () => model.value,
  () => {
    void ensureSelected()
  },
)

onUnmounted(() => {
  if (searchTimer) clearTimeout(searchTimer)
})
</script>

<template>
  <EntitySelect
    v-model="model"
    :label="label"
    :options="options"
    :loading="loading"
    :disabled="disabled"
    :required="required"
    :list-height="listHeight"
    :createable="false"
    remote
    @search="onSearch"
  />
</template>
