<script setup lang="ts">
definePage({
  name: 'login',
  meta: { layout: 'auth', guestOnly: true, title: 'Вход' },
})

import { reactive, ref } from 'vue'
import { message } from 'antdv-next'
import { RouterLink, useRoute, useRouter } from 'vue-router'

import { ApiError } from '@/api/client'
import AppButton from '@/components/ui/AppButton.vue'
import AppInput from '@/components/ui/AppInput.vue'
import { homeRouteName } from '@/constants/roles'
import { useAuthStore } from '@/stores/auth'
import { showErrors } from '@/utils/errors'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()

const form = reactive({
  email: '',
  password: '',
})

const loading = ref(false)

async function submit(): Promise<void> {
  const errors: string[] = []
  if (!form.email.trim()) errors.push('Заполните поле «Email»')
  if (!form.password) errors.push('Заполните поле «Пароль»')
  if (errors.length) {
    showErrors(errors)
    return
  }
  loading.value = true

  try {
    await auth.login({ email: form.email, password: form.password })
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : ''
    await router.replace(
      redirect.startsWith('/') ? redirect : { name: homeRouteName(auth.role) },
    )
  } catch (e) {
    message.error(e instanceof ApiError ? e.message : 'Не удалось войти')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div>
    <h1 class="text-2xl font-semibold tracking-tight text-slate-900">Вход</h1>

    <form class="mt-8 space-y-4" novalidate @submit.prevent="submit">
      <AppInput
        v-model="form.email"
        label="Email"
        type="email"
        autocomplete="email"
        required
      />
      <AppInput
        v-model="form.password"
        label="Пароль"
        type="password"
        autocomplete="current-password"
        required
      />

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
