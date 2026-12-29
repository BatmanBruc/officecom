<script setup lang="ts">
import TaskPageBase from '@/components/domain/TaskPageBase.vue'
import type { OrderTask } from '@/types'

defineProps<{ initialTask?: OrderTask | null }>()
</script>

<template>
  <TaskPageBase kind="cash_register" :initial-task="initialTask" />
</template>
