import { useEffect, useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { api, ApiError, type Customer } from '../api'
import { Alert, Field, TextArea } from '../components/ui'
import { formatPhone, parseMoney } from '../format'

export function NewOrder() {
  const navigate = useNavigate()
  const [customerName, setCustomerName] = useState('')
  const [phone, setPhone] = useState('')
  const [picked, setPicked] = useState<Customer | null>(null)
  const [suggestions, setSuggestions] = useState<Customer[]>([])
  const [device, setDevice] = useState('')
  const [issue, setIssue] = useState('')
  const [price, setPrice] = useState('')
  const [fields, setFields] = useState<Record<string, string>>({})
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const searching = !picked && customerName.trim().length >= 2
  const visibleSuggestions = searching ? suggestions : []

  useEffect(() => {
    if (!searching) return
    const t = setTimeout(() => {
      api.customers(customerName).then((c) => setSuggestions(c.slice(0, 5))).catch(() => {})
    }, 200)
    return () => clearTimeout(t)
  }, [customerName, searching])

  async function submit(ev: FormEvent) {
    ev.preventDefault()
    const cents = parseMoney(price)
    if (Number.isNaN(cents)) {
      setFields({ price_cents: 'Valor inválido. Use o formato 1.500,00' })
      return
    }
    setBusy(true)
    setError('')
    setFields({})
    try {
      const o = await api.createOrder({
        ...(picked ? { customer_id: picked.id } : { customer: { name: customerName, phone, email: '' } }),
        device,
        reported_issue: issue,
        price_cents: cents,
      })
      navigate(`/ordens/${o.id}`, { state: { created: true } })
    } catch (err) {
      if (err instanceof ApiError) {
        setFields(err.fields)
        setError(err.code === 'validation' ? 'Verifique os campos destacados.' : err.message)
      } else setError('Erro inesperado.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <div className="page-head">
        <div>
          <Link to="/painel" className="back">← Painel</Link>
          <h1>Nova ordem de serviço</h1>
        </div>
      </div>

      <form className="card form-card" onSubmit={submit} noValidate>
        <Alert>{error}</Alert>

        <fieldset>
          <legend>Cliente</legend>
          {picked ? (
            <div className="picked">
              <div>
                <strong>{picked.name}</strong>
                <span className="muted">{picked.phone ? formatPhone(picked.phone) : 'sem telefone'}</span>
              </div>
              <button type="button" className="btn-link" onClick={() => { setPicked(null); setCustomerName('') }}>Trocar</button>
            </div>
          ) : (
            <div className="grid-2">
              <div className="autocomplete">
                <Field label="Nome" value={customerName} onChange={(e) => setCustomerName(e.target.value)}
                  error={fields['customer.name'] || fields.customer} autoComplete="off"
                  hint="Digite para buscar clientes já cadastrados" />
                {visibleSuggestions.length > 0 && (
                  <ul className="suggestions" role="listbox">
                    {visibleSuggestions.map((c) => (
                      <li key={c.id}>
                        <button type="button" onClick={() => { setPicked(c); setSuggestions([]) }}>
                          {c.name} <span className="muted">{formatPhone(c.phone)}</span>
                        </button>
                      </li>
                    ))}
                  </ul>
                )}
              </div>
              <Field label="WhatsApp" type="tel" placeholder="(85) 99999-0000" value={phone}
                onChange={(e) => setPhone(e.target.value)} error={fields['customer.phone']} />
            </div>
          )}
        </fieldset>

        <fieldset>
          <legend>Aparelho</legend>
          <Field label="Modelo" placeholder="Ex.: iPhone 13, Notebook Dell G15" value={device}
            onChange={(e) => setDevice(e.target.value)} error={fields.device} />
          <TextArea label="Defeito relatado pelo cliente" rows={3} value={issue}
            onChange={(e) => setIssue(e.target.value)} error={fields.reported_issue} />
          <Field label="Valor estimado (R$)" inputMode="decimal" placeholder="0,00" value={price}
            onChange={(e) => setPrice(e.target.value)} error={fields.price_cents} hint="Opcional; dá para ajustar depois do diagnóstico" />
        </fieldset>

        <div className="form-actions">
          <Link to="/painel" className="btn btn-ghost">Cancelar</Link>
          <button className="btn btn-primary" disabled={busy}>{busy ? 'Abrindo…' : 'Abrir ordem'}</button>
        </div>
      </form>
    </>
  )
}
