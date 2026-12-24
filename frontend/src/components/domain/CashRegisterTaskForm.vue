<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { message } from 'antdv-next'

import { clientEquipmentApi } from '@/api/clientEquipment'
import { equipmentApi } from '@/api/equipment'
import { productsApi } from '@/api/products'
import ClientEquipmentField from '@/components/domain/ClientEquipmentField.vue'
import { useBarcodeContext } from '@/composables/barcodeContext'
import AppButton from '@/components/ui/AppButton.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import TaskFieldInputs from '@/components/domain/TaskFieldInputs.vue'
import type {
  ClientEquipment,
  OrderTaskPayload,
  Product,
  TaskType,
} from '@/types'
import { apiErrorText, showErrors } from '@/utils/errors'
import {
  activeTaskFields,
  initTaskFieldValues,
  parseCashRegisterWorkflow,
  validateTaskFieldValuesAll,
  workflowModeLabel,
  type CashRegisterWorkflow,
  type TaskWorkflowSelection,
  type TaskWorkflowStep,
} from '@/utils/taskFields'

type StepNumber = 1 | 2 | 3 | 4

interface CatalogItem {
  key: string
  kind: 'product' | 'client_equipment'
  id: string
  name: string
  label: string
  cashRegister?: boolean
  fn?: boolean
  equipment?: boolean
}

interface SavedTaskDraft {
  payload: OrderTaskPayload
  label: string
  total: number
  equipmentName: string
  equipmentId: number
  serviceNames: string[]
  productNames: string[]
}

const props = defineProps<{
  taskType: TaskType
  clientId: string
  clientPhone?: string
  initialTask?: OrderTaskPayload
  submitLabel?: string
}>()

const emit = defineEmits<{
  saved: [value: { tasks: SavedTaskDraft[]; total: number }]
  cancel: []
}>()

const initialWorkflow = parseCashRegisterWorkflow(props.initialTask?.attributes?.workflow_steps)
const fields = computed(() => activeTaskFields(props.taskType.fields))
const fieldValues = ref<Record<string, unknown>>(
  initTaskFieldValues(props.taskType.fields, props.initialTask?.attributes),
)

const lastClientPhone = ref<string | null>(null)
watch(
  () => props.clientPhone,
  (phone) => {
    const value = phone ?? ''
    const phoneField = fields.value.find((field) => field.field_key === 'phone')
    if (!phoneField) return
    const current = String(fieldValues.value[phoneField.field_key] ?? '').trim()
    const canFill = !current || (lastClientPhone.value !== null && current === lastClientPhone.value)
    if (canFill) {
      fieldValues.value = { ...fieldValues.value, [phoneField.field_key]: value }
    }
    lastClientPhone.value = value
  },
  { immediate: true },
)

const products = ref<Product[]>([])
const equipmentCategoryId = ref<number | null>(null)
const catalogsLoading = ref(false)

function productItems(): CatalogItem[] {
  return products.value.map((item) => ({
    key: `product:${item.id}`,
    kind: 'product',
    id: item.id,
    name: item.name,
    label: `Товар: ${item.name}${item.barcode ? ` · ${item.barcode}` : ''}`,
    cashRegister: isCashRegisterProduct(item),
    fn: isFnProduct(item),
    equipment: isEquipmentProduct(item),
  }))
}

function productTypeMatches(
  product: Product,
  codes: string[],
  nameMatches: (name: string) => boolean,
): boolean {
  const type = product.product_type
  if (!type) return false
  return codes.includes(type.code.toLowerCase()) || nameMatches(type.name.toLowerCase())
}

function isCashRegisterProduct(product: Product): boolean {
  return productTypeMatches(product, ['cash_register', 'kassa'], (name) => name.includes('касс'))
}

function isFnProduct(product: Product): boolean {
  return productTypeMatches(
    product,
    ['fn', 'fiscal_drive'],
    (name) => name === 'фн' || name.includes('фискальн'),
  )
}

