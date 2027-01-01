<script setup lang="ts">
definePage({
  name: 'catalog',
  meta: { layout: 'app', requiresAuth: true, roles: ['manager', 'admin'], title: 'Каталог услуг' },
})

import { onMounted, reactive, ref, watch } from 'vue'
import { message } from 'antdv-next'

import { servicesApi } from '@/api/services'
import ServiceOptionsEditor from '@/components/domain/ServiceOptionsEditor.vue'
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
import { errorText, showErrors } from '@/utils/errors'
import { formatPrice } from '@/utils/format'
import {
  buildServiceOptions,
  toServiceOptionDrafts,
  type ServiceOptionDraft,
} from '@/utils/serviceOptionSchema'
import { transliterateToSlug } from '@/utils/transliterate'

interface ServiceForm {
  slug: string
  name: string
  description: string
  external_id: string
  base_price: string
  without_price: boolean
  options: ServiceOptionDraft[]
}

const services = ref<Service[]>([])
const loading = ref(false)
const saving = ref(false)
const search = ref('')
const showForm = ref(false)
const editing = ref<Service | null>(null)

const form = reactive<ServiceForm>(blankForm())
let lastGeneratedSlug = ''

function blankForm(): ServiceForm {
  return {
    slug: '',
    name: '',
    description: '',
    external_id: '',
    base_price: '',
    without_price: false,
    options: [],
  }
}

async function load(): Promise<void> {
  loading.value = true
  try {
    services.value = await servicesApi.list({
      includeInactive: true,
      search: search.value.trim() || undefined,
      limit: 100,
    })
  } catch (e) {
    message.error(errorText(e, 'Не удалось загрузить каталог'))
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
  lastGeneratedSlug = ''
  Object.assign(form, blankForm())
  showForm.value = true
}

function openEdit(service: Service): void {
  editing.value = service
  Object.assign(form, {
    slug: service.slug,
    name: service.name,
    description: service.description,
    external_id: service.external_id ?? '',
    base_price: service.base_price ? service.base_price.toString() : '',
    without_price: service.without_price,
    options: toServiceOptionDrafts(service.options ?? []),
  })
  showForm.value = true
}

watch(
  () => form.name,
  (name) => {
    if (!showForm.value || editing.value) return
    const generated = transliterateToSlug(name).slice(0, 80).replace(/-+$/, '')
    if (!form.slug || form.slug === lastGeneratedSlug) {
      form.slug = generated
    }
    lastGeneratedSlug = generated
  },
)

async function submit(): Promise<void> {
  const basePrice = form.without_price ? 0 : Number(form.base_price.replace(',', '.'))
  const errors: string[] = []
  const optionResult = buildServiceOptions(form.options)
  errors.push(...optionResult.errors)
  if (!form.name.trim()) errors.push('Заполните поле «Название»')
  if (!form.slug.trim()) errors.push('Заполните поле «Slug»')
  if (!form.without_price && (!Number.isFinite(basePrice) || basePrice < 0)) {
    errors.push('Укажите корректную цену услуги')
  }
  if (errors.length) {
    showErrors(errors)
    return
  }

  const payload = {
    slug: form.slug.trim(),
    name: form.name.trim(),
    description: form.description.trim(),
    external_id: form.external_id.trim(),
    base_price: basePrice,
    without_price: form.without_price,
    options: optionResult.options,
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
    message.error(errorText(e, 'Не удалось сохранить услугу'))
  } finally {
    saving.value = false
  }
}
async function toggleActive(service: Service): Promise<void> {
  try {
    await servicesApi.update(service.id, { is_active: !service.is_active })
    await load()
  } catch (e) {
    message.error(errorText(e, 'Не удалось изменить статус услуги'))
  }
}
</script>

<template>
  <div>
    <PageHeader
      title="Каталог услуг"
    >
      <template #actions>
        <AppButton @click="openCreate">
        <template #icon><AppIcon name="plus" class="size-4" /></template>
          Добавить услугу
        </AppButton>
      </template>
    </PageHeader>

    <div class="space-y-5">
      <div class="flex items-center justify-between gap-3">
        <div class="w-full sm:w-72">
          <AppInput
            v-model="search"
            type="search"
            placeholder="Поиск"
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
                <p v-if="service.external_id" class="mt-0.5 text-xs text-slate-500">
                  Внешний ID: {{ service.external_id }}
                </p>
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
      @close="showForm = false"
    >
      <form class="space-y-5" novalidate @submit.prevent="submit">
        <div class="grid gap-4 sm:grid-cols-2">
          <AppInput v-model="form.name" label="Название" required />
          <AppInput v-model="form.slug" label="Slug" required />
        </div>

        <AppTextarea v-model="form.description" label="Описание" :rows="2" />
        <AppInput v-model="form.external_id" label="Внешний ID" />

        <div class="grid gap-4 sm:grid-cols-[1fr_auto]">
          <AppInput
            v-model="form.base_price"
            label="Цена, ₽"
            type="number"
            :disabled="form.without_price"
          />
          <div class="flex items-end pb-3">
            <AppCheckbox
              v-model="form.without_price"
              label="Без цены"
            />
          </div>
        </div>

        <ServiceOptionsEditor v-model="form.options" />

        <div class="flex justify-end gap-2">
          <AppButton variant="secondary" @click="showForm = false">Отмена</AppButton>
          <AppButton type="submit" :loading="saving">Сохранить</AppButton>
        </div>
      </form>
    </AppModal>
  </div>
</template>
