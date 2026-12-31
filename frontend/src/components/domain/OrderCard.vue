<script setup lang="ts">
import { computed } from 'vue'

import AppCard from '@/components/ui/AppCard.vue'
import AppBadge from '@/components/ui/AppBadge.vue'
import { orderStatusDisplay, PAYMENT_STATUS_META } from '@/constants/orders'
import type { Order, OrderStatus } from '@/types'
import { formatDate, formatPersonName } from '@/utils/format'

const props = defineProps<{
  order: Order
}>()

const emit = defineEmits<{
  open: []
}>()

type AntBadgeStatus = 'success' | 'processing' | 'default' | 'error' | 'warning'

const statusDisplay = computed(() => orderStatusDisplay(props.order))

function antStatus(status: OrderStatus): AntBadgeStatus {
  switch (status) {
    case 'new':
      return 'processing'
    case 'formed':
      return 'processing'
    case 'ready':
      return 'warning'
    case 'completed':
      // Полный возврат показываем нейтрально, а не как успешное завершение.
      return statusDisplay.value.isReturn ? 'default' : 'success'
    default:
      return 'default'
  }
}
</script>

<template>
  <AppCard
    class="min-w-0 cursor-pointer overflow-hidden transition hover:border-brand-300 hover:shadow-card"
    role="button"
    tabindex="0"
    @click="emit('open')"
    @keydown.enter.prevent="emit('open')"
    @keydown.space.prevent="emit('open')"
  >
    <div class="min-w-0 p-5">
      <div class="flex items-start justify-between gap-3 mb-4 border-b border-gray-100 pb-3">
        <div class="min-w-0">
          <div class="truncate font-mono text-sm font-semibold text-slate-900">
            #{{ order.number || order.external_id || order.id.slice(0, 8) }}
          </div>
          <div class="mt-0.5 text-xs text-slate-400">{{ formatDate(order.created_at) }}</div>
        </div>
        <div class="min-w-0">
          <a-badge
            :status="antStatus(order.status)"
            :text="statusDisplay.label"
            class="shrink-0 whitespace-nowrap"
          />
          <div
            v-if="order.payment_status === 'partially_paid'"
            class="mt-2 flex justify-end"
          >
            <AppBadge tone="warning">
              {{ PAYMENT_STATUS_META.partially_paid.label }}
            </AppBadge>
          </div>
          <div v-if="order.master" class="mt-1 truncate text-xs text-slate-500 text-right">
            Мастер: {{ order.master }}
          </div>
        </div>
      </div>

      <p class="mt-4 min-w-0 truncate text-sm font-medium text-slate-800">
        {{ order.client ? formatPersonName(order.client) : order.contact_name || '—' }}
      </p>

      <div class="mt-4 space-y-4">
        <div
          v-for="item in order.equipment"
          :key="item.id"
          class="min-w-0"
        >
          <p class="break-words text-sm font-medium text-slate-900">{{ item.name }}</p>
          <div class="mt-1 grid min-w-0 grid-cols-2 gap-2 text-xs text-slate-500">
            <div class="truncate">{{ item.model || '—' }}</div>
            <div class="truncate">{{ item.serial_number || '—' }}</div>
          </div>
        </div>

        <p v-if="!order.equipment?.length" class="text-sm text-slate-400">
          Оборудование не указано
        </p>
      </div>
    </div>
  </AppCard>
</template>
