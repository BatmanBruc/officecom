import type {
  TaskType,
  TaskTypeEquipment,
  TaskTypeField,
  TaskTypeFieldOption,
  TaskTypeProduct,
  TaskTypeService,
} from '@/types'
import { http } from './client'
import {
  cacheItemKey,
  cacheKey,
  withOfflineCache,
  writeOfflineCache,
} from './offlineCache'

export interface CreateTaskTypePayload {
  code: string
  name: string
  description?: string
  is_active?: boolean
}

export interface UpdateTaskTypeMetaPayload {
  code: string
  name: string
  description?: string
  is_active: boolean
}

export interface CreateTaskTypeFieldPayload {
  field_key: string
  label: string
  data_type: string
  required?: boolean
  sort_order?: number
  options?: {
    value: string
    label: string
    sort_order?: number
  }[]
}

export const taskTypesApi = {
  async list(includeInactive = false): Promise<TaskType[]> {
    const items = await withOfflineCache(
      cacheKey('task-types:list', { includeInactive }),
      async () => {
        const { data } = await http.get<{ items: TaskType[] }>('/task-types', {
          params: includeInactive ? { include_inactive: true } : undefined,
        })
        return data.items
      },
    )
    for (const item of items) {
      writeOfflineCache(cacheItemKey('task-types:get', item.id), item)
    }
    return items
  },

  async get(id: string): Promise<TaskType> {
    return withOfflineCache(cacheItemKey('task-types:get', id), async () => {
      const { data } = await http.get<TaskType>(`/task-types/${id}`)
      return data
    })
  },

  async create(payload: CreateTaskTypePayload): Promise<TaskType> {
    const { data } = await http.post<TaskType>('/task-types', payload)
    return data
  },

  async updateMeta(id: string, payload: UpdateTaskTypeMetaPayload): Promise<TaskType> {
    const { data } = await http.patch<TaskType>(`/task-types/${id}/meta`, payload)
    return data
  },

  async remove(id: string): Promise<void> {
    await http.delete(`/task-types/${id}`)
  },

  async createField(
    typeId: string,
    payload: CreateTaskTypeFieldPayload,
  ): Promise<TaskTypeField> {
    const { data } = await http.post<TaskTypeField>(
      `/task-types/${typeId}/fields`,
      payload,
    )
    return data
  },

  async setFieldActive(typeId: string, fieldId: string, isActive: boolean): Promise<void> {
    await http.patch(`/task-types/${typeId}/fields/${fieldId}`, { is_active: isActive })
  },

  async createOption(
    typeId: string,
    fieldId: string,
    payload: { value: string; label: string; sort_order?: number },
  ): Promise<TaskTypeFieldOption> {
    const { data } = await http.post<TaskTypeFieldOption>(
      `/task-types/${typeId}/fields/${fieldId}/options`,
      payload,
    )
    return data
  },

  async attachService(
    taskTypeId: string,
    serviceId: string,
    groupId?: string,
  ): Promise<TaskTypeService> {
    const { data } = await http.post<TaskTypeService>(
      `/task-types/${taskTypeId}/services`,
      { service_id: serviceId, ...(groupId ? { group_id: groupId } : {}) },
    )
    return data
  },

  async detachService(taskTypeId: string, taskTypeServiceId: string): Promise<void> {
    await http.delete(`/task-types/${taskTypeId}/services/${taskTypeServiceId}`)
  },

  async attachProduct(taskTypeId: string, productId: string): Promise<TaskTypeProduct> {
    const { data } = await http.post<TaskTypeProduct>(
      `/task-types/${taskTypeId}/products`,
      { product_id: productId },
    )
    return data
  },

  async detachProduct(taskTypeId: string, taskTypeProductId: string): Promise<void> {
    await http.delete(`/task-types/${taskTypeId}/products/${taskTypeProductId}`)
  },

  async attachEquipment(
    taskTypeId: string,
    payload: { equipment_type_id: number; min_quantity: number; max_quantity: number },
  ): Promise<TaskTypeEquipment> {
    const { data } = await http.post<TaskTypeEquipment>(
      `/task-types/${taskTypeId}/equipment`,
      payload,
    )
    return data
  },

  async detachEquipment(taskTypeId: string, equipmentId: string): Promise<void> {
    await http.delete(`/task-types/${taskTypeId}/equipment/${equipmentId}`)
  },
}
