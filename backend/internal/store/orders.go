package store

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"osonline/internal/domain"
)

type CreateOrderInput struct {
	CustomerID    string         `json:"customer_id"`
	Customer      *CustomerInput `json:"customer"`
	Device        string         `json:"device"`
	ReportedIssue string         `json:"reported_issue"`
	PriceCents    int64          `json:"price_cents"`
}

func (in *CreateOrderInput) Validate() error {
	v := &domain.ValidationError{}
	in.Device = strings.TrimSpace(in.Device)
	in.ReportedIssue = strings.TrimSpace(in.ReportedIssue)
	domain.Required(v, "device", in.Device, 120)
	domain.Required(v, "reported_issue", in.ReportedIssue, 2000)
	if in.PriceCents < 0 {
		v.Add("price_cents", "não pode ser negativo")
	}
	switch {
	case in.CustomerID == "" && in.Customer == nil:
		v.Add("customer", "informe um cliente existente ou um novo")
	case in.CustomerID != "" && in.Customer != nil:
		v.Add("customer", "informe só um: customer_id ou customer")
	case in.Customer != nil:
		in.Customer.Validate(v, "customer.")
	}
	return v.Err()
}

type UpdateOrderInput struct {
	Diagnosis  *string `json:"diagnosis"`
	PriceCents *int64  `json:"price_cents"`
}

func (in *UpdateOrderInput) Validate() error {
	v := &domain.ValidationError{}
	if in.Diagnosis != nil && len([]rune(*in.Diagnosis)) > 4000 {
		v.Add("diagnosis", "muito longo")
	}
	if in.PriceCents != nil && *in.PriceCents < 0 {
		v.Add("price_cents", "não pode ser negativo")
	}
	if in.Diagnosis == nil && in.PriceCents == nil {
		v.Add("body", "nada para atualizar")
	}
	return v.Err()
}

type OrderFilter struct {
	Status domain.Status
	Query  string
	Open   bool   // só ordens fora de entregue/cancelado
	Limit  int    // tamanho da página (1 a 100)
	Cursor string // devolvido pela página anterior; vazio = primeira página
}

const (
	DefaultPageSize = 50
	MaxPageSize     = 100
)