function isEquipmentProduct(product: Product): boolean {
  return productTypeMatches(
    product,
    ['equipment'],
    (name) => name.includes('оборудован'),
  )
}

async function loadCatalogs(): Promise<void> {
  catalogsLoading.value = true
  try {
    const [types, productPage] = await Promise.all([
      equipmentApi.listTypes(),
      productsApi.list({ limit: 100 }),
    ])
    const equipmentType = types.find((type) => {
      const code = type.code.toLowerCase()
      const name = type.name.toLowerCase()
      return code === 'equipment' || name.includes('оборудован')
    })
    equipmentCategoryId.value = equipmentType?.id ?? null
    products.value = productPage.items
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось загрузить справочники'))
  } finally {
    catalogsLoading.value = false
  }
}

onMounted(() => {
  void loadCatalogs()
})

const legacyCashMode = initialWorkflow.step2?.mode === 'cash'
const step2Mode = ref(
  legacyCashMode ? 'product' : initialWorkflow.step2?.mode ?? 'product',
)
const step2Selection = ref<TaskWorkflowSelection | undefined>(
  legacyCashMode && initialWorkflow.step2?.selection?.kind !== 'product'
    ? undefined
    : initialWorkflow.step2?.selection,
)
const step2Key = ref(selectionKey(step2Selection.value))
const step2EquipmentId = ref(
  initialWorkflow.step2?.mode === 'client_equipment' &&
    initialWorkflow.step2.selection?.kind === 'client_equipment'
    ? initialWorkflow.step2.selection.id ?? ''
    : '',
)

const step3OwnFn = ref(initialWorkflow.step3?.mode === 'own_fn')
const step3Selection = ref<TaskWorkflowSelection | undefined>(
  initialWorkflow.step3?.mode === 'own_fn' ||
    initialWorkflow.step3?.selection?.kind !== 'product'
    ? undefined
    : initialWorkflow.step3.selection,
)
const step3Key = ref(selectionKey(step3Selection.value))

const step4Remote = ref(
  Boolean(
    initialWorkflow.step4?.remote ||
      initialWorkflow.step4?.mode === 'remote_connection',
  ),
)
const step4Selection = ref<TaskWorkflowSelection | undefined>(
  initialWorkflow.step4?.selection?.kind === 'product'
    ? initialWorkflow.step4.selection
    : undefined,
)
const step4Key = ref(selectionKey(step4Selection.value))

const step2Modes = [
  { value: 'product', label: 'Товар' },
  { value: 'client_equipment', label: 'Оборудование клиента' },
]

const productCatalog = computed(() => productItems())
const step2Options = computed(() => {
  if (step2Mode.value === 'product') {
    return productCatalog.value.filter((item) => item.cashRegister)
  }
  return []
})

const step3Options = computed(() => {
  if (step3OwnFn.value) return []
  return productCatalog.value.filter((item) => item.fn)
})
const step4Options = computed(() =>
  productCatalog.value.filter((item) => item.equipment),
)

const step2SelectOptions = computed(() =>
  step2Options.value.map((item) => ({ value: item.key, label: item.label })),
)
const step3SelectOptions = computed(() =>
  step3Options.value.map((item) => ({ value: item.key, label: item.label })),
)
const step4SelectOptions = computed(() =>
  step4Options.value.map((item) => ({ value: item.key, label: item.label })),
)
const step2AutoSelectPending = ref(
  !initialWorkflow.step2?.selection && step2Mode.value === 'product',
)
const step3AutoSelectPending = ref(
  !initialWorkflow.step3?.selection && !step3OwnFn.value,
)

