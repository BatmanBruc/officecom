import type { Paginated, PagedSearchParams, Product } from '@/types'
import { http } from './client'

export const productsApi = {
  async list(params: PagedSearchParams = {}): Promise<Paginated<Product>> {
    const { data } = await http.get<Paginated<Product>>('/products', { params })
    return data
  },

  async get(id: string): Promise<Product> {
    const { data } = await http.get<Product>(`/products/${id}`)
    return data
  },
}
