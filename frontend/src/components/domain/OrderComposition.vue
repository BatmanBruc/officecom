<script setup lang="ts">
import { computed } from 'vue'

import AppBadge from '@/components/ui/AppBadge.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import type { TaskStatus } from '@/types'
import type { BadgeTone } from '@/types/ui'
import { formatPrice } from '@/utils/format'

export interface OrderCompositionEquipment {
  id?: number
  name: string
}

export interface OrderCompositionTask {
  key: string
  title: string
  subtitle?: string
  price?: number
  products?: string[]
  equipment: OrderCompositionEquipment[]
  statusLabel?: string
  statusTone?: BadgeTone
  status?: TaskStatus
}

const props = withDefaults(
  defineProps<{
    items: OrderCompositionTask[]
    count?: number
    currency?: string
    canAdd?: boolean
    addLabel?: string
    emptyText?: string
    editable?: boolean
    removable?: boolean
  }>(),
  {
    count: undefined,
    currency: 'RUB',
    canAdd: false,
    addLabel: 'Добавить задачу',
    emptyText: 'В заказе пока нет задач',
    editable: false,
    removable: false,
  },
)

const emit = defineEmits<{
  add: []
  edit: [key: string]
  remove: [key: string]
  openEquipment: [id: number]
}>()

const positionCount = computed(() => props.count ?? props.items.length)
const equipment = computed(() => {
  const seen = new Set<string>()
  const result: OrderCompositionEquipment[] = []
  for (const item of props.items) {
    for (const entry of item.equipment) {
      const key = entry.id ? `id-${entry.id}` : `name-${entry.name}`
      if (seen.has(key)) continue
      seen.add(key)
      result.push(entry)
    }
  }
  return result
})

function openEquipment(id?: number): void {
  if (id) emit('openEquipment', id)
}
</script>

<template>
  <section class="space-y-3 border-b border-slate-100 pb-5">
    <div class="flex items-start justify-between gap-3">
      <h2 class="text-base font-semibold text-slate-900">Состав заказа</h2>
      <a-tag :color="positionCount ? 'green' : 'default'">{{ positionCount }} поз.</a-tag>
    </div>

    <div v-if="items.length || $slots.default" class="space-y-3">
      <div
        v-for="item in items"
        :key="item.key"
        class="flex items-start justify-between gap-4 rounded-xl border border-blue-100 bg-blue-50/30 p-3.5"
      >
        <div class="min-w-0">
          <div class="flex items-center gap-2">
            <p class="text-sm font-medium text-slate-900">{{ item.title }}</p>
            <AppIcon
              v-if="item.status === 'done'"
              name="check"
              class="size-4 shrink-0 text-emerald-600"
            />
            <AppIcon
              v-else-if="item.status === 'refused' || item.status === 'returned'"
              name="close"
              class="size-4 shrink-0 text-rose-500"
            />
          </div>
          <p v-if="item.products?.length" class="mt-1 text-xs text-slate-500">
            Товары: {{ item.products.join(', ') }}
          </p>
          <p class="mt-1 text-xs text-slate-500">{{ item.subtitle || 'Задача по оборудованию клиента' }}</p>
          <AppBadge v-if="item.statusLabel" class="mt-2" :tone="item.statusTone">
            {{ item.statusLabel }}
          </AppBadge>
        </div>
        <div class="flex shrink-0 items-center gap-2">
          <a-button v-if="editable" type="link" size="small" @click="emit('edit', item.key)">
            Изменить
          </a-button>
          <span v-if="item.price !== undefined" class="text-sm font-semibold tabular-nums text-slate-900">
            {{ formatPrice(item.price, currency) }}
          </span>
          <a-button
            v-if="removable"
            type="text"
            danger
            shape="circle"
            size="small"
            @click="emit('remove', item.key)"
          >
            <template #icon><AppIcon name="close" class="size-4" /></template>
          </a-button>
        </div>
      </div>

      <slot />
    </div>

    <div v-else class="rounded-2xl border border-dashed border-slate-300 px-5 py-10 text-center">
      <p class="text-sm font-medium text-slate-700">{{ emptyText }}</p>
      <p class="mt-1 text-xs text-slate-500">Добавьте задачу по картриджу или оборудованию клиента.</p>
    </div>

    <div v-if="canAdd" class="flex justify-end">
      <a-button @click="emit('add')">
        <template #icon><AppIcon name="plus" class="size-4" /></template>
        {{ addLabel }}
      </a-button>
    </div>
  </section>

  <section v-if="equipment.length" class="space-y-3 border-b border-slate-100 pb-5">
    <div class="flex items-start justify-between gap-3">
      <h2 class="text-base font-semibold text-slate-900">Оборудование из задач</h2>
      <a-tag>{{ equipment.length }}</a-tag>
    </div>
    <a-space wrap>
      <a-tag
        v-for="entry in equipment"
        :key="entry.id ? `id-${entry.id}` : `name-${entry.name}`"
        color="blue"
        :class="entry.id ? 'cursor-pointer' : ''"
        @click="openEquipment(entry.id)"
      >
        {{ entry.name }}
      </a-tag>
    </a-space>
  </section>
</template>