watch(
  () => [step2Mode.value, step2Options.value.length] as const,
  ([mode, count]) => {
    if (
      !step2AutoSelectPending.value ||
      mode !== 'product' ||
      count === 0 ||
      step2Selection.value
    ) {
      return
    }
    const model = String(fieldValues.value.model ?? '').trim().toLowerCase()
    const preferred = model
      ? step2Options.value.find((item) => {
          const name = item.name.toLowerCase()
          return name.includes(model) || model.includes(name)
        })
      : undefined
    step2AutoSelectPending.value = false
    setStep2Selection((preferred ?? step2Options.value[0]).key)
  },
  { immediate: true },
)
watch(
  () => [step3OwnFn.value, step3Options.value.length] as const,
  ([ownFn, count]) => {
    if (
      !step3AutoSelectPending.value ||
      ownFn ||
      count === 0 ||
      step3Selection.value
    ) {
      return
    }
    step3AutoSelectPending.value = false
    setStep3Selection(step3Options.value[0].key)
  },
  { immediate: true },
)
const step1Summary = computed(() => {
  const organization = String(fieldValues.value.organization ?? '').trim()
  const phone = String(fieldValues.value.phone ?? '').trim()
  return [organization, phone].filter(Boolean).join(' · ')
})

const steps: { number: StepNumber; title: string }[] = [
  { number: 1, title: 'Реквизиты' },
  { number: 2, title: 'Товар или оборудование клиента' },
  { number: 3, title: 'ФН' },
  { number: 4, title: 'ЭЦП' },
]

const activeStep = ref<StepNumber>(1)
const maxStep = ref<StepNumber>(props.initialTask ? 4 : 1)

function selectionKey(selection?: TaskWorkflowSelection): string {
  if (!selection?.kind || !selection.id) return ''
  return `${selection.kind}:${selection.id}`
}

function setStep2Mode(mode: string): void {
  if (step2Mode.value === mode) return
  step2Mode.value = mode
  step2Key.value = ''
  step2Selection.value = undefined
  step2EquipmentId.value = ''
  if (mode === 'product') step2AutoSelectPending.value = true
}

function setStep2Selection(value: string | undefined): void {
  step2AutoSelectPending.value = false
  step2Key.value = value ?? ''
  const item = step2Options.value.find((entry) => entry.key === value)
  step2Selection.value = item
    ? { kind: item.kind, id: item.id, name: item.name }
    : undefined
}

function setStep3OwnFn(value: boolean): void {
  step3OwnFn.value = value
  if (value) {
    step3Key.value = ''
    step3Selection.value = undefined
    step3AutoSelectPending.value = false
  } else {
    step3AutoSelectPending.value = true
  }
}

function setStep3Selection(value: string | undefined): void {
  step3AutoSelectPending.value = false
  step3Key.value = value ?? ''
  const item = step3Options.value.find((entry) => entry.key === value)
  step3Selection.value = item
    ? { kind: item.kind, id: item.id, name: item.name }
    : undefined
}

function onStep2EquipmentSelected(item: ClientEquipment | undefined): void {
  if (!item) {
    step2Key.value = ''
    step2Selection.value = undefined
    return
  }
  step2Key.value = `client_equipment:${item.id}`
  step2Selection.value = {
    kind: 'client_equipment',
    id: String(item.id),
    name: item.name,
  }
}

function setStep4Selection(value: string | undefined): void {
  step4Key.value = value ?? ''
  const item = step4Options.value.find((entry) => entry.key === value)
  step4Selection.value = item
    ? { kind: item.kind, id: item.id, name: item.name }
    : undefined
}

function setStep4Remote(value: boolean): void {
  step4Remote.value = value
}

function stepSummary(step: StepNumber): string {
  if (step === 1) return step1Summary.value
  if (step === 2) {
    if (!step2Mode.value) return ''
    return step2Selection.value?.name
      ? `${workflowModeLabel(step2Mode.value)}: ${step2Selection.value.name}`
      : workflowModeLabel(step2Mode.value)
  }
  if (step === 3) {
    if (step3OwnFn.value) return 'Свой ФН'
    return step3Selection.value?.name
      ? `${workflowModeLabel('product')}: ${step3Selection.value.name}`
      : ''
  }
  if (step === 4) {
    if (step4Remote.value) return workflowModeLabel('remote_connection')
    return step4Selection.value?.name
      ? `${workflowModeLabel('product')}: ${step4Selection.value.name}`
      : ''
  }
  return ''
}

