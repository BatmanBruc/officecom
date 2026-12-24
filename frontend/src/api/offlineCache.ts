import { ApiError } from './client'
import { getStoredUser } from './session'

const CACHE_VERSION = 'v1'
const OFFLINE_BACKOFF_MS = 5_000
let offlineUntil = 0

function stableStringify(value: unknown): string {
  if (value === null || typeof value !== 'object') return JSON.stringify(value)
  if (Array.isArray(value)) {
    return `[${value.map((item) => stableStringify(item)).join(',')}]`
  }
  const record = value as Record<string, unknown>
  return `{${Object.keys(record)
    .sort()
    .filter((key) => record[key] !== undefined)
    .map((key) => `${JSON.stringify(key)}:${stableStringify(record[key])}`)
    .join(',')}}`
}

function cacheScope(): string {
  const user = getStoredUser()
  return user ? `${user.id}:${user.role}` : 'anonymous'
}

function storageKey(key: string): string {
  return `officecom.cache.${CACHE_VERSION}.${cacheScope()}.${key}`
}

export function cacheKey(prefix: string, value?: unknown): string {
  return value === undefined ? prefix : `${prefix}:${stableStringify(value)}`
}

export function cacheItemKey(prefix: string, id: string | number): string {
  return `${prefix}:${id}`
}

export function readOfflineCache<T>(key: string): T | null {
  if (typeof localStorage === 'undefined') return null
  try {
    const raw = localStorage.getItem(storageKey(key))
    if (!raw) return null
    const parsed = JSON.parse(raw) as { data?: T }
    return parsed && 'data' in parsed ? (parsed.data as T) : null
  } catch {
    return null
  }
}

export function writeOfflineCache<T>(key: string, data: T): void {
  if (typeof localStorage === 'undefined') return
  try {
    localStorage.setItem(
      storageKey(key),
      JSON.stringify({ savedAt: Date.now(), data }),
    )
  } catch {
    // Хранилище может быть переполнено или недоступно.
  }
}

export function isOfflineError(error: unknown): boolean {
  return error instanceof ApiError && error.status === 0
}

function readFirstCache<T>(keys: string[]): T | null {
  for (const key of keys) {
    const cached = readOfflineCache<T>(key)
    if (cached !== null) return cached
  }
  return null
}

function shouldUseOfflineCache(): boolean {
  if (typeof navigator !== 'undefined' && navigator.onLine === false) return true
  return Date.now() < offlineUntil
}

export async function withOfflineCache<T>(
  key: string,
  loader: () => Promise<T>,
  fallbackKeys: string[] = [],
): Promise<T> {
  const keys = [key, ...fallbackKeys]

  if (shouldUseOfflineCache()) {
    const cached = readFirstCache<T>(keys)
    if (cached !== null) return cached
  }

  try {
    const data = await loader()
    offlineUntil = 0
    writeOfflineCache(key, data)
    return data
  } catch (error) {
    if (!isOfflineError(error)) throw error
    offlineUntil = Date.now() + OFFLINE_BACKOFF_MS
    const cached = readFirstCache<T>(keys)
    if (cached !== null) return cached
    throw error
  }
}
