<script setup lang="ts">
definePage({
  name: 'orders',
  meta: { layout: 'app', requiresAuth: true, title: 'Заказы' },
})

import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { message } from 'antdv-next'
import { useRouter } from 'vue-router'

import { ordersApi } from '@/api/orders'
import { clientEquipmentApi } from '@/api/clientEquipment'
import { tasksApi } from '@/api/tasks'
import { useAutoRefresh } from '@/composables/autoRefresh'
import { useBarcodeContext } from '@/composables/barcodeContext'
import OrderCard from '@/components/domain/OrderCard.vue'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { ORDER_STATUS_FILTERS } from '@/constants/orders'
import { useAuthStore } from '@/stores/auth'
import type { Order, OrderStatus, OrderTask } from '@/types'
import { errorText } from '@/utils/errors'
import { formatDate, formatDateTime, formatPrice } from '@/utils/format'

const auth = useAuthStore()
const router = useRouter()
const canManageOrders = computed(() => auth.role === 'manager' || auth.role === 'admin')
const isEngineer = computed(() => auth.role === 'engineer')
const isClient = computed(() => auth.role === 'client')

const activeStatus = ref<OrderStatus | 'all'>('all')
const search = ref('')
const dateFrom = ref('')
const dateTo = ref('')
const orders = ref<Order[]>([])
const exportingOrders = ref(false)
const total = ref(0)
const page = ref(1)
const limit = 20
const loading = ref(false)
const loadingMore = ref(false)
const hasMore = ref(true)
const loadMoreSentinel = ref<HTMLElement | null>(null)
let loadVersion = 0
let pageObserver: IntersectionObserver | undefined

const statusOptions = ORDER_STATUS_FILTERS

const pageTitle = computed(() => {
  if (isClient.value) return 'Мои заказы'
  if (isEngineer.value) return 'Задачи'
  return 'Все заказы'
})

async function load(options: { reset?: boolean; silent?: boolean } = {}): Promise<void> {
  const reset = options.reset ?? true
  const version = ++loadVersion
  if (reset) {
    page.value = 1
    hasMore.value = true
  } else {
    loadingMore.value = true
  }
  if (!options.silent && reset) loading.value = true
  let succeeded = false
  try {
    const data = await ordersApi.list({
      page: page.value,
      limit,
      ...(activeStatus.value !== 'all' ? { status: activeStatus.value } : {}),
      ...(search.value.trim() ? { search: search.value.trim() } : {}),
      ...(dateFrom.value ? { date_from: dateFrom.value } : {}),
      ...(dateTo.value ? { date_to: dateTo.value } : {}),
    })
    if (version !== loadVersion) return

    orders.value = reset ? data.items : [...orders.value, ...data.items]
    total.value = data.total
    hasMore.value = orders.value.length < data.total
    succeeded = true
  } catch (e) {
    if (version !== loadVersion) return
    if (!reset) page.value = Math.max(1, page.value - 1)
    message.error(errorText(e, 'Не удалось загрузить заказы'))
  } finally {
    if (version === loadVersion) {
      loading.value = false
      loadingMore.value = false
      if (succeeded) void loadNextIfNeeded()
    }
  }
}

async function exportOrders(): Promise<void> {
  if (exportingOrders.value) return
  exportingOrders.value = true
  try {
    const blob = await ordersApi.exportJson({
      ...(activeStatus.value !== 'all' ? { status: activeStatus.value } : {}),
      ...(search.value.trim() ? { search: search.value.trim() } : {}),
      ...(dateFrom.value ? { date_from: dateFrom.value } : {}),
      ...(dateTo.value ? { date_to: dateTo.value } : {}),
    })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `orders-${new Date().toISOString().slice(0, 10)}.json`
    document.body.appendChild(link)
    link.click()
    link.remove()
    URL.revokeObjectURL(url)
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось выгрузить заказы'))
  } finally {
    exportingOrders.value = false
  }
}

function loadMore(): void {
  if (loading.value || loadingMore.value || !hasMore.value) return
  page.value += 1
  void load({ reset: false, silent: true })
}

async function loadNextIfNeeded(): Promise<void> {
  await nextTick()
  const element = loadMoreSentinel.value
  if (
    element &&
    hasMore.value &&
    element.getBoundingClientRect().top < window.innerHeight + 300
  ) {
    loadMore()
  }
}

onMounted(() => {
  void load()

  if (loadMoreSentinel.value && typeof IntersectionObserver !== 'undefined') {
    pageObserver = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          loadMore()
        }
      },
      { rootMargin: '300px' },
    )
    pageObserver.observe(loadMoreSentinel.value)
  }
})

useAutoRefresh(() => load({ reset: true, silent: true }), {
  interval: 3000,
  enabled: () => page.value === 1 && !loading.value && !loadingMore.value,
})

watch(activeStatus, () => {
  void load()
})

let searchTimer: ReturnType<typeof setTimeout> | undefined
watch(search, () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    void load()
  }, 300)
})

watch(
  [dateFrom, dateTo],
  () => {
    void load()
  },
)

onBeforeUnmount(() => {
  if (searchTimer) clearTimeout(searchTimer)
  pageObserver?.disconnect()
})

function openOrder(order: Order): void {
  if (order.status === 'new' && canManageOrders.value) {
    void router.push({ name: 'order-new', query: { draft: order.id } })
    return
  }
  void router.push(`/orders/${order.id}`)
}

