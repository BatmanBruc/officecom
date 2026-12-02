<script setup lang="ts">
import { useRouter } from 'vue-router'

import { useAuthStore } from '@/stores/auth'

definePage({
  name: 'home',
  meta: { layout: 'blank', title: 'OfficeCom' },
})

const auth = useAuthStore()
const router = useRouter()

void router.replace(auth.isAuthenticated ? { name: 'orders' } : { name: 'login' })
</script>

<template>
  <div />
</template>
