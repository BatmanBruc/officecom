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

export interface PaymentInit {
  payment_url: string
  payment_id: string
}

export const ordersApi = {
  async list(params: OrderListParams = {}): Promise<Paginated<Order>> {
    const { data } = await http.get<Paginated<Order>>('/orders', { params })
    return data
  },

  async get(id: string): Promise<Order> {
    const { data } = await http.get<Order>(`/orders/${id}`)
    return data
  },

  async create(payload: CreateOrderPayload): Promise<Order> {
    const { data } = await http.post<Order>('/orders', payload)
    return data
  },

  async update(id: string, payload: UpdateOrderPayload): Promise<Order> {
    const { data } = await http.patch<Order>(`/orders/${id}`, payload)
    return data
  },

  async setStatus(id: string, status: OrderStatus, comment = ''): Promise<Order> {
    const { data } = await http.post<Order>(`/orders/${id}/status`, { status, comment })
    return data
  },

  async claim(id: string): Promise<Order> {
    const { data } = await http.post<Order>(`/orders/${id}/claim`)
    return data
  },

  async assign(id: string, payload: AssignOrderPayload): Promise<Order> {
    const { data } = await http.post<Order>(`/orders/${id}/assign`, payload)
    return data
  },

  async completeItem(orderId: string, itemId: string, workDone: string): Promise<Order> {
    const { data } = await http.post<Order>(`/orders/${orderId}/items/${itemId}/complete`, {
      work_done: workDone,
    })
    return data
  },

  async updateItemPrice(
    orderId: string,
    itemId: string,
    price: number,
    comment = '',
  ): Promise<Order> {
    const { data } = await http.patch<Order>(`/orders/${orderId}/items/${itemId}/price`, {
      price,
      comment,
    })
    return data
  },

  async addProduct(
    orderId: string,
    productId: string,
    quantity: number,
    equipmentId?: number,
  ): Promise<Order> {
    const { data } = await http.post<Order>(`/orders/${orderId}/products`, {
      product_id: productId,
      ...(equipmentId ? { equipment_id: equipmentId } : {}),
      quantity,
    })
    return data
  },

  async addEquipment(orderId: string, equipmentId: number): Promise<Order> {
    const { data } = await http.post<Order>(`/orders/${orderId}/products`, {
      equipment_id: equipmentId,
      quantity: 1,
    })
    return data
  },

  async removeProduct(orderId: string, orderProductId: string): Promise<Order> {
    const { data } = await http.delete<Order>(`/orders/${orderId}/products/${orderProductId}`)
    return data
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
    const { data } = await http.post<Order>(`/orders/${orderId}/returns`, payload)
    return data
  },

  async updateReturn(
    orderId: string,
    returnId: string,
    payload: { reason?: string; final?: boolean; amount?: number },
  ): Promise<Order> {
    const { data } = await http.patch<Order>(`/orders/${orderId}/returns/${returnId}`, payload)
    return data
  },

  async confirmPayment(id: string): Promise<Order> {
    const { data } = await http.post<Order>(`/orders/${id}/confirm-payment`)
    return data
  },

  async initiatePayment(id: string): Promise<PaymentInit> {
    const { data } = await http.post<PaymentInit>(`/orders/${id}/payment`)
    return data
  },

  async publicGet(token: string): Promise<PublicOrder> {
    const { data } = await http.get<PublicOrder>(`/public/orders/${token}`)
    return data
  },
}