async function openLatestOrderForEquipment(code: string): Promise<void> {
  try {
    const codes = new Set<string>([code])
    try {
      const links = await clientEquipmentApi.list({ search: code, limit: 10 })
      for (const link of links.items) {
        if (link.barcode === code || link.equipment?.barcode === code) {
          if (link.barcode) codes.add(link.barcode)
          if (link.equipment?.barcode) codes.add(link.equipment.barcode)
        }
      }
    } catch {
      // Если связь с клиентским оборудованием не найдена, ищем по исходному коду.
    }

    const found: OrderTask[] = []
    const seen = new Set<string>()
    for (const barcode of codes) {
      const data = await tasksApi.list({
        search: barcode,
        limit: 100,
        has_equipment: true,
      })
      for (const task of data.items) {
        if (!seen.has(task.id)) {
          seen.add(task.id)
          found.push(task)
        }
      }
    }
    const matches = found.filter(
      (task) =>
        Boolean(task.order_id) &&
        task.equipment.some((item) => codes.has(item.equipment_barcode)),
    )
    if (matches.length === 0) {
      message.info('Задача с этим оборудованием не найдена')
      return
    }
    const orderIds = [
      ...new Set(
        matches
          .map((task) => task.order_id)
          .filter((id): id is string => Boolean(id)),
      ),
    ]
    const orders = await Promise.all(orderIds.map((id) => ordersApi.get(id)))
    orders.sort(
      (left, right) =>
        new Date(right.created_at).getTime() - new Date(left.created_at).getTime(),
    )
    const latest = orders[0]
    const task = matches
      .filter((item) => item.order_id === latest.id)
      .sort(
        (left, right) =>
          new Date(right.created_at).getTime() - new Date(left.created_at).getTime(),
      )[0]
    if (!task) {
      message.info('Задача с этим оборудованием не найдена')
      return
    }
    await router.push({
      name: 'order-detail',
      params: { id: latest.id },
      query: { task: task.id },
    })
  } catch (caught) {
    message.error(errorText(caught, 'Не удалось найти заказ по оборудованию'))
  }
}

useBarcodeContext({
  id: 'orders.equipment-task',
  routes: ['orders'],
  priority: 80,
  isActive: () =>
    (canManageOrders.value || isEngineer.value) && !loading.value,
  handle: (code) => {
    if (!code.startsWith('24')) return false
    void openLatestOrderForEquipment(code)
    return true
  },
})

useBarcodeContext({
  id: 'orders.order-ticket',
  routes: ['orders'],
  priority: 70,
  isActive: () => !loading.value,
  handle: (code) => {
    const value = code.trim()
    if (!/^ORD-\d{6,}$/i.test(value)) return false
    search.value = value.toUpperCase()
    activeStatus.value = 'all'
    dateFrom.value = ''
    dateTo.value = ''
    void load()
    return true
  },
})
</script>

<template>
  <div>
    <PageHeader
      :title="pageTitle"
    >
      <template #actions>
        <AppButton
          v-if="canManageOrders"
          :loading="exportingOrders"
          variant="secondary"
          @click="exportOrders"
        >
          Выгрузить JSON
        </AppButton>
        <a-button v-if="canManageOrders" type="primary" @click="router.push('/orders/new')">
          <template #icon><AppIcon name="plus" class="size-4" /></template>
          Новый заказ
        </a-button>
        <a-button @click="load">
          <template #icon><AppIcon name="orders" class="size-4" /></template>
          Обновить
        </a-button>
      </template>
    </PageHeader>

    <div class="space-y-5">
      <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div class="w-full sm:w-56">
          <a-select
            v-model:value="activeStatus"
            :options="statusOptions"
            class="w-full"
            size="large"
          />
        </div>

        <div class="w-full sm:w-auto">
          <div class="flex flex-col gap-2 sm:flex-row sm:items-center">
            <div class="w-full sm:w-64">
              <AppInput v-model="search" type="search" placeholder="Поиск" />
            </div>
            <div class="flex w-full gap-2 sm:w-auto">
              <input
                v-model="dateFrom"
                type="date"
                aria-label="Дата с"
                class="h-10 w-full rounded-xl border border-slate-200 bg-white px-3 text-sm text-slate-700 outline-none focus:border-brand-500 focus:ring-4 focus:ring-brand-500/10 sm:w-40"
              />
              <input
                v-model="dateTo"
                type="date"
                aria-label="Дата по"
                class="h-10 w-full rounded-xl border border-slate-200 bg-white px-3 text-sm text-slate-700 outline-none focus:border-brand-500 focus:ring-4 focus:ring-brand-500/10 sm:w-40"
              />
            </div>
          </div>
        </div>
      </div>

      <div>
        <div
          v-if="loading"
          class="mt-4 rounded-2xl border border-slate-200/80 bg-white px-5 py-10 text-center text-sm text-slate-500"
        >
          Загрузка…
        </div>

        <div
          v-else-if="orders.length === 0"
          class="mt-4 rounded-2xl border border-slate-200/80 bg-white px-5 py-8"
        >
          <AppEmptyState
            title="Заказов не найдено"
          >
            <template #icon>
              <AppIcon name="orders" class="size-6" />
            </template>
          </AppEmptyState>
        </div>

        <div v-else class="mt-4 grid min-w-0 gap-4 sm:grid-cols-2 xl:grid-cols-3">
          <OrderCard
            v-for="order in orders"
            :key="order.id"
            :order="order"
            @open="openOrder(order)"
          />
        </div>

        <div ref="loadMoreSentinel" class="h-4"></div>

        <div
          v-if="loadingMore"
          class="py-4 text-center text-sm text-slate-500"
        >
          Загрузка…
        </div>
        <p
          v-else-if="!hasMore && orders.length > 0"
          class="py-4 text-center text-sm text-slate-400"
        >
          Все заказы загружены
        </p>
      </div>
    </div>
  </div>
</template>
