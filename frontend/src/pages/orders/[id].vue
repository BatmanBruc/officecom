<script setup lang="ts">
definePage({
  name: 'order-detail',
  props: true,
  meta: { layout: 'app', requiresAuth: true, title: 'Заказ' },
})

import { computed, onMounted, ref, watch } from 'vue'

import { ordersApi } from '@/api/orders'
import { servicesApi } from '@/api/services'
import { usersApi } from '@/api/users'
import DetailRow from '@/components/domain/DetailRow.vue'
import ServiceOptionsFields from '@/components/domain/ServiceOptionsFields.vue'
import StatusBadge from '@/components/domain/StatusBadge.vue'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import AppTextarea from '@/components/ui/AppTextarea.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import {
  FULFILLMENT_LABELS,
  ORDER_STATUS_META,
  ORDER_STATUS_OPTIONS,
  PAYMENT_METHOD_LABELS,
  PAYMENT_STATUS_META,
} from '@/constants/orders'
import { useAuthStore } from '@/stores/auth'
import type { Order, OrderItem, OrderStatus, Service, User } from '@/types'
import { errorText } from '@/utils/errors'
import { formatDate, formatDateTime, formatPersonName, formatPrice, shortId } from '@/utils/format'

const props = defineProps<{ id: string }>()
const auth = useAuthStore()

const order = ref<Order | null>(null)
const services = ref<Service[]>([])
const engineers = ref<User[]>([])
const assignEngineerId = ref('')
const loading = ref(true)
const actionLoading = ref(false)
const error = ref('')

const showItemsEditor = ref(false)
const editorItems = ref<EditableItem[]>([])
const editorServiceId = ref('')
const editorOptions = ref<Record<string, string>>({})
const editorQuantity = ref(1)
const editorError = ref('')
const editorSaving = ref(false)

const completingItem = ref<OrderItem | null>(null)
const workDone = ref('')
const itemSaving = ref(false)
const itemError = ref('')

const priceItem = ref<OrderItem | null>(null)
const newItemPrice = ref('')
const priceComment = ref('')
const priceSaving = ref(false)
const priceError = ref('')

const showStatusModal = ref(false)
const statusValue = ref<OrderStatus>('new')
const statusComment = ref('')
const statusSaving = ref(false)
const statusError = ref('')

interface EditableItem {
  key: string
  service: Service
  options: Record<string, string>
  quantity: number
  unitPrice: number
}

const STATUS_TIMELINE_COLORS: Record<OrderStatus, string> = {
  new: '#3b82f6',
  ready_for_work: '#0ea5e9',
  waiting: '#f59e0b',
  return_to_client: '#94a3b8',
  issued: '#10b981',
  ready: '#22c55e',
  return_from_client: '#ef4444',
  in_work: '#f97316',
}

const canManage = computed(() => auth.role === 'manager' || auth.role === 'admin')
const isEngineer = computed(() => auth.role === 'engineer')
const isClient = computed(() => auth.role === 'client')
const isOwner = computed(() => order.value?.client?.id === auth.user?.id)
const isAssignedEngineer = computed(
  () => order.value?.engineer?.id === auth.user?.id,
)
const canMarkItems = computed(
  () =>
    order.value?.status === 'in_work' &&
    (canManage.value || (isEngineer.value && isAssignedEngineer.value)),
)
const completedItemsCount = computed(
  () => order.value?.items.filter((item) => item.completed_at).length ?? 0,
)
const engineerOptions = computed(() =>
  engineers.value.map((engineer) => ({ value: engineer.id, label: formatPersonName(engineer) })),
)

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    order.value = await ordersApi.get(props.id)
  } catch (e) {
    error.value = errorText(e, 'Не удалось загрузить заказ')
  } finally {
    loading.value = false
  }
}

