<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'

import { servicesApi, type ServiceWritePayload } from '@/api/services'
import AppBadge from '@/components/ui/AppBadge.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import AppTextarea from '@/components/ui/AppTextarea.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import type { Service, ServiceOptionType } from '@/types'
import { errorText } from '@/utils/errors'
import { formatPrice } from '@/utils/format'

interface ChoiceForm {
  value: string
  label: string
  price_delta: string
}

interface OptionForm {
  key: string
  label: string
  type: ServiceOptionType
  required: boolean
  placeholder: string
  choices: ChoiceForm[]
}

interface ServiceForm {
  slug: string
  name: string
  description: string
  technical_doc_url: string
  base_price: string
  currency: string
  is_active: boolean
  sort_order: string
  options: OptionForm[]
}

const services = ref<Service[]>([])
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const search = ref('')
const showForm = ref(false)
const editing = ref<Service | null>(null)

const optionTypes = [
  { value: 'select', label: 'Список' },
  { value: 'text', label: 'Текст' },
  { value: 'number', label: 'Число' },
  { value: 'boolean', label: 'Да / нет' },
]

const currencies = [
  { value: 'RUB', label: 'RUB' },
  { value: 'USD', label: 'USD' },
  { value: 'EUR', label: 'EUR' },
]

const form = reactive<ServiceForm>(blankForm())

function blankChoice(): ChoiceForm {
  return { value: '', label: '', price_delta: '0' }
}

function blankOption(): OptionForm {
  return {
    key: '',
    label: '',
    type: 'select',
    required: false,
    placeholder: '',
    choices: [blankChoice()],
  }
}

function blankForm(): ServiceForm {
  return {
    slug: '',
    name: '',
    description: '',
    technical_doc_url: '',
    base_price: '',
    currency: 'RUB',
    is_active: true,
    sort_order: '0',
    options: [],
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
    technical_doc_url: service.technical_doc_url,
    base_price: (service.base_price / 100).toString(),
    currency: service.currency || 'RUB',
    is_active: service.is_active,
    sort_order: String(service.sort_order),
    options: (service.options ?? []).map((option) => ({
      key: option.key,
      label: option.label,
      type: option.type,
      required: option.required,
      placeholder: option.placeholder ?? '',
      choices: (option.choices ?? []).map((choice) => ({
        value: choice.value,
        label: choice.label,
        price_delta: ((choice.price_delta ?? 0) / 100).toString(),
      })),
    })),
  })
  error.value = ''
  showForm.value = true
}

function addOption(): void {
  form.options.push(blankOption())
}

function removeOption(index: number): void {
  form.options.splice(index, 1)
}

function addChoice(option: OptionForm): void {
  option.choices.push(blankChoice())
}

function removeChoice(option: OptionForm, index: number): void {
  option.choices.splice(index, 1)
}

