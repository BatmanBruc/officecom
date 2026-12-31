<script setup lang="ts">
import { computed } from 'vue'

import AppBadge from '@/components/ui/AppBadge.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import StatusBadge from '@/components/domain/StatusBadge.vue'
import {
  FULFILLMENT_LABELS,
  ORDER_STATUS_META,
  PAYMENT_STATUS_META,
  TASK_STATUS_META,
  orderStatusDisplay,
} from '@/constants/orders'
import type {
  Order,
  OrderItem,
  OrderProduct,
  OrderTask,
  TaskProductItem,
  TaskStatus,
} from '@/types'
import type { BadgeTone } from '@/types/ui'
import { formatDate, formatPersonName, formatPrice } from '@/utils/format'

const props = withDefaults(
  defineProps<{
    order: Order
    compact?: boolean
    showHeader?: boolean
    statusInteractive?: boolean
  }>(),
  {
    compact: false,
    showHeader: true,
    statusInteractive: false,
  },
)

const emit = defineEmits<{
  'status-click': []
}>()

interface SketchTaskRow {
  id: string
  title: string
  serviceNames: string[]
  equipmentNames: string[]
  description: string
  engineerName: string
  price: number
  status?: TaskStatus
  statusLabel?: string
  statusTone?: BadgeTone
  completed: boolean
  closed: boolean
  task: OrderTask
}

interface SketchItemRow {
  id: string
  serviceName: string
  optionText: string
  engineerName: string
  price: number
  completed: boolean
  item: OrderItem
}

interface SketchProductRow {
  id: string
  key: string
  name: string
  quantity: number
  unit: string
  unitPrice?: number
  totalPrice?: number
  source: 'order' | 'task'
  hidePrice?: boolean
  task?: OrderTask
}

const tasks = computed(() => props.order.tasks ?? [])
const items = computed(() => props.order.items ?? [])
const products = computed(() => props.order.products ?? [])

const progressTotal = computed(() =>
  tasks.value.length > 0 ? tasks.value.length : items.value.length,
)
const progressDone = computed(() => {
  if (tasks.value.length > 0) {
    // Возвращённая задача больше не считается выполненной: прогресс уменьшается.
    return tasks.value.filter((task) => task.status === 'done').length
  }
  return items.value.filter((item) => Boolean(item.completed_at)).length
})
const progressRefused = computed(() => {
  if (tasks.value.length === 0) return 0
  return tasks.value.filter((task) => task.status === 'refused').length
})
const progressReturned = computed(() => {
  if (tasks.value.length === 0) return 0
  return tasks.value.filter((task) => task.status === 'returned').length
})
const progressDonePercent = computed(() => {
  if (!progressTotal.value) return 0
  return (progressDone.value / progressTotal.value) * 100
})
const progressRefusedPercent = computed(() => {
  if (!progressTotal.value) return 0
  return (progressRefused.value / progressTotal.value) * 100
})
const progressReturnedPercent = computed(() => {
  if (!progressTotal.value) return 0
  return (progressReturned.value / progressTotal.value) * 100
})

const clientName = computed(
  () =>
    (props.order.client ? formatPersonName(props.order.client) : '') ||
    props.order.contact_name ||
    'Не указан',
)

const taskRows = computed<SketchTaskRow[]>(() =>
  tasks.value.map((task) => {
    const taskServices = task.services ?? []
    const taskEquipment = task.equipment ?? []
    const serviceTotal = taskServices.reduce(
      (sum, service) => sum + (service.total_price ?? 0),
      0,
    )
    return {
      id: task.id,
      title: task.task_type_name || 'Задача',
      serviceNames: taskServices
        .map((service) => service.service_name)
        .filter(Boolean),
      equipmentNames: taskEquipment
        .map((equipment) => equipment.equipment_name || equipment.equipment_barcode)
        .filter(Boolean),
      description: task.client_comment ?? '',
      engineerName: task.engineer
        ? formatPersonName(task.engineer)
        : 'Не назначен',
      price: serviceTotal,
      status: task.status,
      statusLabel: TASK_STATUS_META[task.status].label,
      statusTone: TASK_STATUS_META[task.status].tone,
      completed: task.status === 'done',
      closed: task.status === 'returned' || task.status === 'refused',
      task,
    }
  }),
)

