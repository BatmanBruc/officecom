import type { Paginated, Role, User } from '@/types'
import { http } from './client'

export interface UserListParams {
  role?: Role
  is_active?: boolean
  search?: string
  task_type_id?: string
  page?: number
  limit?: number
}

export interface CreateUserPayload {
  last_name: string
  first_name: string
  middle_name: string
  email: string
  phone: string
  password: string
  role: Exclude<Role, 'admin'>
}

export interface UpdateUserPayload {
  last_name?: string
  first_name?: string
  middle_name?: string
  email?: string
  phone?: string
  role?: Exclude<Role, 'client'>
  is_active?: boolean
}

export const usersApi = {
  async list(params: UserListParams = {}): Promise<Paginated<User>> {
    const { data } = await http.get<Paginated<User>>('/users', { params })
    return data
  },

  async create(payload: CreateUserPayload): Promise<User> {
    const { data } = await http.post<User>('/users', payload)
    return data
  },

  async update(id: string, payload: UpdateUserPayload): Promise<User> {
    const { data } = await http.patch<User>(`/users/${id}`, payload)
    return data
  },

  async setCompetencies(id: string, taskTypeIds: string[]): Promise<User> {
    const { data } = await http.put<User>(`/users/${id}/competencies`, {
      task_type_ids: taskTypeIds,
    })
    return data
  },
}