function selectPlaceholder(step: StepNumber): string {
  if (step === 2) {
    if (step2Mode.value === 'product') return 'Товар (Касса)'
    if (step2Mode.value === 'client_equipment') return 'Оборудование клиента'
  }
  if (step === 3) {
    return 'Товар (ФН)'
  }
  if (step === 4) return 'Товар'
  return 'Выбор'
}

function validationErrors(step: StepNumber): string[] {
  if (step === 1) {
    return validateTaskFieldValuesAll(fields.value, fieldValues.value)
  }
  if (step === 2) {
    const errors: string[] = []
    if (!step2Mode.value) {
      errors.push('Выберите товар или оборудование клиента')
    }
    if (!step2Selection.value) {
      errors.push(
        step2Mode.value === 'client_equipment'
          ? 'Выберите оборудование клиента'
          : 'Выберите товар (Касса)',
      )
    }
    return errors
  }
  if (step === 3) {
    if (step3OwnFn.value) return []
    return step3Selection.value ? [] : ['Выберите товар (ФН)']
  }
  if (step4Remote.value) return []
  return step4Selection.value ? [] : ['Выберите товар (ЭЦП)']
}

function openStep(step: StepNumber): void {
  if (step > maxStep.value) return
  activeStep.value = step
}

function goBack(): void {
  if (activeStep.value > 1) {
    activeStep.value = (activeStep.value - 1) as StepNumber
    }
}

async function handleScannedCode(rawCode: string): Promise<void> {
  const code = rawCode.trim()
  if (!code) return
  try {
    const productPage = await productsApi.list({ search: code, limit: 5 })
    const product = productPage.items.find((item) => item.barcode === code)
    if (product) {
      if (!isCashRegisterProduct(product)) {
        message.error('Товар не относится к типу «Касса»')
        return
      }
      if (!products.value.some((item) => item.id === product.id)) {
        products.value = [...products.value, product]
      }
      if (step2Mode.value !== 'product') setStep2Mode('product')
      const entry = productCatalog.value.find((item) => item.id === product.id)
      if (entry) {
        setStep2Selection(entry.key)
      } else {
        step2Key.value = `product:${product.id}`
        step2Selection.value = {
          kind: 'product',
          id: product.id,
          name: product.name,
        }
      }
      return
    }
    if (props.clientId) {
      const page = await clientEquipmentApi.list({
        client_id: props.clientId,
        search: code,
        limit: 5,
      })
      const item = page.items.find(
        (entry) =>
          (entry.barcode === code || entry.equipment?.barcode === code) &&
          (equipmentCategoryId.value === null ||
            entry.equipment?.type_id === equipmentCategoryId.value),
      )
      if (item) {
        if (step2Mode.value !== 'client_equipment') {
          setStep2Mode('client_equipment')
        }
        step2EquipmentId.value = String(item.id)
        onStep2EquipmentSelected(item)
        return
      }
    }
    message.error('Товар или оборудование клиента не найдены')
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось обработать штрихкод'))
  }
}

function workflowStep(
  mode: string,
  selection: TaskWorkflowSelection | undefined,
): TaskWorkflowStep | undefined {
  if (!mode) return undefined
  return {
    mode,
    ...(selection ? { selection } : {}),
  }
}

