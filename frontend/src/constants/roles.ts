import type { Role } from '@/types'

export const ROLE_LABELS: Record<Role, string> = {
  client: 'Клиент',
  manager: 'Менеджер',
  engineer: 'Инженер',
  admin: 'Администратор',
}

export const ROLE_DESCRIPTIONS: Record<Role, string> = {
  client: 'Создаёт заказы и следит за их статусом',
  manager: 'Ведёт заказы, каталог и команду',
  engineer: 'Выполняет задачи по своим компетенциям',
  admin: 'Управляет пользователями, ролями и доступами',
}

export const ROLE_OPTIONS: { value: Role; label: string }[] = (
  Object.keys(ROLE_LABELS) as Role[]
).map((role) => ({ value: role, label: ROLE_LABELS[role] }))

export function homeRouteName(role: Role | null | undefined): 'orders' | 'tasks' {
  return role === 'engineer' ? 'tasks' : 'orders'
}
