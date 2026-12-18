package domain

// Status é o ciclo de vida de uma ordem de serviço.
//
//	recebido ─► em_analise ─► aguardando_aprovacao ─► em_reparo ─► pronto ─► entregue
//	    │            │  └──────────────────────────────►┘
//	    └────────────┴───────────────┴──► cancelado
type Status string

const (
	StatusReceived         Status = "recebido"
	StatusDiagnosing       Status = "em_analise"
	StatusAwaitingApproval Status = "aguardando_aprovacao"
	StatusRepairing        Status = "em_reparo"
	StatusReady            Status = "pronto"
	StatusDelivered        Status = "entregue"
	StatusCanceled         Status = "cancelado"
)

// AllStatuses na ordem em que aparecem no painel.
var AllStatuses = []Status{
	StatusReceived, StatusDiagnosing, StatusAwaitingApproval,
	StatusRepairing, StatusReady, StatusDelivered, StatusCanceled,
}

var transitions = map[Status][]Status{
	StatusReceived:         {StatusDiagnosing, StatusCanceled},
	StatusDiagnosing:       {StatusAwaitingApproval, StatusRepairing, StatusCanceled},
	StatusAwaitingApproval: {StatusRepairing, StatusCanceled},
	StatusRepairing:        {StatusReady},
	StatusReady:            {StatusDelivered},
}

var labels = map[Status]string{
	StatusReceived:         "Recebido",
	StatusDiagnosing:       "Em análise",
	StatusAwaitingApproval: "Aguardando aprovação",
	StatusRepairing:        "Em reparo",
	StatusReady:            "Pronto para retirada",
	StatusDelivered:        "Entregue",
	StatusCanceled:         "Cancelado",
}

func (s Status) Valid() bool {
	_, ok := labels[s]
	return ok
}

func (s Status) Label() string { return labels[s] }

// Next devolve os status para os quais a ordem pode ir a partir de s (nunca nil).
func (s Status) Next() []Status {
	next := transitions[s]
	if next == nil {
		return []Status{}
	}
	out := make([]Status, len(next))
	copy(out, next)
	return out
}

func (s Status) CanTransitionTo(to Status) bool {
	for _, n := range transitions[s] {
		if n == to {
			return true
		}
	}
	return false
}

// IsFinal indica se a ordem saiu do fluxo (entregue ou cancelada).
func (s Status) IsFinal() bool { return len(transitions[s]) == 0 }
