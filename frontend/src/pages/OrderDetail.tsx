import { useEffect, useState } from 'react'
import { Link, useLocation, useParams } from 'react-router-dom'
import { api, ApiError, STATUS_LABEL, type Order, type Status } from '../api'
import { Alert, Field, Spinner, StatusBadge, TextArea } from '../components/ui'
import { Timeline } from '../components/Timeline'
import { centsToInput, fmtDateTime, formatPhone, money, pad, parseMoney } from '../format'

const ACTION_LABEL: Partial<Record<Status, string>> = {
  em_analise: 'Iniciar análise',
  aguardando_aprovacao: 'Enviar orçamento',
  em_reparo: 'Iniciar reparo',
  pronto: 'Marcar como pronto',
  entregue: 'Registrar entrega',
  cancelado: 'Cancelar',
}

export function OrderDetail() {
  const { id = '' } = useParams()
  const location = useLocation()
  const [order, setOrder] = useState<Order | null>(null)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState(location.state?.created ? 'Ordem aberta. Mande o link de acompanhamento para o cliente.' : '')

  useEffect(() => {
    api.order(id).then(setOrder).catch((e) => setError(e instanceof ApiError ? e.message : 'Erro ao carregar.'))
  }, [id])

  if (error && !order) return <Alert>{error}</Alert>
  if (!order) return <Spinner />

  const trackUrl = `${window.location.origin}/acompanhar/${order.tracking_code}`
  const phoneDigits = order.customer.phone
  const waText = encodeURIComponent(
    `Olá, ${order.customer.name.split(' ')[0]}! Acompanhe o reparo do seu ${order.device} por aqui: ${trackUrl}`,
  )
  const waLink = phoneDigits ? `https://wa.me/55${phoneDigits.replace(/^55/, '')}?text=${waText}` : ''

  return (
    <>
      <div className="page-head">
        <div>
          <Link to="/painel" className="back">← Painel</Link>
          <h1>
            <span className="mono">OS #{pad(order.number)}</span> <StatusBadge status={order.status} />
          </h1>
          <p className="muted">Aberta em {fmtDateTime(order.created_at)}</p>
        </div>
      </div>

      <Alert tone="info">{notice}</Alert>
      <Alert>{error}</Alert>

      <div className="detail-grid">
        <div className="stack">
          <section className="card">
            <h2>Aparelho</h2>
            <p className="device-title">{order.device}</p>
            <h3>Defeito relatado</h3>
            <p className="prewrap">{order.reported_issue}</p>
            <DiagnosisForm order={order} onSaved={(o) => { setOrder(o); setNotice('Diagnóstico salvo.') }} />
          </section>

          <section className="card">
            <h2>Histórico</h2>
            <Timeline events={order.events ?? []} showAuthor />
          </section>
        </div>

        <aside className="stack">
          <StatusActions order={order} onChanged={(o) => {
            setOrder(o)
            setNotice(`Status alterado para “${STATUS_LABEL[o.status]}”.`)
            setError('')
          }} onError={setError} />

          <section className="card">
            <h2>Cliente</h2>
            <p className="strong">{order.customer.name}</p>
            <p className="muted">{order.customer.phone ? formatPhone(order.customer.phone) : 'Sem telefone'}</p>
          </section>

          <section className="card">
            <h2>Link do cliente</h2>
            <p className="muted small">O cliente acompanha o status sem precisar de login.</p>
            <code className="track-code">{order.tracking_code}</code>
            <div className="btn-row">
              <CopyButton text={trackUrl} />
              <a className="btn btn-ghost btn-sm" href={`/acompanhar/${order.tracking_code}`} target="_blank" rel="noreferrer">Abrir</a>
              {waLink && <a className="btn btn-wa btn-sm" href={waLink} target="_blank" rel="noreferrer">WhatsApp</a>}
            </div>
          </section>
        </aside>
      </div>
    </>
  )
}