async function loadEngineers(): Promise<void> {
  if (!canManage.value) return
  try {
    const data = await usersApi.list({ role: 'engineer', limit: 100 })
    engineers.value = data.items
    if (!assignEngineerId.value) {
      assignEngineerId.value = data.items[0]?.id ?? ''
    }
  } catch {
    engineers.value = []
  }
}

async function loadServices(): Promise<void> {
  if (!canManage.value) return
  try {
    services.value = await servicesApi.list({ includeInactive: true, limit: 100 })
  } catch {
    services.value = []
  }
}

onMounted(() => {
  void load()
  void loadEngineers()
  void loadServices()
})

async function runAction(action: () => Promise<Order>): Promise<void> {
  if (!order.value) return
  actionLoading.value = true
  error.value = ''
  try {
    order.value = await action()
  } catch (e) {
    error.value = errorText(e, 'Не удалось выполнить действие')
  } finally {
    actionLoading.value = false
  }
}

function claim(): void {
  if (!order.value) return
  void runAction(() => ordersApi.claim(order.value!.id))
}

function assign(): void {
  if (!order.value || !assignEngineerId.value) return
  void runAction(() =>
    ordersApi.assign(order.value!.id, { engineer_id: assignEngineerId.value }),
  )
}

function complete(): void {
  if (!order.value) return
  void runAction(() => ordersApi.complete(order.value!.id))
}

function openStatusModal(): void {
  if (!order.value) return
  statusValue.value = order.value.status
  statusComment.value = ''
  statusError.value = ''
  showStatusModal.value = true
}

async function saveStatus(): Promise<void> {
  if (!order.value) return
  statusSaving.value = true
  statusError.value = ''
  try {
    order.value = await ordersApi.setStatus(
      order.value.id,
      statusValue.value,
      statusComment.value.trim(),
    )
    showStatusModal.value = false
  } catch (e) {
    statusError.value = errorText(e, 'Не удалось изменить статус')
  } finally {
    statusSaving.value = false
  }
}

function take(): void {
  if (!order.value) return
  void runAction(() => ordersApi.take(order.value!.id))
}

function openPriceItem(item: OrderItem): void {
  priceItem.value = item
  newItemPrice.value = item.unit_price.toString()
  priceComment.value = ''
  priceError.value = ''
}

async function saveItemPrice(): Promise<void> {
  if (!order.value || !priceItem.value) return
  const price = Number(newItemPrice.value.replace(',', '.'))
  if (!Number.isFinite(price) || price <= priceItem.value.unit_price) {
    priceError.value = 'Новая цена должна быть выше текущей'
    return
  }

  priceSaving.value = true
  priceError.value = ''
  try {
    order.value = await ordersApi.updateItemPrice(
      order.value.id,
      priceItem.value.id,
      price,
      priceComment.value.trim(),
    )
    priceItem.value = null
  } catch (e) {
    priceError.value = errorText(e, 'Не удалось изменить цену')
  } finally {
    priceSaving.value = false
  }
}

function openCompleteItem(item: OrderItem): void {
  completingItem.value = item
  workDone.value = ''
  itemError.value = ''
}

async function saveItemCompletion(): Promise<void> {
  if (!order.value || !completingItem.value) return
  const value = workDone.value.trim()
  if (!value) {
    itemError.value = 'Заполните, что сделано по услуге'
    return
  }
  itemSaving.value = true
  itemError.value = ''
  try {
    order.value = await ordersApi.completeItem(
      order.value.id,
      completingItem.value.id,
      value,
    )
    completingItem.value = null
    workDone.value = ''
  } catch (e) {
    itemError.value = errorText(e, 'Не удалось отметить услугу')
  } finally {
    itemSaving.value = false
  }
}

function cancel(): void {
  if (!order.value) return
  void runAction(() => ordersApi.cancel(order.value!.id))
}

function confirmPayment(): void {
  if (!order.value) return
  void runAction(() => ordersApi.confirmPayment(order.value!.id))
}

const editorService = computed(
  () => services.value.find((service) => service.id === editorServiceId.value) ?? null,
)

