import { http } from './client'

export interface GeneratedBarcode {
  barcode: string
  entity_type: string
}

export const barcodesApi = {
  async generate(entityType: 'product' | 'action' | 'cartridge' | 'equipment'): Promise<GeneratedBarcode> {
    const { data } = await http.post<GeneratedBarcode>('/barcodes/generate', {
      entity_type: entityType,
    })
    return data
  },
}
