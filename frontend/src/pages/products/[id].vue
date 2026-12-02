<script setup lang="ts">
definePage({
  name: 'product-detail',
  meta: {
    layout: 'app',
    requiresAuth: true,
    roles: ['manager', 'admin', 'engineer'],
    title: 'Товар',
  },
})

import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { productsApi } from '@/api/products'
import AppCard from '@/components/ui/AppCard.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import type { Product } from '@/types'
import { apiErrorText, showApiError } from '@/utils/errors'
import { formatPrice } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const product = ref<Product | null>(null)
const loading = ref(false)
const error = ref('')

const productId = computed(() => String((route.params as { id?: string | string[] }).id ?? ''))

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    product.value = await productsApi.get(productId.value)
  } catch (caught) {
    error.value = apiErrorText(caught, 'Не удалось загрузить товар')
    showApiError(caught, 'Не удалось загрузить товар')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void load()
})
</script>

<template>
  <div>
    <PageHeader
      title="Товар"
      :description="product ? `${product.name} · ${product.barcode}` : ''"
    >
      <template #actions>
        <a-button @click="router.push('/products')">
          <template #icon><AppIcon name="arrow-left" class="size-4" /></template>
          Назад
        </a-button>
      </template>
    </PageHeader>

    <div class="space-y-5">
      <p
        v-if="error"
        class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700"
        role="alert"
      >
        {{ error }}
      </p>

      <div
        v-if="loading && !product"
        class="rounded-2xl border border-slate-200/80 bg-white px-5 py-10 text-center text-sm text-slate-500"
      >
        Загрузка…
      </div>

      <AppCard v-else-if="product">
        <div class="border-b border-slate-100 px-5 py-4">
          <h2 class="text-base font-semibold text-slate-900">Информация</h2>
        </div>
        <dl class="grid gap-x-6 gap-y-4 px-5 py-4 sm:grid-cols-2">
          <div>
            <dt class="text-sm text-slate-500">Название</dt>
            <dd class="mt-0.5 text-sm font-medium text-slate-900">{{ product.name }}</dd>
          </div>
          <div>
            <dt class="text-sm text-slate-500">Штрихкод</dt>
            <dd class="mt-0.5 break-all font-mono text-sm font-medium text-slate-900">
              {{ product.barcode }}
            </dd>
          </div>
          <div>
            <dt class="text-sm text-slate-500">Цена</dt>
            <dd class="mt-0.5 text-sm font-semibold text-brand-700">
              {{ formatPrice(product.price) }}
            </dd>
          </div>
          <div>
            <dt class="text-sm text-slate-500">Производитель</dt>
            <dd class="mt-0.5 text-sm font-medium text-slate-900">
              {{ product.manufacturer || '—' }}
            </dd>
          </div>
          <div>
            <dt class="text-sm text-slate-500">Вендор</dt>
            <dd class="mt-0.5 text-sm font-medium text-slate-900">
              {{ product.vendor || '—' }}
            </dd>
          </div>
        </dl>
      </AppCard>
    </div>
  </div>
</template>