function DiagnosisForm({ order, onSaved }: { order: Order; onSaved: (o: Order) => void }) {
  const [diagnosis, setDiagnosis] = useState(order.diagnosis)
  const [price, setPrice] = useState(centsToInput(order.price_cents))
  const [fields, setFields] = useState<Record<string, string>>({})
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const locked = order.status === 'entregue' || order.status === 'cancelado'
  const dirty = diagnosis !== order.diagnosis || parseMoney(price) !== order.price_cents

  async function save() {
    const cents = parseMoney(price)
    if (Number.isNaN(cents)) return setFields({ price_cents: 'Valor inválido. Use o formato 1.500,00' })
    setBusy(true)
    setError('')
    try {
      onSaved(await api.updateOrder(order.id, { diagnosis, price_cents: cents }))
      setFields({})
    } catch (e) {
      if (e instanceof ApiError) {
        setFields(e.fields)
        if (e.code !== 'validation') setError(e.message)
      } else setError('Erro ao salvar.')
    } finally {
      setBusy(false)
    }
  }

  if (locked) {
    return (
      <>
        <h3>Diagnóstico</h3>
        <p className="prewrap">{order.diagnosis || '—'}</p>
        <h3>Valor</h3>
        <p className="strong">{order.price_cents ? money(order.price_cents) : '—'}</p>
      </>
    )
  }
  return (
    <div className="diagnosis">
      <Alert>{error}</Alert>
      <TextArea label="Diagnóstico técnico" rows={3} value={diagnosis} onChange={(e) => setDiagnosis(e.target.value)}
        error={fields.diagnosis} placeholder="O que foi encontrado e o que será feito" />
      <Field label="Valor do serviço (R$)" inputMode="decimal" value={price} onChange={(e) => setPrice(e.target.value)}
        error={fields.price_cents} placeholder="0,00" hint="Toda mudança de valor fica registrada no histórico" />
      <button className="btn btn-primary btn-sm" onClick={save} disabled={!dirty || busy}>{busy ? 'Salvando…' : 'Salvar'}</button>
    </div>
  )
}

function StatusActions({ order, onChanged, onError }: {
  order: Order; onChanged: (o: Order) => void; onError: (m: string) => void
}) {
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState<Status | ''>('')

  if (order.next_statuses.length === 0) {
    return (
      <section className="card">
        <h2>Próximo passo</h2>
        <p className="muted">Ordem finalizada como <strong>{STATUS_LABEL[order.status]}</strong>.</p>
      </section>
    )
  }

  async function move(to: Status) {
    if (to === 'cancelado' && !window.confirm('Cancelar esta ordem? Essa ação não pode ser desfeita.')) return
    setBusy(to)
    try {
      onChanged(await api.changeStatus(order.id, to, note))
      setNote('')
    } catch (e) {
      onError(e instanceof ApiError ? e.message : 'Erro ao mudar status.')
    } finally {
      setBusy('')
    }
  }

  return (
    <section className="card actions-card">
      <h2>Próximo passo</h2>
      <TextArea label="Mensagem para o cliente (opcional)" rows={2} value={note} onChange={(e) => setNote(e.target.value)}
        hint="Aparece no link de acompanhamento" />
      <div className="action-buttons">
        {order.next_statuses.map((s) => (
          <button key={s} className={`btn ${s === 'cancelado' ? 'btn-danger-ghost' : 'btn-primary'}`}
            onClick={() => move(s)} disabled={!!busy}>
            {busy === s ? 'Salvando…' : ACTION_LABEL[s] ?? STATUS_LABEL[s]}
          </button>
        ))}
      </div>
    </section>
  )
}

function CopyButton({ text }: { text: string }) {
  const [copied, setCopied] = useState(false)
  async function copy() {
    try {
      await navigator.clipboard.writeText(text)
      setCopied(true)
      setTimeout(() => setCopied(false), 1800)
    } catch {
      window.prompt('Copie o link:', text)
    }
  }
  return <button className="btn btn-ghost btn-sm" onClick={copy}>{copied ? 'Copiado ✓' : 'Copiar link'}</button>
}
