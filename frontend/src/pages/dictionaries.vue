<script setup lang="ts">
definePage({
  name: 'dictionaries',
  meta: {
    layout: 'app',
    requiresAuth: true,
    roles: ['manager', 'admin'],
    title: 'Справочники',
  },
})

import { computed, onMounted, reactive, ref } from 'vue'
import { message } from 'antdv-next'

import { dictionariesApi } from '@/api/dictionaries'
import AppBadge from '@/components/ui/AppBadge.vue'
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
import type { DictionaryItem, DictionaryKind } from '@/types'
import { errorText, showApiError, showErrors } from '@/utils/errors'

interface FlatItem {
  item: DictionaryItem
  depth: number
}

const kinds = ref<DictionaryKind[]>([])
const itemsByKind = ref<Record<string, DictionaryItem[]>>({})
const selectedKindId = ref('')
const loading = ref(false)
const saving = ref(false)

const showKindModal = ref(false)
const editingKind = ref<DictionaryKind | null>(null)
const kindForm = reactive({
  slug: '',
  name: '',
  description: '',
  isActive: true,
})

const showItemModal = ref(false)
const editingItem = ref<DictionaryItem | null>(null)
const itemForm = reactive({
  label: '',
  value: '',
  parentKindId: '',
  parentItemId: '',
  sortOrder: 0,
  isActive: true,
})

const selectedKind = computed(
  () => kinds.value.find((kind) => String(kind.id) === selectedKindId.value) ?? null,
)

const currentItems = computed(() => itemsByKind.value[selectedKindId.value] ?? [])

const allItems = computed(() => Object.values(itemsByKind.value).flat())

const allItemsById = computed(() => {
  const result = new Map<number, DictionaryItem>()
  for (const item of allItems.value) result.set(item.id, item)
  return result
})

const flatItems = computed<FlatItem[]>(() => {
  const current = currentItems.value
  const currentIDs = new Set(current.map((item) => item.id))
  const children = new Map<string, DictionaryItem[]>()
  for (const item of current) {
    const parentKey =
      item.parent_id && currentIDs.has(item.parent_id) ? String(item.parent_id) : 'root'
    const list = children.get(parentKey) ?? []
    list.push(item)
    children.set(parentKey, list)
  }
  const sortItems = (items: DictionaryItem[]) =>
    [...items].sort(
      (left, right) =>
        left.sort_order - right.sort_order ||
        left.label.localeCompare(right.label, 'ru'),
    )

  const result: FlatItem[] = []
  const seen = new Set<number>()
  const walk = (parentKey: string, depth: number) => {
    for (const item of sortItems(children.get(parentKey) ?? [])) {
      if (seen.has(item.id)) continue
      seen.add(item.id)
      result.push({ item, depth })
      walk(String(item.id), depth + 1)
    }
  }
  walk('root', 0)
  for (const item of current) {
    if (!seen.has(item.id)) result.push({ item, depth: 0 })
  }
  return result
})

const parentKindOptions = computed(() =>
  kinds.value.map((kind) => ({
    value: String(kind.id),
    label: `${kind.name} (${kind.slug})`,
  })),
)

const parentItemOptions = computed(() => {
  const kindID = itemForm.parentKindId
  if (!kindID) return []
  const blocked = new Set<number>()
  if (editingItem.value) {
    blocked.add(editingItem.value.id)
    for (const id of descendantIDs(editingItem.value.id)) blocked.add(id)
  }
  return [...(itemsByKind.value[kindID] ?? [])]
    .filter((item) => !blocked.has(item.id))
    .sort(
      (left, right) =>
        left.sort_order - right.sort_order ||
        left.label.localeCompare(right.label, 'ru'),
    )
    .map((item) => ({
      value: String(item.id),
      label: `${item.label}${item.value ? ` (${item.value})` : ''}`,
    }))
})

