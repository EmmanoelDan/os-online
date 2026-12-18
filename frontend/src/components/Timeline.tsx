import type { OrderEvent } from '../api'
import { fmtDateTime } from '../format'

export function Timeline({ events, showAuthor = false }: { events: OrderEvent[]; showAuthor?: boolean }) {
  const ordered = [...events].reverse()
  // O status atual é a mudança de status mais recente; mudanças de valor não contam.
  const current = ordered.findIndex((e) => e.kind !== 'price_change')
  return (
    <ol className="timeline">
      {ordered.map((e, i) => (
        <li key={i} className={`tl-item ${e.kind === 'price_change' ? 'tl-price' : `tl-${e.status}`} ${i === current ? 'tl-current' : ''}`}>
          <span className="tl-dot" aria-hidden="true" />
          <div>
            <div className="tl-head">
              <strong>{e.status_label}</strong>
              <time dateTime={e.created_at}>{fmtDateTime(e.created_at)}</time>
            </div>
            {e.note && <p className="tl-note">{e.note}</p>}
            {showAuthor && e.author_name && <p className="tl-author">por {e.author_name}</p>}
          </div>
        </li>
      ))}
    </ol>
  )
}
