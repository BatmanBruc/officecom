<script setup lang="ts">
definePage({
  name: 'users',
  meta: { layout: 'app', requiresAuth: true, roles: ['manager', 'admin'], title: 'Пользователи' },
})

import { computed, onMounted, reactive, ref, watch } from 'vue'
import { message } from 'antdv-next'

import { usersApi, type UserListParams } from '@/api/users'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppPhoneInput from '@/components/ui/AppPhoneInput.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { ROLE_LABELS } from '@/constants/roles'
import {
  MANDATORY_SECTION,
  normalizeSections,
  sectionsForRole,
  type SectionKey,
} from '@/constants/sections'
import { useAuthStore } from '@/stores/auth'
import type { ClientType, Role, User } from '@/types'
import { errorText, showErrors } from '@/utils/errors'
import { isPhoneComplete } from '@/utils/phone'
import { formatDate, formatPersonName, personInitials } from '@/utils/format'

const auth = useAuthStore()
const role = ref<Role | 'all'>('all')
const search = ref('')
const users = ref<User[]>([])
const total = ref(0)
const page = ref(1)
const limit = 20
const loading = ref(false)

const showCreate = ref(false)
const showEdit = ref(false)
const saving = ref(false)
const selected = ref<User | null>(null)

const createForm = reactive({
  client_type: 'individual' as ClientType,
  organization_name: '',
  inn: '',
  last_name: '',
  first_name: '',
  middle_name: '',
  email: '',
  phone: '',
  password: '',
  role: 'client' as Exclude<Role, 'admin'>,
  sections: [] as SectionKey[],
})

const editForm = reactive({
  client_type: 'individual' as ClientType,
  organization_name: '',
  inn: '',
  last_name: '',
  first_name: '',
  middle_name: '',
  email: '',
  phone: '',
  role: 'manager' as Exclude<Role, 'client'>,
  is_active: true,
  sections: [] as SectionKey[],
})

function validateUserForm(
  form: {
    client_type: ClientType
    organization_name: string
    inn: string
    last_name: string
    first_name: string
    email: string
    phone: string
    password?: string
  },
  isClient: boolean,
  requirePassword: boolean,
): string[] {
  const errors: string[] = []
  if (isClient && form.client_type === 'organization') {
    if (!form.organization_name.trim()) errors.push('Заполните поле «Название организации»')
    if (form.inn.trim() && !/^(\d{10}|\d{12})$/.test(form.inn.trim())) {
      errors.push('ИНН должен содержать 10 или 12 цифр')
    }
  } else {
    if (!form.last_name.trim()) errors.push('Заполните поле «Фамилия»')
    if (!form.first_name.trim()) errors.push('Заполните поле «Имя»')
  }
  if (!form.email.trim()) errors.push('Заполните поле «Email»')
  if (form.phone.trim() && !isPhoneComplete(form.phone)) {
    errors.push('Телефон должен содержать 11 цифр в формате +7')
  }
  if (requirePassword && !form.password?.trim()) {
    errors.push('Заполните поле «Начальный пароль»')
  }
  return errors
}

const clientTypeOptions = [
  { value: 'individual', label: 'Физическое лицо' },
  { value: 'organization', label: 'Организация' },
]

const roleTabs = computed<{ value: Role | 'all'; label: string }[]>(() => {
  const tabs: { value: Role | 'all'; label: string }[] = [
    { value: 'all', label: 'Все' },
    { value: 'client', label: ROLE_LABELS.client },
    { value: 'manager', label: ROLE_LABELS.manager },
    { value: 'engineer', label: ROLE_LABELS.engineer },
  ]
  if (auth.role === 'admin') tabs.push({ value: 'admin', label: ROLE_LABELS.admin })
  return tabs
})

const createRoleOptions = [
  { value: 'client', label: ROLE_LABELS.client },
  { value: 'manager', label: ROLE_LABELS.manager },
  { value: 'engineer', label: ROLE_LABELS.engineer },
]

const editRoleOptions = [
  { value: 'manager', label: ROLE_LABELS.manager },
  { value: 'engineer', label: ROLE_LABELS.engineer },
]

const pageCount = computed(() => Math.max(1, Math.ceil(total.value / limit)))

