import type { CashRegisterModel } from '@/types'
import { http } from './client'

export interface CashRegisterModelListParams {
  search?: string
  limit?: number
}

export interface CashRegisterModelPage {
  items: CashRegisterModel[]
  total: number
}

export const cashRegisterModelsApi = {
  async list(
    params: CashRegisterModelListParams = {},
  ): Promise<CashRegisterModelPage> {
    const { data } = await http.get<CashRegisterModelPage>('/cash-register-models', {
      params,
    })
    return data
  },
}
