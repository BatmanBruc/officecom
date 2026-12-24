<script setup lang="ts">
withDefaults(
  defineProps<{
    label?: string
    disabled?: boolean
  }>(),
  { disabled: false },
)

const model = defineModel<boolean>({ default: false })
</script>

<template>
  <a-checkbox v-model:checked="model" :disabled="disabled" class="items-start">
    <span class="min-w-0">
      <span class="block text-sm font-medium text-slate-800">
        <slot>{{ label }}</slot>
      </span>
    </span>
  </a-checkbox>
</template>
