<script setup lang="ts">
import { computed, ref, useId } from 'vue'

export interface EntitySelectOption {
  value: string
  label: string
  description?: string
  disabled?: boolean
}

const props = withDefaults(
  defineProps<{
    label?: string
    options: EntitySelectOption[]
    placeholder?: string
    createLabel?: string
    emptyText?: string
    hint?: string
    error?: string
    required?: boolean
    disabled?: boolean
    loading?: boolean
    allowClear?: boolean
    remote?: boolean
    size?: 'small' | 'default' | 'large'
  }>(),
  {
    placeholder: 'Начните вводить для поиска',
    createLabel: 'Добавить',
    emptyText: 'Введите запрос для поиска',
    required: false,
    disabled: false,
    loading: false,
    allowClear: true,
    remote: false,
    size: 'default',
  },
)

const model = defineModel<string>()
const searchQuery = ref('')
const emit = defineEmits<{
  search: [query: string]
  create: []
  select: [option: EntitySelectOption | undefined]
}>()
const id = useId()

function onSearch(query: string): void {
  searchQuery.value = query.trim()
  emit('search', query)
}

function onChange(_value: string, option: EntitySelectOption | EntitySelectOption[]): void {
  emit('select', Array.isArray(option) ? option[0] : option)
  if (document.activeElement instanceof HTMLElement) {
    document.activeElement.blur()
  }
}

const value = computed({
  get: () => (model.value === '' ? undefined : model.value),
  set: (next: string | undefined) => {
    model.value = next ?? ''
  },
})
</script>

<template>
  <div>
    <label v-if="label" :for="id" class="mb-1.5 block text-sm font-medium text-slate-700">
      {{ label }}
      <span v-if="required" class="text-red-500">*</span>
    </label>

    <a-select
      :id="id"
      v-model:value="value"
      :options="options"
      :placeholder="placeholder"
      :disabled="disabled"
      :loading="loading"
      :allow-clear="allowClear"
      :show-search="true"
      :filter-option="remote ? false : undefined"
      :status="error ? 'error' : undefined"
      :size="size"
      class="w-full"
      @search="onSearch"
      @change="onChange"
    >
      <template v-if="!value" #suffixIcon>
        <span
          class="inline-flex size-6 cursor-pointer items-center justify-center rounded-md text-base font-medium text-slate-500 transition hover:bg-slate-100 hover:text-brand-700"
          role="button"
          tabindex="0"
          title="Добавить запись"
          aria-label="Добавить запись"
          @mousedown.stop.prevent
          @click.stop.prevent="emit('create')"
          @keydown.enter.stop.prevent="emit('create')"
        >
          +
        </span>
      </template>
      <template #notFoundContent>
        <div class="px-3 py-3 text-center text-sm text-slate-500">
          {{ searchQuery ? 'Ничего не найдено' : emptyText }}
        </div>
      </template>
      <template #dropdownRender="{ menuNode }">
        <component :is="menuNode" />
        <a-divider class="!my-1" />
        <div class="px-2 pb-2 pt-1">
          <a-button type="text" block @click="emit('create')">
            <template #icon><span class="text-base leading-none">+</span></template>
            {{ createLabel }}
          </a-button>
        </div>
      </template>
    </a-select>

    <p v-if="error" class="mt-1.5 text-xs text-red-600">{{ error }}</p>
    <p v-else-if="hint" class="mt-1.5 text-xs text-slate-500">{{ hint }}</p>
  </div>
</template>
