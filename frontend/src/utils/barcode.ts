const L_PATTERNS = [
  '0001101',
  '0011001',
  '0010011',
  '0111101',
  '0100011',
  '0110001',
  '0101111',
  '0111011',
  '0110111',
  '0001011',
]
const G_PATTERNS = [
  '0100111',
  '0110011',
  '0011011',
  '0100001',
  '0011101',
  '0111001',
  '0000101',
  '0010001',
  '0001001',
  '0010111',
]
const R_PATTERNS = [
  '1110010',
  '1100110',
  '1101100',
  '1000010',
  '1011100',
  '1001110',
  '1010000',
  '1000100',
  '1001000',
  '1110100',
]
const PARITY = ['LLLLLL', 'LLGLGG', 'LLGGLG', 'LLGGGL', 'LGLLGG', 'LGGLLG', 'LGGGLL', 'LGLGLG', 'LGLGGL', 'LGGLGL']

function ean13CheckDigit(base: string): number {
  let sum = 0
  for (let index = 0; index < base.length; index += 1) {
    const digit = Number(base[index])
    sum += index % 2 === 0 ? digit : digit * 3
  }
  return (10 - (sum % 10)) % 10
}

export function isValidEan13(raw: string): boolean {
  const code = raw.trim()
  if (!/^\d{13}$/.test(code)) return false
  return Number(code[12]) === ean13CheckDigit(code.slice(0, 12))
}

function ean13Bits(code: string): string {
  const left = code.slice(1, 7)
  const right = code.slice(7, 13)
  const parity = PARITY[Number(code[0])] ?? 'LLLLLL'
  let bits = '101'
  for (let index = 0; index < 6; index += 1) {
    const digit = Number(left[index])
    bits += parity[index] === 'G' ? G_PATTERNS[digit] : L_PATTERNS[digit]
  }
  bits += '01010'
  for (const char of right) {
    bits += R_PATTERNS[Number(char)]
  }
  bits += '101'
  return bits
}

export function ean13Svg(code: string): string {
  const bits = ean13Bits(code)
  let x = 10
  let bars = ''
  for (let index = 0; index < bits.length; index += 1) {
    if (bits[index] !== '1') {
      x += 2
      continue
    }
    let end = index
    while (end + 1 < bits.length && bits[end + 1] === '1') end += 1
    const width = (end - index + 1) * 2
    bars += `<rect x="${x}" y="8" width="${width}" height="52" fill="#000"/>`
    x += width
    index = end
  }
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 210 78" width="210" height="78">${bars}<text x="105" y="72" text-anchor="middle" font-family="monospace" font-size="11">${code}</text></svg>`
}

function escapeHtml(value: string): string {
  return value
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;')
}

export function printBarcodeLabel(code: string, name = ''): boolean {
  if (!isValidEan13(code)) return false
  const win = window.open('', '_blank', 'width=420,height=320')
  if (!win) return false
  win.document.write(`<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<title>Штрихкод ${code}</title>
<style>
  @page { size: 58mm 40mm; margin: 2mm; }
  body { margin: 0; font-family: sans-serif; display: flex; align-items: center; justify-content: center; }
  .label { text-align: center; }
  .name { margin-top: 2mm; font-size: 9px; }
  svg { max-width: 54mm; height: auto; }
</style>
</head>
<body>
  <div class="label">
    ${ean13Svg(code)}
    ${name ? `<div class="name">${escapeHtml(name)}</div>` : ''}
  </div>
  <script>window.onload = () => { window.print(); }<\/script>
</body>
</html>`)
  win.document.close()
  win.focus()
  return true
}