async function load(): Promise<void> {
  loading.value = true
  try {
    const loadedKinds = await dictionariesApi.listKinds()
    const entries = await Promise.all(
      loadedKinds.map(async (kind) => {
        const items = await dictionariesApi.listItems(kind.id)
        return [String(kind.id), items] as const
      }),
    )
    kinds.value = loadedKinds
    itemsByKind.value = Object.fromEntries(entries)
    if (!loadedKinds.some((kind) => String(kind.id) === selectedKindId.value)) {
      selectedKindId.value = loadedKinds[0] ? String(loadedKinds[0].id) : ''
    }
  } catch (caught) {
    showApiError(caught, 'Не удалось загрузить справочники')
  } finally {
    loading.value = false
  }
}

onMounted(load)

function descendantIDs(rootID: number): Set<number> {
  const result = new Set<number>()
  const queue = [rootID]
  while (queue.length) {
    const current = queue.shift()
    if (current === undefined) continue
    for (const item of allItems.value) {
      if (item.parent_id !== current || result.has(item.id)) continue
      result.add(item.id)
      queue.push(item.id)
    }
  }
  return result
}

function selectKind(kind: DictionaryKind): void {
  selectedKindId.value = String(kind.id)
}

function kindItemCount(kind: DictionaryKind): number {
  return itemsByKind.value[String(kind.id)]?.length ?? 0
}

function optionLabel(id: number | null | undefined): string {
  if (!id) return ''
  const item = allItemsById.value.get(id)
  if (!item) return ''
  const kind = kinds.value.find((entry) => entry.id === item.kind_id)
  return kind ? `${kind.name}: ${item.label}` : item.label
}

function parentOf(item: DictionaryItem): DictionaryItem | undefined {
  return item.parent_id ? allItemsById.value.get(item.parent_id) : undefined
}

function openCreateKind(): void {
  editingKind.value = null
  kindForm.slug = ''
  kindForm.name = ''
  kindForm.description = ''
  kindForm.isActive = true
  showKindModal.value = true
}

function openEditKind(kind: DictionaryKind): void {
  editingKind.value = kind
  kindForm.slug = kind.slug
  kindForm.name = kind.name
  kindForm.description = kind.description
  kindForm.isActive = kind.is_active
  showKindModal.value = true
}

async function saveKind(): Promise<void> {
  const errors: string[] = []
  if (!kindForm.name.trim()) errors.push('Заполните поле «Название»')
  if (!editingKind.value) {
    const slug = kindForm.slug.trim()
    if (!slug) {
      errors.push('Заполните поле «Slug»')
    } else if (!/^[a-z][a-z0-9_]*$/.test(slug)) {
      errors.push('Slug может содержать латиницу, цифры и _')
    }
  }
  if (errors.length) {
    showErrors(errors)
    return
  }

  saving.value = true
  try {
    if (editingKind.value) {
      await dictionariesApi.updateKind(editingKind.value.id, {
        name: kindForm.name.trim(),
        description: kindForm.description.trim(),
        is_active: kindForm.isActive,
      })
    } else {
      const created = await dictionariesApi.createKind({
        slug: kindForm.slug.trim(),
        name: kindForm.name.trim(),
        description: kindForm.description.trim(),
      })
      selectedKindId.value = String(created.id)
    }
    showKindModal.value = false
    await load()
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось сохранить справочник'))
  } finally {
    saving.value = false
  }
}

function openCreateItem(parent?: DictionaryItem): void {
  editingItem.value = null
  const current = currentItems.value
  const maxSort = Math.max(-10, ...current.map((item) => item.sort_order))
  itemForm.label = ''
  itemForm.value = ''
  itemForm.parentKindId = parent
    ? String(parent.kind_id)
    : String(selectedKind.value?.id ?? '')
  itemForm.parentItemId = parent ? String(parent.id) : ''
  itemForm.sortOrder = maxSort + 10
  itemForm.isActive = true
  showItemModal.value = true
}

