export type Status =
  | 'recebido'
  | 'em_analise'
  | 'aguardando_aprovacao'
  | 'em_reparo'
  | 'pronto'
  | 'entregue'
  | 'cancelado'

export const STATUS_LABEL: Record<Status, string> = {
  recebido: 'Recebido',
  em_analise: 'Em análise',
  aguardando_aprovacao: 'Aguardando aprovação',
  em_reparo: 'Em reparo',
  pronto: 'Pronto para retirada',
  entregue: 'Entregue',
  cancelado: 'Cancelado',
}

export const STATUS_ORDER: Status[] = [
  'recebido', 'em_analise', 'aguardando_aprovacao', 'em_reparo', 'pronto', 'entregue', 'cancelado',
]

export interface User {
  id: string
  org_id: string
  org_name: string
  name: string
  email: string
  is_demo: boolean
}

export interface Customer {
  id: string
  name: string
  phone: string
  email: string
}

export interface OrderEvent {
  kind: 'status' | 'price_change'
  status: Status
  status_label: string
  note: string
  author_name?: string
  created_at: string
}

export interface Order {
  id: string
  number: number
  customer: Customer
  device: string
  reported_issue: string
  diagnosis: string
  status: Status
  status_label: string
  next_statuses: Status[]
  price_cents: number
  tracking_code: string
  created_at: string
  updated_at: string
  events?: OrderEvent[]
}

export interface PublicOrder {
  shop_name: string
  number: number
  device: string
  status: Status
  status_label: string
  price_cents: number
  created_at: string
  updated_at: string
  events: OrderEvent[]
}

export interface Stats {
  by_status: Record<Status, number>
  open: number
  ready_for_pickup: number
  delivered_last_30d: number
  revenue_last_30d_cents: number
}

export interface OrderPage {
  items: Order[]
  next_cursor: string
}

export interface AuthResponse {
  token: string
  user: User
}

export class ApiError extends Error {
  status: number
  code: string
  fields: Record<string, string>
  constructor(status: number, code: string, message: string, fields: Record<string, string> = {}) {
    super(message)
    this.status = status
    this.code = code
    this.fields = fields
  }
}

const TOKEN_KEY = 'osonline.token'

export const tokenStore = {
  get: () => {
    try { return localStorage.getItem(TOKEN_KEY) } catch { return null }
  },
  set: (t: string | null) => {
    try {
      if (t) localStorage.setItem(TOKEN_KEY, t)
      else localStorage.removeItem(TOKEN_KEY)
    } catch { /* navegação privada: sessão fica só em memória */ }
  },
}

let onUnauthorized: () => void = () => {}
export function setUnauthorizedHandler(fn: () => void) {
  onUnauthorized = fn
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  const token = tokenStore.get()
  if (token) headers.Authorization = `Bearer ${token}`

  let res: Response
  try {
    res = await fetch(path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body) })
  } catch {
    throw new ApiError(0, 'network', 'Sem conexão com o servidor. Se for o primeiro acesso, ele pode levar ~30s para acordar.')
  }
  const data = await res.json().catch(() => null)
  if (!res.ok) {
    const e = data?.error ?? {}
    if (res.status === 401 && token) onUnauthorized()
    throw new ApiError(res.status, e.code ?? 'unknown', e.message ?? 'Erro inesperado.', e.fields ?? {})
  }
  return data as T
}

export const api = {
  register: (b: { org_name: string; name: string; email: string; password: string }) =>
    request<AuthResponse>('POST', '/api/auth/register', b),
  login: (email: string, password: string) =>
    request<AuthResponse>('POST', '/api/auth/login', { email, password }),
  demo: () => request<AuthResponse>('POST', '/api/demo'),
  me: () => request<User>('GET', '/api/me'),
  deleteAccount: (password: string, confirm_org_name: string) =>
    request<null>('DELETE', '/api/account', { password, confirm_org_name }),
  stats: () => request<Stats>('GET', '/api/stats'),
  orders: (params: { status?: string; q?: string; open?: boolean; cursor?: string }) => {
    const qs = new URLSearchParams()
    if (params.status) qs.set('status', params.status)
    if (params.q) qs.set('q', params.q)
    if (params.open) qs.set('open', 'true')
    if (params.cursor) qs.set('cursor', params.cursor)
    return request<OrderPage>('GET', `/api/orders?${qs}`)
  },
  order: (id: string) => request<Order>('GET', `/api/orders/${id}`),
  createOrder: (b: {
    customer_id?: string
    customer?: { name: string; phone: string; email: string }
    device: string
    reported_issue: string
    price_cents: number
  }) => request<Order>('POST', '/api/orders', b),
  updateOrder: (id: string, b: { diagnosis?: string; price_cents?: number }) =>
    request<Order>('PATCH', `/api/orders/${id}`, b),
  changeStatus: (id: string, status: Status, note: string) =>
    request<Order>('POST', `/api/orders/${id}/status`, { status, note }),
  customers: (q: string) => request<Customer[]>('GET', `/api/customers?q=${encodeURIComponent(q)}`),
  track: (code: string) => request<PublicOrder>('GET', `/api/public/orders/${encodeURIComponent(code)}`),
}
