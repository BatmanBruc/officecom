import axios, { AxiosError, type InternalAxiosRequestConfig } from 'axios'
import { message } from 'antdv-next'
import { h } from 'vue'

import type { ApiErrorPayload, AuthSession } from '@/types'
import { clearSession, getAccessToken, getRefreshToken, saveSession } from './session'

const isNativeApp =
  typeof window !== 'undefined' &&
  Boolean(
    (window as unknown as { Capacitor?: { isNativePlatform?: () => boolean } })
      .Capacitor?.isNativePlatform?.(),
  )

const primaryBaseURL = isNativeApp
  ? import.meta.env.VITE_NATIVE_API_URL || import.meta.env.VITE_API_URL || '/api/v1'
  : import.meta.env.VITE_API_URL || '/api/v1'
const fallbackBaseURL = isNativeApp
  ? import.meta.env.VITE_NATIVE_FALLBACK_API_URL ||
    import.meta.env.VITE_FALLBACK_API_URL ||
    'http://192.168.88.18:8080/api/v1'
  : import.meta.env.VITE_FALLBACK_API_URL || ''
let activeBaseURL = primaryBaseURL

interface RequestMeta {
  id: string
  method: string
  domain: string
  fullUrl: string
  startedAt: number
}

type RequestConfig = InternalAxiosRequestConfig & {
  _meta?: RequestMeta
  _retry?: boolean
  _fallbackRetry?: boolean
}

function requestURL(config: InternalAxiosRequestConfig): { domain: string; fullUrl: string } {
  const rawURL = config.url ?? ''
  const origin = typeof window !== 'undefined' ? window.location.origin : 'unknown'
  const base = (config.baseURL ?? '').replace(/\/+$/, '')
  const path = rawURL.startsWith('/') ? rawURL : `/${rawURL}`

  if (/^https?:\/\//i.test(rawURL)) {
    try {
      const parsed = new URL(rawURL)
      return { domain: parsed.origin, fullUrl: parsed.toString() }
    } catch {
      return { domain: origin, fullUrl: rawURL }
    }
  }

  const combined = `${base}${path}`
  if (/^https?:\/\//i.test(combined)) {
    try {
      const parsed = new URL(combined)
      return { domain: parsed.origin, fullUrl: parsed.toString() }
    } catch {
      return { domain: origin, fullUrl: combined }
    }
  }

  try {
    const parsed = new URL(combined, origin)
    return { domain: parsed.origin, fullUrl: parsed.toString() }
  } catch {
    return { domain: origin, fullUrl: combined }
  }
}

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

// TODO: при необходимости снова включить информационные тосты запросов.
const REQUEST_TOASTS_ENABLED = false

function showRequestToast(options: Parameters<typeof message.open>[0]): void {
  if (!REQUEST_TOASTS_ENABLED) return
  try {
    message.open(options)
  } catch (error) {
    console.warn('Не удалось показать toast запроса', error)
  }
}

export const http = axios.create({
  baseURL: primaryBaseURL,
  timeout: 15_000,
  headers: { Accept: 'application/json' },
})

http.interceptors.request.use((config) => {
  const token = getAccessToken()
  if (token) {
    config.headers.set('Authorization', `Bearer ${token}`)
  }

  config.baseURL = activeBaseURL
  const requestConfig = config as RequestConfig
  const { domain, fullUrl } = requestURL(config)
  const id = `request-${Date.now()}-${Math.random().toString(36).slice(2)}`
  requestConfig._meta = {
    id,
    method: (config.method ?? 'GET').toUpperCase(),
    domain,
    fullUrl,
    startedAt: Date.now(),
  }

  showRequestToast({
    key: id,
    type: 'loading',
    content: `→ ${requestConfig._meta.method} · ${domain} · ${fullUrl}`,
    duration: 0,
  })

  return config
})

let refreshPromise: Promise<string> | null = null

async function refreshAccessToken(): Promise<string> {
  const refreshToken = getRefreshToken()
  if (!refreshToken) throw new Error('Нет refresh-токена')

  const { data } = await axios.post<AuthSession>(`${activeBaseURL}/auth/refresh`, {
    refresh_token: refreshToken,
  })
  saveSession(data)
  return data.access_token
}

http.interceptors.response.use(
  (response) => {
    const meta = (response.config as RequestConfig)._meta
    if (meta) {
      const elapsed = Date.now() - meta.startedAt
      showRequestToast({
        key: meta.id,
        type: 'success',
        content: `✓ ${response.status} · ${meta.method} · ${meta.domain} · ${meta.fullUrl} · ${elapsed} ms`,
        duration: 3,
      })
    }
    return response
  },
  async (error: AxiosError<ApiErrorPayload>) => {
    const config = error.config as RequestConfig | undefined
    const meta = config?._meta
    const fallbackAvailable =
      Boolean(fallbackBaseURL) && activeBaseURL !== fallbackBaseURL
    const shouldFallback =
      fallbackAvailable &&
      config &&
      !config._fallbackRetry &&
      (!error.response ||
        error.response.status === 502 ||
        error.response.status === 503 ||
        error.response.status === 504)

    if (shouldFallback && config) {
      config._fallbackRetry = true
      activeBaseURL = fallbackBaseURL
      config.baseURL = fallbackBaseURL
      return http(config)
    }

    if (meta) {
      const elapsed = Date.now() - meta.startedAt
      const status = error.response ? String(error.response.status) : 'network'
      const payload = error.response?.data?.error
      const lines = [
        `✕ ${status} · ${meta.method} · ${elapsed} ms`,
        `Домен: ${meta.domain}`,
        `URL: ${meta.fullUrl}`,
      ]

      if (payload?.code) lines.push(`Код API: ${payload.code}`)
      if (payload?.message) lines.push(`Ошибка API: ${payload.message}`)
      if (error.message) lines.push(`Ошибка: ${error.message}`)
      if (error.code) lines.push(`Код запроса: ${error.code}`)
      if (!error.response) {
        lines.push(
          error.code === 'ECONNABORTED'
            ? 'Причина: превышено время ожидания'
            : 'Причина: сеть, CORS или неверный VITE_API_URL',
        )
      }
      if (payload?.details) {
        lines.push(`Детали: ${JSON.stringify(payload.details)}`)
      }

      showRequestToast({
        key: meta.id,
        type: 'error',
        content: h(
          'div',
          { style: { whiteSpace: 'pre-line', lineHeight: '1.5', maxWidth: '520px' } },
          lines.join('\n'),
        ),
        duration: 10,
      })
    }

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
