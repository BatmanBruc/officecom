import { computed, onBeforeMount, onUnmounted, ref, watch } from 'vue'

interface ModalLayer {
  id: symbol
  priority: number
  order: number
}

// Должен быть ниже z-index всплывающих списков Ant Design (1050),
// чтобы выпадающие списки внутри модалок оставались видимыми.
const MODAL_Z_BASE = 900
const layers = ref<ModalLayer[]>([])
let nextOrder = 0
let previousBodyOverflow: string | null = null

function sortedLayers(): ModalLayer[] {
  return [...layers.value].sort(
    (left, right) => left.priority - right.priority || left.order - right.order,
  )
}

function syncBodyLock(): void {
  if (typeof document === 'undefined') return
  if (layers.value.length > 0) {
    if (previousBodyOverflow === null) {
      previousBodyOverflow = document.body.style.overflow
    }
    document.body.style.overflow = 'hidden'
    return
  }
  if (previousBodyOverflow !== null) {
    document.body.style.overflow = previousBodyOverflow
    previousBodyOverflow = null
  }
}

export function isTopModal(id: symbol): boolean {
  const sorted = sortedLayers()
  return sorted[sorted.length - 1]?.id === id
}

export function useModalLayer(priority: () => number) {
  const id = Symbol('modal')
  const zIndex = computed(() => {
    const sorted = sortedLayers()
    const index = sorted.findIndex((layer) => layer.id === id)
    return MODAL_Z_BASE + Math.max(0, index) * 10
  })

  function updatePriority(value: number): void {
    layers.value = layers.value.map((layer) =>
      layer.id === id ? { ...layer, priority: value } : layer,
    )
  }

  onBeforeMount(() => {
    layers.value = [
      ...layers.value,
      { id, priority: priority(), order: nextOrder++ },
    ]
    syncBodyLock()
  })

  onUnmounted(() => {
    layers.value = layers.value.filter((layer) => layer.id !== id)
    syncBodyLock()
  })

  watch(priority, updatePriority)

  return { id, zIndex }
}
