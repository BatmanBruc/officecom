import axios, { AxiosError, type InternalAxiosRequestConfig } from 'axios'

import type { ApiErrorPayload, AuthSession } from '@/types'
import { clearSession, getAccessToken, getRefreshToken, saveSession } from './session'

const baseURL = import.meta.env.VITE_API_URL ?? '/api/v1'

/** Ошибка API с машинным кодом и HTTP-статусом. */
export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly details?: Record<string, string>

  constructor(status: number, code: string, message: string, details?: Record<string, string>) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.details = details
  }
}

export const http = axios.create({
  baseURL,
  timeout: 15_000,
  headers: { Accept: 'application/json' },
})

http.interceptors.request.use((config) => {
  const token = getAccessToken()
  if (token) {
    config.headers.set('Authorization', `Bearer ${token}`)
  }
  return config
})

let refreshPromise: Promise<string> | null = null

async function refreshAccessToken(): Promise<string> {
  const refreshToken = getRefreshToken()
  if (!refreshToken) throw new Error('Нет refresh-токена')

  const { data } = await axios.post<AuthSession>(`${baseURL}/auth/refresh`, {
    refresh_token: refreshToken,
  })
  saveSession(data)
  return data.access_token
}

http.interceptors.response.use(
  (response) => response,
  async (error: AxiosError<ApiErrorPayload>) => {
    const config = error.config as (InternalAxiosRequestConfig & { _retry?: boolean }) | undefined
    const isAuthRequest =
      config?.url?.includes('/auth/login') ||
      config?.url?.includes('/auth/register') ||
      config?.url?.includes('/auth/refresh')

    if (error.response?.status === 401 && config && !config._retry && !isAuthRequest) {
      config._retry = true
      try {
        refreshPromise ??= refreshAccessToken().finally(() => {
          refreshPromise = null
        })
        const token = await refreshPromise
        config.headers.set('Authorization', `Bearer ${token}`)
        return http(config)
      } catch {
        clearSession()
        if (window.location.pathname !== '/login') {
          window.location.assign('/login')
        }
        return Promise.reject(
          new ApiError(401, 'unauthorized', 'Сессия истекла, войдите снова'),
        )
      }
    }

    if (error.response) {
      const payload = error.response.data
      return Promise.reject(
        new ApiError(
          error.response.status,
          payload?.error?.code ?? 'http_error',
          payload?.error?.message ?? `Ошибка запроса (${error.response.status})`,
          payload?.error?.details,
        ),
      )
    }

    if (error.code === 'ECONNABORTED') {
      return Promise.reject(new ApiError(0, 'timeout', 'Превышено время ожидания ответа'))
    }

    return Promise.reject(new ApiError(0, 'network_error', 'Нет связи с сервером'))
  },
)
