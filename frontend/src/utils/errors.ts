import { ApiError } from '@/api/client'

export function errorText(error: unknown, fallback = 'Не удалось выполнить действие'): string {
  if (error instanceof ApiError) return error.message
  if (error instanceof Error) return error.message
  return fallback
}
