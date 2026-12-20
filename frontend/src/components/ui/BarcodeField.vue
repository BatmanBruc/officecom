<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { message } from 'antdv-next'

import { barcodesApi } from '@/api/barcodes'
import AppIcon from '@/components/ui/AppIcon.vue'
import { isValidEan13, printBarcodeLabel } from '@/utils/barcode'

const props = withDefaults(
  defineProps<{
    label?: string
    hint?: string
    required?: boolean
    disabled?: boolean
    barcodeType?: 'product' | 'action' | 'cartridge' | 'equipment'
  }>(),
  {
    label: 'Штрихкод',
    barcodeType: 'equipment',
    required: false,
    disabled: false,
  },
)

const model = defineModel<string>({ default: '' })
const emit = defineEmits<{
  'update:modelValue': [value: string]
  validity: [valid: boolean]
  generated: [code: string]
}>()
const generating = ref(false)

const value = computed({
  get: () => model.value ?? '',
  set: (next: string) => {
    model.value = next.replace(/[^\d]/g, '').slice(0, 13)
  },
})

const error = computed(() => {
  const code = value.value.trim()
  if (!code) return ''
  if (!/^\d{13}$/.test(code)) return 'Штрихкод должен содержать 13 цифр'
  if (!isValidEan13(code)) return 'Неверная контрольная цифра EAN-13'
  return ''
})
const isPrintable = computed(() => value.value.length === 13 && error.value === '')

watch(
  () => [value.value, error.value] as const,
  ([current, currentError]) => {
    emit('validity', !current || !currentError)
  },
  { immediate: true },
)

async function generate(): Promise<void> {
  if (generating.value || props.disabled) return
  generating.value = true
  try {
    const result = await barcodesApi.generate(props.barcodeType)
    model.value = result.barcode
    emit('generated', result.barcode)
    message.success('Штрихкод сгенерирован')
  } catch (caught) {
    message.error(caught instanceof Error ? caught.message : 'Не удалось сгенерировать штрихкод')
  } finally {
    generating.value = false
  }
}

function printBarcode(): void {
  if (!isPrintable.value) {
    message.error('Сначала введите корректный EAN-13')
    return
  }
  if (!printBarcodeLabel(value.value)) {
    message.error('Разрешите всплывающие окна для печати')
  }
}
</script>

<template>
  <div>
    <label class="mb-1.5 block text-sm font-medium text-slate-700">
      {{ label }}
      <span v-if="required" class="text-red-500">*</span>
    </label>

    <a-input
      v-model:value="value"
      data-barcode-field="true"
      :disabled="disabled"
      :status="error ? 'error' : undefined"
      placeholder="13 цифр EAN-13"
      inputmode="numeric"
      size="large"
      class="w-full"
    >
      <template #suffix>
        <span class="flex items-center gap-1">
          <button
            type="button"
            class="inline-flex size-7 items-center justify-center rounded-md text-slate-500 transition hover:bg-slate-100 hover:text-brand-700 disabled:opacity-40"
            :disabled="generating || disabled"
            :title="value ? 'Сгенерировать новый штрихкод' : 'Сгенерировать штрихкод'"
            @click="generate"
          >
            <AppIcon name="refresh" :class="generating ? 'size-4 animate-spin' : 'size-4'" />
          </button>
          <button
            v-if="isPrintable"
            type="button"
            class="inline-flex size-7 items-center justify-center rounded-md text-slate-500 transition hover:bg-slate-100 hover:text-brand-700"
            title="Печать QR-кода"
            @click="printBarcode"
          >
            <AppIcon name="printer" class="size-4" />
          </button>
        </span>
      </template>
    </a-input>

    <p v-if="error" class="mt-1.5 text-xs text-red-600">{{ error }}</p>
    <p v-else-if="hint" class="mt-1.5 text-xs text-slate-500">{{ hint }}</p>
    <p v-else-if="isPrintable" class="mt-1.5 text-xs text-emerald-600">Корректный EAN-13</p>
  </div>
</template>
