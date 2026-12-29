import type { Attachment } from '@/types'
import { http } from './client'

function ownerPath(ownerType: 'order' | 'task'): string {
  return ownerType === 'order' ? 'orders' : 'tasks'
}

export const attachmentsApi = {
  async list(ownerType: 'order' | 'task', ownerId: string): Promise<Attachment[]> {
    const { data } = await http.get<{ items: Attachment[] }>(
      `/${ownerPath(ownerType)}/${ownerId}/attachments`,
    )
    return data.items
  },

  async upload(
    ownerType: 'order' | 'task',
    ownerId: string,
    file: File,
  ): Promise<Attachment> {
    const form = new FormData()
    form.append('file', file)
    const { data } = await http.post<Attachment>(
      `/${ownerPath(ownerType)}/${ownerId}/attachments`,
      form,
      { timeout: 120_000 },
    )
    return data
  },

  async download(id: string): Promise<Blob> {
    const { data } = await http.get<Blob>(`/attachments/${id}`, {
      responseType: 'blob',
      timeout: 120_000,
    })
    return data
  },

  async remove(id: string): Promise<void> {
    await http.delete(`/attachments/${id}`)
  },
}
