export function phoneDigits(value: string): string {
  return String(value ?? '').replace(/\D/g, '')
}

export function isPhoneComplete(value: string): boolean {
  return phoneDigits(value).length === 11
}

export function formatPhone(value: string): string {
  const source = phoneDigits(value)
  if (!source) return ''
  let digits = source
  if (digits.startsWith('8')) digits = `7${digits.slice(1)}`
  if (!digits.startsWith('7')) digits = `7${digits}`
  digits = digits.slice(0, 11)

  let result = '+7'
  if (digits.length > 1) result += ` (${digits.slice(1, 4)}`
  if (digits.length >= 4) result += ')'
  if (digits.length >= 5) result += ` ${digits.slice(4, 7)}`
  if (digits.length >= 8) result += `-${digits.slice(7, 9)}`
  if (digits.length >= 10) result += `-${digits.slice(9, 11)}`
  return result
}
