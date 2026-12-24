<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'

import AppIcon from './AppIcon.vue'
import { isTopModal, useModalLayer } from '@/composables/modalStack'

const props = withDefaults(
  defineProps<{
    title: string
    wide?: boolean
    width?: string
    priority?: number
    maskClosable?: boolean
    keyboard?: boolean
  }>(),
  {
    wide: false,
    priority: 0,
    maskClosable: true,
    keyboard: true,
  },
)

const emit = defineEmits<{ close: [] }>()
const { id, zIndex } = useModalLayer(() => props.priority)

function closeOnBackdrop(): void {
  if (props.maskClosable) emit('close')
}

function onKeydown(event: KeyboardEvent): void {
  if (!props.keyboard || event.key !== 'Escape' || !isTopModal(id)) return
  event.preventDefault()
  emit('close')
}

onMounted(() => {
  document.addEventListener('keydown', onKeydown)
})

onUnmounted(() => {
  document.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <Teleport to="body">
    <div
      class="fixed inset-0 flex items-start justify-center overflow-y-auto p-4 sm:p-6"
      :style="{ zIndex }"
    >
      <div class="fixed inset-0 bg-slate-950/50 backdrop-blur-sm" @click="closeOnBackdrop" />

      <div
        class="relative my-4 w-full rounded-2xl bg-white shadow-2xl"
        :style="{ maxWidth: props.width || (wide ? '56rem' : '36rem') }"
        role="dialog"
        aria-modal="true"
      >
        <div class="flex items-start justify-between gap-4 border-b border-slate-100 px-5 py-4">
          <div class="min-w-0">
            <h2 class="text-base font-semibold text-slate-900">{{ title }}</h2>
          </div>
          <a-button
            type="text"
            shape="circle"
            size="small"
            class="!text-slate-400 hover:!text-slate-700"
            aria-label="Закрыть"
            @click="emit('close')"
          >
            <template #icon><AppIcon name="close" class="size-5" /></template>
          </a-button>
        </div>

        <div class="max-h-[calc(100dvh-12rem)] overflow-y-auto px-5 py-5">
          <slot />
        </div>

        <div v-if="$slots.footer" class="flex justify-end gap-2 border-t border-slate-100 px-5 py-4">
          <slot name="footer" />
        </div>
      </div>
    </div>
  </Teleport>
</template>