async function load(): Promise<void> {
  loading.value = true
  try {
    const params: UserListParams = { page: page.value, limit }
    if (role.value !== 'all') params.role = role.value
    if (search.value.trim()) params.search = search.value.trim()
    const data = await usersApi.list(params)
    users.value = data.items
    total.value = data.total
  } catch (e) {
    message.error(errorText(e, 'Не удалось загрузить пользователей'))
  } finally {
    loading.value = false
  }
}

let searchTimer: number | undefined
watch([role, search], () => {
  window.clearTimeout(searchTimer)
  searchTimer = window.setTimeout(() => {
    page.value = 1
    void load()
  }, 300)
})

watch(
  () => createForm.role,
  (nextRole) => {
    if (!showCreate.value) return
    createForm.sections = normalizeSections(nextRole)
  },
)

watch(
  () => editForm.role,
  (nextRole) => {
    if (!showEdit.value || selected.value?.role === 'client') return
    editForm.sections = normalizeSections(nextRole, editForm.sections)
  },
)

function toggleSection(
  form: { role: Role; sections: SectionKey[] },
  key: SectionKey,
  checked: boolean,
): void {
  if (key === MANDATORY_SECTION) return
  const next = checked
    ? [...form.sections, key]
    : form.sections.filter((item) => item !== key)
  form.sections = normalizeSections(form.role, next)
}

onMounted(load)

function openCreate(): void {
  createForm.client_type = 'individual'
  createForm.organization_name = ''
  createForm.inn = ''
  createForm.last_name = ''
  createForm.first_name = ''
  createForm.middle_name = ''
  createForm.email = ''
  createForm.phone = ''
  createForm.password = ''
  createForm.role = 'client'
  createForm.sections = []
  showCreate.value = true
}

async function submitCreate(): Promise<void> {
  const errors = validateUserForm(createForm, createForm.role === 'client', true)
  if (errors.length) {
    showErrors(errors)
    return
  }
  saving.value = true
  try {
    await usersApi.create({
      ...createForm,
      ...(createForm.role !== 'client' ? { sections: createForm.sections } : {}),
    })
    showCreate.value = false
    page.value = 1
    await load()
  } catch (e) {
    message.error(errorText(e, 'Не удалось создать пользователя'))
  } finally {
    saving.value = false
  }
}

function openEdit(user: User): void {
  selected.value = user
  editForm.client_type = user.client_type ?? 'individual'
  editForm.organization_name = user.organization_name ?? ''
  editForm.inn = user.inn ?? ''
  editForm.last_name = user.last_name
  editForm.first_name = user.first_name
  editForm.middle_name = user.middle_name
  editForm.email = user.email
  editForm.phone = user.phone ?? ''
  editForm.role = user.role === 'engineer' ? 'engineer' : 'manager'
  editForm.is_active = user.is_active
  editForm.sections =
    user.role === 'client'
      ? []
      : normalizeSections(editForm.role, user.sections)
  showEdit.value = true
}

async function submitEdit(): Promise<void> {
  if (!selected.value) return
  const errors = validateUserForm(
    editForm,
    selected.value.role === 'client',
    false,
  )
  if (errors.length) {
    showErrors(errors)
    return
  }
  saving.value = true
  try {
    await usersApi.update(selected.value.id, {
      client_type: editForm.client_type,
      organization_name: editForm.organization_name,
      inn: editForm.inn,
      last_name: editForm.last_name,
      first_name: editForm.first_name,
      middle_name: editForm.middle_name,
      email: editForm.email,
      phone: editForm.phone,
      is_active: editForm.is_active,
      ...(selected.value.role !== 'client'
        ? { role: editForm.role, sections: editForm.sections }
        : {}),
    })
    showEdit.value = false
    await load()
  } catch (e) {
    message.error(errorText(e, 'Не удалось сохранить изменения'))
  } finally {
    saving.value = false
  }
}

function changePage(next: number): void {
  if (next < 1 || next > pageCount.value) return
  page.value = next
  void load()
}
</script>