const itemRows = computed<SketchItemRow[]>(() =>
  items.value.map((item) => {
    const optionText = (item.options ?? [])
      .map((option) => `${option.label}: ${option.value_label ?? option.value}`)
      .join(' · ')
    const engineerName = props.order.engineer
      ? formatPersonName(props.order.engineer)
      : 'Не назначен'
    return {
      id: item.id,
      serviceName: item.service_name,
      optionText,
      engineerName,
      price: item.total_price,
      completed: Boolean(item.completed_at),
      item,
    }
  }),
)

const productRows = computed<SketchProductRow[]>(() => {
  const rows: SketchProductRow[] = products.value.map((product: OrderProduct) => ({
    id: product.id,
    key: `order-${product.id}`,
    name: product.product_name,
    quantity: product.quantity,
    unit: product.unit || product.product?.unit || 'шт',
    unitPrice: product.unit_price,
    totalPrice: product.total_price,
    source: 'order',
    hidePrice: product.product?.product_type?.code === 'toner',
  }))
  for (const task of tasks.value) {
    for (const product of task.products ?? []) {
      const item = product as TaskProductItem
      rows.push({
        id: String(item.id),
        key: `task-${item.id}`,
        name: item.product_name,
        quantity: item.quantity,
        unit: item.unit || 'шт',
        unitPrice: item.unit_price,
        totalPrice: item.total_price,
        source: 'task',
        hidePrice: item.product_type?.code === 'toner',
        task,
      })
    }
  }
  return rows
})

const paymentMeta = computed(() => PAYMENT_STATUS_META[props.order.payment_status])
const statusDisplay = computed(() => orderStatusDisplay(props.order))
const priceLabel = computed(() =>
  props.order.status === 'ready' || props.order.status === 'completed'
    ? 'Итоговая сумма'
    : 'Начальная цена',
)
const orderNumber = computed(
  () => props.order.number || props.order.external_id || props.order.id.slice(0, 8),
)
const listTitle = computed(() => {
  if (tasks.value.length > 0) return 'Задачи'
  if (itemRows.value.length > 0) return 'Услуги'
  return 'Задачи'
})
const pad = computed(() => (props.compact ? 'p-4' : 'p-5'))
const labelClass =
  'text-[10px] font-semibold uppercase tracking-[0.12em] text-slate-400'
</script>

