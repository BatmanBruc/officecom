type BarcodeHandler = (code: string) => void

const handlers = new Set<BarcodeHandler>()
let installed = false

const MIN_CODE_LENGTH = 3
const MAX_CODE_LENGTH = 128
const MAX_CHAR_INTERVAL_MS = 60
const MAX_PAUSE_MS = 150

let buffer = ''
let firstAt = 0
let lastAt = 0

function isBarcodeField(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  return Boolean(target.closest('[data-barcode-field="true"]'))
}

function isTerminator(key: string): boolean {
  return key === 'Enter' || key === 'Tab'
}

function clearActiveInput(target: EventTarget | null): void {
  if (!(target instanceof HTMLInputElement) && !(target instanceof HTMLTextAreaElement)) {
    return
  }
  if (!target.value) return
  target.value = ''
  target.dispatchEvent(new Event('input', { bubbles: true }))
}

function reset(): void {
  buffer = ''
  firstAt = 0
  lastAt = 0
}

function onKeyDown(event: KeyboardEvent): void {
  if (event.isComposing || event.ctrlKey || event.altKey || event.metaKey) return

  if (isTerminator(event.key)) {
    const length = buffer.length
    const averageInterval =
      length > 1 ? (lastAt - firstAt) / (length - 1) : Number.POSITIVE_INFINITY

    if (length >= MIN_CODE_LENGTH && averageInterval <= MAX_CHAR_INTERVAL_MS) {
      const code = buffer.trim()
      reset()
      if (!code) return

      if (isBarcodeField(event.target)) {
        event.preventDefault()
        event.stopPropagation()
        return
      }

      clearActiveInput(event.target)
      event.preventDefault()
      event.stopPropagation()
      handlers.forEach((handler) => handler(code))
      return
    }

    reset()
    return
  }

  if (event.key.length !== 1) return

  const now = performance.now()
  if (!buffer || now - lastAt > MAX_PAUSE_MS || buffer.length >= MAX_CODE_LENGTH) {
    buffer = ''
    firstAt = now
  }

  buffer += event.key
  lastAt = now
}

export function onBarcode(handler: BarcodeHandler): () => void {
  handlers.add(handler)
  return () => {
    handlers.delete(handler)
  }
}

export function installBarcodeScanner(): void {
  if (installed) return
  installed = true
  window.addEventListener('keydown', onKeyDown, true)
}

export function uninstallBarcodeScanner(): void {
  if (!installed) return
  installed = false
  window.removeEventListener('keydown', onKeyDown, true)
  reset()
}