<template>
  <div>
    <PageHeader
      title="Пользователи"
    >
      <template #actions>
        <AppButton @click="openCreate">
        <template #icon><AppIcon name="plus" class="size-4" /></template>
          Создать пользователя
        </AppButton>
      </template>
    </PageHeader>

    <div class="space-y-5">
      <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div class="flex flex-wrap items-center gap-1.5">
          <a-button
            v-for="tab in roleTabs"
            :key="tab.value"
            :type="role === tab.value ? 'primary' : 'default'"
            shape="round"
            size="small"
            @click="role = tab.value"
          >
            {{ tab.label }}
          </a-button>
        </div>

        <div class="w-full sm:w-64">
          <AppInput v-model="search" type="search" placeholder="Поиск" />
        </div>
      </div>

      <AppCard>
        <div class="flex items-center justify-between gap-3 border-b border-slate-100 px-5 py-4">
          <div>
            <h2 class="text-sm font-semibold text-slate-900">Список пользователей</h2>
            <p class="mt-0.5 text-xs text-slate-500">Найдено: {{ total }}</p>
          </div>
        </div>

        <div v-if="loading" class="px-5 py-10 text-center text-sm text-slate-500">
          Загрузка…
        </div>

        <div v-else-if="users.length === 0" class="px-5 pb-5">
          <AppEmptyState
            title="Пользователей не найдено"
          >
            <template #icon>
              <AppIcon name="user" class="size-6" />
            </template>
            <template #actions>
              <AppButton variant="secondary" @click="openCreate">
        <template #icon><AppIcon name="plus" class="size-4" /></template>
                Создать пользователя
              </AppButton>
            </template>
          </AppEmptyState>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="w-full min-w-[780px] text-left text-sm">
            <thead class="bg-slate-50 text-xs uppercase tracking-wider text-slate-400">
              <tr>
                <th class="px-5 py-3 font-medium">Пользователь</th>
                <th class="px-5 py-3 font-medium">Роль</th>
                <th class="px-5 py-3 font-medium">Телефон</th>
                <th class="px-5 py-3 font-medium">Статус</th>
                <th class="px-5 py-3 font-medium">Создан</th>
                <th v-if="auth.role === 'admin'" class="px-5 py-3" />
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
              <tr v-for="user in users" :key="user.id" class="hover:bg-slate-50/70">
                <td class="px-5 py-3.5">
                  <div class="flex items-center gap-3">
                    <span
                      class="flex size-9 shrink-0 items-center justify-center rounded-full bg-brand-100 text-xs font-semibold text-brand-700"
                    >
                      {{ personInitials(user) }}
                    </span>
                    <div class="min-w-0">
                      <p class="truncate font-medium text-slate-900">{{ formatPersonName(user) }}</p>
                      <p class="truncate text-xs text-slate-500">{{ user.email }}</p>
                      <p v-if="user.inn" class="truncate text-xs text-slate-400">
                        ИНН {{ user.inn }}
                      </p>
                    </div>
                  </div>
                </td>
                <td class="px-5 py-3.5">
                  <AppBadge :tone="user.role === 'admin' ? 'warning' : 'neutral'">
                    {{ ROLE_LABELS[user.role] }}
                  </AppBadge>
                </td>
                <td class="px-5 py-3.5 text-slate-600">{{ user.phone || '—' }}</td>
                <td class="px-5 py-3.5">
                  <AppBadge :tone="user.is_active ? 'success' : 'danger'" dot>
                    {{ user.is_active ? 'Активен' : 'Заблокирован' }}
                  </AppBadge>
                </td>
                <td class="px-5 py-3.5 text-slate-600">{{ formatDate(user.created_at) }}</td>
                <td v-if="auth.role === 'admin'" class="px-5 py-3.5 text-right">
                  <AppButton
                    v-if="user.role !== 'admin'"
                    variant="ghost"
                    size="sm"
                    @click="openEdit(user)"
                  >
                    Изменить
                  </AppButton>
                  <span v-else class="text-xs text-slate-400">Защищён</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div
          v-if="!loading && total > limit"
          class="flex items-center justify-between border-t border-slate-100 px-5 py-3 text-sm text-slate-500"
        >
          <span>Страница {{ page }} из {{ pageCount }}</span>
          <div class="flex gap-2">
            <AppButton variant="secondary" size="sm" :disabled="page <= 1" @click="changePage(page - 1)">
              Назад
            </AppButton>
            <AppButton
              variant="secondary"
              size="sm"
              :disabled="page >= pageCount"
              @click="changePage(page + 1)"
            >
              Вперёд
            </AppButton>
          </div>
        </div>
      </AppCard>
    </div>

    <AppModal
      v-if="showCreate"
      title="Новый пользователь"
      @close="showCreate = false"
    >
      <form class="space-y-4" novalidate @submit.prevent="submitCreate">
        <AppSelect v-model="createForm.role" label="Роль" :options="createRoleOptions" />
        <div v-if="createForm.role !== 'client'" class="space-y-2">
          <p class="text-sm font-medium text-slate-800">Разделы</p>
          <div class="grid gap-2 sm:grid-cols-2">
            <AppCheckbox
              v-for="section in sectionsForRole(createForm.role)"
              :key="section.key"
              :model-value="createForm.sections.includes(section.key)"
              :disabled="section.key === MANDATORY_SECTION"
              @update:model-value="toggleSection(createForm, section.key, $event)"
            >
              {{ section.label }}
            </AppCheckbox>
          </div>
        </div>
        <AppSelect
          v-if="createForm.role === 'client'"
          v-model="createForm.client_type"
          label="Тип клиента"
          :options="clientTypeOptions"
        />
        <AppInput
          v-if="createForm.role === 'client' && createForm.client_type === 'organization'"
          v-model="createForm.organization_name"
          label="Название организации"
          required
        />
        <AppInput
          v-if="createForm.role === 'client' && createForm.client_type === 'organization'"
          v-model="createForm.inn"
          label="ИНН"
        />
        <template v-else>
          <AppInput v-model="createForm.last_name" label="Фамилия" required />
          <AppInput v-model="createForm.first_name" label="Имя" required />
          <AppInput v-model="createForm.middle_name" label="Отчество" />
        </template>
        <AppInput v-model="createForm.email" label="Email" type="email" required />
        <AppPhoneInput v-model="createForm.phone" label="Телефон" />
        <AppInput
          v-model="createForm.password"
          label="Начальный пароль"
          type="password"
          autocomplete="new-password"
          required
        />
        <div class="flex justify-end gap-2 pt-2">
          <AppButton variant="secondary" @click="showCreate = false">Отмена</AppButton>
          <AppButton type="submit" :loading="saving">Создать</AppButton>
        </div>
      </form>
    </AppModal>

    <AppModal
      v-if="showEdit && selected"
      title="Изменить пользователя"
      @close="showEdit = false"
    >
      <form class="space-y-4" novalidate @submit.prevent="submitEdit">
        <AppSelect
          v-if="selected.role === 'client'"
          v-model="editForm.client_type"
          label="Тип клиента"
          :options="clientTypeOptions"
        />
        <AppInput
          v-if="selected.role === 'client' && editForm.client_type === 'organization'"
          v-model="editForm.organization_name"
          label="Название организации"
          required
        />
        <AppInput
          v-if="selected.role === 'client' && editForm.client_type === 'organization'"
          v-model="editForm.inn"
          label="ИНН"
        />
        <template v-else>
          <AppInput v-model="editForm.last_name" label="Фамилия" required />
          <AppInput v-model="editForm.first_name" label="Имя" required />
          <AppInput v-model="editForm.middle_name" label="Отчество" />
        </template>
        <AppInput v-model="editForm.email" label="Email" type="email" required />
        <AppPhoneInput v-model="editForm.phone" label="Телефон" />
        <AppSelect
          v-if="selected.role !== 'client'"
          v-model="editForm.role"
          label="Роль"
          :options="editRoleOptions"
        />
        <div v-if="selected.role !== 'client'" class="space-y-2">
          <p class="text-sm font-medium text-slate-800">Разделы</p>
          <div class="grid gap-2 sm:grid-cols-2">
            <AppCheckbox
              v-for="section in sectionsForRole(editForm.role)"
              :key="section.key"
              :model-value="editForm.sections.includes(section.key)"
              :disabled="section.key === MANDATORY_SECTION"
              @update:model-value="toggleSection(editForm, section.key, $event)"
            >
              {{ section.label }}
            </AppCheckbox>
          </div>
        </div>
        <a-checkbox v-model:checked="editForm.is_active">Аккаунт активен</a-checkbox>
        <div class="flex justify-end gap-2 pt-2">
          <AppButton variant="secondary" @click="showEdit = false">Отмена</AppButton>
          <AppButton type="submit" :loading="saving">Сохранить</AppButton>
        </div>
      </form>
    </AppModal>
  </div>
</template>
