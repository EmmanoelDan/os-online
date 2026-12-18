import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { api, ApiError, STATUS_LABEL, STATUS_ORDER, type Order, type Stats, type Status } from '../api'
import { Alert, Spinner, StatusBadge } from '../components/ui'
import { money, pad, timeAgo } from '../format'

export function Dashboard() {
  const [params, setParams] = useSearchParams()
  const status = (params.get('status') ?? '') as Status | ''
  const [q, setQ] = useState(params.get('q') ?? '')
  const [orders, setOrders] = useState<Order[] | null>(null)
  const [cursor, setCursor] = useState('')
  const [loadingMore, setLoadingMore] = useState(false)
  const [stats, setStats] = useState<Stats | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    api.stats().then(setStats).catch(() => {})
  }, [])

  // Busca com debounce para não disparar uma requisição por tecla.
  const open = !status && params.get('todas') !== '1'

  useEffect(() => {
    const t = setTimeout(() => {
      api.orders({ status, q, open })
        .then((p) => { setOrders(p.items); setCursor(p.next_cursor); setError('') })
        .catch((e) => setError(e instanceof ApiError ? e.message : 'Erro ao carregar ordens.'))
    }, q ? 250 : 0)
    return () => clearTimeout(t)
  }, [status, q, open])

  async function loadMore() {
    setLoadingMore(true)
    try {
      const p = await api.orders({ status, q, open, cursor })
      setOrders((prev) => [...(prev ?? []), ...p.items])
      setCursor(p.next_cursor)
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'Erro ao carregar mais ordens.')
    } finally {
      setLoadingMore(false)
    }
  }

  function setFilter(next: Record<string, string>) {
    const p = new URLSearchParams()
    for (const [k, v] of Object.entries(next)) if (v) p.set(k, v)
    if (q) p.set('q', q)
    setParams(p)
  }

  const showingAll = params.get('todas') === '1'

  return (
    <>
      <div className="page-head">
        <div>
          <h1>Painel</h1>
          <p className="muted">O que precisa da sua atenção hoje.</p>
        </div>
        <Link to="/ordens/nova" className="btn btn-primary">+ Nova ordem de serviço</Link>
      </div>

      <section className="stats">
        <Stat label="Em aberto" value={stats?.open} />
        <Stat label="Aguardando aprovação" value={stats?.by_status.aguardando_aprovacao} tone="warn"
          onClick={() => setFilter({ status: 'aguardando_aprovacao' })} />
        <Stat label="Prontas para retirada" value={stats?.ready_for_pickup} tone="ok"
          onClick={() => setFilter({ status: 'pronto' })} />
        <Stat label="Faturado (30 dias)" value={stats ? money(stats.revenue_last_30d_cents) : undefined}
          sub={stats ? `${stats.delivered_last_30d} entregues` : undefined} />
      </section>

      <section className="card list-card">
        <div className="filters">
          <input className="search" type="search" placeholder="Buscar cliente, aparelho, nº ou código…"
            value={q} onChange={(e) => setQ(e.target.value)} aria-label="Buscar ordens" />
          <div className="chips" role="tablist" aria-label="Filtrar por status">
            <button role="tab" aria-selected={!status && !showingAll} className="chip" onClick={() => setFilter({})}>Em aberto</button>
            {STATUS_ORDER.map((s) => (
              <button key={s} role="tab" aria-selected={status === s} className="chip" onClick={() => setFilter({ status: s })}>
                {STATUS_LABEL[s]}
                {stats && stats.by_status[s] > 0 && <span className="chip-count">{stats.by_status[s]}</span>}
              </button>
            ))}
            <button role="tab" aria-selected={showingAll && !status} className="chip" onClick={() => setFilter({ todas: '1' })}>Todas</button>
          </div>
        </div>

        <Alert>{error}</Alert>
        {!orders && !error && <Spinner />}
        {orders && orders.length === 0 && (
          <div className="empty">
            <p>Nenhuma ordem por aqui.</p>
            <Link to="/ordens/nova" className="btn btn-primary btn-sm">Abrir a primeira</Link>
          </div>
        )}
        {orders && orders.length > 0 && (
          <div className="table-wrap">
            <table className="orders">
              <thead>
                <tr><th>Nº</th><th>Cliente</th><th>Aparelho</th><th>Status</th><th className="num">Valor</th><th>Atualizada</th></tr>
              </thead>
              <tbody>
                {orders.map((o) => (
                  <tr key={o.id}>
                    <td className="mono"><Link to={`/ordens/${o.id}`} className="row-link">#{pad(o.number)}</Link></td>
                    <td>{o.customer.name}</td>
                    <td className="device">{o.device}</td>
                    <td><StatusBadge status={o.status} /></td>
                    <td className="num">{o.price_cents ? money(o.price_cents) : '—'}</td>
                    <td className="muted">{timeAgo(o.updated_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        {orders && orders.length > 0 && (
          <div className="list-footer">
            <span className="muted">{orders.length} {orders.length === 1 ? 'ordem' : 'ordens'}{cursor ? ' até agora' : ''}</span>
            {cursor && (
              <button className="btn btn-ghost btn-sm" onClick={loadMore} disabled={loadingMore}>
                {loadingMore ? 'Carregando…' : 'Carregar mais'}
              </button>
            )}
          </div>
        )}
      </section>
    </>
  )
}

function Stat({ label, value, sub, tone, onClick }: {
  label: string; value?: number | string; sub?: string; tone?: 'warn' | 'ok'; onClick?: () => void
}) {
  const body = (
    <>
      <span className="stat-label">{label}</span>
      <span className="stat-value">{value ?? '…'}</span>
      {sub && <span className="stat-sub">{sub}</span>}
    </>
  )
  return onClick
    ? <button className={`stat stat-${tone ?? 'plain'} stat-click`} onClick={onClick}>{body}</button>
    : <div className={`stat stat-${tone ?? 'plain'}`}>{body}</div>
}
