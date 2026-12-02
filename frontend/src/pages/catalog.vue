<script setup lang="ts">
definePage({
  name: 'catalog',
  meta: { layout: 'app', requiresAuth: true, roles: ['manager', 'admin'], title: 'Каталог услуг' },
})

import { onMounted, reactive, ref, watch } from 'vue'

import { servicesApi } from '@/api/services'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppTextarea from '@/components/ui/AppTextarea.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import type { Service } from '@/types'
import { errorText } from '@/utils/errors'
import { formatPrice } from '@/utils/format'

interface ServiceForm {
  slug: string
  name: string
  description: string
  base_price: string
  without_price: boolean
}

const services = ref<Service[]>([])
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const search = ref('')
const showForm = ref(false)
const editing = ref<Service | null>(null)

const form = reactive<ServiceForm>(blankForm())

function blankForm(): ServiceForm {
  return {
    slug: '',
    name: '',
    description: '',
    base_price: '',
    without_price: false,
  }
}

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    services.value = await servicesApi.list({
      includeInactive: true,
      search: search.value.trim() || undefined,
      limit: 100,
    })
  } catch (e) {
    error.value = errorText(e, 'Не удалось загрузить каталог')
  } finally {
    loading.value = false
  }
}

onMounted(load)

let searchTimer: number | undefined
watch(search, () => {
  window.clearTimeout(searchTimer)
  searchTimer = window.setTimeout(() => {
    void load()
  }, 300)
})

function openCreate(): void {
  editing.value = null
  Object.assign(form, blankForm())
  error.value = ''
  showForm.value = true
}

function openEdit(service: Service): void {
  editing.value = service
  Object.assign(form, {
    slug: service.slug,
    name: service.name,
    description: service.description,
    base_price: service.base_price ? service.base_price.toString() : '',
    without_price: service.without_price,
  })
  error.value = ''
  showForm.value = true
}

async function submit(): Promise<void> {
  error.value = ''

  const basePrice = form.without_price ? 0 : Number(form.base_price.replace(',', '.'))
  if (!form.without_price && (!Number.isFinite(basePrice) || basePrice < 0)) {
    error.value = 'Укажите корректную цену услуги'
    return
  }

  const payload = {
    slug: form.slug.trim(),
    name: form.name.trim(),
    description: form.description.trim(),
    base_price: basePrice,
    without_price: form.without_price,
  }

  saving.value = true
  try {
    if (editing.value) {
      await servicesApi.update(editing.value.id, payload)
    } else {
      await servicesApi.create(payload)
    }
    showForm.value = false
    await load()
  } catch (e) {
    error.value = errorText(e, 'Не удалось сохранить услугу')
  } finally {
    saving.value = false
  }
}
async function toggleActive(service: Service): Promise<void> {
  error.value = ''
  try {
    await servicesApi.update(service.id, { is_active: !service.is_active })
    await load()
  } catch (e) {
    error.value = errorText(e, 'Не удалось изменить статус услуги')
  }
}
</script>

<template>
  <div>
    <PageHeader
      title="Каталог услуг"
      description="Услуги, модели, цены и ссылки на техническую документацию."
    >
      <template #actions>
        <AppButton @click="openCreate">
        <template #icon><AppIcon name="plus" class="size-4" /></template>
          Добавить услугу
        </AppButton>
      </template>
    </PageHeader>

    <div class="space-y-5">
      <p
        v-if="error && !showForm"
        class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700"
        role="alert"
      >
        {{ error }}
      </p>

      <div class="flex items-center justify-between gap-3">
        <div class="w-full sm:w-72">
          <AppInput
            v-model="search"
            type="search"
            placeholder="Поиск по названию"
            @keyup.enter="load"
          />
        </div>
        <span class="text-xs text-slate-500">Всего: {{ services.length }}</span>
      </div>

      <div v-if="loading" class="rounded-2xl border border-slate-200 bg-white px-5 py-10 text-center text-sm text-slate-500">
        Загрузка…
      </div>

      <AppEmptyState
        v-else-if="services.length === 0"
        title="Каталог пока пуст"
        description="Добавьте первую услугу: название и slug."
      >
        <template #icon>
          <AppIcon name="catalog" class="size-6" />
        </template>
        <template #actions>
          <AppButton variant="secondary" @click="openCreate">
        <template #icon><AppIcon name="plus" class="size-4" /></template>
            Добавить услугу
          </AppButton>
        </template>
      </AppEmptyState>

      <div v-else class="grid gap-4 lg:grid-cols-2">
        <AppCard v-for="service in services" :key="service.id">
          <div class="p-5">
            <div class="flex items-start justify-between gap-4">
              <div class="min-w-0">
                <h2 class="truncate text-sm font-semibold text-slate-900">{{ service.name }}</h2>
                <p class="mt-0.5 font-mono text-xs text-slate-400">{{ service.slug }}</p>
              </div>
              <AppBadge :tone="service.is_active ? 'success' : 'neutral'" dot>
                {{ service.is_active ? 'Активна' : 'Неактивна' }}
              </AppBadge>
            </div>

            <p class="mt-3 line-clamp-2 text-xs leading-relaxed text-slate-500">
              {{ service.description || 'Без описания' }}
            </p>

            <div class="mt-4 flex flex-wrap items-center gap-2">
              <AppBadge v-if="service.without_price" tone="neutral">Без цены</AppBadge>
              <AppBadge v-else tone="info">
                {{ formatPrice(service.base_price, service.currency) }}
              </AppBadge>
            </div>

            <div class="mt-4 flex items-center justify-between border-t border-slate-100 pt-3">
              <a-button
                type="text"
                size="small"
                class="!px-0 !text-xs !text-slate-500 hover:!text-slate-900"
                @click="toggleActive(service)"
              >
                {{ service.is_active ? 'Деактивировать' : 'Активировать' }}
              </a-button>
              <AppButton variant="ghost" size="sm" @click="openEdit(service)">
                Изменить
              </AppButton>
            </div>
          </div>
        </AppCard>
      </div>
    </div>

    <AppModal
      v-if="showForm"
      wide
      :title="editing ? 'Изменить услугу' : 'Новая услуга'"
      description="Название, slug, описание и цена услуги."
      @close="showForm = false"
    >
      <form class="space-y-5" @submit.prevent="submit">
        <div class="grid gap-4 sm:grid-cols-2">
          <AppInput v-model="form.name" label="Название" required />
          <AppInput v-model="form.slug" label="Slug" placeholder="cartridge-refill" required />
        </div>

        <AppTextarea v-model="form.description" label="Описание" :rows="2" />

        <div class="grid gap-4 sm:grid-cols-[1fr_auto]">
          <AppInput
            v-model="form.base_price"
            label="Цена, ₽"
            type="number"
            placeholder="0"
            :disabled="form.without_price"
            hint="Цена в рублях с копейками"
          />
          <div class="flex items-end pb-3">
            <AppCheckbox
              v-model="form.without_price"
              label="Без цены"
              description="Стоимость будет определяться при оформлении"
            />
          </div>
        </div>

        <p v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
          {{ error }}
        </p>

        <div class="flex justify-end gap-2">
          <AppButton variant="secondary" @click="showForm = false">Отмена</AppButton>
          <AppButton type="submit" :loading="saving">Сохранить</AppButton>
        </div>
      </form>
    </AppModal>
  </div>
</template>
