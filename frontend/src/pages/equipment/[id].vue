<script setup lang="ts">
definePage({
  name: 'equipment-detail',
  meta: {
    layout: 'app',
    requiresAuth: true,
    roles: ['manager', 'admin', 'engineer'],
    title: 'Оборудование',
  },
})

import { message } from 'antdv-next'
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { clientEquipmentApi } from '@/api/clientEquipment'
import { equipmentApi } from '@/api/equipment'
import { tasksApi } from '@/api/tasks'
import EquipmentFormModal from '@/components/domain/EquipmentFormModal.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { TASK_STATUS_META } from '@/constants/orders'
import type {
  ClientEquipment,
  EquipmentItem,
  EquipmentType,
  EquipmentTypeField,
  OrderTask,
} from '@/types'
import { apiErrorText } from '@/utils/errors'
import { printBarcodeLabel } from '@/utils/barcode'
import { fieldAppliesTo } from '@/utils/equipmentFields'
import { formatDateTime, formatPersonName } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const id = Number((route.params as { id?: string }).id)

const equipment = ref<EquipmentItem | null>(null)
const type = ref<EquipmentType | null>(null)
const links = ref<ClientEquipment[]>([])
const tasks = ref<OrderTask[]>([])
const equipmentTypes = ref<EquipmentType[]>([])
const showEdit = ref(false)
const typesLoading = ref(false)
const loading = ref(true)

const fields = computed(() =>
  (type.value?.fields ?? [])
    .filter((field) => field.is_active && fieldAppliesTo(field, 'equipment'))
    .sort((a, b) => a.sort_order - b.sort_order),
)

const clientLinks = computed(() =>
  links.value.filter((item) => item.client_id || item.client_name),
)

function optionLabel(field: EquipmentTypeField, raw: unknown): string {
  if (raw === null || raw === undefined || raw === '') return '—'
  if (field.data_type === 'bool') {
    return raw === true || raw === 'true' || raw === 1 || raw === '1' ? 'Да' : 'Нет'
  }
  const value = String(raw)
  const option = (field.options ?? []).find(
    (item) => item.value === value || item.label === value,
  )
  return option?.label ?? value
}

function clientName(link: ClientEquipment): string {
  if (link.client) return formatPersonName(link.client)
  return link.client_name || 'Клиент'
}

async function load(): Promise<void> {
  loading.value = true
  try {
    const item = await equipmentApi.get(id)
    equipment.value = item
    const [typeDetails, linkPage] = await Promise.all([
      equipmentApi.getType(item.type_id),
      clientEquipmentApi.list({ equipment_id: id, limit: 100 }),
    ])
    type.value = typeDetails
    links.value = linkPage.items
    try {
      const taskPage = await tasksApi.list({ equipment_id: id, limit: 100 })
      tasks.value = taskPage.items
    } catch {
      tasks.value = []
    }
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось загрузить оборудование'))
  } finally {
    loading.value = false
  }
}

function goBack(): void {
  void router.push({ name: 'equipment' })
}

async function edit(): Promise<void> {
  try {
    if (!equipmentTypes.value.length) {
      typesLoading.value = true
      equipmentTypes.value = await equipmentApi.listTypes()
    }
    showEdit.value = true
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось загрузить типы оборудования'))
  } finally {
    typesLoading.value = false
  }
}

function onEquipmentSaved(): void {
  showEdit.value = false
  void load()
}

function printBarcode(): void {
  const code = equipment.value?.barcode
  if (!code) return
  if (!printBarcodeLabel(code)) {
    message.error('Разрешите всплывающие окна для печати штрихкода')
  }
}

onMounted(load)
</script>

