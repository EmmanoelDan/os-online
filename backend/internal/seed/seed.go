// Package seed cria (e recria) a conta de demonstração usada no deploy público.
package seed

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"osonline/internal/auth"
	"osonline/internal/domain"
	"osonline/internal/store"
)

const (
	DemoEmail    = "demo@osonline.dev"
	DemoPassword = "demo1234"
)

type demoOrder struct {
	customer  string
	phone     string
	device    string
	issue     string
	diagnosis string
	price     int64
	daysAgo   int
	path      []domain.Status
	notes     map[domain.Status]string
}

var orders = []demoOrder{
	{"Mariana Souza", "(85) 99812-3344", "iPhone 13", "Tela trincada após queda, touch falhando no canto", "Troca de display completo", 89000, 1, nil, nil},
	{"Carlos Lima", "(85) 98877-1020", "Samsung Galaxy S22", "Não carrega, conector com mau contato", "", 0, 0, nil, nil},
	{"Juliana Rocha", "(85) 99654-7781", "Notebook Dell Inspiron 15", "Muito lento e esquentando", "Limpeza interna, troca de pasta térmica e SSD 480GB", 52000, 3,
		[]domain.Status{domain.StatusDiagnosing, domain.StatusAwaitingApproval},
		map[domain.Status]string{domain.StatusAwaitingApproval: "Orçamento enviado por WhatsApp: R$ 520,00"}},
	{"Rafael Teixeira", "(85) 98123-4455", "PlayStation 5", "Desliga sozinho depois de 10 minutos", "Ventoinha com rolamento travado", 38000, 5,
		[]domain.Status{domain.StatusDiagnosing, domain.StatusRepairing},
		map[domain.Status]string{domain.StatusRepairing: "Ventoinha nova encomendada, chega amanhã"}},
	{"Patrícia Gomes", "(85) 99700-1122", "iPhone 11", "Bateria descarregando rápido", "Saúde da bateria em 71%", 32000, 6,
		[]domain.Status{domain.StatusDiagnosing, domain.StatusRepairing, domain.StatusReady},
		map[domain.Status]string{domain.StatusReady: "Pode retirar a partir das 14h"}},
	{"Bruno Alves", "(85) 98555-9090", "MacBook Air M1", "Teclado com teclas falhando", "Líquido derramado no teclado", 145000, 9,
		[]domain.Status{domain.StatusDiagnosing, domain.StatusAwaitingApproval, domain.StatusRepairing, domain.StatusReady, domain.StatusDelivered},
		nil},
	{"Fernanda Dias", "(85) 99231-6677", "Motorola Edge 30", "Câmera traseira embaçada", "Lente da câmera riscada", 18000, 12,
		[]domain.Status{domain.StatusDiagnosing, domain.StatusRepairing, domain.StatusReady, domain.StatusDelivered}, nil},
	{"Lucas Martins", "(85) 98400-3030", "Xiaomi Redmi Note 12", "Molhou, não liga", "Placa oxidada, reparo inviável", 0, 8,
		[]domain.Status{domain.StatusDiagnosing, domain.StatusAwaitingApproval, domain.StatusCanceled},
		map[domain.Status]string{domain.StatusCanceled: "Cliente optou por não reparar; aparelho devolvido"}},
	{"Aline Freitas", "(85) 99001-2020", "iPad 9ª geração", "Botão home não funciona", "Flex do botão rompido", 24000, 15,
		[]domain.Status{domain.StatusDiagnosing, domain.StatusRepairing, domain.StatusReady, domain.StatusDelivered}, nil},
	{"Diego Cavalcante", "(85) 98765-4321", "Smart TV LG 50\"", "Sem imagem, só áudio", "Barramento de LED queimado", 41000, 2,
		[]domain.Status{domain.StatusDiagnosing}, nil},
	{"Camila Nunes", "(85) 99456-7890", "Nintendo Switch", "Joy-Con com drift", "Troca dos analógicos", 15000, 4,
		[]domain.Status{domain.StatusDiagnosing, domain.StatusRepairing}, nil},
	{"Thiago Barros", "(85) 98234-5678", "Samsung Galaxy A54", "Tela verde após atualização", "Display OLED com defeito", 67000, 20,
		[]domain.Status{domain.StatusDiagnosing, domain.StatusAwaitingApproval, domain.StatusRepairing, domain.StatusReady, domain.StatusDelivered}, nil},
}

// ResetDemo apaga a empresa demo (cascata) e cria tudo de novo com datas realistas.
func ResetDemo(ctx context.Context, db *sql.DB, s *store.Store, passwordIter int) error {
	if _, err := db.ExecContext(ctx, `DELETE FROM organizations WHERE is_demo`); err != nil {
		return fmt.Errorf("limpando demo: %w", err)
	}
	hash, err := auth.HashPassword(DemoPassword, passwordIter)
	if err != nil {
		return err
	}
	user, err := s.CreateOrganization(ctx, "Conserta Já Assistência Técnica", "Ana Ribeiro", DemoEmail, hash, true)
	if err != nil {
		return fmt.Errorf("criando org demo: %w", err)
	}

	now := time.Now()
	// Criadas da mais antiga para a mais nova, para os números seguirem a ordem cronológica.
	sorted := slices.Clone(orders)
	slices.SortStableFunc(sorted, func(a, b demoOrder) int { return b.daysAgo - a.daysAgo })
	for _, d := range sorted {
		in := store.CreateOrderInput{
			Customer:      &store.CustomerInput{Name: d.customer, Phone: d.phone},
			Device:        d.device,
			ReportedIssue: d.issue,
			PriceCents:    d.price,
		}
		if err := in.Validate(); err != nil { // mesma validação e normalização da API
			return fmt.Errorf("dado de demo inválido (%s): %w", d.customer, err)
		}
		o, err := s.CreateOrder(ctx, user.OrgID, user.ID, in)
		if err != nil {
			return err
		}
		if d.diagnosis != "" {
			diag := d.diagnosis
			if _, err := s.UpdateOrder(ctx, user.OrgID, o.ID, user.ID, store.UpdateOrderInput{Diagnosis: &diag}); err != nil {
				return err
			}
		}
		for _, st := range d.path {
			if _, err := s.ChangeStatus(ctx, user.OrgID, o.ID, user.ID, st, d.notes[st]); err != nil {
				return fmt.Errorf("ordem %d -> %s: %w", o.Number, st, err)
			}
		}
		if err := backdate(ctx, db, o.ID, now.Add(-time.Duration(d.daysAgo)*24*time.Hour-3*time.Hour), len(d.path)); err != nil {
			return err
		}
	}
	slog.Info("conta demo recriada", "email", DemoEmail, "ordens", len(orders))
	return nil
}

// backdate espalha os eventos da ordem a partir de start, terminando antes de "agora".
func backdate(ctx context.Context, db *sql.DB, orderID string, start time.Time, steps int) error {
	span := time.Since(start) - time.Hour
	step := span
	if steps > 0 {
		step = span / time.Duration(steps+1)
	}
	rows, err := db.QueryContext(ctx, `SELECT id FROM order_events WHERE order_id = $1 ORDER BY id`, orderID)
	if err != nil {
		return err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	last := start
	for i, id := range ids {
		last = start.Add(time.Duration(i) * step)
		if _, err := db.ExecContext(ctx, `UPDATE order_events SET created_at = $2 WHERE id = $1`, id, last); err != nil {
			return err
		}
	}
	_, err = db.ExecContext(ctx,
		`UPDATE service_orders SET created_at = $2, updated_at = $3 WHERE id = $1`, orderID, start, last)
	return err
}
