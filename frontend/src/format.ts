const brl = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' })

export const money = (cents: number) => brl.format(cents / 100)

/** "1.234,56" ou "1234.5" -> centavos */
export function parseMoney(input: string): number {
  const clean = input.replace(/[^\d,.-]/g, '')
  if (!clean) return 0
  const normalized = clean.includes(',') ? clean.replace(/\./g, '').replace(',', '.') : clean
  const n = Number(normalized)
  return Number.isFinite(n) ? Math.round(n * 100) : NaN
}

export const centsToInput = (cents: number) =>
  cents ? (cents / 100).toFixed(2).replace('.', ',') : ''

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
