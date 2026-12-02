<script setup lang="ts">
definePage({
  name: 'team',
  meta: { layout: 'app', requiresAuth: true, roles: ['manager', 'admin'], title: 'Команда' },
})

import { computed, onMounted, reactive, ref } from 'vue'

import { servicesApi } from '@/api/services'
import { usersApi } from '@/api/users'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import type { Service, User } from '@/types'
import { errorText } from '@/utils/errors'
import { formatPersonName, formatPrice, personInitials } from '@/utils/format'

const engineers = ref<User[]>([])
const services = ref<Service[]>([])
const loading = ref(false)
const saving = ref(false)
const error = ref('')

const showCreate = ref(false)
const showCompetencies = ref(false)
const selected = ref<User | null>(null)
const selectedServiceIds = ref<string[]>([])

const createForm = reactive({
  last_name: '',
  first_name: '',
  middle_name: '',
  email: '',
  phone: '',
  password: '',
})

const serviceNames = computed(() => new Map(services.value.map((item) => [item.id, item.name])))

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const [page, serviceList] = await Promise.all([
      usersApi.list({ role: 'engineer', limit: 100 }),
      servicesApi.list({ includeInactive: true, limit: 100 }),
    ])
    engineers.value = page.items
    services.value = serviceList
  } catch (e) {
    error.value = errorText(e, 'Не удалось загрузить команду')
  } finally {
    loading.value = false
  }
}

onMounted(load)

function openCreate(): void {
  error.value = ''
  createForm.last_name = ''
  createForm.first_name = ''
  createForm.middle_name = ''
  createForm.email = ''
  createForm.phone = ''
  createForm.password = ''
  showCreate.value = true
}

async function submitCreate(): Promise<void> {
  saving.value = true
  error.value = ''
  try {
    await usersApi.create({ ...createForm, role: 'engineer' })
    showCreate.value = false
    await load()
  } catch (e) {
    error.value = errorText(e, 'Не удалось создать инженера')
  } finally {
    saving.value = false
  }
}

function openCompetencies(engineer: User): void {
  error.value = ''
  selected.value = engineer
  selectedServiceIds.value = engineer.competencies?.map((service) => service.id) ?? []
  showCompetencies.value = true
}

function toggleService(serviceID: string, event: { target?: { checked?: boolean } }): void {
  const checked = Boolean(event.target?.checked)
  if (checked && !selectedServiceIds.value.includes(serviceID)) {
    selectedServiceIds.value = [...selectedServiceIds.value, serviceID]
  } else if (!checked) {
    selectedServiceIds.value = selectedServiceIds.value.filter((id) => id !== serviceID)
  }
}

async function submitCompetencies(): Promise<void> {
  if (!selected.value) return
  saving.value = true
  error.value = ''
  try {
    await usersApi.setCompetencies(selected.value.id, selectedServiceIds.value)
    showCompetencies.value = false
    await load()
  } catch (e) {
    error.value = errorText(e, 'Не удалось сохранить компетенции')
  } finally {
    saving.value = false
  }
}

function competencyNames(engineer: User): string[] {
  return (engineer.competencies ?? []).map(
    (service) => serviceNames.value.get(service.id) ?? service.name,
  )
}
</script>

