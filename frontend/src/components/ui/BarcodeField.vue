<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { message } from 'antdv-next'

import { barcodesApi } from '@/api/barcodes'
import AppIcon from '@/components/ui/AppIcon.vue'

const L_PATTERNS = [
  '0001101',
  '0011001',
  '0010011',
  '0111101',
  '0100011',
  '0110001',
  '0101111',
  '0111011',
  '0110111',
  '0001011',
]
const G_PATTERNS = [
  '0100111',
  '0110011',
  '0011011',
  '0100001',
  '0011101',
  '0111001',
  '0000101',
  '0010001',
  '0001001',
  '0010111',
]
const R_PATTERNS = [
  '1110010',
  '1100110',
  '1101100',
  '1000010',
  '1011100',
  '1001110',
  '1010000',
  '1000100',
  '1001000',
  '1110100',
]
const PARITY = ['LLLLLL', 'LLGLGG', 'LLGGLG', 'LLGGGL', 'LGLLGG', 'LGGLLG', 'LGGGLL', 'LGLGLG', 'LGLGGL', 'LGGLGL']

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

const error = computed(() => validateEan13(value.value))
const isPrintable = computed(() => value.value.length === 13 && error.value === '')

watch(
  () => [value.value, error.value] as const,
  ([current, currentError]) => {
    emit('validity', !current || !currentError)
  },
  { immediate: true },
)

function ean13CheckDigit(base: string): number {
  let sum = 0
  for (let index = 0; index < base.length; index += 1) {
    const digit = Number(base[index])
    sum += index % 2 === 0 ? digit : digit * 3
  }
  return (10 - (sum % 10)) % 10
}

function validateEan13(raw: string): string {
  const code = raw.trim()
  if (!code) return ''
  if (!/^\d{13}$/.test(code)) return 'Штрихкод должен содержать 13 цифр'
  const expected = ean13CheckDigit(code.slice(0, 12))
  if (Number(code[12]) !== expected) {
    return `Неверная контрольная цифра EAN-13: ожидается ${expected}`
  }
  return ''
}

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

function ean13Bits(code: string): string {
  const left = code.slice(1, 7)
  const right = code.slice(7, 13)
  const parity = PARITY[Number(code[0])] ?? 'LLLLLL'
  let bits = '101'
  for (let index = 0; index < 6; index += 1) {
    const digit = Number(left[index])
    bits += parity[index] === 'G' ? G_PATTERNS[digit] : L_PATTERNS[digit]
  }
  bits += '01010'
  for (const char of right) {
    bits += R_PATTERNS[Number(char)]
  }
  bits += '101'
  return bits
}

function barcodeSvg(code: string): string {
  const bits = ean13Bits(code)
  let x = 10
  let bars = ''
  for (let index = 0; index < bits.length; index += 1) {
    if (bits[index] !== '1') {
      x += 2
      continue
    }
    let end = index
    while (end + 1 < bits.length && bits[end + 1] === '1') end += 1
    const width = (end - index + 1) * 2
    bars += `<rect x="${x}" y="8" width="${width}" height="52" fill="#000"/>`
    x += width
    index = end
  }
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 210 78" width="210" height="78">${bars}<text x="105" y="72" text-anchor="middle" font-family="monospace" font-size="11">${code}</text></svg>`
}

function printBarcode(): void {
  if (!isPrintable.value) {
    message.error('Сначала введите корректный EAN-13')
    return
  }
  const win = window.open('', '_blank', 'width=420,height=320')
  if (!win) {
    message.error('Разрешите всплывающие окна для печати')
    return
  }
  win.document.write(`<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<title>Штрихкод ${value.value}</title>
<style>
  @page { size: 58mm 40mm; margin: 2mm; }
  body { margin: 0; font-family: sans-serif; display: flex; align-items: center; justify-content: center; }
  .label { text-align: center; }
  svg { max-width: 54mm; height: auto; }
</style>
</head>
<body>
  <div class="label">${barcodeSvg(value.value)}</div>
  <script>window.onload = () => { window.print(); }<\/script>
</body>
</html>`)
  win.document.close()
  win.focus()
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
            title="Печать штрихкода"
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
