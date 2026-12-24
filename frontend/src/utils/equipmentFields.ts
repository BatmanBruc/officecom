import type { EquipmentFieldScope, EquipmentTypeField } from '@/types'

export const equipmentFieldScopeOptions: { value: EquipmentFieldScope; label: string }[] = [
  { value: 'both', label: 'Оборудование и товары' },
  { value: 'equipment', label: 'Оборудование' },
  { value: 'product', label: 'Товар' },
]

export function fieldScope(field: EquipmentTypeField): EquipmentFieldScope {
  return field.scope ?? 'both'
}

export function fieldAppliesTo(
  field: EquipmentTypeField,
  target: 'equipment' | 'product',
): boolean {
  const scope = fieldScope(field)
  return scope === 'both' || scope === target
}

export function fieldScopeAllowsParent(
  parentScope: EquipmentFieldScope,
  childScope: EquipmentFieldScope,
): boolean {
  return parentScope === 'both' || parentScope === childScope
}
