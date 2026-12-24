import type { TaskTypeField, TaskTypeFieldOption } from '@/types'
import { isPhoneComplete } from '@/utils/phone'

export function activeTaskFields(fields: TaskTypeField[] | undefined): TaskTypeField[] {
  return [...(fields ?? [])]
    .filter((field) => field.is_active)
    .sort((left, right) => left.sort_order - right.sort_order)
}

export function activeTaskFieldOptions(field: TaskTypeField): TaskTypeFieldOption[] {
  return [...(field.options ?? [])]
    .filter((option) => option.is_active)
    .sort((left, right) => left.sort_order - right.sort_order)
}

export function initTaskFieldValues(
  fields: TaskTypeField[] | undefined,
  attributes: Record<string, unknown> | undefined,
): Record<string, unknown> {
  const values: Record<string, unknown> = {}
  for (const field of activeTaskFields(fields)) {
    const raw = attributes?.[field.field_key]
    if (field.data_type === 'bool') {
      values[field.field_key] = Boolean(raw)
    } else if (raw === undefined || raw === null) {
      values[field.field_key] = ''
    } else {
      values[field.field_key] = String(raw)
    }
  }
  return values
}

export function validateTaskFieldValuesAll(
  fields: TaskTypeField[] | undefined,
  values: Record<string, unknown>,
): string[] {
  const errors: string[] = []
  for (const field of activeTaskFields(fields)) {
    const value = values[field.field_key]
    if (field.data_type === 'bool') {
      if (field.required && value !== true) {
        errors.push(`Отметьте поле «${field.label}»`)
      }
      continue
    }
    const text = String(value ?? '').trim()
    if (field.required && !text) {
      errors.push(
        field.data_type === 'select'
          ? `Выберите значение поля «${field.label}»`
          : `Заполните поле «${field.label}»`,
      )
    }
    if (!text) continue
    if (field.data_type === 'phone' && !isPhoneComplete(text)) {
      errors.push(`Поле «${field.label}» должно содержать 11 цифр в формате +7`)
    }
    if (
      field.data_type === 'select' &&
      !activeTaskFieldOptions(field).some((option) => option.value === text)
    ) {
      errors.push(`Недопустимое значение поля «${field.label}»`)
    }
    if (field.data_type === 'number' && !Number.isFinite(Number(text))) {
      errors.push(`Поле «${field.label}» должно быть числом`)
    }
    if (field.data_type === 'date' && !/^\d{4}-\d{2}-\d{2}$/.test(text)) {
      errors.push(`Поле «${field.label}» должно быть датой`)
    }
  }
  return errors
}

export function validateTaskFieldValues(
  fields: TaskTypeField[] | undefined,
  values: Record<string, unknown>,
): string {
  return validateTaskFieldValuesAll(fields, values)[0] ?? ''
}

export function taskFieldDisplayValue(field: TaskTypeField, value: unknown): string {
  if (field.data_type === 'bool') {
    if (value === undefined || value === null) return '—'
    return value ? 'Да' : 'Нет'
  }
  const text = String(value ?? '').trim()
  if (!text) return '—'
  if (field.data_type === 'select') {
    const option = (field.options ?? []).find((item) => item.value === text)
    return option?.label || text
  }
  return text
}

export interface TaskWorkflowSelection {
  kind: string
  id?: string
  name?: string
}

export interface TaskWorkflowStep {
  mode: string
  selection?: TaskWorkflowSelection
  remote?: boolean
}

export interface CashRegisterWorkflow {
  step2?: TaskWorkflowStep
  step3?: TaskWorkflowStep
  step4?: TaskWorkflowStep
}

const workflowModeLabels: Record<string, string> = {
  cash: 'Касса',
  product: 'Товар',
  client_equipment: 'Оборудование клиента',
  fn: 'ФН',
  own_fn: 'Свой ФН',
  eds: 'ЭЦП',
  remote_connection: 'Удалённое подключение',
}

export function workflowModeLabel(mode: string): string {
  return workflowModeLabels[mode] || mode
}

export function workflowStepText(step: TaskWorkflowStep | undefined): string {
  if (!step?.mode) return '—'
  const label = workflowModeLabel(step.mode)
  const name = step.selection?.name?.trim()
  const parts: string[] = []
  if (name) {
    parts.push(`${label}: ${name}`)
  } else if (!step.remote) {
    parts.push(label)
  }
  if (step.remote) parts.push(workflowModeLabel('remote_connection'))
  return parts.join(' · ') || label
}

export function parseCashRegisterWorkflow(raw: unknown): CashRegisterWorkflow {
  if (typeof raw !== 'string' || !raw.trim()) return {}
  try {
    const parsed = JSON.parse(raw) as CashRegisterWorkflow
    if (!parsed || typeof parsed !== 'object') return {}
    return parsed
  } catch {
    return {}
  }
}

export function cashRegisterWorkflowRows(raw: unknown): { label: string; value: string }[] {
  const workflow = parseCashRegisterWorkflow(raw)
  if (!workflow.step2 && !workflow.step3 && !workflow.step4) return []
  return [
    { label: 'Товар / оборудование клиента', value: workflowStepText(workflow.step2) },
    { label: 'ФН', value: workflowStepText(workflow.step3) },
    { label: 'ЭЦП / удалённое подключение', value: workflowStepText(workflow.step4) },
  ]
}
