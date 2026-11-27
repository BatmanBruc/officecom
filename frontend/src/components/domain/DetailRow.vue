<script setup lang="ts">
defineProps<{ label: string }>()
</script>

<template>
  <div class="flex items-start justify-between gap-4 py-3">
    <dt class="shrink-0 text-sm text-slate-500">{{ label }}</dt>
    <dd class="text-right text-sm font-medium text-slate-900">
      <slot>—</slot>
    </dd>
  </div>
</template>
