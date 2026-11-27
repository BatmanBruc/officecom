<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import { ordersApi } from '@/api/orders'
import { usersApi } from '@/api/users'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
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
const orders = ref<Order[]>([])
const total = ref(0)
const page = ref(1)
const limit = 20
const loading = ref(false)
const error = ref('')

const selected = ref<Order | null>(null)
const detailLoading = ref(false)
const actionLoading = ref(false)
const engineers = ref<User[]>([])
const assignEngineerId = ref('')

const statusTabs = ORDER_STATUS_FILTERS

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

const pageCount = computed(() => Math.max(1, Math.ceil(total.value / limit)))

const visibleOrders = computed(() => {
  const query = search.value.trim().toLowerCase()
  if (!query) return orders.value
  return orders.value.filter((order) => {
    const haystack = [
      order.id,
      order.contact_name,
      order.contact_phone,
      order.client ? formatPersonName(order.client) : '',
      order.engineer ? formatPersonName(order.engineer) : '',
    ]
      .join(' ')
      .toLowerCase()
    return haystack.includes(query)
  })
})

function statusTone(status: OrderStatus): BadgeTone {
  return ORDER_STATUS_META[status].tone
}

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const data = await ordersApi.list({
      page: page.value,
      limit,
      ...(activeStatus.value !== 'all' ? { status: activeStatus.value } : {}),
    })
    orders.value = data.items
    total.value = data.total
  } catch (e) {
    error.value = errorText(e, 'Не удалось загрузить заказы')
  } finally {
    loading.value = false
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
})

