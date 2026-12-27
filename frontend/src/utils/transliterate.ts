const russianToLatin: Record<string, string> = {
  а: 'a',
  б: 'b',
  в: 'v',
  г: 'g',
  д: 'd',
  е: 'e',
  ё: 'e',
  ж: 'zh',
  з: 'z',
  и: 'i',
  й: 'y',
  к: 'k',
  л: 'l',
  м: 'm',
  н: 'n',
  о: 'o',
  п: 'p',
  р: 'r',
  с: 's',
  т: 't',
  у: 'u',
  ф: 'f',
  х: 'h',
  ц: 'ts',
  ч: 'ch',
  ш: 'sh',
  щ: 'sch',
  ъ: '',
  ы: 'y',
  ь: '',
  э: 'e',
  ю: 'yu',
  я: 'ya',
}

function transliterateBase(value: string): string {
  let result = value
    .toLowerCase()
    .trim()
    .split('')
    .map((char) => russianToLatin[char] ?? char)
    .join('')
  result = result
    .replace(/[^a-z0-9]+/g, '_')
    .replace(/^_+|_+$/g, '')
  return result
}

export function transliterateToCode(value: string): string {
  return transliterateBase(value)
}

export function transliterateToSlug(value: string): string {
  return transliterateBase(value).replace(/_/g, '-')
}

export function transliterateToFieldKey(value: string): string {
  let result = transliterateBase(value)
  if (!result) return ''
  if (!/^[a-z]/.test(result)) result = `field_${result}`
  return result
}
