import type {
  OrderTask,
  OrderTaskPayload,
  Paginated,
  TaskHistoryItem,
  TaskScanResult,
  TaskStatus,
} from '@/types'
import { http } from './client'

export interface TaskListParams {
  page?: number
  limit?: number
  search?: string
  status?: TaskStatus
  task_type_code?: string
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

  async createStandalone(payload: {
    task_type_id: string
    engineer_id?: string
    equipment_ids?: number[]
    service_selections?: {
      task_type_service_id: string
      service_id: string
    }[]
    product_selections?: {
      task_type_product_id: string
      product_id: string
    }[]
    comment?: string
    due_date?: string | null
  }): Promise<OrderTask> {
    const { data } = await http.post<OrderTask>('/tasks', payload)
    return data
  },

  async claim(id: string): Promise<OrderTask> {
    const { data } = await http.post<OrderTask>(`/tasks/${id}/claim`)
    return data
  },

  async scan(id: string, barcode: string): Promise<TaskScanResult> {
    const { data } = await http.post<TaskScanResult>(`/tasks/${id}/scan`, { barcode })
    return data
  },

  async events(id: string): Promise<TaskHistoryItem[]> {
    const { data } = await http.get<{ items: TaskHistoryItem[] }>(`/tasks/${id}/events`)
    return data.items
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

  async remove(id: string): Promise<void> {
    await http.delete(`/tasks/${id}`)
  },
}
