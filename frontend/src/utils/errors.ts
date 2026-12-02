import { message } from 'antdv-next'

import { ApiError } from '@/api/client'

export function errorText(error: unknown, fallback = 'Не удалось выполнить действие'): string {
  if (error instanceof ApiError) return error.message
  if (error instanceof Error) return error.message
  return fallback
}

/** Приводит ошибку API к тексту для пользователя с учётом HTTP-статуса. */
export function apiErrorText(error: unknown, fallback = 'Не удалось выполнить действие'): string {
  if (error instanceof ApiError) {
    if (error.status === 401) return 'Сессия истекла, войдите снова'
    if (error.status === 403) return 'Нет доступа'
    if (error.status === 404) return 'Не найдено'
    if (error.status >= 500) return 'Ошибка сервера. Попробуйте позже'
    return error.message || fallback
  }

  return errorText(error, fallback)
}

/** Показывает ошибку API тостом. */
export function showApiError(error: unknown, fallback = 'Не удалось выполнить действие'): void {
  message.error(apiErrorText(error, fallback))
}
