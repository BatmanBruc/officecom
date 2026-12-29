<script setup lang="ts">
definePage({
  name: 'task-detail',
  meta: {
    layout: 'app',
    requiresAuth: true,
    roles: ['manager', 'admin', 'engineer'],
    title: 'Задача',
  },
})

import { computed } from 'vue'
import { useRoute } from 'vue-router'

import TaskTypePage from '@/components/domain/TaskTypePage.vue'

const route = useRoute()
const taskId = computed(() => String((route.params as { id?: string }).id ?? ''))
</script>

<template>
  <TaskTypePage :task-id="taskId" />
</template>
