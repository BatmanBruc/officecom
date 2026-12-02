import type { MaintenanceAction, Paginated, PagedSearchParams } from '@/types'
import { http } from './client'

export const actionsApi = {
  async list(params: PagedSearchParams = {}): Promise<Paginated<MaintenanceAction>> {
    const { data } = await http.get<Paginated<MaintenanceAction>>('/actions', { params })
    return data
  },

  async get(id: string): Promise<MaintenanceAction> {
    const { data } = await http.get<MaintenanceAction>(`/actions/${id}`)
    return data
  },
}