function openEditItem(item: DictionaryItem): void {
  editingItem.value = item
  const parent = parentOf(item)
  itemForm.label = item.label
  itemForm.value = item.value
  itemForm.parentKindId = parent ? String(parent.kind_id) : String(item.kind_id)
  itemForm.parentItemId = parent ? String(parent.id) : ''
  itemForm.sortOrder = item.sort_order
  itemForm.isActive = item.is_active
  showItemModal.value = true
}

function onParentKindChange(value: string | undefined): void {
  itemForm.parentKindId = value ?? ''
  itemForm.parentItemId = ''
}

async function saveItem(): Promise<void> {
  const errors: string[] = []
  if (!itemForm.label.trim()) errors.push('Заполните поле «Название»')
  if (!itemForm.value.trim()) errors.push('Заполните поле «Значение»')
  if (errors.length) {
    showErrors(errors)
    return
  }

  const payload = {
    label: itemForm.label.trim(),
    value: itemForm.value.trim(),
    parent_id: itemForm.parentItemId ? Number(itemForm.parentItemId) : null,
    sort_order: Number(itemForm.sortOrder) || 0,
    is_active: itemForm.isActive,
  }
  saving.value = true
  try {
    if (editingItem.value) {
      await dictionariesApi.updateItem(
        editingItem.value.kind_id,
        editingItem.value.id,
        payload,
      )
    } else {
      await dictionariesApi.createItem(Number(selectedKindId.value), payload)
    }
    showItemModal.value = false
    await load()
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось сохранить значение'))
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div>
    <PageHeader title="Справочники">
      <template #actions>
        <AppButton @click="openCreateKind">
          <template #icon><AppIcon name="plus" class="size-4" /></template>
          Добавить вид
        </AppButton>
      </template>
    </PageHeader>

    <div class="space-y-5">
      <div
        v-if="loading"
        class="rounded-2xl border border-slate-200 bg-white px-5 py-10 text-center text-sm text-slate-500"
      >
        Загрузка…
      </div>

      <AppEmptyState
        v-else-if="kinds.length === 0"
        title="Справочников пока нет"
      >
        <template #icon>
          <AppIcon name="catalog" class="size-6" />
        </template>
        <template #actions>
          <AppButton @click="openCreateKind">
            <template #icon><AppIcon name="plus" class="size-4" /></template>
            Добавить вид
          </AppButton>
        </template>
      </AppEmptyState>

      <div v-else class="grid gap-5 lg:grid-cols-[320px_1fr]">
        <AppCard>
          <div class="divide-y divide-slate-100">
            <button
              v-for="kind in kinds"
              :key="kind.id"
              type="button"
              class="flex w-full items-start justify-between gap-3 px-4 py-3 text-left transition hover:bg-slate-50"
              :class="String(kind.id) === selectedKindId ? 'bg-slate-50' : ''"
              @click="selectKind(kind)"
            >
              <span class="min-w-0">
                <span class="block truncate text-sm font-medium text-slate-900">
                  {{ kind.name }}
                </span>
                <span class="mt-0.5 block font-mono text-xs text-slate-400">
                  {{ kind.slug }}
                </span>
                <span class="mt-0.5 block text-xs text-slate-500">
                  Значений: {{ kindItemCount(kind) }}
                </span>
              </span>
              <AppBadge :tone="kind.is_active ? 'success' : 'neutral'" dot>
                {{ kind.is_active ? 'Активен' : 'Отключён' }}
              </AppBadge>
            </button>
          </div>
        </AppCard>

        <AppCard v-if="selectedKind">
          <div class="border-b border-slate-100 px-5 py-4">
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div class="min-w-0">
                <h2 class="text-base font-semibold text-slate-900">{{ selectedKind.name }}</h2>
                <p class="mt-0.5 font-mono text-xs text-slate-400">{{ selectedKind.slug }}</p>
                <p v-if="selectedKind.description" class="mt-2 text-xs text-slate-500">
                  {{ selectedKind.description }}
                </p>
              </div>
              <div class="flex flex-wrap items-center gap-2">
                <AppButton variant="secondary" size="sm" @click="openEditKind(selectedKind)">
                  Изменить
                </AppButton>
                <AppButton size="sm" @click="openCreateItem()">
                  <template #icon><AppIcon name="plus" class="size-4" /></template>
                  Значение
                </AppButton>
              </div>
            </div>
          </div>

          <div class="px-5 py-4">
            <div
              v-if="flatItems.length === 0"
              class="rounded-xl border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500"
            >
              Значений пока нет.
            </div>
            <div v-else class="space-y-2">
              <div
                v-for="entry in flatItems"
                :key="entry.item.id"
                class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 px-3 py-2.5"
                :class="!entry.item.is_active ? 'opacity-50' : ''"
                :style="{ marginLeft: `${entry.depth * 20}px` }"
              >
                <div class="min-w-0">
                  <p class="text-sm font-medium text-slate-900">{{ entry.item.label }}</p>
                  <p class="mt-0.5 font-mono text-xs text-slate-400">
                    {{ entry.item.value }}
                  </p>
                  <p
                    v-if="parentOf(entry.item) && parentOf(entry.item)?.kind_id !== entry.item.kind_id"
                    class="mt-0.5 text-xs text-slate-500"
                  >
                    Родитель: {{ optionLabel(entry.item.parent_id) }}
                  </p>
                </div>
                <div class="flex flex-wrap items-center justify-end gap-2">
                  <AppButton
                    size="sm"
                    variant="ghost"
                    @click="openCreateItem(entry.item)"
                  >
                    Дочернее
                  </AppButton>
                  <AppButton size="sm" variant="ghost" @click="openEditItem(entry.item)">
                    Изменить
                  </AppButton>
                </div>
              </div>
            </div>
          </div>
        </AppCard>
      </div>
    </div>

    <AppModal
      v-if="showKindModal"
      :title="editingKind ? 'Изменить вид справочника' : 'Новый вид справочника'"
      @close="showKindModal = false"
    >
      <div class="space-y-4">
        <div class="grid gap-4 sm:grid-cols-2">
          <AppInput v-model="kindForm.name" label="Название" required />
          <AppInput
            v-model="kindForm.slug"
            label="Slug"
            required
            :disabled="Boolean(editingKind)"
          />
        </div>
        <AppTextarea v-model="kindForm.description" label="Описание" :rows="2" />
        <AppCheckbox
          v-if="editingKind"
          v-model="kindForm.isActive"
          label="Активен"
        />
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showKindModal = false">Отмена</AppButton>
        <AppButton :loading="saving" @click="saveKind">Сохранить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showItemModal"
      :title="editingItem ? 'Изменить значение' : 'Новое значение'"
      @close="showItemModal = false"
    >
      <div class="space-y-4">
        <div class="grid gap-4 sm:grid-cols-2">
          <AppInput v-model="itemForm.label" label="Название" required />
          <AppInput v-model="itemForm.value" label="Значение" required />
        </div>
        <div class="grid gap-4 sm:grid-cols-2">
          <AppSelect
            :model-value="itemForm.parentKindId"
            label="Справочник родителя"
            :options="parentKindOptions"
            @update:model-value="onParentKindChange"
          />
          <AppSelect
            :model-value="itemForm.parentItemId"
            label="Родительское значение"
            :options="parentItemOptions"
            @update:model-value="(value) => itemForm.parentItemId = value ?? ''"
          />
        </div>
        <div class="grid gap-4 sm:grid-cols-2 sm:items-end">
          <AppInput v-model="itemForm.sortOrder" label="Порядок" type="number" />
          <div class="pb-2.5">
            <AppCheckbox v-model="itemForm.isActive" label="Активно" />
          </div>
        </div>
      </div>
      <template #footer>
        <AppButton variant="secondary" @click="showItemModal = false">Отмена</AppButton>
        <AppButton :loading="saving" @click="saveItem">Сохранить</AppButton>
      </template>
    </AppModal>
  </div>
</template>
