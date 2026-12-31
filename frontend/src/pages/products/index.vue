<script setup lang="ts">
definePage({
  name: 'products',
  meta: {
    layout: 'app',
    requiresAuth: true,
    roles: ['manager', 'admin', 'engineer'],
    title: 'Товары',
  },
})

import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { message } from 'antdv-next'

import { equipmentApi } from '@/api/equipment'
import { productsApi } from '@/api/products'
import { useBarcodeContext } from '@/composables/barcodeContext'
import ProductFormModal from '@/components/domain/ProductFormModal.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { useAuthStore } from '@/stores/auth'
import type { EquipmentType, Product } from '@/types'
import { showApiError } from '@/utils/errors'
import { formatPrice } from '@/utils/format'

const router = useRouter()
const auth = useAuthStore()
const canManageProducts = computed(
  () => auth.role === 'manager' || auth.role === 'admin',
)
const search = ref('')
const typeFilter = ref('')
const productTypes = ref<EquipmentType[]>([])
const items = ref<Product[]>([])
const total = ref(0)
const page = ref(1)
const limit = 20
const loading = ref(false)
const importing = ref(false)
const showCreate = ref(false)
const typeOptions = computed(() => [
  { value: '', label: 'Все типы' },
  ...productTypes.value.map((type) => ({
    value: String(type.id),
    label: type.name,
  })),
])

async function load(): Promise<void> {
  loading.value = true
  try {
    const data = await productsApi.list({
      page: page.value,
      limit,
      ...(search.value.trim() ? { search: search.value.trim() } : {}),
      ...(typeFilter.value ? { product_type_id: Number(typeFilter.value) } : {}),
    })
    items.value = data.items
    total.value = data.total
  } catch (caught) {
    showApiError(caught, 'Не удалось загрузить товары')
  } finally {
    loading.value = false
  }
}

async function loadTypes(): Promise<void> {
  try {
    const data = await equipmentApi.listTypes()
    productTypes.value = [...data].sort((left, right) =>
      left.name.localeCompare(right.name, 'ru'),
    )
  } catch (caught) {
    showApiError(caught, 'Не удалось загрузить типы товаров')
  }
}

async function importFrom1C(): Promise<void> {
  if (importing.value) return
  importing.value = true
  try {
    const result = await productsApi.importFrom1C()
    message.success(`Загружено товаров: ${result.products}`)
    page.value = 1
    await Promise.all([load(), loadTypes()])
  } catch (caught) {
    showApiError(caught, 'Не удалось загрузить товары из 1С')
  } finally {
    importing.value = false
  }
}

let searchTimer: ReturnType<typeof setTimeout> | undefined

watch(search, () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    page.value = 1
    void load()
  }, 300)
})

watch(typeFilter, () => {
  page.value = 1
  void load()
})

onMounted(() => {
  void load()
  void loadTypes()
})

async function openProductByBarcode(rawCode: string): Promise<void> {
  const code = rawCode.trim()
  if (!code) return
  try {
    const data = await productsApi.list({ search: code, limit: 100 })
    const matches = data.items.filter(
      (item) => item.barcode === code || item.external_barcode === code,
    )
    if (matches.length === 1) {
      await router.push(`/products/${matches[0].id}`)
      return
    }
    if (matches.length > 1) {
      search.value = code
      page.value = 1
      await load()
      return
    }
    message.error('Товар со штрихкодом не найден')
  } catch (caught) {
    showApiError(caught, 'Не удалось найти товар по штрихкоду')
  }
}

useBarcodeContext({
  id: 'products.open-by-barcode',
  routes: ['products'],
  isActive: () => !showCreate.value,
  handle: (code) => {
    void openProductByBarcode(code)
    return true
  },
})

onBeforeUnmount(() => {
  if (searchTimer) clearTimeout(searchTimer)
})

function onPageChange(next: number): void {
  page.value = next
  void load()
}

function onProductSaved(): void {
  showCreate.value = false
  page.value = 1
  void load()
}
</script>

<template>
  <div>
    <PageHeader
      title="Товары"
    >
      <template #actions>
        <AppButton v-if="canManageProducts" variant="secondary" to="/equipment-types">
          Типы и поля
        </AppButton>
        <AppButton
          v-if="canManageProducts"
          variant="secondary"
          :loading="importing"
          @click="importFrom1C"
        >
          <template #icon><AppIcon name="refresh" class="size-4" /></template>
          Загрузить товары из 1С
        </AppButton>
        <AppButton v-if="canManageProducts" @click="showCreate = true">
          <template #icon><AppIcon name="plus" class="size-4" /></template>
          Добавить товар
        </AppButton>
        <a-button @click="load">
          <template #icon><AppIcon name="catalog" class="size-4" /></template>
          Обновить
        </a-button>
      </template>
    </PageHeader>

    <div class="space-y-5">
      <AppCard>
        <div class="grid gap-3 px-5 py-4 sm:grid-cols-[minmax(0,1fr)_280px]">
          <AppInput
            v-model="search"
            type="search"
            label="Поиск"
          />
          <AppSelect
            v-model="typeFilter"
            label="Тип товара"
            :options="typeOptions"
            show-search
            option-filter-prop="label"
            :list-height="280"
          />
        </div>
      </AppCard>

      <div
        v-if="loading"
        class="rounded-2xl border border-slate-200/80 bg-white px-5 py-10 text-center text-sm text-slate-500"
      >
        Загрузка…
      </div>

      <div
        v-else-if="items.length === 0"
        class="rounded-2xl border border-slate-200/80 bg-white px-5 py-8"
      >
        <AppEmptyState title="Товары не найдены">
          <template #icon>
            <AppIcon name="catalog" class="size-6" />
          </template>
        </AppEmptyState>
      </div>

      <div v-else class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        <RouterLink
          v-for="item in items"
          :key="item.id"
          :to="`/products/${item.id}`"
          class="block min-w-0"
        >
          <AppCard class="min-w-0 cursor-pointer p-5 transition hover:border-brand-300 hover:shadow-card">
            <p class="truncate text-base font-semibold text-slate-900">{{ item.name }}</p>
            <span class="mt-2 inline-flex rounded-md bg-slate-100 px-2 py-1 text-xs font-medium text-slate-600">
              {{ item.product_type?.name || 'Без типа' }}
            </span>
            <p v-if="item.external_id" class="mt-2 text-xs text-slate-500">
              Внешний ID: {{ item.external_id }}
            </p>

            <div class="mt-4 flex items-center justify-between gap-3 border-t border-slate-100 pt-4">
              <div class="min-w-0 text-sm">
                <p class="text-slate-500">Производитель</p>
                <p class="truncate font-medium text-slate-800">{{ item.manufacturer || '—' }}</p>
              </div>
              <p class="shrink-0 text-lg font-semibold text-brand-700">
                {{ formatPrice(item.price) }}
                <span class="text-xs font-medium text-slate-500">
                  / {{ item.unit || 'шт' }}
                </span>
              </p>
            </div>
          </AppCard>
        </RouterLink>
      </div>

      <div v-if="total > limit" class="flex flex-wrap items-center justify-between gap-3">
        <span class="text-sm text-slate-500">Всего: {{ total }}</span>
        <a-pagination
          :current="page"
          :page-size="limit"
          :total="total"
          :disabled="loading"
          @change="onPageChange"
        />
      </div>
    </div>

    <ProductFormModal v-if="showCreate" @close="showCreate = false" @saved="onProductSaved" />
  </div>
</template>
