<script setup lang="ts">
import { computed } from 'vue'

import { ORDER_STATUS_META } from '@/constants/orders'
import type { OrderStatus } from '@/types'
import AppBadge from '@/components/ui/AppBadge.vue'

const props = defineProps<{ status: OrderStatus }>()

const meta = computed(() => ORDER_STATUS_META[props.status])
</script>

<template>
  <AppBadge :tone="meta.tone" dot>{{ meta.code }} · {{ meta.label }}</AppBadge>
</template>
