<script setup lang="ts">
definePage({
  name: 'login',
  meta: { layout: 'auth', guestOnly: true, title: 'Вход' },
})

import { reactive, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'

import { ApiError } from '@/api/client'
import AppButton from '@/components/ui/AppButton.vue'
import AppInput from '@/components/ui/AppInput.vue'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()

const form = reactive({
  email: '',
  password: '',
})

const loading = ref(false)
const error = ref('')

async function submit(): Promise<void> {
  error.value = ''
  loading.value = true

  try {
    await auth.login({ email: form.email, password: form.password })
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : ''
    await router.replace(redirect.startsWith('/') ? redirect : { name: 'orders' })
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Не удалось войти'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div>
    <h1 class="text-2xl font-semibold tracking-tight text-slate-900">Вход</h1>
    <p class="mt-1.5 text-sm text-slate-500">
      Войдите, чтобы создавать заказы или выполнять задачи.
    </p>

    <form class="mt-8 space-y-4" @submit.prevent="submit">
      <AppInput
        v-model="form.email"
        label="Email"
        type="email"
        placeholder="you@example.com"
        autocomplete="email"
        required
      />
      <AppInput
        v-model="form.password"
        label="Пароль"
        type="password"
        placeholder="••••••••"
        autocomplete="current-password"
        required
      />

      <p
        v-if="error"
        class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700"
        role="alert"
      >
        {{ error }}
      </p>

      <AppButton type="submit" block :loading="loading">Войти</AppButton>
    </form>

    <p class="mt-5 text-center text-sm text-slate-500">
      Нет аккаунта?
      <RouterLink to="/register" class="font-medium text-brand-600 hover:text-brand-700">
        Зарегистрироваться
      </RouterLink>
    </p>
  </div>
</template>
