import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { api, ApiError, type PublicOrder, type Status } from '../api'
import { Timeline } from '../components/Timeline'
import { Alert, Spinner, StatusBadge } from '../components/ui'
import { money, pad } from '../format'

const STEPS: { status: Status; label: string }[] = [
  { status: 'recebido', label: 'Recebido' },
  { status: 'em_analise', label: 'Análise' },
  { status: 'em_reparo', label: 'Reparo' },
  { status: 'pronto', label: 'Pronto' },
  { status: 'entregue', label: 'Entregue' },
]

const STEP_INDEX: Record<Status, number> = {
  recebido: 0, em_analise: 1, aguardando_aprovacao: 1, em_reparo: 2, pronto: 3, entregue: 4, cancelado: -1,
}

const MESSAGE: Partial<Record<Status, string>> = {
  recebido: 'Seu aparelho chegou à loja e está na fila para análise.',
  em_analise: 'Um técnico está avaliando o defeito.',
  aguardando_aprovacao: 'O orçamento está pronto e aguarda sua aprovação. Fale com a loja para seguir.',
  em_reparo: 'O reparo está em andamento.',
  pronto: 'Pronto! Seu aparelho já pode ser retirado.',
  entregue: 'Aparelho entregue. Obrigado pela confiança!',
  cancelado: 'Esta ordem foi encerrada sem reparo.',
}

export function Track() {
  const { code = '' } = useParams()
  const [order, setOrder] = useState<PublicOrder | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    api.track(code).then(setOrder).catch((e) =>
      setError(e instanceof ApiError && e.status === 404
        ? 'Não encontramos uma ordem com esse código. Confira o link que a loja enviou.'
        : 'Não foi possível carregar agora. Tente de novo em instantes.'))
  }, [code])

  const current = order ? STEP_INDEX[order.status] : 0

  return (
    <div className="track-page">
      <div className="track-card card">
        {!order && !error && <Spinner />}
        <Alert>{error}</Alert>
        {order && (
          <>
            <p className="track-shop">{order.shop_name}</p>
            <h1>{order.device}</h1>
            <p className="muted">Ordem de serviço <span className="mono">#{pad(order.number)}</span></p>

            <div className={`track-status track-${order.status}`}>
              <StatusBadge status={order.status} />
              <p>{MESSAGE[order.status]}</p>
              {order.status === 'aguardando_aprovacao' && order.price_cents > 0 && (
                <p className="strong">Orçamento: {money(order.price_cents)}</p>
              )}
            </div>

            {order.status !== 'cancelado' && (
              <ol className="steps" aria-label="Progresso do reparo">
                {STEPS.map((s, i) => (
                  <li key={s.status} className={i < current ? 'done' : i === current ? 'now' : ''}
                    aria-current={i === current ? 'step' : undefined}>
                    <span className="step-dot" />
                    <span className="step-label">{s.label}</span>
                  </li>
                ))}
              </ol>
            )}

            <h2>Atualizações</h2>
            <Timeline events={order.events} />
          </>
        )}
      </div>
      <p className="track-footer">Acompanhamento por <a href="/">OS Online</a> · <a href="/privacidade">Privacidade</a></p>
    </div>
  )
}
