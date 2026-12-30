<script setup lang="ts">
definePage({
  name: 'public-order',
  props: true,
  meta: { layout: 'blank', title: 'Статус заказа' },
})

import { computed, onMounted, ref } from 'vue'
import { message } from 'antdv-next'

import { ordersApi } from '@/api/orders'
import DetailRow from '@/components/domain/DetailRow.vue'
import StatusBadge from '@/components/domain/StatusBadge.vue'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppBrand from '@/components/ui/AppBrand.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import {
  FULFILLMENT_LABELS,
  PAYMENT_STATUS_META,
  TASK_STATUS_META,
} from '@/constants/orders'
import type { PublicOrder } from '@/types'
import { errorText } from '@/utils/errors'
import { formatDate, formatDateTime, formatPrice } from '@/utils/format'

const props = defineProps<{ token: string }>()

const order = ref<PublicOrder | null>(null)
const loading = ref(true)
const paymentBalance = computed(() => {
  if (!order.value) return 0
  return (
    Math.round(
      (order.value.total_price - (order.value.paid_amount - order.value.refunded_amount)) * 100,
    ) / 100
  )
})
const paymentMethodLabels: Record<string, string> = {
  cash: 'Наличные',
  card: 'Карта',
  transfer: 'Перевод',
}

async function load(): Promise<void> {
  loading.value = true
  try {
    order.value = await ordersApi.publicGet(props.token)
  } catch (e) {
    message.error(errorText(e, 'Не удалось загрузить заказ'))
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div>
    <header class="border-b border-slate-200 bg-white">
      <div class="mx-auto flex max-w-3xl items-center justify-between gap-4 px-4 py-4 sm:px-6">
        <AppBrand />
        <AppBadge tone="neutral">Публичная ссылка</AppBadge>
      </div>
    </header>

    <main class="mx-auto w-full max-w-3xl px-4 py-8 sm:px-6 sm:py-12">
      <div class="mb-6">
        <p class="text-xs font-semibold uppercase tracking-wider text-brand-600">Заказ</p>
        <h1 class="mt-1 text-2xl font-semibold tracking-tight text-slate-900 sm:text-3xl">
          Статус заказа
        </h1>
      </div>

      <div v-if="loading" class="rounded-2xl border border-slate-200 bg-white px-5 py-12 text-center text-sm text-slate-500">
        Загрузка…
      </div>

      <div v-else-if="!order" class="rounded-2xl border border-red-200 bg-red-50 px-5 py-6 text-sm text-red-700">
        Заказ не найден
        <AppButton variant="secondary" class="mt-3" @click="load">Повторить</AppButton>
      </div>

      <template v-else>
        <AppCard>
          <div class="border-b border-slate-100 px-5 py-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div class="flex items-center gap-2">
                <StatusBadge :status="order.status" />
                <AppBadge :tone="PAYMENT_STATUS_META[order.payment_status].tone">
                  {{ PAYMENT_STATUS_META[order.payment_status].label }}
                </AppBadge>
              </div>
              <span class="font-mono text-xs text-slate-400">{{ order.id.slice(0, 8) }}</span>
            </div>
          </div>

          <div class="divide-y divide-slate-100 px-5">
            <div
              v-for="item in order.items"
              :key="item.id"
              class="flex items-start justify-between gap-4 py-3.5"
            >
              <div class="min-w-0">
                <p class="text-sm font-medium text-slate-900">{{ item.service_name }}</p>
                <p v-if="item.options.length" class="mt-0.5 text-xs text-slate-500">
                  {{ item.options.map((option) => option.value_label ?? option.value).join(' · ') }}
                </p>
                <p class="mt-1 text-xs text-slate-500">
                  {{ item.quantity }} × {{ formatPrice(item.unit_price, order.currency) }}
                </p>
              </div>
              <span class="text-sm font-semibold tabular-nums text-slate-900">
                {{ formatPrice(item.total_price, order.currency) }}
              </span>
            </div>
          </div>

          <div v-if="order.tasks?.length" class="border-t border-slate-100 px-5 py-3">
            <h2 class="mb-2 text-xs font-semibold uppercase tracking-wider text-slate-400">Задачи</h2>
            <div class="divide-y divide-slate-100">
              <div
                v-for="task in order.tasks"
                :key="task.id"
                class="flex items-start justify-between gap-4 py-3"
              >
                <div class="min-w-0">
                  <p class="text-sm font-medium text-slate-900">{{ task.task_type_name }}</p>
                  <p v-if="task.service_names.length" class="mt-0.5 text-xs text-slate-500">
                    {{ task.service_names.join(', ') }}
                  </p>
                  <p v-if="task.equipment_names.length" class="mt-0.5 text-xs text-slate-500">
                    Оборудование: {{ task.equipment_names.join(', ') }}
                  </p>
                  <AppBadge
                    class="mt-1.5"
                    :tone="TASK_STATUS_META[task.status].tone"
                  >
                    {{ TASK_STATUS_META[task.status].label }}
                  </AppBadge>
                </div>
                <span class="text-sm font-semibold tabular-nums text-slate-900">
                  {{ formatPrice(task.total_price, order.currency) }}
                </span>
              </div>
            </div>
          </div>

          <div class="flex items-center justify-between border-t border-slate-100 bg-slate-50/60 px-5 py-3.5">
            <span class="text-sm text-slate-500">Итого</span>
            <span class="text-lg font-semibold tabular-nums text-slate-900">
              {{ formatPrice(order.total_price, order.currency) }}
            </span>
          </div>
          <div
            v-if="order.paid_amount || order.refunded_amount || paymentBalance"
            class="divide-y divide-slate-100 border-t border-slate-100 px-5 text-sm"
          >
            <div class="flex items-center justify-between py-2.5">
              <span class="text-slate-500">Оплачено</span>
              <span class="tabular-nums text-slate-900">
                {{ formatPrice(order.paid_amount, order.currency) }}
              </span>
            </div>
            <div class="flex items-center justify-between py-2.5">
              <span class="text-slate-500">
                {{ paymentBalance > 0 ? 'Остаток' : paymentBalance < 0 ? 'К возврату' : 'Оплачено полностью' }}
              </span>
              <span
                v-if="paymentBalance !== 0"
                class="font-semibold tabular-nums"
                :class="paymentBalance > 0 ? 'text-amber-700' : 'text-emerald-700'"
              >
                {{ formatPrice(Math.abs(paymentBalance), order.currency) }}
              </span>
            </div>
          </div>
        </AppCard>

        <AppCard class="mt-4">
          <dl class="divide-y divide-slate-100 px-5">
            <DetailRow label="Телефон менеджера">{{ order.manager_phone || '—' }}</DetailRow>
            <DetailRow label="Получение">{{ FULFILLMENT_LABELS[order.fulfillment_type] }}</DetailRow>
            <DetailRow label="Адрес">{{ order.address || '—' }}</DetailRow>
            <DetailRow label="Дата и время выполнения">{{ formatDateTime(order.due_date) }}</DetailRow>
            <DetailRow label="Стоимость">{{ formatPrice(order.total_price, order.currency) }}</DetailRow>
            <DetailRow label="Оплата">{{ PAYMENT_STATUS_META[order.payment_status].label }}</DetailRow>
          </dl>
        </AppCard>

        <AppCard v-if="order.payments?.length" class="mt-4">
          <div class="border-b border-slate-100 px-5 py-4">
            <h2 class="text-sm font-semibold text-slate-900">Платежи</h2>
          </div>
          <div class="divide-y divide-slate-100 px-5">
            <div
              v-for="item in order.payments"
              :key="item.id"
              class="flex items-start justify-between gap-4 py-3"
            >
              <div class="min-w-0">
                <p class="text-sm font-medium text-slate-900">
                  {{ item.kind === 'payment' ? 'Платёж' : 'Возврат' }}
                </p>
                <p class="mt-0.5 text-xs text-slate-500">
                  {{ paymentMethodLabels[item.method] ?? item.method }} ·
                  {{ formatDateTime(item.created_at) }}
                </p>
                <p v-if="item.comment" class="mt-0.5 text-xs text-slate-600">
                  {{ item.comment }}
                </p>
              </div>
              <span class="text-sm font-semibold tabular-nums text-slate-900">
                {{ formatPrice(item.amount, order.currency) }}
              </span>
            </div>
          </div>
        </AppCard>

        <AppCard class="mt-4">
          <div class="border-b border-slate-100 px-5 py-4">
            <h2 class="text-sm font-semibold text-slate-900">История</h2>
          </div>
          <ol class="space-y-3 px-5 py-4">
            <li v-for="entry in order.status_history" :key="entry.id" class="flex gap-3">
              <div class="flex flex-col items-center">
                <StatusBadge :status="entry.status" />
                <span class="mt-1 h-full w-px bg-slate-200" />
              </div>
              <div class="min-w-0 pb-2">
                <p class="text-sm text-slate-700">{{ entry.comment }}</p>
                <p class="mt-0.5 text-xs text-slate-400">{{ formatDate(entry.created_at) }}</p>
              </div>
            </li>
          </ol>
        </AppCard>

      </template>
    </main>
  </div>
</template>
