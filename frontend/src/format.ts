const brl = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' })

export const money = (cents: number) => brl.format(cents / 100)

/**
 * Converte o que a pessoa digitou em centavos. Devolve NaN para entrada ambígua ou inválida,
 * para o formulário pedir correção em vez de gravar um valor errado (DEF-02).
 *
 * - vírgula é sempre decimal: "250,5" = R$ 250,50; "1,500" é ambíguo (NaN)
 * - ponto seguido de exatamente 3 dígitos é milhar: "1.500" = R$ 1.500,00
 * - com ponto e vírgula, o último separador é o decimal: "1.234,56" e "1,234.56"
 */
export function parseMoney(input: string): number {
  const s = input.replace(/^\s*R\$/i, '').replace(/\s+/g, '')
  if (s === '') return 0
  if (!/^\d[\d.,]*$/.test(s)) return NaN

  const comma = s.lastIndexOf(',')
  const dot = s.lastIndexOf('.')
  let decimalSep: ',' | '.' | null = null
  if (comma >= 0 && dot >= 0) decimalSep = comma > dot ? ',' : '.'
  else if (comma >= 0) decimalSep = ','
  else if (dot >= 0) {
    const groups = s.split('.')
    decimalSep = groups.length === 2 && groups[1].length !== 3 ? '.' : null
  }

  let intPart = s
  let decPart = ''
  if (decimalSep) {
    const i = s.lastIndexOf(decimalSep)
    intPart = s.slice(0, i)
    decPart = s.slice(i + 1)
    if (!/^\d{1,2}$/.test(decPart)) return NaN
  }
  const thousandSep = decimalSep === '.' ? ',' : '.'
  if (intPart.includes(thousandSep)) {
    const groups = intPart.split(thousandSep)
    if (!/^\d{1,3}$/.test(groups[0]) || groups.slice(1).some((g) => !/^\d{3}$/.test(g))) return NaN
    intPart = groups.join('')
  }
  if (!/^\d+$/.test(intPart)) return NaN
  return Number(intPart) * 100 + Number(decPart.padEnd(2, '0'))
}

/** Centavos -> texto editável no padrão brasileiro ("1.500,00"). */
export const centsToInput = (cents: number) =>
  cents ? new Intl.NumberFormat('pt-BR', { minimumFractionDigits: 2 }).format(cents / 100) : ''

/** Telefone guardado só com dígitos (DEF-07) -> "(85) 99812-3344". */
export function formatPhone(digits: string): string {
  let d = digits
  let prefix = ''
  if ((d.length === 12 || d.length === 13) && d.startsWith('55')) {
    prefix = '+55 '
    d = d.slice(2)
  }
  if (d.length === 11) return `${prefix}(${d.slice(0, 2)}) ${d.slice(2, 7)}-${d.slice(7)}`
  if (d.length === 10) return `${prefix}(${d.slice(0, 2)}) ${d.slice(2, 6)}-${d.slice(6)}`
  return digits
}

const dateTime = new Intl.DateTimeFormat('pt-BR', { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit' })
const dateOnly = new Intl.DateTimeFormat('pt-BR', { day: '2-digit', month: 'short' })

export const fmtDateTime = (iso: string) => dateTime.format(new Date(iso))
export const fmtDate = (iso: string) => dateOnly.format(new Date(iso))

export function timeAgo(iso: string): string {
  const diff = (Date.now() - new Date(iso).getTime()) / 1000
  if (diff < 60) return 'agora'
  if (diff < 3600) return `há ${Math.floor(diff / 60)} min`
  if (diff < 86400) return `há ${Math.floor(diff / 3600)} h`
  const d = Math.floor(diff / 86400)
  return d === 1 ? 'ontem' : `há ${d} dias`
}

export const pad = (n: number) => String(n).padStart(4, '0')
