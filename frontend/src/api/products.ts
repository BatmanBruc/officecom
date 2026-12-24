import type { Paginated, PagedSearchParams, Product } from '@/types'
import { http } from './client'

export interface ProductPayload {
  barcode: string
  name: string
  price: number
  manufacturer: string
  vendor: string
  external_id: string
  external_barcode: string
  product_type_id: number
  attributes: Record<string, unknown>
}

export const productsApi = {
  async list(params: PagedSearchParams = {}): Promise<Paginated<Product>> {
    const { data } = await http.get<Paginated<Product>>('/products', { params })
    return data
  },

  async get(id: string): Promise<Product> {
    const { data } = await http.get<Product>(`/products/${id}`)
    return data
  },

  async create(payload: ProductPayload): Promise<Product> {
    const { data } = await http.post<Product>('/products', payload)
    return data
  },

  async update(id: string, payload: Partial<ProductPayload>): Promise<Product> {
    const { data } = await http.patch<Product>(`/products/${id}`, payload)
    return data
  },
}