watch(activeStatus, () => {
  page.value = 1
  void load()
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

function changePage(next: number): void {
  if (next < 1 || next > pageCount.value) return
  page.value = next
  void load()
}
</script>

<template>
  <div>
    <PageHeader
      :title="pageTitle"
      :description="pageDescription"
    >
      <template #actions>
        <AppButton v-if="!isEngineer" to="/orders/new">
        <template #icon><AppIcon name="plus" class="size-4" /></template>
          Новый заказ
        </AppButton>
        <AppButton variant="secondary" @click="load">
        <template #icon><AppIcon name="orders" class="size-4" /></template>
          Обновить
        </AppButton>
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
        <div class="flex flex-wrap items-center gap-1.5">
          <a-button
            v-for="tab in statusTabs"
            :key="tab.value"
            :type="activeStatus === tab.value ? 'primary' : 'default'"
            shape="round"
            size="small"
            @click="activeStatus = tab.value"
          >
            {{ tab.label }}
          </a-button>
        </div>

        <div class="w-full sm:w-64">
          <AppInput v-model="search" type="search" placeholder="Поиск по клиенту или номеру" />
        </div>
      </div>

      <AppCard>
        <div class="flex items-center justify-between gap-3 border-b border-slate-100 px-5 py-4">
          <div>
            <h2 class="text-sm font-semibold text-slate-900">Список заказов</h2>
            <p class="mt-0.5 text-xs text-slate-500">Найдено: {{ total }}</p>
          </div>
          <span class="text-xs text-slate-400">Страница {{ page }} из {{ pageCount }}</span>
        </div>

        <div v-if="loading" class="px-5 py-10 text-center text-sm text-slate-500">
          Загрузка…
        </div>

        <div v-else-if="visibleOrders.length === 0" class="px-5 pb-5">
          <AppEmptyState
            title="Заказов не найдено"
            description="Измените фильтр или дождитесь новых заявок."
          >
            <template #icon>
              <AppIcon name="orders" class="size-6" />
            </template>
          </AppEmptyState>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="w-full min-w-[900px] text-left text-sm">
            <thead class="bg-slate-50 text-xs uppercase tracking-wider text-slate-400">
              <tr>
                <th class="px-5 py-3 font-medium">Заказ</th>
                <th class="px-5 py-3 font-medium">Клиент</th>
                <th class="px-5 py-3 font-medium">Инженер</th>
                <th class="px-5 py-3 font-medium">Позиции</th>
                <th class="px-5 py-3 font-medium">Статус</th>
                <th class="px-5 py-3 font-medium">Оплата</th>
                <th class="px-5 py-3 text-right font-medium">Сумма</th>
                <th class="px-5 py-3 font-medium">Дата</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
              <tr
                v-for="order in visibleOrders"
                :key="order.id"
                class="cursor-pointer hover:bg-slate-50/70"
                @click="openOrder(order)"
              >
                <td class="px-5 py-3.5">
                  <span class="font-mono text-xs text-slate-500">
                    {{ order.id.slice(0, 8) }}
                  </span>
                  <p class="mt-0.5 text-xs text-slate-400">{{ order.contact_name }}</p>
                </td>
                <td class="px-5 py-3.5 text-slate-700">{{ order.client ? formatPersonName(order.client) : '—' }}</td>
                <td class="px-5 py-3.5 text-slate-700">
                  {{ order.engineer ? formatPersonName(order.engineer) : '—' }}
                </td>
                <td class="px-5 py-3.5 text-slate-600">{{ order.items.length }}</td>
                <td class="px-5 py-3.5">
                  <AppBadge :tone="statusTone(order.status)" dot>
                    {{ ORDER_STATUS_META[order.status].label }}
                  </AppBadge>
                </td>
                <td class="px-5 py-3.5">
                  <AppBadge :tone="order.payment_status === 'paid' ? 'success' : 'warning'">
                    {{ PAYMENT_STATUS_META[order.payment_status].label }}
                  </AppBadge>
                </td>
                <td class="px-5 py-3.5 text-right font-medium text-slate-900">
                  {{ formatPrice(order.total_price, order.currency) }}
                </td>
                <td class="px-5 py-3.5 text-slate-600">{{ formatDate(order.created_at) }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <div
          v-if="!loading && total > limit"
          class="flex items-center justify-between border-t border-slate-100 px-5 py-3 text-sm text-slate-500"
        >
          <span>Страница {{ page }} из {{ pageCount }}</span>
          <div class="flex gap-2">
            <AppButton variant="secondary" size="sm" :disabled="page <= 1" @click="changePage(page - 1)">
              Назад
            </AppButton>
            <AppButton
              variant="secondary"
              size="sm"
              :disabled="page >= pageCount"
              @click="changePage(page + 1)"
            >
              Вперёд
            </AppButton>
          </div>
        </div>
      </AppCard>
    </div>

    <AppModal
      v-if="selected"
      wide
      :title="`Заказ ${selected.id.slice(0, 8)}`"
      :description="formatDate(selected.created_at)"
      @close="selected = null"
    >
      <div v-if="detailLoading" class="py-8 text-center text-sm text-slate-500">
        Загрузка заказа…
      </div>

      <div v-else class="space-y-5">
        <div class="flex flex-wrap items-center gap-2">
          <AppBadge :tone="statusTone(selected.status)" dot>
            {{ ORDER_STATUS_META[selected.status].label }}
          </AppBadge>
          <AppBadge :tone="selected.payment_status === 'paid' ? 'success' : 'warning'">
            {{ PAYMENT_STATUS_META[selected.payment_status].label }}
          </AppBadge>
          <AppBadge v-if="selected.is_asap" tone="danger">Срочно</AppBadge>
          <AppBadge tone="neutral">{{ selected.payment_method === 'cash' ? 'Наличные' : 'Онлайн' }}</AppBadge>
        </div>

        <div class="grid gap-3 rounded-xl border border-slate-200 p-4 text-sm sm:grid-cols-2">
          <p><span class="text-slate-500">Клиент:</span> {{ selected.client ? formatPersonName(selected.client) : '—' }}</p>
          <p><span class="text-slate-500">Менеджер:</span> {{ selected.manager ? formatPersonName(selected.manager) : '—' }}</p>
          <p><span class="text-slate-500">Инженер:</span> {{ selected.engineer ? formatPersonName(selected.engineer) : '—' }}</p>
          <p><span class="text-slate-500">Телефон:</span> {{ selected.contact_phone }}</p>
          <p>
            <span class="text-slate-500">Получение:</span>
            {{ selected.fulfillment_type === 'delivery' ? 'Доставка' : selected.fulfillment_type === 'remote' ? 'Удалённо' : 'Самовывоз' }}
          </p>
          <p><span class="text-slate-500">Адрес:</span> {{ selected.address || '—' }}</p>
          <p><span class="text-slate-500">Срок:</span> {{ formatDateTime(selected.due_date) }}</p>
          <p><span class="text-slate-500">Сумма:</span> {{ formatPrice(selected.total_price, selected.currency) }}</p>
          <p class="sm:col-span-2">
            <span class="text-slate-500">Комментарий:</span> {{ selected.comment || '—' }}
          </p>
        </div>

        <div>
          <h3 class="text-sm font-semibold text-slate-900">Позиции</h3>
          <div class="mt-2 overflow-x-auto rounded-xl border border-slate-200">
            <table class="w-full min-w-[560px] text-left text-sm">
              <thead class="bg-slate-50 text-xs uppercase tracking-wider text-slate-400">
                <tr>
                  <th class="px-4 py-2.5 font-medium">Услуга</th>
                  <th class="px-4 py-2.5 font-medium">Опции</th>
                  <th class="px-4 py-2.5 text-right font-medium">Кол-во</th>
                  <th class="px-4 py-2.5 text-right font-medium">Сумма</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100">
                <tr v-for="item in selected.items" :key="item.id">
                  <td class="px-4 py-2.5 text-slate-800">{{ item.service_name }}</td>
                  <td class="px-4 py-2.5 text-xs text-slate-500">
                    {{ item.options.map((option) => `${option.label}: ${option.value_label ?? option.value}`).join('; ') || '—' }}
                  </td>
                  <td class="px-4 py-2.5 text-right text-slate-700">{{ item.quantity }}</td>
                  <td class="px-4 py-2.5 text-right font-medium text-slate-900">
                    {{ formatPrice(item.total_price, selected.currency) }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <div>
          <h3 class="text-sm font-semibold text-slate-900">История</h3>
          <ul class="mt-2 space-y-2">
            <li
              v-for="entry in selected.status_history"
              :key="entry.id"
              class="flex items-start gap-3 rounded-xl border border-slate-100 px-3 py-2 text-sm"
            >
              <AppBadge :tone="statusTone(entry.status)" dot>
                {{ ORDER_STATUS_META[entry.status].label }}
              </AppBadge>
              <div class="min-w-0 flex-1">
                <p class="text-slate-700">{{ entry.comment }}</p>
                <p class="text-xs text-slate-400">{{ formatDate(entry.created_at) }}</p>
              </div>
            </li>
          </ul>
        </div>

        <div class="rounded-xl border border-slate-200 p-4">
          <h3 class="text-sm font-semibold text-slate-900">Действия</h3>
          <div class="mt-3 flex flex-wrap items-end gap-2">
            <AppButton
              v-if="canManageOrders && selected.status === 'new' && !selected.manager"
              variant="secondary"
              :loading="actionLoading"
              @click="claim"
            >
              Взять на оформление
            </AppButton>

            <div
              v-if="canManageOrders && (selected.status === 'new' || selected.status === 'in_progress')"
              class="flex items-end gap-2"
            >
              <div class="w-56">
                <AppSelect
                  v-model="assignEngineerId"
                  label="Инженер"
                  :options="engineerOptions"
                  placeholder="Выберите инженера"
                />
              </div>
              <AppButton variant="secondary" :disabled="!assignEngineerId" :loading="actionLoading" @click="assign">
                Назначить
              </AppButton>
            </div>

            <AppButton
              v-if="
                isEngineer &&
                selected.status === 'new' &&
                selected.engineer?.id === auth.user?.id
              "
              variant="secondary"
              :loading="actionLoading"
              @click="take"
            >
              Взять в работу
            </AppButton>

            <AppButton
              v-if="
                selected.status === 'in_progress' &&
                (canManageOrders || (isEngineer && selected.engineer?.id === auth.user?.id))
              "
              variant="success"
              :loading="actionLoading"
              @click="complete"
            >
              Завершить
            </AppButton>
            <AppButton
              v-if="
                (selected.status === 'new' || selected.status === 'in_progress') &&
                selected.payment_status !== 'paid' &&
                (canManageOrders || (isClient && selected.status === 'new'))
              "
              variant="danger"
              :loading="actionLoading"
              @click="cancel"
            >
              Отменить
            </AppButton>
            <AppButton
              v-if="canManageOrders && selected.payment_status === 'unpaid' && selected.status !== 'canceled'"
              variant="secondary"
              :loading="actionLoading"
              @click="confirmPayment"
            >
              Подтвердить оплату
            </AppButton>
          </div>

          <p v-if="error" class="mt-3 rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
            {{ error }}
          </p>
        </div>
      </div>

      <template #footer>
        <AppButton
          variant="secondary"
          :to="`/orders/${selected.id}`"
        >
          Открыть карточку
        </AppButton>
        <AppButton variant="secondary" @click="selected = null">Закрыть</AppButton>
      </template>
    </AppModal>
  </div>
</template>
