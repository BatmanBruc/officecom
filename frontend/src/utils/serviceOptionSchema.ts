import type {
  ServiceOption,
  ServiceOptionChoice,
  ServiceOptionType,
} from '@/types'

export const SERVICE_OPTION_TYPE_OPTIONS: {
  value: ServiceOptionType
  label: string
}[] = [
  { value: 'select', label: 'Список' },
  { value: 'text', label: 'Текст' },
  { value: 'number', label: 'Число' },
  { value: 'boolean', label: 'Да/Нет' },
  { value: 'quantity', label: 'Количество' },
]

export interface ServiceOptionChoiceDraft {
  id: string
  value: string
  label: string
  price_delta: string
}

export interface ServiceOptionDraft {
  id: string
  key: string
  label: string
  type: ServiceOptionType
  required: boolean
  placeholder: string
  choices: ServiceOptionChoiceDraft[]
  unit: string
  min: string
  max: string
  step: string
}

let nextDraftId = 0

function newDraftId(): string {
  nextDraftId += 1
  return `service-option-${nextDraftId}`
}

export function emptyServiceOptionDraft(): ServiceOptionDraft {
  return {
    id: newDraftId(),
    key: '',
    label: '',
    type: 'text',
    required: false,
    placeholder: '',
    choices: [],
    unit: '',
    min: '',
    max: '',
    step: '',
  }
}

export function emptyServiceOptionChoiceDraft(): ServiceOptionChoiceDraft {
  return {
    id: newDraftId(),
    value: '',
    label: '',
    price_delta: '',
  }
}

export function toServiceOptionDrafts(options: ServiceOption[] = []): ServiceOptionDraft[] {
  return options.map((option) => ({
    id: newDraftId(),
    key: option.key,
    label: option.label,
    type: option.type,
    required: option.required,
    placeholder: option.placeholder ?? '',
    choices: (option.choices ?? []).map((choice) => ({
      id: newDraftId(),
      value: choice.value,
      label: choice.label,
      price_delta: choice.price_delta != null ? String(choice.price_delta) : '',
    })),
    unit: option.unit ?? '',
    min: option.min != null ? String(option.min) : '',
    max: option.max != null ? String(option.max) : '',
    step: option.step != null ? String(option.step) : '',
  }))
}

function parseNumber(raw: string): { value?: number; invalid: boolean } {
  const trimmed = raw.trim()
  if (!trimmed) return { invalid: false }
  const value = Number(trimmed.replace(',', '.'))
  if (!Number.isFinite(value)) return { invalid: true }
  return { value, invalid: false }
}

export function buildServiceOptions(drafts: ServiceOptionDraft[]): {
  options: ServiceOption[]
  errors: string[]
} {
  const options: ServiceOption[] = []
  const errors: string[] = []
  const keys = new Set<string>()

  drafts.forEach((draft, index) => {
    const key = draft.key.trim()
    const label = draft.label.trim()
    const name = label || key || `Параметр ${index + 1}`

    if (!key) errors.push(`«${name}»: заполните ключ`)
    else if (keys.has(key)) errors.push(`«${name}»: ключ «${key}» уже используется`)
    else keys.add(key)
    if (!label) errors.push(`«${name}»: заполните название`)

    const option: ServiceOption = {
      key,
      label,
      type: draft.type,
      required: draft.required,
    }
    const placeholder = draft.placeholder.trim()
    if (placeholder) option.placeholder = placeholder

    if (draft.type === 'select') {
      const choices: ServiceOptionChoice[] = []
      const values = new Set<string>()
      draft.choices.forEach((choice, choiceIndex) => {
        const value = choice.value.trim()
        const choiceLabel = choice.label.trim()
        if (!value) errors.push(`«${name}»: у варианта ${choiceIndex + 1} не заполнено значение`)
        else if (values.has(value)) errors.push(`«${name}»: значение «${value}» уже используется`)
        else values.add(value)
        if (!choiceLabel) errors.push(`«${name}»: у варианта ${choiceIndex + 1} не заполнено название`)

        const priceDelta = parseNumber(choice.price_delta)
        if (priceDelta.invalid) {
          errors.push(`«${name}»: у варианта ${choiceIndex + 1} некорректная надбавка`)
        }
        const item: ServiceOptionChoice = { value, label: choiceLabel }
        if (priceDelta.value) item.price_delta = priceDelta.value
        choices.push(item)
      })
      if (draft.choices.length === 0) errors.push(`«${name}»: добавьте хотя бы один вариант`)
      option.choices = choices
    } else if (draft.type === 'quantity') {
      const unit = draft.unit.trim()
      if (!unit) errors.push(`«${name}»: укажите единицу измерения`)
      option.unit = unit

      const min = parseNumber(draft.min)
      if (min.invalid) errors.push(`«${name}»: некорректный минимум`)
      else if (min.value != null) {
        if (min.value < 0) errors.push(`«${name}»: минимум не может быть отрицательным`)
        else option.min = min.value
      }

      const max = parseNumber(draft.max)
      if (max.invalid) errors.push(`«${name}»: некорректный максимум`)
      else if (max.value != null) {
        if (max.value < 0) errors.push(`«${name}»: максимум не может быть отрицательным`)
        else option.max = max.value
      }
      if (min.value != null && max.value != null && max.value < min.value) {
        errors.push(`«${name}»: максимум не может быть меньше минимума`)
      }

      const step = parseNumber(draft.step)
      if (step.invalid) errors.push(`«${name}»: некорректный шаг`)
      else if (step.value != null) {
        if (step.value <= 0) errors.push(`«${name}»: шаг должен быть положительным`)
        else option.step = step.value
      }
    }

    options.push(option)
  })

  return { options, errors }
}
