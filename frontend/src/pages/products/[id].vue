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
import { equipmentApi } from '@/api/equipment'
import ProductFormModal from '@/components/domain/ProductFormModal.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { useAuthStore } from '@/stores/auth'
import type { EquipmentType, EquipmentTypeField, Product } from '@/types'
import { showApiError } from '@/utils/errors'
import { fieldAppliesTo } from '@/utils/equipmentFields'
import { formatPrice } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const product = ref<Product | null>(null)
const productType = ref<EquipmentType | null>(null)
const loading = ref(false)
const showEdit = ref(false)
const canManageProducts = computed(
  () => auth.role === 'manager' || auth.role === 'admin',
)

const productId = computed(() => String((route.params as { id?: string | string[] }).id ?? ''))
const fields = computed(() =>
  (productType.value?.fields ?? [])
    .filter((field) => field.is_active && fieldAppliesTo(field, 'product'))
    .sort((left, right) => left.sort_order - right.sort_order),
)

function fieldLabel(field: EquipmentTypeField): string {
  const raw = product.value?.attributes?.[field.field_key]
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

async function load(): Promise<void> {
  loading.value = true
  try {
    product.value = await productsApi.get(productId.value)
    productType.value = product.value.product_type_id
      ? await equipmentApi.getType(product.value.product_type_id)
      : null
  } catch (caught) {
    showApiError(caught, 'Не удалось загрузить товар')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void load()
})

async function onProductSaved(saved: Product): Promise<void> {
  product.value = saved
  showEdit.value = false
  try {
    productType.value = saved.product_type_id
      ? await equipmentApi.getType(saved.product_type_id)
      : null
  } catch (caught) {
    showApiError(caught, 'Не удалось загрузить тип товара')
  }
}
</script>

<template>
  <div>
    <PageHeader
      title="Товар"
    >
      <template #actions>
        <AppButton v-if="canManageProducts && product" @click="showEdit = true">
          Редактировать
        </AppButton>
        <a-button @click="router.push('/products')">
          <template #icon><AppIcon name="arrow-left" class="size-4" /></template>
          Назад
        </a-button>
      </template>
    </PageHeader>

    <div class="space-y-5">
      <div
        v-if="loading && !product"
        class="rounded-2xl border border-slate-200/80 bg-white px-5 py-10 text-center text-sm text-slate-500"
      >
        Загрузка…
      </div>

      <AppCard v-else-if="product">
        <div v-if="fields.length" class="border-b border-slate-100 px-5 py-4">
          <h2 class="text-base font-semibold text-slate-900">Характеристики</h2>
        </div>
        <dl v-if="fields.length" class="grid gap-x-6 gap-y-4 px-5 py-4 sm:grid-cols-2">
          <div v-for="field in fields" :key="field.id">
            <dt class="text-sm text-slate-500">{{ field.label }}</dt>
            <dd class="mt-0.5 text-sm font-medium text-slate-900">
              {{ fieldLabel(field) }}
            </dd>
          </div>
        </dl>
        <div class="border-b border-slate-100 px-5 py-4">
          <h2 class="text-base font-semibold text-slate-900">Информация</h2>
        </div>
        <dl class="grid gap-x-6 gap-y-4 px-5 py-4 sm:grid-cols-2">
          <div>
            <dt class="text-sm text-slate-500">Название</dt>
            <dd class="mt-0.5 text-sm font-medium text-slate-900">{{ product.name }}</dd>
          </div>
          <div>
            <dt class="text-sm text-slate-500">Цена</dt>
            <dd class="mt-0.5 text-sm font-semibold text-brand-700">
              {{ formatPrice(product.price) }} / {{ product.unit || 'шт' }}
            </dd>
          </div>
          <div>
            <dt class="text-sm text-slate-500">Единица измерения</dt>
            <dd class="mt-0.5 text-sm font-medium text-slate-900">
              {{ product.unit || 'шт' }}
            </dd>
          </div>
          <div>
              <dt class="text-sm text-slate-500">Тип</dt>
            <dd class="mt-0.5 text-sm font-medium text-slate-900">
              {{ product.product_type?.name || 'Без типа' }}
            </dd>
          </div>
          <div>
            <dt class="text-sm text-slate-500">Производитель</dt>
            <dd class="mt-0.5 text-sm font-medium text-slate-900">
              {{ product.manufacturer || '—' }}
            </dd>
          </div>
          <div>
            <dt class="text-sm text-slate-500">Внешний ID</dt>
            <dd class="mt-0.5 text-sm font-medium text-slate-900">
              {{ product.external_id || '—' }}
            </dd>
          </div>
          <div>
            <dt class="text-sm text-slate-500">Штрихкод 1С</dt>
            <dd class="mt-0.5 text-sm font-medium text-slate-900">
              {{ product.external_barcode || '—' }}
            </dd>
          </div>
        </dl>
      </AppCard>
    </div>

    <ProductFormModal
      v-if="showEdit && product"
      :product="product"
      @close="showEdit = false"
      @saved="onProductSaved"
    />
  </div>
</template>
