import { onBeforeUnmount, onMounted } from 'vue'

interface AutoRefreshOptions {
  interval?: number
  enabled?: () => boolean
}

export function useAutoRefresh(
  callback: () => void | Promise<void>,
  options: AutoRefreshOptions = {},
): void {
  const interval = options.interval ?? 3000
  let timer: number | undefined
  let running = false

  async function run(): Promise<void> {
    if (document.hidden || running) return
    if (options.enabled && !options.enabled()) return
    running = true
    try {
      await callback()
    } finally {
      running = false
    }
  }

  function onVisibilityChange(): void {
    if (!document.hidden) void run()
  }

  onMounted(() => {
    window.addEventListener('visibilitychange', onVisibilityChange)
    timer = window.setInterval(() => {
      void run()
    }, interval)
  })

  onBeforeUnmount(() => {
    window.removeEventListener('visibilitychange', onVisibilityChange)
    if (timer !== undefined) window.clearInterval(timer)
  })
}
