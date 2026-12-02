import type { BadgeTone } from '@/types/ui'
import type {
  FulfillmentType,
  OrderStatus,
  PaymentMethod,
  PaymentStatus,
} from '@/types'

export const ORDER_STATUS_META: Record<
  OrderStatus,
  { code: number; label: string; tone: BadgeTone; description: string }
> = {
  new: {
    code: 1,
    label: 'Новый',
    tone: 'info',
    description: 'Заказ создан и ожидает обработки',
  },
  ready_for_work: {
    code: 3,
    label: 'Готов к работе',
    tone: 'info',
    description: 'Заказ можно брать в работу',
  },
  waiting: {
    code: 4,
    label: 'Ожидает',
    tone: 'warning',
    description: 'Ожидание запчастей или действий клиента',
  },
  return_to_client: {
    code: 5,
    label: 'Возврат клиенту',
    tone: 'neutral',
    description: 'Оборудование возвращено клиенту',
  },
  issued: {
    code: 6,
    label: 'Отдан',
    tone: 'success',
    description: 'Оборудование выдано клиенту',
  },
  ready: {
    code: 7,
    label: 'Готов',
    tone: 'success',
    description: 'Работа выполнена, заказ готов',
  },
  return_from_client: {
    code: 8,
    label: 'Возврат от клиента',
    tone: 'danger',
    description: 'Клиент вернул оборудование',
  },
  in_work: {
    code: 9,
    label: 'В работе',
    tone: 'warning',
    description: 'Инженер выполняет работу',
  },
}

export const ORDER_STATUS_OPTIONS: { value: OrderStatus; label: string }[] = (
  Object.entries(ORDER_STATUS_META) as [OrderStatus, (typeof ORDER_STATUS_META)[OrderStatus]][]
)
  .sort(([, left], [, right]) => left.code - right.code)
  .map(([value, meta]) => ({
    value,
    label: `${meta.code} · ${meta.label}`,
  }))

export const ORDER_STATUS_FILTERS: { value: OrderStatus | 'all'; label: string }[] = [
  { value: 'all', label: 'Все' },
  ...ORDER_STATUS_OPTIONS.map((item) => ({
    value: item.value,
    label: item.label,
  })),
]

export const FULFILLMENT_LABELS: Record<FulfillmentType, string> = {
  pickup: 'Самовывоз',
  remote: 'Удалённо',
  delivery: 'Доставка',
}

export const FULFILLMENT_HINTS: Record<FulfillmentType, string> = {
  pickup: 'Клиент привезёт оборудование сам',
  remote: 'Работа выполняется удалённо',
  delivery: 'Нужен адрес и выезд инженера',
}

export const PAYMENT_METHOD_LABELS: Record<PaymentMethod, string> = {
  cash: 'Наличными',
  online: 'Онлайн',
}

export const PAYMENT_STATUS_META: Record<
  PaymentStatus,
  { label: string; tone: BadgeTone }
> = {
  unpaid: { label: 'Не оплачен', tone: 'warning' },
  paid: { label: 'Оплачен', tone: 'success' },
  refunded: { label: 'Возврат', tone: 'neutral' },
}