// O cursor aponta para a última ordem da página: (created_at, id). Paginar por cursor, e
// não por OFFSET, mantém as páginas estáveis quando ordens novas entram no meio (DEF-05).
func encodeCursor(o domain.Order) string {
	raw := o.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + o.ID
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(c string) (time.Time, string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(c)
	if err != nil {
		return time.Time{}, "", err
	}
	ts, id, ok := strings.Cut(string(raw), "|")
	if !ok || len(id) != 36 {
		return time.Time{}, "", errors.New("cursor malformado")
	}
	t, err := time.Parse(time.RFC3339Nano, ts)
	return t, id, err
}

const orderCols = `so.id, so.number, so.device, so.reported_issue, so.diagnosis, so.status, so.price_cents,
	so.tracking_code, so.created_at, so.updated_at,
	c.id, c.name, c.phone, c.email, c.created_at`

func scanOrder(row interface{ Scan(...any) error }) (domain.Order, error) {
	var o domain.Order
	err := row.Scan(&o.ID, &o.Number, &o.Device, &o.ReportedIssue, &o.Diagnosis, &o.Status, &o.PriceCents,
		&o.TrackingCode, &o.CreatedAt, &o.UpdatedAt,
		&o.Customer.ID, &o.Customer.Name, &o.Customer.Phone, &o.Customer.Email, &o.Customer.CreatedAt)
	o.StatusLabel = o.Status.Label()
	o.NextStatuses = o.Status.Next()
	return o, err
}

// CreateOrder gera o número sequencial da ordem por empresa. O UPDATE ... RETURNING trava a
// linha da organização, então duas ordens criadas ao mesmo tempo nunca recebem o mesmo número.
func (s *Store) CreateOrder(ctx context.Context, orgID, authorID string, in CreateOrderInput) (domain.Order, error) {
	var id string
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		customerID := in.CustomerID
		if in.Customer != nil {
			c, err := createCustomer(ctx, tx, orgID, *in.Customer)
			if err != nil {
				return err
			}
			customerID = c.ID
		} else {
			var ok bool
			err := tx.QueryRowContext(ctx,
				`SELECT EXISTS (SELECT 1 FROM customers WHERE id = $1 AND org_id = $2)`, customerID, orgID).Scan(&ok)
			if isInvalidUUID(err) || (err == nil && !ok) {
				return &domain.ValidationError{Fields: map[string]string{"customer_id": "cliente não encontrado"}}
			}
			if err != nil {
				return err
			}
		}

		var number int
		if err := tx.QueryRowContext(ctx,
			`UPDATE organizations SET next_order_number = next_order_number + 1
			 WHERE id = $1 RETURNING next_order_number - 1`, orgID).Scan(&number); err != nil {
			return err
		}
		code, err := newTrackingCode()
		if err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO service_orders (org_id, number, customer_id, device, reported_issue, status, price_cents, tracking_code)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
			orgID, number, customerID, in.Device, in.ReportedIssue, domain.StatusReceived, in.PriceCents, code).Scan(&id); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO order_events (order_id, status, note, author_id) VALUES ($1, $2, $3, $4)`,
			id, domain.StatusReceived, "Aparelho recebido na loja", nullable(authorID))
		return err
	})
	if err != nil {
		return domain.Order{}, err
	}
	return s.GetOrder(ctx, orgID, id)
}

// ListOrders devolve uma página e o cursor da próxima ("" quando acabou).
func (s *Store) ListOrders(ctx context.Context, orgID string, f OrderFilter) ([]domain.Order, string, error) {
	if f.Limit <= 0 || f.Limit > MaxPageSize {
		f.Limit = DefaultPageSize
	}
	var afterTime, afterID any
	if f.Cursor != "" {
		t, id, err := decodeCursor(f.Cursor)
		if err != nil {
			return nil, "", &domain.ValidationError{Fields: map[string]string{"cursor": "cursor inválido"}}
		}
		afterTime, afterID = t, id
	}
	// Busca uma a mais que o tamanho da página para saber se existe próxima.
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+orderCols+` FROM service_orders so JOIN customers c ON c.id = so.customer_id
		 WHERE so.org_id = $1
		   AND ($2 = '' OR so.status = $2)
		   AND (NOT $3 OR so.status NOT IN ('entregue', 'cancelado'))
		   AND ($4 = '' OR so.device ILIKE $5 OR c.name ILIKE $5
		        OR so.number::text = ltrim($4, '#0') OR so.tracking_code = upper($4))
		   AND ($6::timestamptz IS NULL OR (so.created_at, so.id) < ($6::timestamptz, $7::uuid))
		 ORDER BY so.created_at DESC, so.id DESC
		 LIMIT $8`,
		orgID, string(f.Status), f.Open, strings.TrimSpace(f.Query), likePattern(f.Query),
		afterTime, afterID, f.Limit+1)
	if isInvalidUUID(err) {
		return nil, "", &domain.ValidationError{Fields: map[string]string{"cursor": "cursor inválido"}}
	}
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := []domain.Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, "", err
		}
		out = append(out, o)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(out) > f.Limit {
		out = out[:f.Limit]
		next = encodeCursor(out[len(out)-1])
	}
	return out, next, nil
}

func (s *Store) GetOrder(ctx context.Context, orgID, id string) (domain.Order, error) {
	o, err := scanOrder(s.db.QueryRowContext(ctx,
		`SELECT `+orderCols+` FROM service_orders so JOIN customers c ON c.id = so.customer_id
		 WHERE so.id = $1 AND so.org_id = $2`, id, orgID))
	if errors.Is(err, sql.ErrNoRows) || isInvalidUUID(err) {
		return o, domain.ErrNotFound
	}
	if err != nil {
		return o, err
	}
	o.Events, err = s.events(ctx, o.ID, false)
	return o, err
}

// events devolve o histórico. Para o link público (public=true) só vão as mudanças de
// status, sem o nome de quem fez (RN07).
func (s *Store) events(ctx context.Context, orderID string, public bool) ([]domain.Event, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT e.kind, e.status, e.note, COALESCE(u.name, ''), e.created_at FROM order_events e
		 LEFT JOIN users u ON u.id = e.author_id
		 WHERE e.order_id = $1 AND (NOT $2 OR e.kind = 'status')
		 ORDER BY e.created_at, e.id`, orderID, public)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Event{}
	for rows.Next() {
		var e domain.Event
		if err := rows.Scan(&e.Kind, &e.Status, &e.Note, &e.AuthorName, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.StatusLabel = e.Status.Label()
		if e.Kind == domain.EventPriceChange {
			e.StatusLabel = "Valor alterado"
		}
		if public {
			e.AuthorName = ""
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// UpdateOrder altera diagnóstico e valor. Ordem finalizada é somente leitura (RN05, DEF-03)
// e toda mudança de valor vira um evento interno com valor anterior, novo e autor (RN06, DEF-04).
func (s *Store) UpdateOrder(ctx context.Context, orgID, id, authorID string, in UpdateOrderInput) (domain.Order, error) {
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		var status domain.Status
		var oldPrice int64
		err := tx.QueryRowContext(ctx,
			`SELECT status, price_cents FROM service_orders WHERE id = $1 AND org_id = $2 FOR UPDATE`, id, orgID).
			Scan(&status, &oldPrice)
		if errors.Is(err, sql.ErrNoRows) || isInvalidUUID(err) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		if status.IsFinal() {
			return domain.ErrOrderFinalized
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE service_orders SET
			   diagnosis = COALESCE($2, diagnosis),
			   price_cents = COALESCE($3, price_cents),
			   updated_at = now()
			 WHERE id = $1`, id, in.Diagnosis, in.PriceCents); err != nil {
			return err
		}
		if in.PriceCents != nil && *in.PriceCents != oldPrice {
			note := fmt.Sprintf("De %s para %s", domain.FormatBRL(oldPrice), domain.FormatBRL(*in.PriceCents))
			_, err = tx.ExecContext(ctx,
				`INSERT INTO order_events (order_id, kind, status, note, author_id) VALUES ($1, $2, $3, $4, $5)`,
				id, domain.EventPriceChange, status, note, nullable(authorID))
		}
		return err
	})
	if err != nil {
		return domain.Order{}, err
	}
	return s.GetOrder(ctx, orgID, id)
}

// ChangeStatus valida a transição com a linha travada (SELECT ... FOR UPDATE), evitando que
// duas pessoas mudem o status da mesma ordem ao mesmo tempo para caminhos incompatíveis.
func (s *Store) ChangeStatus(ctx context.Context, orgID, id, authorID string, to domain.Status, note string) (domain.Order, error) {
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		var current domain.Status
		err := tx.QueryRowContext(ctx,
			`SELECT status FROM service_orders WHERE id = $1 AND org_id = $2 FOR UPDATE`, id, orgID).Scan(&current)
		if errors.Is(err, sql.ErrNoRows) || isInvalidUUID(err) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		if !current.CanTransitionTo(to) {
			return domain.ErrInvalidTransition
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE service_orders SET status = $2, updated_at = now() WHERE id = $1`, id, to); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO order_events (order_id, status, note, author_id) VALUES ($1, $2, $3, $4)`,
			id, to, strings.TrimSpace(note), nullable(authorID))
		return err
	})
	if err != nil {
		return domain.Order{}, err
	}
	return s.GetOrder(ctx, orgID, id)
}

func (s *Store) Stats(ctx context.Context, orgID string) (domain.Stats, error) {
	st := domain.Stats{ByStatus: map[domain.Status]int{}}
	for _, status := range domain.AllStatuses {
		st.ByStatus[status] = 0
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT status, count(*) FROM service_orders WHERE org_id = $1 GROUP BY status`, orgID)
	if err != nil {
		return st, err
	}
	defer rows.Close()
	for rows.Next() {
		var status domain.Status
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return st, err
		}
		st.ByStatus[status] = n
		if !status.IsFinal() {
			st.Open += n
		}
	}
	if err := rows.Err(); err != nil {
		return st, err
	}
	st.ReadyForPickup = st.ByStatus[domain.StatusReady]

	err = s.db.QueryRowContext(ctx,
		`SELECT count(*), COALESCE(sum(price_cents), 0) FROM service_orders so
		 WHERE so.org_id = $1 AND so.status = 'entregue'
		   AND EXISTS (SELECT 1 FROM order_events e WHERE e.order_id = so.id
		               AND e.status = 'entregue' AND e.created_at > now() - interval '30 days')`, orgID).
		Scan(&st.DeliveredLast30d, &st.RevenueLast30d)
	return st, err
}

// TrackByCode é a consulta pública: não recebe orgID, só o código não adivinhável.
func (s *Store) TrackByCode(ctx context.Context, code string) (domain.PublicOrder, error) {
	var p domain.PublicOrder
	var id string
	err := s.db.QueryRowContext(ctx,
		`SELECT so.id, o.name, so.number, so.device, so.status, so.price_cents, so.created_at, so.updated_at
		 FROM service_orders so JOIN organizations o ON o.id = so.org_id
		 WHERE so.tracking_code = upper($1)`, strings.TrimSpace(code)).
		Scan(&id, &p.ShopName, &p.Number, &p.Device, &p.Status, &p.PriceCents, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return p, domain.ErrNotFound
	}
	if err != nil {
		return p, err
	}
	p.StatusLabel = p.Status.Label()
	p.Events, err = s.events(ctx, id, true)
	return p, err
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}
