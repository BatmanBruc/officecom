<script setup lang="ts">
import { RouterLink } from 'vue-router'

withDefaults(defineProps<{ compact?: boolean }>(), { compact: false })
</script>

<template>
  <RouterLink to="/" class="inline-flex items-center gap-2.5" aria-label="OfficeCom — на главную">
    <span
      class="flex size-9 shrink-0 items-center justify-center rounded-xl bg-brand-600 text-sm font-bold tracking-tight text-white shadow-sm"
    >
      OC
    </span>
    <span v-if="!compact" class="leading-tight">
      <span class="block text-sm font-semibold text-slate-900">OfficeCom</span>
      <span class="block text-xs font-medium uppercase tracking-wider text-slate-400">
        Manager
      </span>
    </span>
  </RouterLink>
</template>
