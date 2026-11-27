<script setup lang="ts">
import { computed } from 'vue'

import { formatPrice } from '@/utils/format'

const props = withDefaults(
  defineProps<{
    amount: number
    currency?: string
    size?: 'sm' | 'md' | 'lg'
  }>(),
  { currency: 'RUB', size: 'md' },
)

const value = computed(() => formatPrice(props.amount, props.currency))

const sizes = {
  sm: 'text-sm',
  md: 'text-base',
  lg: 'text-2xl',
}
</script>

<template>
  <span class="font-semibold tabular-nums text-slate-900" :class="sizes[size]">{{ value }}</span>
</template>
