package store

import (
	"context"
	"database/sql"
	"strings"

	"osonline/internal/domain"
)

type CustomerInput struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

func (in *CustomerInput) Validate(v *domain.ValidationError, prefix string) {
	in.Name = strings.TrimSpace(in.Name)
	in.Phone = strings.TrimSpace(in.Phone)
	in.Email = strings.TrimSpace(in.Email)
	domain.Required(v, prefix+"name", in.Name, 120)
	// Telefone é opcional. Aceita máscara comum e guarda só os dígitos (DEF-07):
	// DDD + número = 10 ou 11 dígitos, com DDI 55 = 12 ou 13.
	if in.Phone != "" {
		digits := onlyDigits(in.Phone)
		if strings.Trim(in.Phone, "0123456789 ()+-.") != "" || len(digits) < 10 || len(digits) > 13 {
			v.Add(prefix+"phone", "telefone inválido: use DDD + número, ex. (85) 99999-0000")
		} else {
			in.Phone = digits
		}
	}
	if in.Email != "" && (!strings.Contains(in.Email, "@") || len(in.Email) > 200) {
		v.Add(prefix+"email", "e-mail inválido")
	}
}

func (s *Store) ListCustomers(ctx context.Context, orgID, query string) ([]domain.Customer, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, phone, email, created_at FROM customers
		 WHERE org_id = $1 AND ($2 = '' OR name ILIKE $3 OR ($4 <> '' AND phone LIKE '%' || $4 || '%'))
		 ORDER BY lower(name) LIMIT 50`, orgID, strings.TrimSpace(query), likePattern(query), onlyDigits(query))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Customer{}
	for rows.Next() {
		var c domain.Customer
		if err := rows.Scan(&c.ID, &c.Name, &c.Phone, &c.Email, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func createCustomer(ctx context.Context, q querier, orgID string, in CustomerInput) (domain.Customer, error) {
	var c domain.Customer
	err := q.QueryRowContext(ctx,
		`INSERT INTO customers (org_id, name, phone, email) VALUES ($1, $2, $3, $4)
		 RETURNING id, name, phone, email, created_at`, orgID, in.Name, in.Phone, in.Email).
		Scan(&c.ID, &c.Name, &c.Phone, &c.Email, &c.CreatedAt)
	return c, err
}

func (s *Store) CreateCustomer(ctx context.Context, orgID string, in CustomerInput) (domain.Customer, error) {
	return createCustomer(ctx, s.db, orgID, in)
}
