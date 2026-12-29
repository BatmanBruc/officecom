<script setup lang="ts">
definePage({
  name: 'profile',
  meta: { layout: 'app', requiresAuth: true, title: 'Профиль' },
})

import { computed } from 'vue'
import { useRouter } from 'vue-router'

import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { ROLE_DESCRIPTIONS, ROLE_LABELS } from '@/constants/roles'
import { useAuthStore } from '@/stores/auth'
import { formatDate } from '@/utils/format'

const auth = useAuthStore()
const router = useRouter()

const roleLabel = computed(() => (auth.role ? ROLE_LABELS[auth.role] : 'Гость'))
const roleDescription = computed(() => (auth.role ? ROLE_DESCRIPTIONS[auth.role] : ''))
const createdAt = computed(() => formatDate(auth.user?.created_at))

async function onLogout(): Promise<void> {
  await auth.logout()
  await router.replace({ name: 'login' })
}
</script>

<template>
  <div class="max-w-3xl">
    <PageHeader title="Профиль" />

    <div class="grid gap-5 sm:grid-cols-[minmax(0,1fr)_240px]">
      <AppCard>
        <div class="p-5">
          <div class="flex items-center gap-4">
            <span
              class="flex size-14 shrink-0 items-center justify-center rounded-2xl bg-brand-100 text-lg font-semibold text-brand-700"
            >
              {{ auth.initials }}
            </span>
            <div class="min-w-0">
              <h2 class="truncate text-lg font-semibold text-slate-900">
                {{ auth.displayName }}
              </h2>
              <div class="mt-1 flex flex-wrap items-center gap-2">
                <AppBadge tone="info">{{ roleLabel }}</AppBadge>
              </div>
            </div>
          </div>

          <dl class="mt-6 divide-y divide-slate-100 border-t border-slate-100">
            <div class="flex items-center justify-between gap-4 py-3">
              <dt class="text-sm text-slate-500">Email</dt>
              <dd class="text-right text-sm font-medium text-slate-900">
                {{ auth.user?.email || '—' }}
              </dd>
            </div>
            <div class="flex items-center justify-between gap-4 py-3">
              <dt class="text-sm text-slate-500">Телефон</dt>
              <dd class="text-right text-sm font-medium text-slate-900">
                {{ auth.user?.phone || '—' }}
              </dd>
            </div>
            <div
              v-if="auth.user?.client_type === 'organization'"
              class="flex items-center justify-between gap-4 py-3"
            >
              <dt class="text-sm text-slate-500">ИНН</dt>
              <dd class="text-right text-sm font-medium text-slate-900">
                {{ auth.user?.inn || '—' }}
              </dd>
            </div>
            <div class="flex items-center justify-between gap-4 py-3">
              <dt class="text-sm text-slate-500">Аккаунт создан</dt>
              <dd class="text-right text-sm font-medium text-slate-900">{{ createdAt }}</dd>
            </div>
            <div class="flex items-center justify-between gap-4 py-3">
              <dt class="text-sm text-slate-500">ID</dt>
              <dd class="max-w-[60%] truncate text-right font-mono text-xs text-slate-500">
                {{ auth.user?.id }}
              </dd>
            </div>
          </dl>

          <p class="mt-4 rounded-xl bg-slate-50 px-3.5 py-3 text-xs leading-relaxed text-slate-500">
            {{ roleDescription }}
          </p>
        </div>
      </AppCard>

      <div class="space-y-5">
        <AppCard>
          <div class="p-5">
            <h2 class="text-sm font-semibold text-slate-900">Сессия</h2>
            <p class="mt-1.5 text-xs leading-relaxed text-slate-500">
              Выход завершит текущую сессию на этом устройстве.
            </p>
            <AppButton variant="secondary" block class="mt-4" @click="onLogout">
        <template #icon><AppIcon name="logout" class="size-4" /></template>
              Выйти
            </AppButton>
          </div>
        </AppCard>
      </div>
    </div>
  </div>
</template>