<template>
  <article class="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-card">
    <div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100" :class="pad">
      <div v-if="showHeader" class="min-w-0">
        <p :class="labelClass">Заказ</p>
        <p class="mt-0.5 truncate font-mono text-sm font-semibold text-slate-900">
          #{{ orderNumber }}
        </p>
        <p class="mt-0.5 text-xs text-slate-400">{{ formatDate(order.created_at) }}</p>
      </div>
      <div class="ml-auto flex shrink-0 items-center gap-2">
        <button
          v-if="statusInteractive"
          type="button"
          class="rounded-full transition hover:ring-2 hover:ring-brand-200 focus:outline-none focus-visible:ring-2 focus-visible:ring-brand-400"
          aria-label="Изменить статус"
          @click="emit('status-click')"
        >
          <StatusBadge :status="order.status" />
        </button>
        <AppBadge v-else :tone="statusDisplay.tone" dot>
          {{ ORDER_STATUS_META[order.status].code }} · {{ statusDisplay.label }}
        </AppBadge>
      </div>
    </div>

    <div v-if="progressTotal" class="flex items-center gap-3 border-b border-slate-100" :class="pad">
      <div
        class="flex h-2 min-w-0 flex-1 overflow-hidden rounded-full bg-slate-200"
        role="progressbar"
        :aria-valuemin="0"
        :aria-valuemax="progressTotal"
        :aria-valuenow="progressDone"
      >
        <div
          v-if="progressDonePercent > 0"
          class="h-full bg-emerald-500 transition-all"
          :style="{ width: `${progressDonePercent}%` }"
        />
        <div
          v-if="progressRefusedPercent > 0"
          class="h-full bg-rose-500 transition-all"
          :style="{ width: `${progressRefusedPercent}%` }"
        />
        <div
          v-if="progressReturnedPercent > 0"
          class="h-full bg-amber-400 transition-all"
          :style="{ width: `${progressReturnedPercent}%` }"
        />
      </div>
      <span class="shrink-0 text-sm font-semibold tabular-nums text-slate-600">
        {{ progressDone }}/{{ progressTotal }}
      </span>
      <span
        v-if="progressReturned > 0"
        class="shrink-0 text-xs font-medium text-amber-600"
      >
        возврат {{ progressReturned }}
      </span>
    </div>

    <div
      class="grid"
      :class="compact ? 'grid-cols-1' : 'lg:grid-cols-[minmax(260px,1fr)_1.5fr]'"
    >
      <div
        class="min-w-0 flex h-full flex-col border-b border-slate-100 lg:border-b-0 lg:border-r"
        :class="pad"
      >
        <div class="space-y-4">
          <section>
            <p :class="labelClass">Клиент</p>
            <p class="mt-1 truncate text-sm font-medium text-slate-900">{{ clientName }}</p>
            <p
              v-if="order.client?.client_type === 'organization' && order.client?.inn"
              class="mt-0.5 text-xs text-slate-500"
            >
              ИНН {{ order.client.inn }}
            </p>
          </section>

          <section>
            <p :class="labelClass">Контактные данные</p>
            <p class="mt-1 text-sm text-slate-700">{{ order.contact_name || '—' }}</p>
            <p class="mt-0.5 text-sm text-slate-500">{{ order.contact_phone || '—' }}</p>
          </section>

          <section>
            <p :class="labelClass">Выезд? — Адрес</p>
            <p class="mt-1 text-sm text-slate-700">
              {{ FULFILLMENT_LABELS[order.fulfillment_type] }}
            </p>
            <p v-if="order.address" class="mt-0.5 text-sm text-slate-500">
              {{ order.address }}
            </p>
          </section>
        </div>

        <slot name="left-additional" />

        <div class="mt-6 border-t border-slate-100 pt-4">
          <p :class="labelClass">{{ priceLabel }}</p>
          <p class="mt-1 text-2xl font-semibold tracking-tight tabular-nums text-slate-900">
            {{ formatPrice(order.total_price, order.currency) }}
          </p>
          <AppBadge class="mt-2" :tone="paymentMeta.tone">
            {{ paymentMeta.label }}
          </AppBadge>
          <slot name="left-footer" />
        </div>
      </div>

      <div class="min-w-0 space-y-5" :class="pad">
        <section>
          <div class="flex flex-wrap items-center justify-between gap-3">
            <h2 class="text-sm font-semibold text-slate-900">{{ listTitle }}</h2>
            <div class="flex flex-wrap items-center gap-2">
              <slot name="tasks-actions" />
            </div>
          </div>

          <div v-if="taskRows.length" class="mt-3 space-y-2">
            <div
              v-for="row in taskRows"
              :key="row.id"
              class="rounded-xl border border-slate-200 bg-slate-50/40 p-3"
            >
              <div class="flex items-start justify-between gap-3">
                <div class="min-w-0">
                  <div class="flex min-w-0 items-center gap-2">
                    <p class="min-w-0 truncate text-sm font-medium text-slate-900">{{ row.title }}</p>
                    <AppIcon
                      v-if="row.completed"
                      name="check"
                      class="size-4 shrink-0 text-emerald-600"
                    />
                    <AppIcon
                      v-else-if="row.closed"
                      name="close"
                      class="size-4 shrink-0 text-rose-500"
                    />
                  </div>
                  <dl class="mt-1.5 grid gap-x-3 gap-y-0.5 text-xs text-slate-500 sm:grid-cols-2">
                    <div class="min-w-0">
                      <dt class="inline text-slate-400">Услуги: </dt>
                      <dd class="inline">{{ row.serviceNames.join(', ') || '—' }}</dd>
                    </div>
                    <div class="min-w-0">
                      <dt class="inline text-slate-400">Оборудование: </dt>
                      <dd class="inline">{{ row.equipmentNames.join(', ') || '—' }}</dd>
                    </div>
                    <div class="min-w-0">
                      <dt class="inline text-slate-400">Инженер: </dt>
                      <dd class="inline">{{ row.engineerName }}</dd>
                    </div>
                  </dl>
                  <p
                    v-if="row.description"
                    class="mt-2 line-clamp-2 whitespace-pre-line text-xs text-slate-600"
                  >
                    Описание: {{ row.description }}
                  </p>
                </div>
                <div class="shrink-0 text-right">
                  <p class="text-[10px] uppercase tracking-wide text-slate-400">Цена услуг</p>
                  <p class="text-sm font-semibold tabular-nums text-slate-900">
                    {{ formatPrice(row.price, order.currency) }}
                  </p>
                  <AppBadge v-if="row.statusLabel" class="mt-1" :tone="row.statusTone">
                    {{ row.statusLabel }}
                  </AppBadge>
                </div>
              </div>
              <div v-if="$slots['task-actions']" class="mt-2 flex flex-wrap justify-end gap-2">
                <slot name="task-actions" :task="row.task" />
              </div>
            </div>
          </div>
          <p
            v-if="!taskRows.length && !itemRows.length"
            class="mt-2 text-sm text-slate-400"
          >
            Задач пока нет
          </p>

          <div v-if="itemRows.length" class="mt-4 space-y-2">
            <p v-if="taskRows.length" :class="labelClass">Услуги</p>
            <div
              v-for="row in itemRows"
              :key="row.id"
              class="rounded-xl border border-slate-200 bg-slate-50/40 p-3"
            >
              <div class="flex items-start justify-between gap-3">
                <div class="min-w-0">
                  <div class="flex min-w-0 items-center gap-2">
                    <p class="min-w-0 truncate text-sm font-medium text-slate-900">{{ row.serviceName }}</p>
                    <AppIcon
                      v-if="row.completed"
                      name="check"
                      class="size-4 shrink-0 text-emerald-600"
                    />
                  </div>
                  <p v-if="row.optionText" class="mt-1 text-xs text-slate-500">
                    {{ row.optionText }}
                  </p>
                  <p class="mt-1 text-xs text-slate-400">Инженер: {{ row.engineerName }}</p>
                </div>
                <div class="shrink-0 text-right">
                  <p class="text-sm font-semibold tabular-nums text-slate-900">
                    {{ formatPrice(row.price, order.currency) }}
                  </p>
                  <AppBadge v-if="row.completed" class="mt-1" tone="success">
                    Выполнено
                  </AppBadge>
                </div>
              </div>
              <div v-if="$slots['items-actions']" class="mt-2 flex flex-wrap justify-end gap-2">
                <slot name="items-actions" :item="row.item" />
              </div>
            </div>
          </div>
        </section>

        <section>
          <div class="flex flex-wrap items-center justify-between gap-3">
            <h2 class="text-sm font-semibold text-slate-900">Товары</h2>
            <div class="flex flex-wrap items-center gap-2">
              <slot name="products-actions" />
            </div>
          </div>
          <div v-if="productRows.length" class="mt-2 divide-y divide-slate-100">
            <div
              v-for="product in productRows"
              :key="product.key"
              class="flex items-center justify-between gap-3 py-2.5"
            >
              <div class="min-w-0">
                <p class="truncate text-sm text-slate-900">{{ product.name }}</p>
                <p class="text-xs text-slate-400">
                  {{ product.quantity }} {{ product.unit }}
                  <span v-if="product.source === 'task'"> · из задачи</span>
                </p>
              </div>
              <div class="flex shrink-0 items-center gap-2">
                <span class="text-sm font-semibold tabular-nums text-slate-900">
                  <template v-if="!product.hidePrice">
                    {{ formatPrice(product.totalPrice ?? 0, order.currency) }}
                  </template>
                </span>
                <slot name="product-actions" :product="product" />
              </div>
            </div>
          </div>
          <p v-else class="mt-2 text-sm text-slate-400">Товаров нет</p>
        </section>
      </div>
    </div>

    <div v-if="$slots['footer']" class="border-t border-slate-100 bg-slate-50/60" :class="pad">
      <slot name="footer" />
    </div>
  </article>
</template>
