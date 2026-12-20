import qrcode from 'qrcode-generator'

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

export function qrCodeSvg(code: string): string {
  const qr = qrcode(0, 'M')
  qr.addData(code, 'Numeric')
  qr.make()

  const margin = 2
  const count = qr.getModuleCount()
  const size = count + margin * 2
  const parts: string[] = []
  for (let row = 0; row < count; row += 1) {
    for (let col = 0; col < count; col += 1) {
      if (qr.isDark(row, col)) {
        parts.push(`M${col + margin} ${row + margin}h1v1h-1z`)
      }
    }
  }
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${size} ${size}" width="${size * 4}" height="${size * 4}" shape-rendering="crispEdges"><rect width="${size}" height="${size}" fill="#fff"/><path d="${parts.join('')}" fill="#000"/></svg>`
}

export function printBarcodeLabel(code: string): boolean {
  if (!isValidEan13(code)) return false
  const win = window.open('', '_blank', 'width=420,height=320')
  if (!win) return false
  win.document.write(`<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<title>QR-код ${code}</title>
<style>
  @page { size: 58mm 40mm; margin: 2mm; }
  body { margin: 0; font-family: sans-serif; display: flex; align-items: center; justify-content: center; }
  .label { text-align: center; }
  .label svg { width: 36mm; height: 36mm; }
</style>
</head>
<body>
  <div class="label">
    ${qrCodeSvg(code)}
  </div>
  <script>window.onload = () => { window.print(); }<\/script>
</body>
</html>`)
  win.document.close()
  win.focus()
  return true
}
