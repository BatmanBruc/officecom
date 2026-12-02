<script setup lang="ts">
definePage({
  name: 'not-found',
  meta: { layout: 'blank', title: 'Страница не найдена' },
})

import AppButton from '@/components/ui/AppButton.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
</script>

<template>
  <div class="flex min-h-dvh flex-col items-center justify-center px-6 py-16 text-center">
    <span
      class="flex size-12 items-center justify-center rounded-2xl bg-slate-900 text-sm font-bold text-white"
    >
      OC
    </span>

    <p class="mt-6 text-sm font-semibold uppercase tracking-[0.2em] text-brand-600">404</p>
    <h1 class="mt-2 text-2xl font-semibold tracking-tight text-slate-900">
      Страница не найдена
    </h1>
    <p class="mt-2 max-w-sm text-sm text-slate-500">
      Возможно, ссылка устарела или у вас нет доступа к этому разделу.
    </p>

    <AppButton to="/" class="mt-6" variant="secondary">
        <template #icon><AppIcon name="arrow-left" class="size-4" /></template>
      На главную
    </AppButton>
  </div>
</template>
