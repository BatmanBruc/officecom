<script setup lang="ts">
import { computed } from 'vue'

import type { Service, TaskProductItem, TaskServiceItem, TaskType } from '@/types'

const props = defineProps<{
  services: TaskServiceItem[]
  products?: TaskProductItem[]
  taskType?: TaskType | null
  catalogServices?: Service[]
}>()

const serviceRows = computed(() =>
  props.services.map((service) => {
    const schema =
      props.taskType?.services.find((item) => item.service_id === service.service_id)?.service ??
      props.catalogServices?.find((item) => item.id === service.service_id)
    const quantityOptionKeys = new Set(
      (schema?.options ?? [])
        .filter((option) => option.type === 'quantity')
        .map((option) => option.key),
    )
    return {
      id: `service-${service.id}`,
      name: service.service_name,
      quantity: String(service.quantity),
      options: (service.options ?? [])
        .filter((option) => !quantityOptionKeys.has(option.key))
        .map((option) => ({
          key: option.key,
          label: option.label,
          value: option.value_label ?? option.value,
        })),
    }
  }),
)

const productRows = computed(() =>
  (props.products ?? []).map((product) => ({
    id: `product-${product.id}`,
    name: product.product_name,
    quantity: String(product.quantity),
  })),
)
</script>

<template>
  <div class="space-y-4">
    <div v-if="serviceRows.length">
      <p class="text-xs text-slate-400">Услуги</p>
      <div class="mt-1 border-t border-slate-200" />
      <div class="mt-2 space-y-2">
        <div v-for="row in serviceRows" :key="row.id" class="py-1">
          <p class="text-sm text-slate-800">
            {{ row.name }} × {{ row.quantity }}
          </p>
          <div class="mt-2 space-y-1 text-sm text-slate-800">
            <p v-for="option in row.options" :key="option.key">
              <span class="text-slate-400">{{ option.label }}:</span>
              {{ option.value }}
            </p>
          </div>
        </div>
      </div>
    </div>

    <div v-if="productRows.length">
      <p class="text-xs text-slate-400">Товары</p>
      <div class="mt-1 border-t border-slate-200" />
      <div class="mt-2 space-y-2">
        <div v-for="row in productRows" :key="row.id" class="py-1">
          <p class="text-sm text-slate-800">
            {{ row.name }} × {{ row.quantity }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>
