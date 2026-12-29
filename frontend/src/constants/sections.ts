import type { Role } from '@/types'

export type SectionKey =
  | 'orders'
  | 'tasks'
  | 'task_types'
  | 'catalog'
  | 'equipment'
  | 'equipment_exemplars'
  | 'warehouse'
  | 'equipment_types'
  | 'dictionaries'
  | 'products'
  | 'team'
  | 'users'

export interface SectionDefinition {
  key: SectionKey
  label: string
  path: string
}

export const SECTION_DEFINITIONS: SectionDefinition[] = [
  { key: 'orders', label: 'Заказы', path: '/orders' },
  { key: 'tasks', label: 'Задачи', path: '/tasks' },
  { key: 'task_types', label: 'Типы задач', path: '/task-types' },
  { key: 'catalog', label: 'Каталог', path: '/catalog' },
  { key: 'equipment', label: 'Оборудование', path: '/equipment' },
  { key: 'equipment_exemplars', label: 'Экземпляры', path: '/equipment-exemplars' },
  { key: 'warehouse', label: 'Склад', path: '/warehouse' },
  { key: 'equipment_types', label: 'Типы оборудования и товаров', path: '/equipment-types' },
  { key: 'dictionaries', label: 'Справочники', path: '/dictionaries' },
  { key: 'products', label: 'Товары', path: '/products' },
  { key: 'team', label: 'Команда', path: '/team' },
  { key: 'users', label: 'Пользователи', path: '/users' },
]

export const ROLE_SECTIONS: Record<Role, SectionKey[]> = {
  client: [],
  manager: [
    'orders',
    'tasks',
    'task_types',
    'equipment',
    'equipment_exemplars',
    'equipment_types',
    'dictionaries',
    'products',
  ],
  engineer: ['orders', 'tasks', 'equipment', 'equipment_exemplars'],
  admin: [
    'orders',
    'tasks',
    'task_types',
    'catalog',
    'equipment',
    'equipment_exemplars',
    'warehouse',
    'equipment_types',
    'dictionaries',
    'products',
    'team',
    'users',
  ],
}

export const MANDATORY_SECTION: SectionKey = 'tasks'

const sectionByKey = new Map(SECTION_DEFINITIONS.map((section) => [section.key, section]))

export function sectionsForRole(role: Role | null | undefined): SectionDefinition[] {
  if (!role) return []
  return (ROLE_SECTIONS[role] ?? []).map((key) => sectionByKey.get(key)).filter(
    (section): section is SectionDefinition => Boolean(section),
  )
}

export function normalizeSections(
  role: Role | null | undefined,
  sections?: string[] | null,
): SectionKey[] {
  if (!role || role === 'client') return []
  const allowed = ROLE_SECTIONS[role] ?? []
  const requested = new Set(sections ?? allowed)
  return allowed.filter((key) => key === MANDATORY_SECTION || requested.has(key))
}

export function sectionForPath(path: string): SectionKey | null {
  const ordered = [...SECTION_DEFINITIONS].sort((left, right) => right.path.length - left.path.length)
  for (const section of ordered) {
    if (path === section.path || path.startsWith(`${section.path}/`)) return section.key
  }
  return null
}

export function homeRoutePath(
  role: Role | null | undefined,
  sections?: string[] | null,
): string {
  if (!role) return '/login'
  if (role === 'client') return '/orders'
  const allowed = normalizeSections(role, sections)
  if (allowed.includes('tasks')) return '/tasks'
  const first = allowed[0]
  return first ? (sectionByKey.get(first)?.path ?? '/profile') : '/profile'
}
