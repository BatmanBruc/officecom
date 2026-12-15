import type { OrderTask, OrderTaskPayload, Paginated, TaskStatus } from '@/types'
import { http } from './client'

export interface TaskListParams {
  page?: number
  limit?: number
  search?: string
  status?: TaskStatus
  order_id?: string
  engineer_id?: string
  has_equipment?: boolean
}

export const tasksApi = {
  async list(params: TaskListParams = {}): Promise<Paginated<OrderTask>> {
    const { data } = await http.get<Paginated<OrderTask>>('/tasks', { params })
    return data
  },

  async get(id: string): Promise<OrderTask> {
    const { data } = await http.get<OrderTask>(`/tasks/${id}`)
    return data
  },

  async create(orderId: string, payload: OrderTaskPayload): Promise<OrderTask> {
    const { data } = await http.post<OrderTask>(`/orders/${orderId}/tasks`, payload)
    return data
  },

  async update(
    id: string,
    payload: {
      engineer_id?: string | null
      clear_engineer?: boolean
      status?: TaskStatus
      work_done?: string
      postpone_reason?: string
      return_reason?: string
      refund_amount?: number
      refund_final?: boolean
      comment?: string
      due_date?: string | null
    },
  ): Promise<OrderTask> {
    const { data } = await http.patch<OrderTask>(`/tasks/${id}`, payload)
    return data
  },

  async updateComposition(
    id: string,
    payload: {
      services?: { task_type_service_id: string; service_id: string }[]
      products?: { task_type_product_id: string; product_id: string }[]
    },
  ): Promise<OrderTask> {
    const { data } = await http.patch<OrderTask>(`/tasks/${id}/composition`, payload)
    return data
  },
}
