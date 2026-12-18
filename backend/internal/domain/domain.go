// Package domain contém as regras de negócio que não dependem de banco nem de HTTP.
package domain

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var (
	ErrNotFound          = errors.New("não encontrado")
	ErrConflict          = errors.New("conflito")
	ErrInvalidTransition = errors.New("transição de status inválida")
	ErrOrderFinalized    = errors.New("ordem finalizada não pode ser alterada")
	ErrUnauthorized      = errors.New("credenciais inválidas")
)

// FormatBRL formata centavos como "R$ 1.234,56".
func FormatBRL(cents int64) string {
	neg := cents < 0
	if neg {
		cents = -cents
	}
	reais := strconv.FormatInt(cents/100, 10)
	var b strings.Builder
	for i, r := range reais {
		if i > 0 && (len(reais)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	s := fmt.Sprintf("R$ %s,%02d", b.String(), cents%100)
	if neg {
		s = "-" + s
	}
	return s
}

// ValidationError carrega mensagens por campo para o cliente exibir no formulário.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "dados inválidos" }

func (e *ValidationError) Add(field, msg string) {
	if e.Fields == nil {
		e.Fields = map[string]string{}
	}
	if _, ok := e.Fields[field]; !ok {
		e.Fields[field] = msg
	}
}

// Err devolve nil quando nenhum campo falhou, para permitir `return v.Err()`.
func (e *ValidationError) Err() error {
	if len(e.Fields) == 0 {
		return nil
	}
	return e
}

func Required(v *ValidationError, field, value string, max int) {
	value = strings.TrimSpace(value)
	switch {
	case value == "":
		v.Add(field, "obrigatório")
	case len([]rune(value)) > max:
		v.Add(field, "muito longo")
	}
}

type User struct {
	ID        string    `json:"id"`
	OrgID     string    `json:"org_id"`
	OrgName   string    `json:"org_name"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	IsDemo    bool      `json:"is_demo"`
	CreatedAt time.Time `json:"created_at"`
}

type Customer struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type Order struct {
	ID            string    `json:"id"`
	Number        int       `json:"number"`
	Customer      Customer  `json:"customer"`
	Device        string    `json:"device"`
	ReportedIssue string    `json:"reported_issue"`
	Diagnosis     string    `json:"diagnosis"`
	Status        Status    `json:"status"`
	StatusLabel   string    `json:"status_label"`
	NextStatuses  []Status  `json:"next_statuses"`
	PriceCents    int64     `json:"price_cents"`
	TrackingCode  string    `json:"tracking_code"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Events        []Event   `json:"events,omitempty"`
}

type EventKind string

const (
	EventStatus      EventKind = "status"       // mudança de status: aparece no link público
	EventPriceChange EventKind = "price_change" // mudança de valor: só no histórico interno
)

type Event struct {
	Kind        EventKind `json:"kind"`
	Status      Status    `json:"status"`
	StatusLabel string    `json:"status_label"`
	Note        string    `json:"note"`
	AuthorName  string    `json:"author_name,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// PublicOrder é o que o cliente final vê pelo link de acompanhamento: sem dados internos.
type PublicOrder struct {
	ShopName    string    `json:"shop_name"`
	Number      int       `json:"number"`
	Device      string    `json:"device"`
	Status      Status    `json:"status"`
	StatusLabel string    `json:"status_label"`
	PriceCents  int64     `json:"price_cents"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Events      []Event   `json:"events"`
}

type Stats struct {
	ByStatus         map[Status]int `json:"by_status"`
	Open             int            `json:"open"`
	ReadyForPickup   int            `json:"ready_for_pickup"`
	DeliveredLast30d int            `json:"delivered_last_30d"`
	RevenueLast30d   int64          `json:"revenue_last_30d_cents"`
}
