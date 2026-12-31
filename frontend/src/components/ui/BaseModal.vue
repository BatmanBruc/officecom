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
    mobileFullscreen?: boolean
  }>(),
  {
    wide: false,
    priority: 0,
    maskClosable: true,
    keyboard: true,
    mobileFullscreen: false,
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
      class="modal-overlay fixed inset-0 flex items-start justify-center overflow-y-auto p-4 sm:p-6"
      :class="{ 'modal-overlay--fullscreen': props.mobileFullscreen }"
      :style="{ zIndex }"
    >
      <div class="fixed inset-0 bg-slate-950/50 backdrop-blur-sm" @click="closeOnBackdrop" />

      <div
        class="modal-panel relative my-4 w-full rounded-2xl bg-white shadow-2xl"
        :class="{ 'modal-panel--fullscreen': props.mobileFullscreen }"
        :style="{ maxWidth: props.width || (wide ? '56rem' : '36rem') }"
        role="dialog"
        aria-modal="true"
      >
        <div class="modal-header flex items-start justify-between gap-4 border-b border-slate-100 px-5 py-4">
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

        <div class="modal-body max-h-[calc(100dvh-12rem)] overflow-y-auto px-5 py-5">
          <slot />
        </div>

        <div v-if="$slots.footer" class="modal-footer flex justify-end gap-2 border-t border-slate-100 px-5 py-4">
          <slot name="footer" />
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
@media (max-width: 639px) {
  .modal-overlay--fullscreen {
    align-items: stretch;
    padding: 0;
  }

  .modal-panel--fullscreen {
    display: flex;
    flex-direction: column;
    width: 100%;
    max-width: none !important;
    height: 100vh;
    height: 100dvh;
    max-height: 100vh;
    max-height: 100dvh;
    margin: 0;
    border-radius: 0;
  }

  .modal-panel--fullscreen .modal-header,
  .modal-panel--fullscreen .modal-footer {
    flex: 0 0 auto;
  }

  .modal-panel--fullscreen .modal-body {
    flex: 1 1 auto;
    min-height: 0;
    max-height: none;
    overflow-y: auto;
  }
}
</style>
