import type { AuthSession, LoginPayload, RegisterPayload, User } from '@/types'
import { http } from './client'

export const authApi = {
  async register(payload: RegisterPayload): Promise<AuthSession> {
    const { data } = await http.post<AuthSession>('/auth/register', payload)
    return data
  },

  async login(payload: LoginPayload): Promise<AuthSession> {
    const { data } = await http.post<AuthSession>('/auth/login', payload)
    return data
  },

  async refresh(refreshToken: string): Promise<AuthSession> {
    const { data } = await http.post<AuthSession>('/auth/refresh', {
      refresh_token: refreshToken,
    })
    return data
  },

  async logout(refreshToken: string): Promise<void> {
    await http.post('/auth/logout', { refresh_token: refreshToken })
  },

  async me(): Promise<User> {
    const { data } = await http.get<User>('/auth/me')
    return data
  },
}
