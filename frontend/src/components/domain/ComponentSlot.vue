<script setup lang="ts">
import { computed } from 'vue'

import AppIcon from '@/components/ui/AppIcon.vue'

const props = withDefaults(
  defineProps<{
    code?: string | null
    label: string
    caption?: string | null
    filled?: boolean
    running?: boolean
    showAction?: boolean
  }>(),
  {
    code: '',
    caption: '',
    filled: false,
    running: false,
    showAction: false,
  },
)

const silhouettes: Record<string, string[]> = {
  cartridge: [
    'M26 18h68a10 10 0 0 1 10 10v30a10 10 0 0 1-10 10H26A10 10 0 0 1 16 58V28a10 10 0 0 1 10-10Zm14 14v22h40V32H40Z',
    'M52 10h16a4 4 0 0 1 4 4v4H48v-4a4 4 0 0 1 4-4Z',
  ],
  chip: [
    'M42 28h36a6 6 0 0 1 6 6v18a6 6 0 0 1-6 6H42a6 6 0 0 1-6-6V34a6 6 0 0 1 6-6Z',
    'M18 32h10v4H18zM18 40h10v4H18zM18 48h10v4H18zM92 32h10v4H92zM92 40h10v4H92zM92 48h10v4H92z',
  ],
  toner: [
    'M48 12h24a4 4 0 0 1 4 4v10l8 12v28a6 6 0 0 1-6 6H42a6 6 0 0 1-6-6V38l8-12V16a4 4 0 0 1 4-4Z',
  ],
  drum: [
    'M30 26h60a14 14 0 0 1 0 28H30a14 14 0 0 1 0-28Zm0 10a4 4 0 1 0 0 8 4 4 0 0 0 0-8Z',
  ],
  photoreceptor: [
    'M44 14h32a10 10 0 0 1 10 10v32a10 10 0 0 1-10 10H44a10 10 0 0 1-10-10V24a10 10 0 0 1 10-10Zm16 16a10 10 0 1 0 0 20 10 10 0 0 0 0-20Z',
  ],
  roller: [
    'M20 34h80a6 6 0 0 1 0 12H20a6 6 0 0 1 0-12Z',
    'M6 38h14v4H6zM100 38h14v4h-14z',
  ],
  blade: [
    'M24 56 78 18l16 22-54 38Z',
  ],
  doctor_blade: [
    'M22 50h80l8 12H30Z',
    'M30 42h64v6H30z',
  ],
  magnetic_shaft: [
    'M18 36h84v8H18z',
    'M32 28h10v24H32zM55 28h10v24H55zM78 28h10v24H78z',
  ],
  default: [
    'M36 22h48l14 18-14 18H36L22 40Z',
  ],
}

const paths = computed(() => silhouettes[props.code ?? ''] ?? silhouettes.default)
const cardClass = computed(() => {
  if (props.running) return 'border-emerald-200 bg-emerald-50/50'
  if (props.filled) return 'border-brand-200 bg-brand-50/50'
  return 'border-dashed border-slate-300 bg-slate-50/40'
})
const silhouetteClass = computed(() => {
  if (props.running) return 'text-emerald-500'
  if (props.filled) return 'text-brand-500'
  return 'text-slate-300'
})
</script>

<template>
  <div
    class="flex min-h-[112px] flex-col rounded-xl border p-3 transition"
    :class="cardClass"
  >
    <div class="flex items-start justify-between gap-2">
      <span
        class="text-[11px] font-semibold uppercase tracking-wide"
        :class="filled || running ? 'text-slate-800' : 'text-slate-500'"
      >
        {{ label }}
      </span>
      <span
        v-if="running"
        class="inline-flex items-center gap-1 text-[11px] font-medium text-emerald-600"
      >
        <span class="size-1.5 animate-pulse rounded-full bg-emerald-500"></span>
        идёт
      </span>
      <AppIcon v-else-if="filled" name="check" class="size-3.5 text-emerald-600" />
    </div>

    <div class="flex flex-1 items-center justify-center py-2">
      <svg
        viewBox="0 0 120 80"
        class="h-12 w-full"
        :class="silhouetteClass"
        aria-hidden="true"
      >
        <path
          v-for="(path, index) in paths"
          :key="index"
          :d="path"
          fill="currentColor"
          fill-rule="evenodd"
        />
      </svg>
    </div>

    <p
      class="min-h-[1.5rem] text-center text-[11px] leading-4"
      :class="filled || running ? 'font-medium text-slate-800' : 'text-slate-400'"
    >
      {{ caption || (filled ? 'Установлено' : 'Не установлено') }}
    </p>
    <div v-if="showAction" class="mt-2">
      <slot name="action" />
    </div>
  </div>
</template>
