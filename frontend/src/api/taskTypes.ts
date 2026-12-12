import type { TaskType } from '@/types'
import { http } from './client'

export const taskTypesApi = {
  async list(includeInactive = false): Promise<TaskType[]> {
    const { data } = await http.get<{ items: TaskType[] }>('/task-types', {
      params: includeInactive ? { include_inactive: true } : undefined,
    })
    return data.items
  },

  async get(id: string): Promise<TaskType> {
    const { data } = await http.get<TaskType>(`/task-types/${id}`)
    return data
  },
}