function submitStep(): void {
  const currentErrors = validationErrors(activeStep.value)
  if (currentErrors.length) {
    showErrors(currentErrors)
    return
  }

  if (activeStep.value < 4) {
    const next = (activeStep.value + 1) as StepNumber
    if (next > maxStep.value) maxStep.value = next
    activeStep.value = next
    return
  }

  const stepErrors = ([1, 2, 3, 4] as StepNumber[]).map((step) => ({
    step,
    errors: validationErrors(step),
  }))
  const allErrors = stepErrors.flatMap((item) => item.errors)
  if (allErrors.length) {
    const firstInvalidStep = stepErrors.find((item) => item.errors.length)
    if (firstInvalidStep) activeStep.value = firstInvalidStep.step
    showErrors(allErrors)
    return
  }

  const workflow: CashRegisterWorkflow = {
    ...(workflowStep(
      step2Mode.value,
      step2Selection.value,
    )
      ? { step2: workflowStep(step2Mode.value, step2Selection.value) }
      : {}),
    ...(step3OwnFn.value
      ? { step3: { mode: 'own_fn' } }
      : step3Selection.value
        ? {
            step3: {
              mode: 'product',
              selection: step3Selection.value,
            },
          }
        : {}),
    ...(step4Remote.value
      ? { step4: { mode: 'remote_connection', remote: true } }
      : step4Selection.value
      ? {
          step4: {
            mode: 'product',
            selection: step4Selection.value,
          },
        }
      : {}),
  }
  const attributes = {
    ...fieldValues.value,
    workflow_steps: JSON.stringify(workflow),
  }
  const clientEquipmentIDs = [step2Selection.value]
    .filter((selection) => selection?.kind === 'client_equipment' && selection.id)
    .map((selection) => Number(selection?.id))
    .filter((id) => Number.isFinite(id) && id > 0)
  const clientEquipmentID = clientEquipmentIDs[0] ?? 0
  const payload: OrderTaskPayload = {
    task_type_id: props.taskType.id,
    equipment_ids: [...new Set(clientEquipmentIDs)],
    service_selections: [],
    product_selections: [],
    attributes,
  }
  const equipmentName = [2, 3, 4]
    .map((step) => stepSummary(step as StepNumber))
    .filter(Boolean)
    .join('; ')
  emit('saved', {
    tasks: [
      {
        payload,
        label: props.taskType.name,
        total: 0,
        equipmentName,
        equipmentId: clientEquipmentID,
        serviceNames: [],
        productNames: [],
      },
    ],
    total: 0,
  })
}

useBarcodeContext({
  id: 'task.cash-register-step2',
  priority: 200,
  isActive: () => activeStep.value === 2,
  handle: (code) => {
    void handleScannedCode(code)
    return true
  },
})
</script>

