<script setup lang="ts">
definePage({
  name: 'register',
  meta: { layout: 'auth', guestOnly: true, title: 'Регистрация' },
})

import { reactive, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'

import { ApiError } from '@/api/client'
import AppButton from '@/components/ui/AppButton.vue'
import AppInput from '@/components/ui/AppInput.vue'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()

const form = reactive({
  last_name: '',
  first_name: '',
  middle_name: '',
  email: '',
  phone: '',
  password: '',
})

const loading = ref(false)
const error = ref('')

async function submit(): Promise<void> {
  error.value = ''

  if (form.password.length < 8) {
    error.value = 'Пароль должен содержать не менее 8 символов'
    return
  }

  loading.value = true
  try {
    await auth.register({ ...form })
    await router.replace({ name: 'orders' })
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Не удалось зарегистрироваться'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div>
    <h1 class="text-2xl font-semibold tracking-tight text-slate-900">Регистрация</h1>
    <p class="mt-1.5 text-sm text-slate-500">
      Аккаунт клиента, чтобы создавать заказы и следить за статусом.
    </p>

    <form class="mt-8 space-y-4" @submit.prevent="submit">
      <AppInput
        v-model="form.last_name"
        label="Фамилия"
        placeholder="Петров"
        autocomplete="family-name"
        required
      />
      <AppInput
        v-model="form.first_name"
        label="Имя"
        placeholder="Иван"
        autocomplete="given-name"
        required
      />
      <AppInput
        v-model="form.middle_name"
        label="Отчество"
        placeholder="Сергеевич"
        autocomplete="additional-name"
      />
      <AppInput
        v-model="form.email"
        label="Email"
        type="email"
        placeholder="you@example.com"
        autocomplete="email"
        required
      />
      <AppInput
        v-model="form.phone"
        label="Телефон"
        type="tel"
        placeholder="+7 999 000-00-00"
        autocomplete="tel"
        required
      />
      <AppInput
        v-model="form.password"
        label="Пароль"
        type="password"
        placeholder="Минимум 8 символов"
        autocomplete="new-password"
        hint="Не менее 8 символов"
        required
      />

      <p
        v-if="error"
        class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700"
        role="alert"
      >
        {{ error }}
      </p>

      <AppButton type="submit" block :loading="loading">Создать аккаунт</AppButton>
    </form>

    <p class="mt-5 text-center text-sm text-slate-500">
      Уже есть аккаунт?
      <RouterLink to="/login" class="font-medium text-brand-600 hover:text-brand-700">
        Войти
      </RouterLink>
    </p>
  </div>
</template>
