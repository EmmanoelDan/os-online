// Package seed cria as assistências de demonstração: uma por visitante, descartável (R01).
package seed

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"osonline/internal/domain"
	"osonline/internal/store"
)

// unusablePassword não é um hash válido: CheckPassword sempre falha, então ninguém entra
// numa demo com senha. O acesso é só pelo token devolvido em POST /api/demo.
const unusablePassword = "!demo"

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

// CreateDemo cria uma assistência demo nova, só para quem pediu, com 12 ordens em todos
// os status e datas realistas.
func CreateDemo(ctx context.Context, db *sql.DB, s *store.Store) (domain.User, error) {
	suffix := make([]byte, 8)
	if _, err := rand.Read(suffix); err != nil {
		return domain.User{}, err
	}
	// .invalid é um domínio reservado (RFC 2606): nunca vai existir caixa de e-mail real.
	email := "demo-" + hex.EncodeToString(suffix) + "@demo.invalid"
	user, err := s.CreateOrganization(ctx, "Conserta Já Assistência Técnica", "Ana Ribeiro", email, unusablePassword, true)
	if err != nil {
		return user, fmt.Errorf("criando org demo: %w", err)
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
			return user, fmt.Errorf("dado de demo inválido (%s): %w", d.customer, err)
		}
		o, err := s.CreateOrder(ctx, user.OrgID, user.ID, in)
		if err != nil {
			return user, err
		}
		if d.diagnosis != "" {
			diag := d.diagnosis
			if _, err := s.UpdateOrder(ctx, user.OrgID, o.ID, user.ID, store.UpdateOrderInput{Diagnosis: &diag}); err != nil {
				return user, err
			}
		}
		for _, st := range d.path {
			if _, err := s.ChangeStatus(ctx, user.OrgID, o.ID, user.ID, st, d.notes[st]); err != nil {
				return user, fmt.Errorf("ordem %d -> %s: %w", o.Number, st, err)
			}
		}
		if err := backdate(ctx, db, o.ID, now.Add(-time.Duration(d.daysAgo)*24*time.Hour-3*time.Hour), len(d.path)); err != nil {
			return user, err
		}
	}
	slog.Info("demo criada", "org", user.OrgID)
	return user, nil
}

// CleanupDemos apaga as demos mais velhas que maxAge e, se ainda sobrarem mais que
// maxActive, as mais antigas além do limite. Protege o banco gratuito contra cliques em massa.
// Só toca em organizações com is_demo = true.
func CleanupDemos(ctx context.Context, db *sql.DB, maxAge time.Duration, maxActive int) (int64, error) {
	res, err := db.ExecContext(ctx,
		`DELETE FROM organizations WHERE is_demo AND (
		   created_at < now() - make_interval(secs => $1)
		   OR id IN (SELECT id FROM organizations WHERE is_demo
		             ORDER BY created_at DESC OFFSET $2))`,
		maxAge.Seconds(), maxActive)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	if n > 0 {
		slog.Info("demos removidas", "quantidade", n)
	}
	return n, nil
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
