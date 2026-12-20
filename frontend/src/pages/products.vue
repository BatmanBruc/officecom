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

import { productsApi } from '@/api/products'
import ProductFormModal from '@/components/domain/ProductFormModal.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppInput from '@/components/ui/AppInput.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { useAuthStore } from '@/stores/auth'
import type { Product } from '@/types'
import { apiErrorText, showApiError } from '@/utils/errors'
import { formatPrice } from '@/utils/format'

const router = useRouter()
const auth = useAuthStore()
const canManageProducts = computed(
  () => auth.role === 'manager' || auth.role === 'admin',
)
const search = ref('')
const items = ref<Product[]>([])
const total = ref(0)
const page = ref(1)
const limit = 20
const loading = ref(false)
const error = ref('')
const showCreate = ref(false)

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const data = await productsApi.list({
      page: page.value,
      limit,
      ...(search.value.trim() ? { search: search.value.trim() } : {}),
    })
    items.value = data.items
    total.value = data.total
  } catch (caught) {
    error.value = apiErrorText(caught, 'Не удалось загрузить товары')
    showApiError(caught, 'Не удалось загрузить товары')
  } finally {
    loading.value = false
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

onMounted(() => {
  void load()
})

onBeforeUnmount(() => {
  if (searchTimer) clearTimeout(searchTimer)
})

function onPageChange(next: number): void {
  page.value = next
  void load()
}

function openProduct(product: Product): void {
  void router.push(`/products/${product.id}`)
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
      description="Поиск по названию, штрихкоду, производителю и вендору."
    >
      <template #actions>
        <AppButton v-if="canManageProducts" variant="secondary" to="/equipment-types">
          Типы и поля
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
        <div class="px-5 py-4">
          <AppInput
            v-model="search"
            type="search"
            label="Поиск"
            data-barcode-field="true"
            placeholder="Например, Барабан или 2000000001029"
          />
        </div>
      </AppCard>

      <p
        v-if="error"
        class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700"
        role="alert"
      >
        {{ error }}
      </p>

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
        <AppEmptyState title="Товары не найдены" description="Измените поисковый запрос.">
          <template #icon>
            <AppIcon name="catalog" class="size-6" />
          </template>
        </AppEmptyState>
      </div>

      <div v-else class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        <AppCard
          v-for="item in items"
          :key="item.id"
          class="min-w-0 cursor-pointer p-5 transition hover:border-brand-300 hover:shadow-card"
          role="button"
          tabindex="0"
        >
          <p class="truncate text-base font-semibold text-slate-900">{{ item.name }}</p>
          <span class="mt-2 inline-flex rounded-md bg-slate-100 px-2 py-1 text-xs font-medium text-slate-600">
            {{ item.product_type?.name || 'Без типа' }}
          </span>

          <div class="mt-4 flex items-center justify-between gap-3 border-t border-slate-100 pt-4">
            <div class="min-w-0 text-sm">
              <p class="text-slate-500">Производитель</p>
              <p class="truncate font-medium text-slate-800">{{ item.manufacturer || '—' }}</p>
              <p class="mt-2 text-slate-500">Вендор</p>
              <p class="truncate font-medium text-slate-800">{{ item.vendor || '—' }}</p>
            </div>
            <p class="shrink-0 text-lg font-semibold text-brand-700">
              {{ formatPrice(item.price) }}
            </p>
          </div>
        </AppCard>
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
