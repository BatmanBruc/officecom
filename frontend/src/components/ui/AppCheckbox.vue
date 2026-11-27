<script setup lang="ts">
withDefaults(
  defineProps<{
    label?: string
    description?: string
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
      <span v-if="description" class="mt-0.5 block text-xs text-slate-500">
        {{ description }}
      </span>
    </span>
  </a-checkbox>
</template>
