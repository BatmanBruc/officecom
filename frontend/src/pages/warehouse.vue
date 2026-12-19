<script setup lang="ts">
definePage({
  name: 'warehouse',
  meta: {
    layout: 'app',
    requiresAuth: true,
    roles: ['manager', 'admin', 'engineer'],
    title: 'Склад',
  },
})

import { message } from 'antdv-next'
import { onMounted, ref } from 'vue'

import { clientEquipmentApi } from '@/api/clientEquipment'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import type { ClientEquipment } from '@/types'
import { apiErrorText, showApiError } from '@/utils/errors'
import { printBarcodeLabel } from '@/utils/barcode'
import { formatDate, formatPersonName } from '@/utils/format'

const items = ref<ClientEquipment[]>([])
const total = ref(0)
const page = ref(1)
const limit = 20
const search = ref('')
const loading = ref(false)
const error = ref('')

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const data = await clientEquipmentApi.list({
      page: page.value,
      limit,
      ...(search.value.trim() ? { search: search.value.trim() } : {}),
    })
    items.value = data.items
    total.value = data.total
  } catch (caught) {
    error.value = apiErrorText(caught, 'Не удалось загрузить склад')
    showApiError(caught, 'Не удалось загрузить склад')
  } finally {
    loading.value = false
  }
}

onMounted(load)

function clientLabel(item: ClientEquipment): string {
  if (item.client) return formatPersonName(item.client)
  return item.client_name || 'Не указан'
}

function clientPhone(item: ClientEquipment): string {
  return item.client?.phone || item.client_phone || '—'
}

function isRegistered(item: ClientEquipment): boolean {
  return Boolean(item.client_id && item.client)
}

function attributes(item: ClientEquipment): { key: string; value: string }[] {
  const values = item.equipment?.attributes ?? {}
  return Object.entries(values)
    .filter(([, value]) => value !== null && value !== undefined && String(value) !== '')
    .map(([key, value]) => ({ key, value: String(value) }))
}

function onPageChange(next: number): void {
  page.value = next
  void load()
}

function printBarcode(item: ClientEquipment): void {
  if (!printBarcodeLabel(item.barcode, item.name)) {
    message.error('Разрешите всплывающие окна для печати штрихкода')
  }
}
</script>

<template>
  <div>
    <PageHeader
      title="Склад"
      description="Оборудование клиентов, закреплённое по штрихкоду."
    />

    <div class="space-y-5">
      <AppCard>
        <div class="flex flex-col gap-3 p-5 sm:flex-row sm:items-end">
          <div class="flex-1">
            <AppInput
              v-model="search"
              type="search"
              label="Поиск"
              placeholder="Штрихкод, клиент или телефон"
              @keyup.enter="load"
            />
          </div>
          <AppButton variant="secondary" @click="load">Найти</AppButton>
        </div>
      </AppCard>

      <p v-if="error" class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700">
        {{ error }}
      </p>

      <div v-if="loading" class="rounded-2xl border border-slate-200 bg-white px-5 py-10 text-center text-sm text-slate-500">
        Загрузка…
      </div>

      <div v-else-if="items.length === 0" class="rounded-2xl border border-slate-200 bg-white px-5 py-8">
        <AppEmptyState title="На складе пока пусто" description="Оборудование клиентов появится здесь после привязки." />
      </div>

      <div v-else class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        <AppCard v-for="item in items" :key="item.id" class="p-5">
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <h2 class="truncate text-base font-semibold text-slate-900">{{ item.name || 'Оборудование' }}</h2>
            </div>
            <span
              class="shrink-0 rounded-full px-2 py-0.5 text-[11px] font-medium"
              :class="isRegistered(item) ? 'bg-emerald-50 text-emerald-700' : 'bg-amber-50 text-amber-700'"
            >
              {{ isRegistered(item) ? 'Клиент в системе' : 'Без регистрации' }}
            </span>
          </div>

          <dl class="mt-4 space-y-2 text-sm">
            <div class="flex items-start justify-between gap-3">
              <dt class="text-slate-500">Оборудование</dt>
              <dd class="text-right text-slate-900">
                {{ item.equipment?.type?.name || '—' }}
                <span v-if="item.equipment?.name" class="block font-mono text-xs text-slate-500">
                  {{ item.equipment.name }}
                </span>
              </dd>
            </div>
            <div class="flex items-start justify-between gap-3">
              <dt class="text-slate-500">Клиент</dt>
              <dd class="text-right text-slate-900">{{ clientLabel(item) }}</dd>
            </div>
            <div class="flex items-start justify-between gap-3">
              <dt class="text-slate-500">Телефон</dt>
              <dd class="text-right text-slate-900">{{ clientPhone(item) }}</dd>
            </div>
            <div class="flex items-start justify-between gap-3">
              <dt class="text-slate-500">Добавлено</dt>
              <dd class="text-right text-slate-500">{{ formatDate(item.created_at) }}</dd>
            </div>
          </dl>

          <div class="mt-4 flex items-center justify-between gap-3 border-t border-slate-100 pt-3">
            <div class="min-w-0">
              <p class="text-xs text-slate-500">Штрихкод</p>
              <p class="mt-0.5 font-mono text-sm text-slate-900">{{ item.barcode }}</p>
            </div>
            <AppButton size="sm" variant="secondary" @click="printBarcode(item)">
              <template #icon><AppIcon name="printer" class="size-4" /></template>
              Печать
            </AppButton>
          </div>

          <div v-if="attributes(item).length" class="mt-4 flex flex-wrap gap-1.5 border-t border-slate-100 pt-3">
            <span
              v-for="attribute in attributes(item)"
              :key="attribute.key"
              class="rounded-md bg-slate-100 px-2 py-1 text-xs text-slate-600"
            >
              {{ attribute.key }}: {{ attribute.value }}
            </span>
          </div>
        </AppCard>
      </div>

      <div v-if="total > limit" class="flex items-center justify-between gap-3">
        <span class="text-sm text-slate-500">Всего: {{ total }}</span>
        <a-pagination :current="page" :page-size="limit" :total="total" :disabled="loading" @change="onPageChange" />
      </div>
    </div>
  </div>
</template>
