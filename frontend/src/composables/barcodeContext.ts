import { onMounted, onUnmounted } from 'vue'

import { onBarcode } from './barcodeScanner'

export type BarcodeContextHandler = (code: string) => boolean | void

export interface BarcodeContext {
  /** Уникальный id контекста. Повторная регистрация заменяет обработчик. */
  id: string
  /** Маршруты, в которых контекст активен. Если не указано — любой маршрут. */
  routes?: string[]
  /** Чем больше число, тем раньше контекст получает код. */
  priority?: number
  /** Дополнительная проверка: например, открыта ли модалка. */
  isActive?: () => boolean
  /** Верните true, если код обработан и другие контексты не нужны. */
  handle: BarcodeContextHandler
}

const contexts = new Map<string, BarcodeContext>()
let unsubscribeScanner: (() => void) | null = null
let resolveRoute: (() => string | undefined) | null = null

function normalizeRoute(route: string | undefined): string {
  return route?.trim() ?? ''
}

function matchesRoute(context: BarcodeContext, route: string): boolean {
  if (!context.routes?.length) return true
  return context.routes.includes(route)
}

function isActive(context: BarcodeContext): boolean {
  try {
    return context.isActive ? context.isActive() : true
  } catch {
    return false
  }
}

/**
 * Регистрирует действие для сканера в текущем контексте.
 * Возвращает функцию отписки.
 */
export function registerBarcodeContext(context: BarcodeContext): () => void {
  contexts.set(context.id, context)
  return () => {
    if (contexts.get(context.id) === context) {
      contexts.delete(context.id)
    }
  }
}

/**
 * Передаёт код в контекст, соответствующий маршруту.
 * Возвращает true, если хотя бы один контекст обработал код.
 */
export function dispatchBarcode(code: string, route?: string): boolean {
  const normalizedRoute = normalizeRoute(route)
  const candidates = [...contexts.values()]
    .filter((context) => matchesRoute(context, normalizedRoute) && isActive(context))
    .sort((a, b) => (b.priority ?? 0) - (a.priority ?? 0))

  for (const context of candidates) {
    try {
      if (context.handle(code) === true) return true
    } catch (error) {
      console.error(`[barcode:${context.id}]`, error)
    }
  }
  return false
}

/** Подключает диспетчер к сканеру. Вызывается один раз на приложение. */
export function installBarcodeContext(getRoute: () => string | undefined): void {
  resolveRoute = getRoute
  if (unsubscribeScanner) return
  unsubscribeScanner = onBarcode((code) => {
    const route = resolveRoute?.()
    if (!dispatchBarcode(code, route)) {
      console.info('[barcode:unhandled]', { code, route })
    }
  })
}

export function uninstallBarcodeContext(): void {
  unsubscribeScanner?.()
  unsubscribeScanner = null
  resolveRoute = null
  contexts.clear()
}

/**
 * Регистрирует контекст на время жизни компонента.
 * Использовать в setup страницы или модалки.
 */
export function useBarcodeContext(context: BarcodeContext): void {
  let unsubscribe: (() => void) | null = null
  onMounted(() => {
    unsubscribe = registerBarcodeContext(context)
  })
  onUnmounted(() => {
    unsubscribe?.()
    unsubscribe = null
  })
}
