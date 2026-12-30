import type { Service } from '@/types'
import { http } from './client'

export type ServiceWritePayload = Pick<Service, 'name' | 'slug'> &
  Partial<
    Pick<
      Service,
      | 'description'
      | 'technical_doc_url'
      | 'external_id'
      | 'base_price'
      | 'without_price'
      | 'currency'
      | 'is_active'
      | 'sort_order'
    >
  > & {
    /** Схема опций услуги (JSONB), если её нужно изменить. */
    options?: Service['options']
  }

export interface ServiceListParams {
  search?: string
  includeInactive?: boolean
  page?: number
  limit?: number
}

export const servicesApi = {
  async list(params: ServiceListParams = {}): Promise<Service[]> {
    const { data } = await http.get<Service[]>('/services', {
      params: {
        search: params.search,
        include_inactive: params.includeInactive || undefined,
        page: params.page || undefined,
        limit: params.limit,
      },
    })
    return data
  },

  async get(id: string): Promise<Service> {
    const { data } = await http.get<Service>(`/services/${id}`)
    return data
  },

  async create(payload: ServiceWritePayload): Promise<Service> {
    const { data } = await http.post<Service>('/services', payload)
    return data
  },

  async update(id: string, payload: Partial<ServiceWritePayload>): Promise<Service> {
    const { data } = await http.patch<Service>(`/services/${id}`, payload)
    return data
  },
}

export async function listAllActiveServices(): Promise<Service[]> {
  const all: Service[] = []
  for (let page = 1; page <= 100; page += 1) {
    const batch = await servicesApi.list({ page, limit: 100 })
    all.push(...batch)
    if (batch.length < 100) break
  }
  return all
}
