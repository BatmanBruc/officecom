<script setup lang="ts">
import AppIcon from './AppIcon.vue'

withDefaults(
  defineProps<{
    title: string
    description?: string
    wide?: boolean
  }>(),
  { description: '', wide: false },
)

const emit = defineEmits<{ close: [] }>()
</script>

<template>
  <Teleport to="body">
    <div class="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto p-4 sm:p-6">
      <div class="fixed inset-0 bg-slate-950/50 backdrop-blur-sm" @click="emit('close')" />

      <div
        class="relative my-4 w-full rounded-2xl bg-white shadow-2xl"
        :class="wide ? 'max-w-4xl' : 'max-w-xl'"
        role="dialog"
        aria-modal="true"
      >
        <div class="flex items-start justify-between gap-4 border-b border-slate-100 px-5 py-4">
          <div class="min-w-0">
            <h2 class="text-base font-semibold text-slate-900">{{ title }}</h2>
            <p v-if="description" class="mt-1 text-xs leading-relaxed text-slate-500">
              {{ description }}
            </p>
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
