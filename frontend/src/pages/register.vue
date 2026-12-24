<script setup lang="ts">
definePage({
  name: 'register',
  meta: { layout: 'auth', guestOnly: true, title: 'Регистрация' },
})

import { reactive, ref } from 'vue'
import { message } from 'antdv-next'
import { RouterLink, useRouter } from 'vue-router'

import { ApiError } from '@/api/client'
import AppButton from '@/components/ui/AppButton.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppPhoneInput from '@/components/ui/AppPhoneInput.vue'
import { useAuthStore } from '@/stores/auth'
import { showErrors } from '@/utils/errors'
import { isPhoneComplete } from '@/utils/phone'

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

async function submit(): Promise<void> {
  const errors: string[] = []
  if (!form.last_name.trim()) errors.push('Заполните поле «Фамилия»')
  if (!form.first_name.trim()) errors.push('Заполните поле «Имя»')
  if (!form.email.trim()) errors.push('Заполните поле «Email»')
  if (!form.phone.trim()) {
    errors.push('Заполните поле «Телефон»')
  } else if (!isPhoneComplete(form.phone)) {
    errors.push('Телефон должен содержать 11 цифр в формате +7')
  }
  if (!form.password) {
    errors.push('Заполните поле «Пароль»')
  } else if (form.password.length < 8) {
    errors.push('Пароль должен содержать не менее 8 символов')
  }
  if (errors.length) {
    showErrors(errors)
    return
  }

  loading.value = true
  try {
    await auth.register({ ...form })
    await router.replace({ name: 'orders' })
  } catch (e) {
    message.error(e instanceof ApiError ? e.message : 'Не удалось зарегистрироваться')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div>
    <h1 class="text-2xl font-semibold tracking-tight text-slate-900">Регистрация</h1>

    <form class="mt-8 space-y-4" novalidate @submit.prevent="submit">
      <AppInput
        v-model="form.last_name"
        label="Фамилия"
        autocomplete="family-name"
        required
      />
      <AppInput
        v-model="form.first_name"
        label="Имя"
        autocomplete="given-name"
        required
      />
      <AppInput
        v-model="form.middle_name"
        label="Отчество"
        autocomplete="additional-name"
      />
      <AppInput
        v-model="form.email"
        label="Email"
        type="email"
        autocomplete="email"
        required
      />
      <AppPhoneInput
        v-model="form.phone"
        label="Телефон"
        autocomplete="tel"
        required
      />
      <AppInput
        v-model="form.password"
        label="Пароль"
        type="password"
        autocomplete="new-password"
        required
      />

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
