<script setup lang="ts">
definePage({
  name: 'order-new',
  meta: { layout: 'app', requiresAuth: true, roles: ['client', 'manager', 'admin'], title: 'Новый заказ' },
})

import { message } from 'antdv-next'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import { ordersApi } from '@/api/orders'
import { servicesApi } from '@/api/services'
import { usersApi } from '@/api/users'
import ServiceOptionsFields from '@/components/domain/ServiceOptionsFields.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import AppTextarea from '@/components/ui/AppTextarea.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { useAuthStore } from '@/stores/auth'
import type {
  CreateOrderItemPayload,
  FulfillmentType,
  OrderEquipmentPayload,
  PaymentMethod,
  Service,
  User,
} from '@/types'
import { errorText } from '@/utils/errors'
import { formatPersonName, formatPrice } from '@/utils/format'

interface CartItem {
  key: string
  service: Service
  options: Record<string, string>
  comment: string
  quantity: number
  unitPrice: number
}

interface EquipmentDraft {
  key: string
  name: string
  model: string
  barcode: string
  serialNumber: string
  comment: string
}

const auth = useAuthStore()
const router = useRouter()

const canManageOrders = computed(
  () => auth.role === 'manager' || auth.role === 'admin',
)
const isDelivery = computed(() => form.fulfillment === 'delivery')

const services = ref<Service[]>([])
const clients = ref<User[]>([])
const engineers = ref<User[]>([])
const cartItems = ref<CartItem[]>([])
const equipmentItems = ref<EquipmentDraft[]>([])
const loading = ref(false)
const saving = ref(false)
const error = ref('')

const showAddService = ref(false)
const selectedServiceId = ref('')
const selectedOptions = ref<Record<string, string>>({})
const quantity = ref(1)
const addError = ref('')
const serviceComment = ref('')

const form = reactive({
  clientId: '',
  engineerId: '',
  contactName: formatPersonName(auth.user),
  contactPhone: auth.user?.phone ?? '',
  fulfillment: 'pickup' as FulfillmentType,
  address: '',
  comment: '',
  isAsap: false,
  dueDate: '',
  paymentMethod: 'cash' as PaymentMethod,
})

const selectedService = computed(
  () => services.value.find((service) => service.id === selectedServiceId.value) ?? null,
)

const clientOptions = computed(() =>
  clients.value.map((client) => ({ value: client.id, label: formatPersonName(client) })),
)

const engineerOptions = computed(() => [
  { value: '', label: 'Назначить позже' },
  ...engineers.value.map((engineer) => ({ value: engineer.id, label: formatPersonName(engineer) })),
])

const itemsCount = computed(() =>
  cartItems.value.reduce((total, item) => total + item.quantity, 0),
)
const cartTotal = computed(() =>
  cartItems.value.reduce((total, item) => total + item.quantity * item.unitPrice, 0),
)
const cartCurrency = computed(() => cartItems.value[0]?.service.currency ?? 'RUB')

const fulfillmentOptions: { value: FulfillmentType; label: string; hint: string }[] = [
  { value: 'pickup', label: 'Самовывоз', hint: 'Клиент привезёт оборудование сам' },
  { value: 'remote', label: 'Удалённо', hint: 'Работа выполняется без выезда' },
  { value: 'delivery', label: 'Доставка', hint: 'Нужен адрес и выезд инженера' },
]

const paymentOptions: { value: PaymentMethod; label: string; hint: string }[] = [
  { value: 'cash', label: 'Наличными', hint: 'Менеджер подтвердит оплату' },
  { value: 'online', label: 'Онлайн', hint: 'Онлайн-оплата пока недоступна' },
]

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    services.value = await servicesApi.list({ limit: 100 })
    if (canManageOrders.value) {
      const [clientPage, engineerPage] = await Promise.all([
        usersApi.list({ role: 'client', limit: 100 }),
        usersApi.list({ role: 'engineer', limit: 100 }),
      ])
      clients.value = clientPage.items
      engineers.value = engineerPage.items
    }
  } catch (e) {
    error.value = errorText(e, 'Не удалось загрузить каталог и участников')
  } finally {
    loading.value = false
  }
}

onMounted(load)


watch(
  () => form.clientId,
  (id) => {
    const client = clients.value.find((item) => item.id === id)
    if (!client) return
    form.contactName = formatPersonName(client)
    form.contactPhone = client.phone ?? ''
  },
)

