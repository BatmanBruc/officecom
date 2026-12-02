import type { ClientEquipment, PagedSearchParams, Paginated } from '@/types'
import { http } from './client'

export interface ClientEquipmentListParams extends PagedSearchParams {
  client_id?: string
  equipment_id?: number
}

export const clientEquipmentApi = {
  async list(params: ClientEquipmentListParams = {}): Promise<Paginated<ClientEquipment>> {
    const { data } = await http.get<Paginated<ClientEquipment>>('/client-equipment', { params })
    return data
  },
}