const editorTotal = computed(() =>
  editorItems.value.reduce((total, item) => total + item.unitPrice * item.quantity, 0),
)

watch(editorServiceId, () => {
  editorOptions.value = {}
  editorError.value = ''
})

function serviceFallback(item: Order['items'][number]): Service {
  return {
    id: item.service_id,
    slug: '',
    name: item.service_name,
    description: '',
    technical_doc_url: item.technical_doc_url,
    base_price: item.unit_price,
    without_price: false,
    currency: order.value?.currency ?? 'RUB',
    is_active: true,
    sort_order: 0,
    options: [],
  }
}

function choiceDelta(service: Service, key: string, value: string): number {
  const option = service.options.find((item) => item.key === key)
  if (!option || option.type !== 'select') return 0
  return option.choices?.find((choice) => choice.value === value)?.price_delta ?? 0
}

function calcUnitPrice(service: Service, values: Record<string, string>): number {
  return service.options.reduce(
    (price, option) => price + choiceDelta(service, option.key, values[option.key] ?? ''),
    service.base_price,
  )
}

function optionsSummary(service: Service, values: Record<string, string>): string {
  return service.options
    .map((option) => {
      const value = values[option.key]
      if (!value) return ''
      const choice = option.choices?.find((item) => item.value === value)
      return `${option.label}: ${choice?.label ?? (value === 'true' ? 'Да' : value === 'false' ? 'Нет' : value)}`
    })
    .filter(Boolean)
    .join(' · ')
}

async function openItemsEditor(): Promise<void> {
  if (!order.value) return
  if (!services.value.length) await loadServices()

  editorItems.value = order.value.items.map((item) => {
    const service = services.value.find((entry) => entry.id === item.service_id) ?? serviceFallback(item)
    const options = Object.fromEntries(item.options.map((option) => [option.key, option.value]))
    return {
      key: `${item.id}-${Math.random()}`,
      service,
      options,
      quantity: item.quantity,
      unitPrice: calcUnitPrice(service, options),
    }
  })
  editorServiceId.value = services.value[0]?.id ?? ''
  editorOptions.value = {}
  editorQuantity.value = 1
  editorError.value = ''
  showItemsEditor.value = true
}

function addEditorItem(): void {
  editorError.value = ''
  const service = editorService.value
  if (!service) {
    editorError.value = 'Выберите услугу'
    return
  }
  const quantity = Number(editorQuantity.value)
  if (!Number.isInteger(quantity) || quantity < 1 || quantity > 1000) {
    editorError.value = 'Количество должно быть от 1 до 1000'
    return
  }
  for (const option of service.options) {
    const value = editorOptions.value[option.key]?.trim() ?? ''
    if (option.required && !value) {
      editorError.value = `Заполните опцию «${option.label}»`
      return
    }
  }
  editorItems.value.push({
    key: `${service.id}-${Date.now()}`,
    service,
    options: { ...editorOptions.value },
    quantity,
    unitPrice: calcUnitPrice(service, editorOptions.value),
  })
  editorOptions.value = {}
  editorQuantity.value = 1
}

function removeEditorItem(key: string): void {
  editorItems.value = editorItems.value.filter((item) => item.key !== key)
}

async function saveItems(): Promise<void> {
  if (!order.value) return
  if (editorItems.value.length === 0) {
    editorError.value = 'В заказе должна остаться хотя бы одна услуга'
    return
  }
  editorSaving.value = true
  editorError.value = ''
  try {
    order.value = await ordersApi.update(order.value.id, {
      items: editorItems.value.map((item) => ({
        service_id: item.service.id,
        options: item.options,
        quantity: item.quantity,
      })),
    })
    showItemsEditor.value = false
  } catch (e) {
    editorError.value = errorText(e, 'Не удалось изменить состав заказа')
  } finally {
    editorSaving.value = false
  }
}

