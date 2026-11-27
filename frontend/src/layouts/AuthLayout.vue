<script setup lang="ts">
import AppBrand from '@/components/ui/AppBrand.vue'
</script>

<template>
  <div class="flex min-h-dvh flex-col bg-white">
    <div class="mx-auto flex w-full max-w-6xl flex-1 flex-col px-6 py-10 sm:px-10 lg:px-16">
      <AppBrand />

      <div class="flex flex-1 items-center py-10">
        <div class="mx-auto w-full max-w-md">
          <slot />
        </div>
      </div>

      <p class="text-xs text-slate-400">© 2026 OfficeCom · заказы на IT-услуги</p>
    </div>
  </div>
</template>