<template>
  <div>
    <PageHeader
      title="Команда"
      description="Инженеры компании и их компетенции: какие услуги они могут выполнять."
    >
      <template #actions>
        <AppButton @click="openCreate">
        <template #icon><AppIcon name="plus" class="size-4" /></template>
          Добавить инженера
        </AppButton>
      </template>
    </PageHeader>

    <div class="space-y-5">
      <p
        v-if="error && !showCreate && !showCompetencies"
        class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700"
        role="alert"
      >
        {{ error }}
      </p>

      <div v-if="loading" class="rounded-2xl border border-slate-200 bg-white px-5 py-10 text-center text-sm text-slate-500">
        Загрузка…
      </div>

      <AppEmptyState
        v-else-if="engineers.length === 0"
        title="Инженеров пока нет"
        description="Добавьте инженера и отметьте услуги, которые он выполняет."
      >
        <template #icon>
          <AppIcon name="team" class="size-6" />
        </template>
        <template #actions>
          <AppButton variant="secondary" @click="openCreate">
        <template #icon><AppIcon name="plus" class="size-4" /></template>
            Добавить инженера
          </AppButton>
        </template>
      </AppEmptyState>

      <div v-else class="grid gap-4 lg:grid-cols-2">
        <AppCard v-for="engineer in engineers" :key="engineer.id">
          <div class="p-5">
            <div class="flex items-start justify-between gap-4">
              <div class="flex min-w-0 items-center gap-3">
                <span class="flex size-11 shrink-0 items-center justify-center rounded-2xl bg-brand-100 text-sm font-semibold text-brand-700">
                  {{ personInitials(engineer) }}
                </span>
                <div class="min-w-0">
                  <h2 class="truncate text-sm font-semibold text-slate-900">{{ formatPersonName(engineer) }}</h2>
                  <p class="truncate text-xs text-slate-500">{{ engineer.email }}</p>
                </div>
              </div>
              <AppBadge :tone="engineer.is_active ? 'success' : 'danger'" dot>
                {{ engineer.is_active ? 'Активен' : 'Заблокирован' }}
              </AppBadge>
            </div>

            <div class="mt-4">
              <p class="text-xs font-medium uppercase tracking-wider text-slate-400">Компетенции</p>
              <div v-if="competencyNames(engineer).length" class="mt-2 flex flex-wrap gap-1.5">
                <AppBadge v-for="name in competencyNames(engineer)" :key="name" tone="info">
                  {{ name }}
                </AppBadge>
              </div>
              <p v-else class="mt-2 text-xs text-slate-500">
                Компетенции не назначены — инженер не сможет брать заказы.
              </p>
            </div>

            <div class="mt-4 flex items-center justify-between border-t border-slate-100 pt-3">
              <span class="text-xs text-slate-400">{{ engineer.phone || 'Телефон не указан' }}</span>
              <AppButton variant="ghost" size="sm" @click="openCompetencies(engineer)">
                Настроить компетенции
              </AppButton>
            </div>
          </div>
        </AppCard>
      </div>
    </div>

    <AppModal
      v-if="showCreate"
      title="Новый инженер"
      description="Аккаунт создаётся менеджером или администратором."
      @close="showCreate = false"
    >
      <form class="space-y-4" @submit.prevent="submitCreate">
        <AppInput v-model="createForm.last_name" label="Фамилия" required />
        <AppInput v-model="createForm.first_name" label="Имя" required />
        <AppInput v-model="createForm.middle_name" label="Отчество" />
        <AppInput v-model="createForm.email" label="Email" type="email" required />
        <AppInput v-model="createForm.phone" label="Телефон" placeholder="+7 999 000-00-00" />
        <AppInput
          v-model="createForm.password"
          label="Начальный пароль"
          type="password"
          autocomplete="new-password"
          required
        />
        <p v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
          {{ error }}
        </p>
        <div class="flex justify-end gap-2 pt-2">
          <AppButton variant="secondary" @click="showCreate = false">Отмена</AppButton>
          <AppButton type="submit" :loading="saving">Создать</AppButton>
        </div>
      </form>
    </AppModal>

    <AppModal
      v-if="showCompetencies && selected"
      wide
      title="Компетенции инженера"
      :description="selected ? formatPersonName(selected) : ''"
      @close="showCompetencies = false"
    >
      <p class="mb-4 text-xs leading-relaxed text-slate-500">
        Отметьте услуги, которые инженер умеет выполнять. Без компетенций он не сможет
        взять заказ.
      </p>

      <div v-if="services.length === 0" class="rounded-xl border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500">
        В каталоге пока нет услуг. Сначала создайте услугу.
      </div>

      <div v-else class="grid gap-2 sm:grid-cols-2">
        <div
          v-for="service in services"
          :key="service.id"
          class="flex cursor-pointer items-start gap-2.5 rounded-xl border border-slate-200 p-3 transition hover:border-brand-300 hover:bg-brand-50/30"
        >
          <a-checkbox
            :checked="selectedServiceIds.includes(service.id)"
            class="mt-0.5"
            @change="toggleService(service.id, $event)"
          />
          <span class="min-w-0">
            <span class="block text-sm font-medium text-slate-800">{{ service.name }}</span>
            <span class="mt-0.5 block text-xs text-slate-500">
              {{ formatPrice(service.base_price, service.currency) }}
              <template v-if="!service.is_active"> · неактивна</template>
            </span>
          </span>
        </div>
      </div>

      <p v-if="error" class="mt-4 rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
        {{ error }}
      </p>

      <template #footer>
        <AppButton variant="secondary" @click="showCompetencies = false">Отмена</AppButton>
        <AppButton :loading="saving" :disabled="services.length === 0" @click="submitCompetencies">
          Сохранить
        </AppButton>
      </template>
    </AppModal>
  </div>
</template>