watch(selectedServiceId, () => {
  selectedOptions.value = {}
  addError.value = ''
  serviceComment.value = ''
})


function openAddService(): void {
  selectedServiceId.value = services.value[0]?.id ?? ''
  selectedOptions.value = {}
  serviceComment.value = ''
  quantity.value = 1
  addError.value = ''
  showAddService.value = true
}

function choiceDelta(service: Service, key: string, value: string): number {
  const option = service.options.find((item) => item.key === key)
  if (!option || option.type !== 'select') return 0
  return option.choices?.find((choice) => choice.value === value)?.price_delta ?? 0
}

function unitPrice(service: Service, values: Record<string, string>): number {
  return service.options.reduce(
    (price, option) => price + choiceDelta(service, option.key, values[option.key] ?? ''),
    service.base_price,
  )
}

function optionSummary(service: Service, values: Record<string, string>): string {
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

function validateOptions(service: Service): boolean {
  for (const option of service.options) {
    const value = selectedOptions.value[option.key]?.trim() ?? ''
    if (option.required && !value) {
      addError.value = `Заполните опцию «${option.label}»`
      return false
    }
    if (option.type === 'select' && value && !option.choices?.some((choice) => choice.value === value)) {
      addError.value = `Недопустимое значение опции «${option.label}»`
      return false
    }
  }
  return true
}

async function addToCart(): Promise<void> {
  addError.value = ''
  const service = selectedService.value
  if (!service) {
    addError.value = 'Выберите услугу'
    return
  }
  if (!validateOptions(service)) return

  const count = Number(quantity.value)
  if (!Number.isInteger(count) || count < 1 || count > 1000) {
    addError.value = 'Количество должно быть от 1 до 1000'
    return
  }

  cartItems.value.push({
    key: `${service.id}-${Date.now()}-${cartItems.value.length}`,
    service,
    options: { ...selectedOptions.value },
    comment: serviceComment.value.trim(),
    quantity: count,
    unitPrice: unitPrice(service, selectedOptions.value),
  })
  showAddService.value = false
}

function removeItem(key: string): void {
  cartItems.value = cartItems.value.filter((item) => item.key !== key)
}

function addEquipment(): void {
  equipmentItems.value.push({
    key: `equipment-${Date.now()}-${equipmentItems.value.length}`,
    name: '',
    model: '',
    barcode: '',
    serialNumber: '',
    comment: '',
  })
}

function removeEquipment(key: string): void {
  equipmentItems.value = equipmentItems.value.filter((item) => item.key !== key)
}

function showError(text: string): void {
  error.value = text
  message.error(text)
}

async function submit(): Promise<void> {
  error.value = ''
  if (cartItems.value.length === 0) {
    showError('Добавьте хотя бы одну услугу')
    return
  }
  if (!form.contactName.trim() || !form.contactPhone.trim()) {
    showError('Укажите контактное лицо и телефон')
    return
  }
  if (isDelivery.value && !form.address.trim()) {
    showError('Для доставки нужен адрес')
    return
  }
  if (canManageOrders.value && !form.clientId) {
    showError('Выберите клиента')
    return
  }

  const items: CreateOrderItemPayload[] = cartItems.value.map((item) => ({
    service_id: item.service.id,
    ...(item.comment ? { comment: item.comment } : {}),
    options: item.options,
    quantity: item.quantity,
  }))

  const equipment: OrderEquipmentPayload[] = []
  for (const item of equipmentItems.value) {
    const name = item.name.trim()
    const model = item.model.trim()
    const barcode = item.barcode.trim()
    const serialNumber = item.serialNumber.trim()
    const comment = item.comment.trim()
    if (!name && !model && !barcode && !serialNumber && !comment) continue
    if (!name) {
      showError('Укажите название оборудования')
      return
    }
    if (!barcode) {
      showError('Укажите штрихкод оборудования')
      return
    }
    equipment.push({
      name,
      model,
      barcode,
      serial_number: serialNumber,
      comment,
    })
  }

  saving.value = true
  try {
    const order = await ordersApi.create({
      items,
      equipment,
      ...(canManageOrders.value && form.clientId ? { client_id: form.clientId } : {}),
      ...(canManageOrders.value && form.engineerId ? { engineer_id: form.engineerId } : {}),
      contact_name: form.contactName.trim(),
      contact_phone: form.contactPhone.trim(),
      fulfillment_type: form.fulfillment,
      address: isDelivery.value ? form.address.trim() : '',
      comment: form.comment.trim(),
      is_asap: form.isAsap,
      due_date: form.dueDate ? new Date(form.dueDate).toISOString() : null,
      payment_method: form.paymentMethod,
    })
    await router.push({ name: 'order-detail', params: { id: order.id } })
  } catch (e) {
    showError(errorText(e, 'Не удалось создать заказ'))
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div>
    <PageHeader
      title="Новый заказ"
      description="Соберите корзину из одной или нескольких услуг и оформите заказ."
    >
      <template #actions>
        <AppButton to="/orders" variant="ghost">
        <template #icon><AppIcon name="arrow-left" class="size-4" /></template>
          К списку
        </AppButton>
      </template>
    </PageHeader>

    <p v-if="error" class="mb-5 rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700" role="alert">
      {{ error }}
    </p>

    <div class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
      <form class="space-y-5" @submit.prevent="submit">
        <AppCard>
          <div class="flex items-start justify-between gap-3 border-b border-slate-100 px-5 py-4">
            <div>
              <h2 class="text-sm font-semibold text-slate-900">Корзина</h2>
              <p class="mt-0.5 text-xs text-slate-500">Можно добавить несколько услуг в один заказ.</p>
            </div>
            <span class="rounded-full bg-slate-100 px-2.5 py-1 text-xs font-medium text-slate-600">
              {{ itemsCount }} поз.
            </span>
          </div>

          <div v-if="canManageOrders" class="grid gap-4 border-b border-slate-100 p-5 sm:grid-cols-2">
            <AppSelect
              v-model="form.clientId"
              label="Клиент"
              :options="clientOptions"
              placeholder="Клиент не выбран"
            />
            <AppSelect
              v-model="form.engineerId"
              label="Инженер"
              :options="engineerOptions"
              placeholder="Назначить позже"
            />
          </div>

          <div class="p-5 flex flex-col gap-4">
            <div v-if="cartItems.length" class="space-y-3">
              <div
                v-for="item in cartItems"
                :key="item.key"
                class="flex items-start justify-between gap-4 rounded-xl border border-slate-200 p-3.5"
              >
                <div class="min-w-0">
                  <p class="text-sm font-medium text-slate-900">{{ item.service.name }}</p>
                  <p v-if="optionSummary(item.service, item.options)" class="mt-0.5 text-xs text-slate-500">
                    {{ optionSummary(item.service, item.options) }}
                  </p>
                  <p class="mt-1 text-xs text-slate-500">
                    {{ item.quantity }} × {{ formatPrice(item.unitPrice, item.service.currency) }}
                  </p>
                </div>
                <div class="flex items-center gap-3">
                  <span class="text-sm font-semibold tabular-nums text-slate-900">
                    {{ formatPrice(item.quantity * item.unitPrice, item.service.currency) }}
                  </span>
                  <a-button
                    type="text"
                    danger
                    shape="circle"
                    size="small"
                    aria-label="Удалить позицию"
                    @click="removeItem(item.key)"
                  >
        <template #icon><AppIcon name="close" class="size-4" /></template>
                  </a-button>
                </div>
              </div>
            </div>

            <div
              v-else
              class="rounded-xl border border-dashed border-slate-300 bg-slate-50/60 px-6 py-8 text-center"
            >
              <AppIcon name="catalog" class="mx-auto size-8 text-slate-300" />
              <p class="mt-3 text-sm font-medium text-slate-700">Корзина пуста</p>
              <p class="mt-1 text-xs text-slate-500">
                Добавьте услугу из каталога — в заказе может быть несколько позиций.
              </p>
            </div>

            <AppButton variant="secondary" size="sm" class="mt-3" :disabled="loading" @click="openAddService">
        <template #icon><AppIcon name="plus" class="size-4" /></template>
              Добавить услугу
            </AppButton>
          </div>

          <div class="flex items-center justify-between gap-4 border-t border-slate-100 bg-slate-50/60 px-5 py-3.5">
            <span class="text-sm text-slate-500">Итого по корзине</span>
            <span class="text-lg font-semibold tabular-nums text-slate-900">
              {{ cartItems.length ? formatPrice(cartTotal, cartCurrency) : '—' }}
            </span>
          </div>
        </AppCard>

        <AppCard>
          <div class="border-b border-slate-100 px-5 py-4">
            <h2 class="text-sm font-semibold text-slate-900">Получение</h2>
          </div>

          <div class="space-y-4 p-5">
            <div class="grid gap-3 sm:grid-cols-3">
              <div
                v-for="option in fulfillmentOptions"
                :key="option.value"
                class="flex cursor-pointer gap-3 rounded-xl border p-3 transition"
                :class="
                  form.fulfillment === option.value
                    ? 'border-brand-500 bg-brand-50/60 ring-1 ring-brand-500'
                    : 'border-slate-200 hover:border-slate-300'
                "
                @click="form.fulfillment = option.value"
              >
                <a-radio
                  :checked="form.fulfillment === option.value"
                  @change="form.fulfillment = option.value"
                />
                <span class="min-w-0">
                  <span class="block text-sm font-medium text-slate-900">{{ option.label }}</span>
                  <span class="mt-0.5 block text-xs leading-relaxed text-slate-500">{{ option.hint }}</span>
                </span>
              </div>
            </div>

            <AppInput
              v-if="isDelivery"
              v-model="form.address"
              label="Адрес"
              placeholder="Город, улица, дом, офис"
              required
            />

            <div class="grid gap-4 sm:grid-cols-2">
              <AppInput v-model="form.contactName" label="Контактное лицо" required />
              <AppInput v-model="form.contactPhone" label="Телефон" type="tel" required />
            </div>
          </div>
        </AppCard>

        <AppCard>
          <div class="flex items-center justify-between gap-3 border-b border-slate-100 px-5 py-4">
            <div>
              <h2 class="text-sm font-semibold text-slate-900">Оборудование клиента</h2>
              <p class="mt-0.5 text-xs text-slate-500">Каждая единица оборудования добавляется отдельно.</p>
            </div>
            <AppButton variant="secondary" size="sm" @click="addEquipment">
              <template #icon><AppIcon name="plus" class="size-4" /></template>
              Добавить
            </AppButton>
          </div>

          <div class="space-y-3 p-5">
            <div
              v-if="equipmentItems.length === 0"
              class="rounded-xl border border-dashed border-slate-300 px-4 py-5 text-center text-sm text-slate-500"
            >
              Оборудование не добавлено. Это необязательно.
            </div>

            <div
              v-for="item in equipmentItems"
              :key="item.key"
              class="space-y-3 rounded-xl border border-slate-200 p-3"
            >
              <div class="grid gap-3 sm:grid-cols-2">
                <AppInput v-model="item.name" label="Название" placeholder="Принтер HP LaserJet" required />
                <AppInput v-model="item.model" label="Модель" placeholder="LaserJet Pro M404dn" />
              </div>
              <div class="grid gap-3 sm:grid-cols-2">
                <AppInput v-model="item.barcode" label="Штрихкод" placeholder="Штрихкод единицы" required />
                <AppInput v-model="item.serialNumber" label="Серийный номер" placeholder="S/N" />
              </div>
              <div class="grid gap-3 sm:grid-cols-[1fr_auto] sm:items-end">
                <AppInput v-model="item.comment" label="Комментарий" placeholder="Состояние, комплектация" />
                <a-button
                  type="text"
                  danger
                  shape="circle"
                  aria-label="Удалить оборудование"
                  @click="removeEquipment(item.key)"
                >
                  <template #icon><AppIcon name="close" class="size-4" /></template>
                </a-button>
              </div>
            </div>
          </div>
        </AppCard>

        <AppCard>
          <div class="border-b border-slate-100 px-5 py-4">
            <h2 class="text-sm font-semibold text-slate-900">Детали и сроки</h2>
          </div>

          <div class="p-5 flex flex-col gap-4">
            <AppTextarea v-model="form.comment" label="Комментарий" placeholder="Опишите проблему или пожелания" />
            <AppCheckbox v-model="form.isAsap" label="Как можно скорее" description="Заказ будет помечен как срочный" />
            <div>
              <label class="mb-1.5 block text-sm font-medium text-slate-700">Дата и время выполнения</label>
              <input
                v-model="form.dueDate"
                type="datetime-local"
                step="60"
                class="block h-11 w-full rounded-xl border border-slate-200 bg-white px-3.5 text-sm text-slate-900 shadow-sm outline-none transition focus:border-brand-500 focus:ring-4 focus:ring-brand-500/10"
              />
            </div>
          </div>
        </AppCard>

        <AppCard>
          <div class="border-b border-slate-100 px-5 py-4">
            <h2 class="text-sm font-semibold text-slate-900">Оплата</h2>
          </div>

          <div class="grid gap-3 p-5 sm:grid-cols-2">
            <div
              v-for="option in paymentOptions"
              :key="option.value"
              class="flex cursor-pointer gap-3 rounded-xl border p-3 transition"
              :class="
                form.paymentMethod === option.value
                  ? 'border-brand-500 bg-brand-50/60 ring-1 ring-brand-500'
                  : 'border-slate-200 hover:border-slate-300'
              "
              @click="form.paymentMethod = option.value"
            >
              <a-radio
                :checked="form.paymentMethod === option.value"
                @change="form.paymentMethod = option.value"
              />
              <span>
                <span class="block text-sm font-medium text-slate-900">{{ option.label }}</span>
                <span class="mt-0.5 block text-xs text-slate-500">{{ option.hint }}</span>
              </span>
            </div>
          </div>
        </AppCard>
      </form>

      <aside class="lg:sticky lg:top-10 lg:self-start">
        <AppCard>
          <div class="p-5">
            <h2 class="text-sm font-semibold text-slate-900">Итого</h2>
            <dl class="mt-4 space-y-2.5 text-sm">
              <div class="flex items-center justify-between gap-4">
                <dt class="text-slate-500">Позиции</dt>
                <dd class="tabular-nums font-medium text-slate-900">{{ itemsCount }}</dd>
              </div>
              <div class="flex items-center justify-between gap-4">
                <dt class="text-slate-500">Услуги</dt>
                <dd class="tabular-nums font-medium text-slate-900">{{ cartItems.length }}</dd>
              </div>
            </dl>
            <div class="mt-4 border-t border-slate-100 pt-4">
              <p class="text-xs text-slate-500">К оплате</p>
              <p class="mt-1 text-3xl font-semibold tracking-tight text-slate-900">
                {{ cartItems.length ? formatPrice(cartTotal, cartCurrency) : '—' }}
              </p>
            </div>
            <AppButton block class="mt-4" type="button" :loading="saving" :disabled="cartItems.length === 0" @click="submit">
              Оформить заказ
            </AppButton>
            <p v-if="cartItems.length === 0" class="mt-2 text-center text-xs text-slate-400">
              Добавьте хотя бы одну услугу в корзину
            </p>
          </div>
        </AppCard>
      </aside>
    </div>

    <AppModal
      v-if="showAddService"
      title="Добавить услугу"
      description="Выберите услугу, значения опций и количество."
      @close="showAddService = false"
    >
      <div v-if="loading" class="py-6 text-center text-sm text-slate-500">Загрузка…</div>
      <div v-else-if="services.length === 0" class="rounded-xl border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500">
        В каталоге пока нет активных услуг.
      </div>
      <div v-else class="space-y-4">
        <AppSelect
          v-model="selectedServiceId"
          label="Услуга"
          :options="services.map((service) => ({ value: service.id, label: service.name }))"
        />

        <div v-if="selectedService" class="rounded-xl border border-slate-200 p-3">
          <div class="flex items-center justify-between gap-3">
            <p class="text-sm font-medium text-slate-900">{{ selectedService.name }}</p>
            <span class="text-sm font-semibold text-slate-900">
              {{ formatPrice(unitPrice(selectedService, selectedOptions), selectedService.currency) }}
            </span>
          </div>
          <p v-if="selectedService.description" class="mt-1 text-xs text-slate-500">
            {{ selectedService.description }}
          </p>

          <div class="mt-3">
            <ServiceOptionsFields
              v-model="selectedOptions"
              :options="selectedService.options"
            />
          </div>
        </div>

        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Количество</label>
          <a-input-number
            v-model:value="quantity"
            :min="1"
            :max="1000"
            class="w-full"
            size="large"
          />
        </div>

        <AppTextarea
          v-model="serviceComment"
          label="Комментарий к услуге"
          :rows="2"
          placeholder="Общий комментарий клиента к этой услуге"
        />

        <p v-if="addError" class="rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
          {{ addError }}
        </p>
      </div>

      <template #footer>
        <AppButton variant="secondary" @click="showAddService = false">Отмена</AppButton>
        <AppButton :disabled="!selectedService" @click="addToCart">Добавить</AppButton>
      </template>
    </AppModal>
  </div>
</template>
