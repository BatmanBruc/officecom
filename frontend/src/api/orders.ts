import type {
  AssignOrderPayload,
  CreateOrderPayload,
  Order,
  OrderListParams,
  OrderStatus,
  Paginated,
  PublicOrder,
  UpdateOrderPayload,
} from '@/types'
import { http } from './client'
import {
  cacheItemKey,
  cacheKey,
  withOfflineCache,
  writeOfflineCache,
} from './offlineCache'

function rememberOrder(order: Order): Order {
  writeOfflineCache(cacheItemKey('orders:get', order.id), order)
  writeOfflineCache(cacheItemKey('orders:item', order.id), order)
  return order
}

async function orderRequest(request: Promise<{ data: Order }>): Promise<Order> {
  const { data } = await request
  return rememberOrder(data)
}

export const ordersApi = {
  async exportJson(
    params: Omit<OrderListParams, 'page' | 'limit'> = {},
  ): Promise<Blob> {
    const { data } = await http.get<Blob>('/orders/export', {
      params,
      responseType: 'blob',
    })
    return data
  },

  async list(params: OrderListParams = {}): Promise<Paginated<Order>> {
    const data = await withOfflineCache(cacheKey('orders:list', params), async () => {
      const response = await http.get<Paginated<Order>>('/orders', { params })
      return response.data
    })
    for (const item of data.items) {
      writeOfflineCache(cacheItemKey('orders:item', item.id), item)
    }
    return data
  },

  async get(id: string): Promise<Order> {
    return withOfflineCache(
      cacheItemKey('orders:get', id),
      async () => {
        const { data } = await http.get<Order>(`/orders/${id}`)
        return data
      },
      [cacheItemKey('orders:item', id)],
    )
  },

  async create(payload: CreateOrderPayload): Promise<Order> {
    return orderRequest(http.post<Order>('/orders', payload))
  },

  async update(id: string, payload: UpdateOrderPayload): Promise<Order> {
    return orderRequest(http.patch<Order>(`/orders/${id}`, payload))
  },

  async remove(id: string): Promise<void> {
    await http.delete(`/orders/${id}`)
  },

  async setStatus(id: string, status: OrderStatus, comment = ''): Promise<Order> {
    return orderRequest(http.post<Order>(`/orders/${id}/status`, { status, comment }))
  },

  async claim(id: string): Promise<Order> {
    return orderRequest(http.post<Order>(`/orders/${id}/claim`))
  },

  async assign(id: string, payload: AssignOrderPayload): Promise<Order> {
    return orderRequest(http.post<Order>(`/orders/${id}/assign`, payload))
  },

  async completeItem(orderId: string, itemId: string, workDone: string): Promise<Order> {
    return orderRequest(
      http.post<Order>(`/orders/${orderId}/items/${itemId}/complete`, {
        work_done: workDone,
      }),
    )
  },

  async updateItemPrice(
    orderId: string,
    itemId: string,
    price: number,
    comment = '',
  ): Promise<Order> {
    return orderRequest(
      http.patch<Order>(`/orders/${orderId}/items/${itemId}/price`, {
        price,
        comment,
      }),
    )
  },

  async addProduct(
    orderId: string,
    productId: string,
    quantity: number,
    equipmentId?: number,
  ): Promise<Order> {
    return orderRequest(
      http.post<Order>(`/orders/${orderId}/products`, {
        product_id: productId,
        ...(equipmentId ? { equipment_id: equipmentId } : {}),
        quantity,
      }),
    )
  },

  async addEquipment(orderId: string, equipmentId: number): Promise<Order> {
    return orderRequest(
      http.post<Order>(`/orders/${orderId}/products`, {
        equipment_id: equipmentId,
        quantity: 1,
      }),
    )
  },

  async removeProduct(orderId: string, orderProductId: string): Promise<Order> {
    return orderRequest(
      http.delete<Order>(`/orders/${orderId}/products/${orderProductId}`),
    )
  },

  async createReturn(
    orderId: string,
    payload: {
      target_type?: 'product'
      order_product_id: string
      reason: string
      final: boolean
      amount: number
    },
  ): Promise<Order> {
    return orderRequest(http.post<Order>(`/orders/${orderId}/returns`, payload))
  },

  async updateReturn(
    orderId: string,
    returnId: string,
    payload: { reason?: string; final?: boolean; amount?: number },
  ): Promise<Order> {
    return orderRequest(
      http.patch<Order>(`/orders/${orderId}/returns/${returnId}`, payload),
    )
  },

  async confirmPayment(id: string): Promise<Order> {
    return orderRequest(http.post<Order>(`/orders/${id}/confirm-payment`))
  },

  async recordPayment(
    id: string,
    payload: { amount: number; method: string; comment?: string },
  ): Promise<Order> {
    return orderRequest(http.post<Order>(`/orders/${id}/payments`, payload))
  },

  async recordRefund(
    id: string,
    payload: { amount: number; method: string; comment?: string },
  ): Promise<Order> {
    return orderRequest(http.post<Order>(`/orders/${id}/refunds`, payload))
  },

  async addExtraCharge(
    id: string,
    payload: { amount: number; comment: string },
  ): Promise<Order> {
    return orderRequest(http.post<Order>(`/orders/${id}/extra-charges`, payload))
  },

  async removeExtraCharge(id: string, extraId: string): Promise<Order> {
    return orderRequest(http.delete<Order>(`/orders/${id}/extra-charges/${extraId}`))
  },

  async issueEquipment(id: string, productIds: string[]): Promise<Order> {
    return orderRequest(
      http.post<Order>(`/orders/${id}/equipment/issue`, { product_ids: productIds }),
    )
  },

  async publicGet(token: string): Promise<PublicOrder> {
    return withOfflineCache(cacheKey('orders:public', token), async () => {
      const { data } = await http.get<PublicOrder>(`/public/orders/${token}`)
      return data
    })
  },
}
