import type { BadgeTone } from '@/types/ui'
import type {
  FulfillmentType,
  OrderStatus,
  PaymentMethod,
  PaymentStatus,
  TaskStatus,
} from '@/types'

export const ORDER_STATUS_META: Record<
  OrderStatus,
  { code: number; label: string; tone: BadgeTone; description: string }
> = {
  new: {
    code: 1,
    label: 'Новый',
    tone: 'info',
    description: 'Заказ создан клиентом или как черновик менеджера',
  },
  formed: {
    code: 2,
    label: 'Оформленный',
    tone: 'info',
    description: 'Заказ оформлен, инженер может взять задачи в работу',
  },
  ready: {
    code: 3,
    label: 'Готов',
    tone: 'success',
    description: 'Все задачи выполнены или закрыты возвратом',
  },
  completed: {
    code: 4,
    label: 'Завершён',
    tone: 'success',
    description: 'Заказ оплачен и завершён',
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
  delivery: 'Выезд',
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

export const TASK_STATUS_META: Record<
  TaskStatus,
  { label: string; tone: BadgeTone; description: string }
> = {
  created: {
    label: 'Создан',
    tone: 'info',
    description: 'Задача создана и ожидает назначения инженера',
  },
  postponed: {
    label: 'Отложен',
    tone: 'warning',
    description: 'Задача временно отложена, причина обязательна',
  },
  returned: {
    label: 'Возвращен',
    tone: 'neutral',
    description: 'Возврат оформлен, причина обязательна',
  },
  in_progress: {
    label: 'В работе',
    tone: 'warning',
    description: 'Инженер выполняет задачу',
  },
  done: {
    label: 'Выполнено',
    tone: 'success',
    description: 'Работа по задаче выполнена',
  },
  refused: {
    label: 'Отказ',
    tone: 'danger',
    description: 'Клиент отказался от оплаты или запросил возврат',
  },
}
