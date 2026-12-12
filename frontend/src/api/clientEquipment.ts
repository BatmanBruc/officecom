import type { ClientEquipment, PagedSearchParams, Paginated } from '@/types'
import { http } from './client'

export interface ClientEquipmentListParams extends PagedSearchParams {
  client_id?: string
  equipment_id?: number
}

export interface CreateClientEquipmentPayload {
  name: string
  barcode: string
  equipment_id: number
  client_id: string
}

export const clientEquipmentApi = {
  async list(params: ClientEquipmentListParams = {}): Promise<Paginated<ClientEquipment>> {
    const { data } = await http.get<Paginated<ClientEquipment>>('/client-equipment', { params })
    return data
  },

  async get(id: number): Promise<ClientEquipment> {
    const { data } = await http.get<ClientEquipment>(`/client-equipment/${id}`)
    return data
  },

  async create(payload: CreateClientEquipmentPayload): Promise<ClientEquipment> {
    const { data } = await http.post<ClientEquipment>('/client-equipment', payload)
    return data
  },

  async update(id: number, clientId: string): Promise<ClientEquipment> {
    const { data } = await http.patch<ClientEquipment>(`/client-equipment/${id}`, {
      client_id: clientId,
    })
    return data
  },

  async remove(id: number): Promise<void> {
    await http.delete(`/client-equipment/${id}`)
  },
}