const canCancel = computed(() => {
  if (!order.value) return false
  if (order.value.payment_status === 'paid') return false
  if (order.value.status !== 'new' && order.value.status !== 'in_work') return false
  if (canManage.value) return true
  return isClient.value && isOwner.value && order.value.status === 'new'
})

const canComplete = computed(() => {
  if (!order.value || order.value.status !== 'in_work') return false
  return canManage.value || (isEngineer.value && isAssignedEngineer.value)
})

const canTake = computed(() => {
  if (!order.value || order.value.status !== 'new') return false
  return isEngineer.value && isAssignedEngineer.value
})
</script>

<template>
  <div>
    <PageHeader
      :title="order ? `Заказ #${order.number || order.external_id || shortId(order.id)}` : `Заказ #${shortId(props.id)}`"
      description="Услуги, получение, оплата и история статусов."
    >
      <template #actions>
        <AppButton to="/orders" variant="ghost">
        <template #icon><AppIcon name="arrow-left" class="size-4" /></template>
          К списку
        </AppButton>
      </template>
    </PageHeader>

    <div v-if="loading" class="rounded-2xl border border-slate-200 bg-white px-5 py-12 text-center text-sm text-slate-500">
      Загрузка заказа…
    </div>

    <div v-else-if="!order" class="rounded-2xl border border-red-200 bg-red-50 px-5 py-6 text-sm text-red-700">
      {{ error || 'Заказ не найден' }}
      <AppButton variant="secondary" class="mt-3" @click="load">Повторить</AppButton>
    </div>

    <div v-else class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
      <div class="space-y-5">
        <p v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700">
          {{ error }}
        </p>

        <AppCard>
          <div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 px-5 py-4">
            <div class="flex items-center gap-2">
              <StatusBadge :status="order.status" />
              <AppBadge :tone="PAYMENT_STATUS_META[order.payment_status].tone">
                {{ PAYMENT_STATUS_META[order.payment_status].label }}
              </AppBadge>
              <AppBadge v-if="order.is_asap" tone="danger">Срочно</AppBadge>
            </div>
            <div class="text-right text-xs text-slate-500">
              <p>{{ formatDate(order.created_at) }}</p>
              <p class="mt-0.5">Выполнено {{ completedItemsCount }} из {{ order.items.length }}</p>
            </div>
          </div>

          <div class="divide-y divide-slate-100 px-5">
            <div
              v-for="item in order.items"
              :key="item.id"
              class=""
            >
              <div class="flex items-start justify-between gap-4 py-3.5">
                <div class="min-w-0 flex-1">
                  <div class="flex flex-wrap items-center gap-2">
                    <p class="text-sm font-medium text-slate-900">{{ item.service_name }}</p>
                    <AppBadge v-if="item.completed_at" tone="success">Выполнено</AppBadge>
                  </div>
                  <p v-if="item.options.length" class="mt-0.5 text-xs text-slate-500">
                    {{ item.options.map((option) => `${option.label}: ${option.value_label ?? option.value}`).join(' · ') }}
                  </p>
                  <p v-if="item.comment" class="mt-1 whitespace-pre-line text-xs text-slate-600">
                    Комментарий: {{ item.comment }}
                  </p>
                  <p class="mt-1 text-xs text-slate-500">
                    {{ item.quantity }} × {{ formatPrice(item.unit_price, order.currency) }}
                  </p>
                  <p
                    v-if="item.initial_unit_price && item.initial_unit_price !== item.unit_price"
                    class="mt-0.5 text-xs text-slate-400"
                  >
                    Начальная цена: {{ formatPrice(item.initial_unit_price, order.currency) }}
                  </p>
                  <p v-if="item.price_adjustment_comment" class="mt-1 text-xs text-amber-700">
                    Изменение цены: {{ item.price_adjustment_comment }}
                  </p>
                </div>
                <span class="text-sm font-semibold tabular-nums text-slate-900">
                  {{ formatPrice(item.total_price, order.currency) }}
                </span>
              </div>
              <div
                v-if="item.completed_at"
                class="mt-2 rounded-lg border border-emerald-100 bg-emerald-50/60 px-3 py-2"
              >
                <p class="text-xs font-medium text-emerald-800">Что сделано</p>
                <p class="mt-0.5 whitespace-pre-line text-xs text-emerald-900">{{ item.work_done }}</p>
                <p class="mt-1 text-xs text-emerald-700">{{ formatDate(item.completed_at) }}</p>
              </div>
              <AppButton
                v-else-if="canMarkItems"
                variant="secondary"
                class="mt-2"
                @click="openCompleteItem(item)"
              >
                Отметить выполненной
              </AppButton>
              <AppButton
                v-if="canMarkItems"
                variant="ghost"
                class="mt-2 ml-2"
                @click="openPriceItem(item)"
              >
                Изменить цену
              </AppButton>
            </div>
          </div>

          <div class="flex items-center justify-between border-t border-slate-100 bg-slate-50/60 px-5 py-3.5">
            <span class="text-sm text-slate-500">Итого</span>
            <span class="text-lg font-semibold tabular-nums text-slate-900">
              {{ formatPrice(order.total_price, order.currency) }}
            </span>
          </div>
        </AppCard>

        <AppCard v-if="order.equipment?.length">
          <div class="flex items-center justify-between gap-3 border-b border-slate-100 px-5 py-4">
            <h2 class="text-sm font-semibold text-slate-900">Оборудование клиента</h2>
            <span class="text-xs text-slate-400">{{ order.equipment.length }}</span>
          </div>
          <div class="divide-y divide-slate-100 px-5">
            <div v-for="item in order.equipment" :key="item.id" class="py-3.5">
              <div class="flex items-start justify-between gap-3">
                <div class="min-w-0">
                  <p class="text-sm font-medium text-slate-900">{{ item.name }}</p>
                  <p v-if="item.model" class="mt-0.5 text-xs text-slate-500">Модель: {{ item.model }}</p>
                  <p class="mt-0.5 text-xs text-slate-500">Штрихкод: {{ item.barcode }}</p>
                  <p v-if="item.serial_number" class="mt-0.5 text-xs text-slate-500">
                    Серийный номер: {{ item.serial_number }}
                  </p>
                  <p v-if="item.comment" class="mt-1 text-xs text-slate-600">{{ item.comment }}</p>
                </div>
              </div>
            </div>
          </div>
        </AppCard>

        <AppCard>
          <div class="border-b border-slate-100 px-5 py-4">
            <h2 class="text-sm font-semibold text-slate-900">Получение</h2>
          </div>
          <dl class="divide-y divide-slate-100 px-5">
            <DetailRow label="Способ">{{ FULFILLMENT_LABELS[order.fulfillment_type] }}</DetailRow>
            <DetailRow label="Адрес">{{ order.address || '—' }}</DetailRow>
            <DetailRow label="Клиент">{{ order.client ? formatPersonName(order.client) : order.contact_name || '—' }}</DetailRow>
            <DetailRow v-if="order.master" label="Мастер">{{ order.master }}</DetailRow>
            <DetailRow label="Менеджер">{{ order.manager ? formatPersonName(order.manager) : '—' }}</DetailRow>
            <DetailRow label="Инженер">{{ order.engineer ? formatPersonName(order.engineer) : '—' }}</DetailRow>
            <DetailRow label="Дата и время выполнения">{{ formatDateTime(order.due_date) }}</DetailRow>
            <DetailRow label="Контактное лицо">{{ order.contact_name }}</DetailRow>
            <DetailRow label="Телефон">{{ order.contact_phone }}</DetailRow>
          </dl>
        </AppCard>

        <AppCard>
          <div class="border-b border-slate-100 px-5 py-4">
            <h2 class="text-sm font-semibold text-slate-900">Комментарий</h2>
          </div>
          <p class="whitespace-pre-line px-5 py-4 text-sm text-slate-600">
            {{ order.comment || '—' }}
          </p>
        </AppCard>

        <AppCard>
          <div class="border-b border-slate-100 px-5 py-4">
            <h2 class="text-base font-semibold text-slate-900">История</h2>
          </div>
          <div class="px-5 py-5">
            <a-timeline>
              <a-timeline-item
                v-for="entry in order.status_history"
                :key="entry.id"
                :color="STATUS_TIMELINE_COLORS[entry.status]"
              >
                <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
                  <span class="text-base font-semibold text-slate-900">
                    {{ ORDER_STATUS_META[entry.status].code }} · {{ ORDER_STATUS_META[entry.status].label }}
                  </span>
                  <span class="text-sm text-slate-500">{{ formatDate(entry.created_at) }}</span>
                </div>
                <p v-if="entry.comment" class="mt-1.5 whitespace-pre-line text-base leading-6 text-slate-700">
                  {{ entry.comment }}
                </p>
                <p v-if="entry.changed_by" class="mt-1 text-sm text-slate-500">
                  {{ formatPersonName(entry.changed_by) }}
                </p>
              </a-timeline-item>
            </a-timeline>
          </div>
        </AppCard>
      </div>

      <aside class="space-y-5">
        <AppCard>
          <div class="p-5">
            <h2 class="text-sm font-semibold text-slate-900">Действия</h2>
            <div class="mt-4 space-y-2">
              <AppButton
                v-if="canManage"
                block
                variant="secondary"
                @click="openStatusModal"
              >
                Изменить статус
              </AppButton>

              <AppButton
                v-if="canManage && order.status !== 'ready' && order.status !== 'return_to_client'"
                block
                variant="secondary"
                @click="openItemsEditor"
              >
                Изменить состав заказа
              </AppButton>

              <AppButton
                v-if="canManage && order.status === 'new' && !order.manager"
                block
                variant="secondary"
                :loading="actionLoading"
                @click="claim"
              >
                Взять на оформление
              </AppButton>

              <div v-if="canManage && (order.status === 'new' || order.status === 'in_work')" class="space-y-2">
                <AppSelect
                  v-model="assignEngineerId"
                  label="Инженер"
                  :options="engineerOptions"
                  placeholder="Выберите инженера"
                />
                <AppButton
                  block
                  variant="secondary"
                  :disabled="!assignEngineerId"
                  :loading="actionLoading"
                  @click="assign"
                >
                  Назначить инженера
                </AppButton>
              </div>

              <AppButton
                v-if="canTake"
                block
                variant="secondary"
                :loading="actionLoading"
                @click="take"
              >
                Взять в работу
              </AppButton>

              <AppButton
                v-if="canComplete"
                block
                variant="success"
                :loading="actionLoading"
                @click="complete"
              >
                Завершить
              </AppButton>

              <AppButton
                v-if="canCancel"
                block
                variant="danger"
                :loading="actionLoading"
                @click="cancel"
              >
                Отменить
              </AppButton>

              <AppButton
                v-if="canManage && order.payment_status === 'unpaid' && order.status !== 'return_to_client'"
                block
                variant="secondary"
                :loading="actionLoading"
                @click="confirmPayment"
              >
                Подтвердить оплату
              </AppButton>
            </div>

            <p v-if="!canManage && !isEngineer && !isClient" class="mt-3 text-xs text-slate-400">
              Нет доступных действий.
            </p>
            <p v-if="isClient" class="mt-3 text-xs leading-relaxed text-slate-400">
              Онлайн-оплата пока недоступна. Наличные подтверждает менеджер.
            </p>
          </div>
        </AppCard>

        <AppCard>
          <div class="p-5">
            <div class="flex items-center justify-between gap-3">
              <h2 class="text-sm font-semibold text-slate-900">Оплата</h2>
              <AppBadge :tone="PAYMENT_STATUS_META[order.payment_status].tone">
                {{ PAYMENT_STATUS_META[order.payment_status].label }}
              </AppBadge>
            </div>
            <dl class="mt-2 divide-y divide-slate-100">
              <DetailRow label="Способ">{{ PAYMENT_METHOD_LABELS[order.payment_method] }}</DetailRow>
              <DetailRow label="Сумма">{{ formatPrice(order.total_price, order.currency) }}</DetailRow>
              <DetailRow label="Оплачено">{{ formatDate(order.paid_at) }}</DetailRow>
            </dl>
            <AppButton
              v-if="order.public_token && (isClient || canManage)"
              variant="secondary"
              block
              class="mt-3"
              :to="`/order/${order.public_token}`"
            >
              Публичная ссылка
            </AppButton>
          </div>
        </AppCard>
      </aside>
    </div>

    <AppModal
      v-if="showStatusModal && order"
      title="Статус заказа"
      description="Выберите новый статус и при необходимости добавьте комментарий."
      @close="showStatusModal = false"
    >
      <div class="space-y-4">
        <AppSelect
          v-model="statusValue"
          label="Статус"
          :options="ORDER_STATUS_OPTIONS"
        />
        <AppTextarea
          v-model="statusComment"
          label="Комментарий"
          placeholder="Необязательно"
          :rows="3"
          :maxlength="2000"
        />
        <p v-if="statusError" class="rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
          {{ statusError }}
        </p>
      </div>

      <template #footer>
        <AppButton variant="secondary" @click="showStatusModal = false">Отмена</AppButton>
        <AppButton :loading="statusSaving" @click="saveStatus">Сохранить</AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="showItemsEditor && order"
      wide
      title="Состав заказа"
      description="Можно удалить позиции, изменить количество и добавить услуги."
      @close="showItemsEditor = false"
    >
      <div class="space-y-4">
        <div v-if="editorItems.length === 0" class="rounded-xl border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500">
          В заказе не осталось услуг. Добавьте хотя бы одну.
        </div>

        <div v-else class="space-y-2">
          <div
            v-for="item in editorItems"
            :key="item.key"
            class="flex items-start justify-between gap-3 rounded-xl border border-slate-200 p-3"
          >
            <div class="min-w-0 flex-1">
              <p class="text-sm font-medium text-slate-900">{{ item.service.name }}</p>
              <p v-if="optionsSummary(item.service, item.options)" class="mt-0.5 text-xs text-slate-500">
                {{ optionsSummary(item.service, item.options) }}
              </p>
              <p class="mt-1 text-xs text-slate-500">
                {{ formatPrice(item.unitPrice, order.currency) }} за единицу
              </p>
            </div>
            <div class="flex items-center gap-2">
              <a-input-number
                v-model:value="item.quantity"
                :min="1"
                :max="1000"
                class="w-24"
              />
              <a-button
                type="text"
                danger
                shape="circle"
                size="small"
                aria-label="Удалить позицию"
                @click="removeEditorItem(item.key)"
              >
        <template #icon><AppIcon name="close" class="size-4" /></template>
              </a-button>
            </div>
          </div>
        </div>

        <div class="rounded-xl border border-slate-200 bg-slate-50/50 p-4">
          <h3 class="text-sm font-semibold text-slate-900">Добавить услугу</h3>
          <div class="mt-3 space-y-3">
            <AppSelect
              v-model="editorServiceId"
              label="Услуга"
              :options="services.map((service) => ({ value: service.id, label: service.name }))"
            />
            <div v-if="editorService" class="rounded-xl border border-slate-200 bg-white p-3">
              <div class="flex items-center justify-between gap-3">
                <p class="text-sm font-medium text-slate-900">{{ editorService.name }}</p>
                <span class="text-sm font-semibold text-slate-900">
                  {{ formatPrice(calcUnitPrice(editorService, editorOptions), editorService.currency) }}
                </span>
              </div>
              <div class="mt-3">
                <ServiceOptionsFields v-model="editorOptions" :options="editorService.options" />
              </div>
            </div>
            <div class="flex items-end gap-2">
              <div class="w-28">
                <label class="mb-1.5 block text-sm font-medium text-slate-700">Количество</label>
                <a-input-number
                  v-model:value="editorQuantity"
                  :min="1"
                  :max="1000"
                  class="w-full"
                  size="large"
                />
              </div>
              <AppButton variant="secondary" :disabled="!editorService" @click="addEditorItem">
        <template #icon><AppIcon name="plus" class="size-4" /></template>
                Добавить
              </AppButton>
            </div>
          </div>
        </div>

        <div class="flex items-center justify-between border-t border-slate-100 pt-3">
          <span class="text-sm text-slate-500">Итого</span>
          <span class="text-lg font-semibold text-slate-900">
            {{ formatPrice(editorTotal, order.currency) }}
          </span>
        </div>

        <p v-if="editorError" class="rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
          {{ editorError }}
        </p>
      </div>

      <template #footer>
        <AppButton variant="secondary" @click="showItemsEditor = false">Отмена</AppButton>
        <AppButton :loading="editorSaving" :disabled="editorItems.length === 0" @click="saveItems">
          Сохранить состав
        </AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="completingItem && order"
      title="Завершение услуги"
      description="Опишите, что именно сделано по этой услуге. Без описания отметить нельзя."
      @close="completingItem = null"
    >
      <div class="space-y-4">
        <div class="rounded-xl border border-slate-200 bg-slate-50/60 p-3">
          <p class="text-sm font-medium text-slate-900">{{ completingItem.service_name }}</p>
          <p v-if="completingItem.options.length" class="mt-1 text-xs text-slate-500">
            {{ completingItem.options.map((option) => `${option.label}: ${option.value_label ?? option.value}`).join(' · ') }}
          </p>
        </div>

        <AppTextarea
          v-model="workDone"
          label="Что сделано"
          placeholder="Например: заменил картридж, прочистил печатающую головку, проверил тестовую печать"
          :rows="5"
          :maxlength="2000"
          :error="itemError"
          hint="Обязательное поле, до 2000 символов."
        />
      </div>

      <template #footer>
        <AppButton variant="secondary" @click="completingItem = null">Отмена</AppButton>
        <AppButton
          variant="success"
          :loading="itemSaving"
          :disabled="!workDone.trim()"
          @click="saveItemCompletion"
        >
          Отметить выполненной
        </AppButton>
      </template>
    </AppModal>

    <AppModal
      v-if="priceItem && order"
      title="Изменение стоимости услуги"
      description="Новая цена должна быть выше начальной. Укажите причину изменения."
      @close="priceItem = null"
    >
      <div class="space-y-4">
        <div class="rounded-xl border border-slate-200 bg-slate-50/60 p-3">
          <p class="text-sm font-medium text-slate-900">{{ priceItem.service_name }}</p>
          <p class="mt-1 text-xs text-slate-500">
            Текущая цена: {{ formatPrice(priceItem.unit_price, order.currency) }}
          </p>
          <p v-if="priceItem.initial_unit_price" class="mt-0.5 text-xs text-slate-500">
            Начальная цена: {{ formatPrice(priceItem.initial_unit_price, order.currency) }}
          </p>
        </div>

        <AppInput
          v-model="newItemPrice"
          label="Новая цена, ₽"
          type="number"
          :error="priceError"
        />

        <AppTextarea
          v-model="priceComment"
          label="Причина изменения"
          :rows="3"
          placeholder="Например: потребовалась замена дополнительного узла"
        />
      </div>

      <template #footer>
        <AppButton variant="secondary" @click="priceItem = null">Отмена</AppButton>
        <AppButton :loading="priceSaving" @click="saveItemPrice">
          Повысить цену
        </AppButton>
      </template>
    </AppModal>
  </div>
</template>
