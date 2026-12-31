import type {
  OrderTask,
  OrderTaskPayload,
  OrderTaskServiceSelection,
  Paginated,
  TaskHistoryItem,
  TaskScanResult,
  TaskStatus,
} from '@/types'
import { http } from './client'
import {
  cacheItemKey,
  cacheKey,
  withOfflineCache,
  writeOfflineCache,
} from './offlineCache'

function rememberTask(task: OrderTask): OrderTask {
  writeOfflineCache(cacheItemKey('tasks:get', task.id), task)
  writeOfflineCache(cacheItemKey('tasks:item', task.id), task)
  return task
}

async function taskRequest(request: Promise<{ data: OrderTask }>): Promise<OrderTask> {
  const { data } = await request
  return rememberTask(data)
}

export interface TaskListParams {
  page?: number
  limit?: number
  search?: string
  status?: TaskStatus
  task_type_code?: string
  order_id?: string
  engineer_id?: string
  has_equipment?: boolean
  equipment_id?: number
}

export const tasksApi = {
  async list(params: TaskListParams = {}): Promise<Paginated<OrderTask>> {
    const data = await withOfflineCache(cacheKey('tasks:list', params), async () => {
      const response = await http.get<Paginated<OrderTask>>('/tasks', { params })
      return response.data
    })
    for (const item of data.items) rememberTask(item)
    return data
  },

  async get(id: string): Promise<OrderTask> {
    return withOfflineCache(
      cacheItemKey('tasks:get', id),
      async () => {
        const { data } = await http.get<OrderTask>(`/tasks/${id}`)
        return data
      },
      [cacheItemKey('tasks:item', id)],
    )
  },

  async create(orderId: string, payload: OrderTaskPayload): Promise<OrderTask> {
    return taskRequest(http.post<OrderTask>(`/orders/${orderId}/tasks`, payload))
  },

  async createStandalone(payload: {
    task_type_id: string
    engineer_id?: string
    equipment_ids?: number[]
    service_selections?: OrderTaskServiceSelection[]
    product_selections?: {
      task_type_product_id: string
      product_id: string
    }[]
    comment?: string
    due_date?: string | null
    attributes?: Record<string, unknown>
  }): Promise<OrderTask> {
    return taskRequest(http.post<OrderTask>('/tasks', payload))
  },

  async claim(id: string): Promise<OrderTask> {
    return taskRequest(http.post<OrderTask>(`/tasks/${id}/claim`))
  },

  async scan(id: string, barcode: string): Promise<TaskScanResult> {
    const { data } = await http.post<TaskScanResult>(`/tasks/${id}/scan`, { barcode })
    rememberTask(data.task)
    return data
  },

  async events(id: string): Promise<TaskHistoryItem[]> {
    return withOfflineCache(cacheKey('tasks:events', id), async () => {
      const { data } = await http.get<{ items: TaskHistoryItem[] }>(`/tasks/${id}/events`)
      return data.items
    })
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
      attributes?: Record<string, unknown>
    },
  ): Promise<OrderTask> {
    return taskRequest(http.patch<OrderTask>(`/tasks/${id}`, payload))
  },

  async updateComposition(
    id: string,
    payload: {
      services?: OrderTaskServiceSelection[]
      products?: { task_type_product_id: string; product_id: string; quantity?: number }[]
    },
  ): Promise<OrderTask> {
    return taskRequest(http.patch<OrderTask>(`/tasks/${id}/composition`, payload))
  },

  async updateServiceQuantity(
    id: string,
    serviceId: string,
    payload: { quantity: number; reason?: string },
  ): Promise<OrderTask> {
    return taskRequest(
      http.patch<OrderTask>(`/tasks/${id}/services/${serviceId}/quantity`, payload),
    )
  },

  async addProduct(
    taskId: string,
    payload: { product_id: string; quantity: number },
  ): Promise<OrderTask> {
    return taskRequest(http.post<OrderTask>(`/tasks/${taskId}/products`, payload))
  },

  async updateProductQuantity(
    taskId: string,
    productItemId: string,
    payload: { quantity: number },
  ): Promise<OrderTask> {
    return taskRequest(
      http.patch<OrderTask>(`/tasks/${taskId}/products/${productItemId}/quantity`, payload),
    )
  },

  async removeProduct(taskId: string, productItemId: string): Promise<OrderTask> {
    return taskRequest(
      http.delete<OrderTask>(`/tasks/${taskId}/products/${productItemId}`),
    )
  },

  async removeService(taskId: string, serviceId: string): Promise<OrderTask> {
    return taskRequest(
      http.delete<OrderTask>(`/tasks/${taskId}/services/${serviceId}`),
    )
  },

  async remove(id: string): Promise<void> {
    await http.delete(`/tasks/${id}`)
  },
}
