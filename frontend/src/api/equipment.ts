import type {
  EquipmentFieldOption,
  EquipmentItem,
  EquipmentType,
  EquipmentTypeField,
  EquipmentWritePayload,
  PagedSearchParams,
  Paginated,
} from '@/types'
import { http } from './client'

export interface EquipmentListParams extends PagedSearchParams {
  type_id?: number
}

export const equipmentApi = {
  async listTypes(): Promise<EquipmentType[]> {
    const { data } = await http.get<{ items: EquipmentType[] }>('/equipment-types')
    return data.items
  },

  async getType(id: number): Promise<EquipmentType> {
    const { data } = await http.get<EquipmentType>(`/equipment-types/${id}`)
    return data
  },

  async createType(payload: { code: string; name: string; description?: string }): Promise<EquipmentType> {
    const { data } = await http.post<EquipmentType>('/equipment-types', payload)
    return data
  },

  async createField(
    typeId: number,
    payload: {
      field_key: string
      label: string
      data_type: string
      required?: boolean
      allow_custom?: boolean
      sort_order?: number
      depends_on_field_id?: number | null
    },
  ): Promise<EquipmentTypeField> {
    const { data } = await http.post<EquipmentTypeField>(
      `/equipment-types/${typeId}/fields`,
      payload,
    )
    return data
  },

  async setFieldActive(
    typeId: number,
    fieldId: number,
    isActive: boolean,
  ): Promise<EquipmentTypeField> {
    const { data } = await http.patch<EquipmentTypeField>(
      `/equipment-types/${typeId}/fields/${fieldId}`,
      { is_active: isActive },
    )
    return data
  },

  async createOption(
    typeId: number,
    fieldId: number,
    payload: {
      value: string
      label: string
      parent_id?: number | null
      sort_order?: number
      meta?: Record<string, unknown>
    },
  ): Promise<EquipmentFieldOption> {
    const { data } = await http.post<EquipmentFieldOption>(
      `/equipment-types/${typeId}/fields/${fieldId}/options`,
      payload,
    )
    return data
  },

  async list(params: EquipmentListParams = {}): Promise<Paginated<EquipmentItem>> {
    const { data } = await http.get<Paginated<EquipmentItem>>('/equipment', { params })
    return data
  },

  async get(id: number): Promise<EquipmentItem> {
    const { data } = await http.get<EquipmentItem>(`/equipment/${id}`)
    return data
  },

  async create(payload: EquipmentWritePayload): Promise<EquipmentItem> {
    const { data } = await http.post<EquipmentItem>('/equipment', payload)
    return data
  },

  async update(id: number, payload: Partial<EquipmentWritePayload>): Promise<EquipmentItem> {
    const { data } = await http.patch<EquipmentItem>(`/equipment/${id}`, payload)
    return data
  },
}