<template>
  <div class="space-y-3">
    <section
      v-for="step in steps"
      :key="step.number"
      class="overflow-hidden rounded-2xl border border-slate-200"
    >
      <button
        type="button"
        class="flex w-full items-center justify-between gap-3 px-4 py-3 text-left transition"
        :class="
          step.number > maxStep
            ? 'cursor-not-allowed bg-slate-50 text-slate-400'
            : 'bg-white hover:bg-slate-50'
        "
        :disabled="step.number > maxStep"
        @click="openStep(step.number)"
      >
        <span class="flex min-w-0 items-center gap-2.5">
          <span
            class="flex size-6 shrink-0 items-center justify-center rounded-full text-xs font-semibold"
            :class="
              activeStep === step.number
                ? 'bg-brand-600 text-white'
                : step.number <= maxStep
                  ? 'bg-brand-50 text-brand-700'
                  : 'bg-slate-100 text-slate-400'
            "
          >
            {{ step.number }}
          </span>
          <span class="min-w-0">
            <span class="block text-sm font-semibold text-slate-900">{{ step.title }}</span>
            <span
              v-if="activeStep !== step.number && stepSummary(step.number)"
              class="mt-0.5 block truncate text-xs text-slate-500"
            >
              {{ stepSummary(step.number) }}
            </span>
          </span>
        </span>
        <AppIcon
          :name="activeStep === step.number ? 'chevron-up' : 'chevron-down'"
          class="size-4 shrink-0 text-slate-400"
        />
      </button>

      <div v-if="activeStep === step.number" class="border-t border-slate-100 p-4">
        <template v-if="step.number === 1">
          <TaskFieldInputs v-model="fieldValues" :fields="fields" />
        </template>

        <template v-else-if="step.number === 2">
          <div class="flex flex-wrap gap-2">
            <AppButton
              v-for="option in step2Modes"
              :key="option.value"
              size="sm"
              :variant="step2Mode === option.value ? 'primary' : 'secondary'"
              :disabled="option.value === 'client_equipment' && !clientId"
              @click="setStep2Mode(option.value)"
            >
              {{ option.label }}
            </AppButton>
          </div>
          <div class="mt-4">
            <ClientEquipmentField
              v-if="step2Mode === 'client_equipment'"
              v-model="step2EquipmentId"
              :client-id="clientId"
              :equipment-type-id="equipmentCategoryId"
              :disabled="!clientId"
              require-client
              label="Оборудование клиента"
              create-label="Добавить оборудование"
              :list-height="220"
              @select="onStep2EquipmentSelected"
            />
            <template v-else>
              <AppSelect
                :model-value="step2Key"
                :label="selectPlaceholder(2)"
                :options="step2SelectOptions"
                :disabled="catalogsLoading || step2Options.length === 0"
                show-search
                option-filter-prop="label"
                :list-height="220"
                @update:model-value="setStep2Selection"
              />
              <p v-if="catalogsLoading" class="mt-2 text-sm text-slate-500">Загрузка…</p>
              <p v-else-if="step2Mode && step2Options.length === 0" class="mt-2 text-sm text-slate-500">
                Нет данных.
              </p>
            </template>
          </div>
        </template>

        <template v-else-if="step.number === 3">
          <AppCheckbox
            :model-value="step3OwnFn"
            label="У клиента свой ФН"
            @update:model-value="setStep3OwnFn"
          />
          <template v-if="!step3OwnFn">
            <div class="mt-4">
              <AppSelect
                :model-value="step3Key"
                :label="selectPlaceholder(3)"
                :options="step3SelectOptions"
                :disabled="catalogsLoading || step3Options.length === 0"
                show-search
                option-filter-prop="label"
                :list-height="220"
                @update:model-value="setStep3Selection"
              />
              <p v-if="catalogsLoading" class="mt-2 text-sm text-slate-500">Загрузка…</p>
              <p v-else-if="step3Options.length === 0" class="mt-2 text-sm text-slate-500">
                Нет данных.
              </p>
            </div>
          </template>
        </template>

        <template v-else>
          <AppCheckbox
            :model-value="step4Remote"
            label="Удалённое подключение"
            @update:model-value="setStep4Remote"
          />
          <div v-if="!step4Remote" class="mt-4">
            <AppSelect
              :model-value="step4Key"
              :label="selectPlaceholder(4)"
              :options="step4SelectOptions"
              :disabled="catalogsLoading || step4Options.length === 0"
              show-search
              option-filter-prop="label"
              :list-height="220"
              @update:model-value="setStep4Selection"
            />
            <p v-if="catalogsLoading" class="mt-2 text-sm text-slate-500">Загрузка…</p>
            <p v-else-if="step4Options.length === 0" class="mt-2 text-sm text-slate-500">
              Нет данных.
            </p>
          </div>
        </template>

        <div class="mt-4 flex flex-wrap justify-end gap-2 border-t border-slate-100 pt-4">
          <AppButton variant="secondary" @click="emit('cancel')">Отмена</AppButton>
          <AppButton v-if="step.number > 1" variant="secondary" @click="goBack">Назад</AppButton>
          <AppButton @click="submitStep">
            {{ step.number === 4 ? submitLabel || 'Создать задачу' : 'Далее' }}
          </AppButton>
        </div>
      </div>
    </section>
  </div>
</template>