<template>
  <div>
    <PageHeader
      :title="equipment?.name || 'Оборудование'"
      eyebrow="Оборудование"
    >
      <template #actions>
        <AppButton variant="secondary" @click="goBack">
          <template #icon><AppIcon name="arrow-left" class="size-4" /></template>
          К списку
        </AppButton>
        <AppButton v-if="equipment" :loading="typesLoading" @click="edit">
          Редактировать
        </AppButton>
      </template>
    </PageHeader>

    <div v-if="loading" class="rounded-2xl border border-slate-200 bg-white px-5 py-10 text-center text-sm text-slate-500">
      Загрузка…
    </div>

    <div v-else-if="equipment" class="grid gap-5 lg:grid-cols-[minmax(0,1fr)_320px]">
      <div class="space-y-5">
        <AppCard>
          <div class="border-b border-slate-100 px-5 py-4">
            <h2 class="text-sm font-semibold text-slate-900">Характеристики</h2>
          </div>
          <dl v-if="fields.length" class="divide-y divide-slate-100 px-5">
            <div v-for="field in fields" :key="field.id" class="grid gap-1 py-3.5 sm:grid-cols-[220px_1fr]">
              <dt class="text-xs font-medium text-slate-500">{{ field.label }}</dt>
              <dd class="text-sm text-slate-900">
                {{ optionLabel(field, equipment.attributes[field.field_key]) }}
              </dd>
            </div>
          </dl>
          <p v-else class="px-5 py-5 text-sm text-slate-500">У этого типа нет активных полей.</p>
        </AppCard>

        <AppCard>
          <div class="border-b border-slate-100 px-5 py-4">
            <h2 class="text-sm font-semibold text-slate-900">История задач</h2>
          </div>
          <div v-if="tasks.length" class="divide-y divide-slate-100 px-5">
            <div v-for="task in tasks" :key="task.id" class="py-3.5">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <RouterLink
                  :to="`/tasks/${task.id}`"
                  class="text-sm font-medium text-brand-700 hover:underline"
                >
                  {{ task.task_type_name || 'Задача' }}
                </RouterLink>
                <span class="text-xs text-slate-400">
                  {{ formatDateTime(task.created_at) }}
                </span>
              </div>
              <p class="mt-0.5 text-xs text-slate-500">
                {{ TASK_STATUS_META[task.status]?.label || task.status }}
              </p>
              <p class="mt-2 whitespace-pre-line text-sm text-slate-700">
                <span class="text-slate-500">Что сделано: </span>
                {{ task.work_done || '—' }}
              </p>
            </div>
          </div>
          <p v-else class="px-5 py-5 text-sm text-slate-500">
            Задач с этим оборудованием нет.
          </p>
        </AppCard>
      </div>

      <div class="space-y-5">
        <AppCard>
          <div class="border-b border-slate-100 px-5 py-4">
            <h2 class="text-sm font-semibold text-slate-900">Клиенты</h2>
          </div>
          <div v-if="clientLinks.length" class="divide-y divide-slate-100 px-5">
            <div v-for="link in clientLinks" :key="link.id" class="py-3.5">
              <p class="text-sm font-medium text-slate-900">{{ clientName(link) }}</p>
              <p v-if="link.client?.phone || link.client_phone" class="mt-0.5 text-xs text-slate-500">
                {{ link.client?.phone || link.client_phone }}
              </p>
            </div>
          </div>
          <p v-else class="px-5 py-5 text-sm text-slate-500">Оборудование не привязано к клиенту.</p>
        </AppCard>

        <AppCard>
          <div class="border-b border-slate-100 px-5 py-4">
            <h2 class="text-sm font-semibold text-slate-900">Информация</h2>
          </div>
          <dl class="divide-y divide-slate-100 px-5">
            <div v-if="equipment.barcode" class="flex items-center justify-between gap-3 py-3">
              <dt class="text-xs text-slate-500">Штрихкод</dt>
              <dd class="flex items-center gap-2">
                <span class="font-mono text-xs text-slate-900">{{ equipment.barcode }}</span>
                <AppButton size="sm" variant="secondary" @click="printBarcode">
                  <template #icon><AppIcon name="printer" class="size-4" /></template>
                  Печать
                </AppButton>
              </dd>
            </div>
            <div class="flex items-center justify-between gap-3 py-3">
              <dt class="text-xs text-slate-500">ID</dt>
              <dd class="font-mono text-xs text-slate-900">{{ equipment.id }}</dd>
            </div>
            <div class="flex items-center justify-between gap-3 py-3">
              <dt class="text-xs text-slate-500">Тип</dt>
              <dd class="text-sm text-slate-900">{{ type?.name || equipment.type?.name || '—' }}</dd>
            </div>
            <div class="flex items-center justify-between gap-3 py-3">
              <dt class="text-xs text-slate-500">Создано</dt>
              <dd class="text-xs text-slate-900">{{ formatDateTime(equipment.created_at) }}</dd>
            </div>
            <div class="flex items-center justify-between gap-3 py-3">
              <dt class="text-xs text-slate-500">Обновлено</dt>
              <dd class="text-xs text-slate-900">{{ formatDateTime(equipment.updated_at) }}</dd>
            </div>
          </dl>
        </AppCard>
      </div>
    </div>

    <EquipmentFormModal
      v-if="showEdit && equipment"
      :equipment="equipment"
      :types="equipmentTypes"
      @close="showEdit = false"
      @saved="onEquipmentSaved"
    />
  </div>
</template>
