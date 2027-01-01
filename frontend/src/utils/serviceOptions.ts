import type { SelectedOption, Service, ServiceOption } from '@/types'

export function optionsToValues(options: SelectedOption[] = []): Record<string, string> {
  return Object.fromEntries(options.map((option) => [option.key, option.value]))
}

export function serviceOptionSummary(options: SelectedOption[] = []): string {
  return options
    .map((option) => `${option.label}: ${option.value_label ?? option.value}`)
    .join(' · ')
}

export function serviceOptionErrors(
  service: Service,
  values: Record<string, string>,
): string[] {
  const errors: string[] = []
  for (const option of service.options) {
    const raw = (values[option.key] ?? '').trim()
    if (!raw) {
      if (option.required) errors.push(`Заполните поле «${option.label}»`)
      continue
    }
    validateOptionValue(option, raw, errors)
  }
  return errors
}

function validateOptionValue(option: ServiceOption, raw: string, errors: string[]): void {
  switch (option.type) {
    case 'select':
      if (!(option.choices ?? []).some((choice) => choice.value === raw)) {
        errors.push(`Недопустимое значение поля «${option.label}»`)
      }
      break
    case 'boolean':
      if (raw !== 'true' && raw !== 'false') {
        errors.push(`Поле «${option.label}» должно быть «Да» или «Нет»`)
      }
      break
    case 'number':
      if (!Number.isFinite(Number(raw.replace(',', '.')))) {
        errors.push(`Поле «${option.label}» должно быть числом`)
      }
      break
    case 'quantity': {
      const value = Number(raw.replace(',', '.'))
      if (!Number.isFinite(value)) {
        errors.push(`Поле «${option.label}» должно быть числом`)
        break
      }
      if (option.min != null && value < option.min) {
        errors.push(`Поле «${option.label}» не может быть меньше ${option.min}`)
      }
      if (option.max != null && value > option.max) {
        errors.push(`Поле «${option.label}» не может быть больше ${option.max}`)
      }
      break
    }
  }
}

export function servicePriceWithOptions(
  service: Service,
  values: Record<string, string>,
): number {
  let price = service.base_price
  let quantityMultiplier = 1
  for (const option of service.options) {
    const raw = (values[option.key] ?? '').trim()
    if (!raw) continue
    if (option.type === 'select') {
      const choice = option.choices?.find((item) => item.value === raw)
      price += choice?.price_delta ?? 0
    } else if (option.type === 'quantity') {
      const value = Number(raw.replace(',', '.'))
      if (Number.isFinite(value)) quantityMultiplier *= value
    }
  }
  return Math.round(price * quantityMultiplier * 100) / 100
}
