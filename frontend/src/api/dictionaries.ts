import type { DictionaryItem, DictionaryKind } from '@/types'
import { http } from './client'

export interface DictionaryKindPayload {
  slug?: string
  name: string
  description?: string
  is_active?: boolean
}

export interface DictionaryItemPayload {
  value?: string
  label?: string
  parent_id?: number | null
  sort_order?: number
  is_active?: boolean
}

export const dictionariesApi = {
  async listKinds(): Promise<DictionaryKind[]> {
    const { data } = await http.get<{ items: DictionaryKind[] }>('/dictionaries')
    return data.items
  },

  async createKind(payload: DictionaryKindPayload): Promise<DictionaryKind> {
    const { data } = await http.post<DictionaryKind>('/dictionaries', payload)
    return data
  },

  async updateKind(id: number, payload: DictionaryKindPayload): Promise<DictionaryKind> {
    const { data } = await http.patch<DictionaryKind>(`/dictionaries/${id}`, payload)
    return data
  },

  async listItems(kindId: number): Promise<DictionaryItem[]> {
    const { data } = await http.get<{ items: DictionaryItem[] }>(
      `/dictionaries/${kindId}/items`,
    )
    return data.items
  },

  async createItem(kindId: number, payload: DictionaryItemPayload): Promise<DictionaryItem> {
    const { data } = await http.post<DictionaryItem>(
      `/dictionaries/${kindId}/items`,
      payload,
    )
    return data
  },

  async updateItem(
    kindId: number,
    itemId: number,
    payload: DictionaryItemPayload,
  ): Promise<DictionaryItem> {
    const { data } = await http.patch<DictionaryItem>(
      `/dictionaries/${kindId}/items/${itemId}`,
      payload,
    )
    return data
  },
}