async function submit(): Promise<void> {
  error.value = ''
  const basePrice = Number(form.base_price.replace(',', '.'))
  if (!Number.isFinite(basePrice) || basePrice < 0) {
    error.value = 'Укажите корректную базовую цену'
    return
  }

  const options = form.options.map((option) => ({
    key: option.key.trim(),
    label: option.label.trim(),
    type: option.type,
    required: option.required,
    ...(option.placeholder.trim() ? { placeholder: option.placeholder.trim() } : {}),
    ...(option.type === 'select'
      ? {
          choices: option.choices.map((choice) => ({
            value: choice.value.trim(),
            label: choice.label.trim(),
            price_delta: Math.round(Number(choice.price_delta.replace(',', '.') || 0) * 100),
          })),
        }
      : {}),
  }))

  const payload: ServiceWritePayload = {
    slug: form.slug.trim(),
    name: form.name.trim(),
    description: form.description.trim(),
    technical_doc_url: form.technical_doc_url.trim(),
    base_price: Math.round(basePrice * 100),
    currency: form.currency,
    is_active: form.is_active,
    sort_order: Number(form.sort_order) || 0,
    options,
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
        description="Добавьте первую услугу: цену, опции и техническую документацию."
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
              <AppBadge tone="info">{{ formatPrice(service.base_price, service.currency) }}</AppBadge>
              <AppBadge tone="neutral">{{ service.options.length }} опц.</AppBadge>
              <AppBadge tone="neutral">Порядок: {{ service.sort_order }}</AppBadge>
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
      description="Опции хранятся в JSONB и не требуют отдельной таблицы."
      @close="showForm = false"
    >
      <form class="space-y-5" @submit.prevent="submit">
        <div class="grid gap-4 sm:grid-cols-2">
          <AppInput v-model="form.name" label="Название" required />
          <AppInput v-model="form.slug" label="Slug" placeholder="cartridge-refill" required />
        </div>

        <AppTextarea v-model="form.description" label="Описание" :rows="2" />

        <div class="grid gap-4 sm:grid-cols-2">
          <AppInput
            v-model="form.base_price"
            label="Базовая цена, ₽"
            placeholder="9999"
            hint="Введите цену в рублях; на сервер уйдёт в копейках."
            required
          />
          <AppInput v-model="form.technical_doc_url" label="Ссылка на документацию" />
        </div>

        <div class="grid gap-4 sm:grid-cols-3">
          <AppSelect v-model="form.currency" label="Валюта" :options="currencies" />
          <AppInput v-model="form.sort_order" label="Порядок" />
          <a-checkbox v-model:checked="form.is_active">Услуга активна</a-checkbox>
        </div>

        <div class="rounded-2xl border border-slate-200 p-4">
          <div class="flex items-center justify-between gap-3">
            <div>
              <h3 class="text-sm font-semibold text-slate-900">Опции услуги</h3>
              <p class="mt-0.5 text-xs text-slate-500">
                Например, модель, цвет, объём. Для списка задайте варианты и надбавки.
              </p>
            </div>
            <AppButton variant="secondary" size="sm" @click="addOption">
        <template #icon><AppIcon name="plus" class="size-4" /></template>
              Опция
            </AppButton>
          </div>

          <div v-if="form.options.length === 0" class="mt-4 rounded-xl border border-dashed border-slate-300 p-4 text-center text-xs text-slate-500">
            Опций пока нет — услуга будет без выбора.
          </div>

          <div v-for="(option, optionIndex) in form.options" :key="optionIndex" class="mt-4 rounded-xl border border-slate-200 bg-slate-50/50 p-3">
            <div class="grid gap-3 sm:grid-cols-2">
              <AppInput v-model="option.key" label="Ключ" placeholder="model" />
              <AppInput v-model="option.label" label="Название" placeholder="Модель" />
            </div>

            <div class="mt-3 grid gap-3 sm:grid-cols-[1fr_auto]">
              <AppSelect v-model="option.type" label="Тип" :options="optionTypes" />
              <div class="flex items-end gap-3 pb-2.5">
                <a-checkbox v-model:checked="option.required">Обязательная</a-checkbox>
              </div>
            </div>

            <div v-if="option.type === 'select'" class="mt-3 space-y-2">
              <p class="text-xs font-medium text-slate-500">Варианты</p>
              <div v-for="(choice, choiceIndex) in option.choices" :key="choiceIndex" class="grid gap-2 sm:grid-cols-[1fr_1fr_100px_auto]">
                <AppInput v-model="choice.value" placeholder="Значение" />
                <AppInput v-model="choice.label" placeholder="Подпись" />
                <AppInput v-model="choice.price_delta" placeholder="+₽" />
                <AppButton variant="ghost" size="sm" @click="removeChoice(option, choiceIndex)">
        <template #icon><AppIcon name="close" class="size-4" /></template>
                </AppButton>
              </div>
              <AppButton variant="ghost" size="sm" @click="addChoice(option)">
        <template #icon><AppIcon name="plus" class="size-4" /></template>
                Добавить вариант
              </AppButton>
            </div>

            <div class="mt-3 flex justify-end">
              <AppButton variant="ghost" size="sm" @click="removeOption(optionIndex)">
                Удалить опцию
              </AppButton>
            </div>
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
