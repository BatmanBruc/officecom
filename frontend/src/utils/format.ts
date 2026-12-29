/** Форматирует сумму в рублях. */
export function formatPrice(rubles: number, currency = 'RUB'): string {
  const value = rubles
  return new Intl.NumberFormat('ru-RU', {
    style: 'currency',
    currency,
    maximumFractionDigits: Number.isInteger(value) ? 0 : 2,
  }).format(value)
}

/** Форматирует ISO-дату как «дд.мм.гггг, чч:мм». */
export function formatDateTime(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'

  return new Intl.DateTimeFormat('ru-RU', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  }).format(date)
}

/** Форматирует ISO-дату как «дд.мм.гггг». */
export function formatDate(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'

  return new Intl.DateTimeFormat('ru-RU', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  }).format(date)
}

/** Преобразует ISO-дату в значение для поля type="date". */
export function toDateInput(value?: string | null): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return date.toISOString().slice(0, 10)
}

/** Короткий идентификатор для карточек и заголовков. */
export function shortId(id: string): string {
  return id.slice(0, 8).toUpperCase()
}

/** Склонение существительных: plural(5, 'заказ', 'заказа', 'заказов'). */
export function plural(count: number, one: string, few: string, many: string): string {
  const mod10 = count % 10
  const mod100 = count % 100
  if (mod10 === 1 && mod100 !== 11) return one
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 10 || mod100 >= 20)) return few
  return many
}

export interface PersonName {
  client_type?: string
  organization_name?: string
  last_name?: string
  first_name?: string
  middle_name?: string
}

/** Собирает ФИО из отдельных полей. */
export function formatPersonName(person?: PersonName | null): string {
  if (!person) return ''
  if (person.client_type === 'organization' && person.organization_name?.trim()) {
    return person.organization_name.trim()
  }
  return [person.last_name, person.first_name, person.middle_name]
    .map((part) => part?.trim() ?? '')
    .filter(Boolean)
    .join(' ')
}

/** Инициалы для аватара: фамилия + имя. */
export function personInitials(person?: PersonName | null): string {
  if (!person) return 'OC'
  if (person.client_type === 'organization' && person.organization_name?.trim()) {
    const words = person.organization_name.trim().split(/\s+/).filter(Boolean)
    return words
      .slice(0, 2)
      .map((word) => word[0]?.toUpperCase() ?? '')
      .join('') || 'OC'
  }
  const parts = [person.last_name, person.first_name]
    .map((part) => part?.trim() ?? '')
    .filter(Boolean)
  if (parts.length === 0) return 'OC'
  return parts
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? '')
    .join('')
}
