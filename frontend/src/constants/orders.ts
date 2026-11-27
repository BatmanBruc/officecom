import type { BadgeTone } from '@/types/ui'
import type {
  FulfillmentType,
  OrderStatus,
  PaymentMethod,
  PaymentStatus,
} from '@/types'

export const ORDER_STATUS_META: Record<
  OrderStatus,
  { label: string; tone: BadgeTone; description: string }
> = {
  new: {
    label: 'Новый',
    tone: 'info',
    description: 'Заказ создан и ожидает инженера',
  },
  in_progress: {
    label: 'В работе',
    tone: 'warning',
    description: 'Инженер уже выполняет заказ',
  },
  completed: {
    label: 'Выполнен',
    tone: 'success',
    description: 'Работа завершена',
  },
  canceled: {
    label: 'Отменён',
    tone: 'neutral',
    description: 'Заказ отменён',
  },
}

export const ORDER_STATUS_FILTERS: { value: OrderStatus | 'all'; label: string }[] = [
  { value: 'all', label: 'Все' },
  { value: 'new', label: 'Новые' },
  { value: 'in_progress', label: 'В работе' },
  { value: 'completed', label: 'Выполненные' },
  { value: 'canceled', label: 'Отменённые' },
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
