<script setup lang="ts">
definePage({
  name: 'orders',
  meta: { layout: 'app', requiresAuth: true, title: 'Заказы' },
})

import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import { ordersApi } from '@/api/orders'
import { usersApi } from '@/api/users'
import OrderCard from '@/components/domain/OrderCard.vue'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { ORDER_STATUS_FILTERS, ORDER_STATUS_META, PAYMENT_STATUS_META } from '@/constants/orders'
import { useAuthStore } from '@/stores/auth'
import type { Order, OrderStatus, User } from '@/types'
import type { BadgeTone } from '@/types/ui'
import { errorText } from '@/utils/errors'
import { formatDate, formatDateTime, formatPersonName, formatPrice } from '@/utils/format'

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
const total = ref(0)
const page = ref(1)
const limit = 20
const loading = ref(false)
const loadingMore = ref(false)
const hasMore = ref(true)
const loadMoreSentinel = ref<HTMLElement | null>(null)
const error = ref('')
let loadVersion = 0
let pageObserver: IntersectionObserver | undefined

const selected = ref<Order | null>(null)
const detailLoading = ref(false)
const actionLoading = ref(false)
const engineers = ref<User[]>([])
const assignEngineerId = ref('')

const statusOptions = ORDER_STATUS_FILTERS

const pageTitle = computed(() => {
  if (isClient.value) return 'Мои заказы'
  if (isEngineer.value) return 'Задачи'
  return 'Все заказы'
})

const pageDescription = computed(() => {
  if (isClient.value) return 'Заказы, которые вы создали. Статус обновляется по мере выполнения.'
  if (isEngineer.value) return 'Задачи по вашим компетенциям.'
  return 'Все заказы компании: распределение инженеров, статусы и оплата.'
})

const engineerOptions = computed(() =>
  engineers.value.map((engineer) => ({ value: engineer.id, label: formatPersonName(engineer) })),
)

function statusTone(status: OrderStatus): BadgeTone {
  return ORDER_STATUS_META[status].tone
}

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
  error.value = ''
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
    error.value = errorText(e, 'Не удалось загрузить заказы')
  } finally {
    if (version === loadVersion) {
      loading.value = false
      loadingMore.value = false
      if (succeeded) void loadNextIfNeeded()
    }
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

async function loadEngineers(): Promise<void> {
  if (!canManageOrders.value) return
  try {
    const data = await usersApi.list({ role: 'engineer', limit: 100 })
    engineers.value = data.items
  } catch {
    engineers.value = []
  }
}

onMounted(() => {
  void load()
  void loadEngineers()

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

const refreshTimer = setInterval(() => {
  if (page.value === 1 && !loading.value && !loadingMore.value) {
    void load({ reset: true, silent: true })
  }
}, 30000)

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
  clearInterval(refreshTimer)
  pageObserver?.disconnect()
})

function openOrder(order: Order): void {
  void router.push(`/orders/${order.id}`)
}

async function runAction(action: () => Promise<Order>): Promise<void> {
  actionLoading.value = true
  error.value = ''
  try {
    selected.value = await action()
    await load()
  } catch (e) {
    error.value = errorText(e, 'Не удалось выполнить действие')
  } finally {
    actionLoading.value = false
  }
}

function claim(): void {
  if (!selected.value) return
  void runAction(() => ordersApi.claim(selected.value!.id))
}

function assign(): void {
  if (!selected.value || !assignEngineerId.value) return
  void runAction(() =>
    ordersApi.assign(selected.value!.id, { engineer_id: assignEngineerId.value }),
  )
}

function complete(): void {
  if (!selected.value) return
  void runAction(() => ordersApi.complete(selected.value!.id))
}

function take(): void {
  if (!selected.value) return
  void runAction(() => ordersApi.take(selected.value!.id))
}

function cancel(): void {
  if (!selected.value) return
  void runAction(() => ordersApi.cancel(selected.value!.id))
}

function confirmPayment(): void {
  if (!selected.value) return
  void runAction(() => ordersApi.confirmPayment(selected.value!.id))
}
</script>

<template>
  <div>
    <PageHeader
      :title="pageTitle"
      :description="pageDescription"
    >
      <template #actions>
        <a-button v-if="!isEngineer" type="primary" @click="router.push('/orders/new')">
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
      <p
        v-if="error && !selected"
        class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700"
        role="alert"
      >
        {{ error }}
      </p>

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
              <AppInput v-model="search" type="search" placeholder="Поиск: номер, клиент, мастер, оборудование" />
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
            description="Измените фильтр или дождитесь новых заявок."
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
