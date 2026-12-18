package domain

import "testing"

func TestTransitions(t *testing.T) {
	cases := []struct {
		from, to Status
		want     bool
	}{
		{StatusReceived, StatusDiagnosing, true},
		{StatusReceived, StatusReady, false},
		{StatusDiagnosing, StatusRepairing, true},
		{StatusDiagnosing, StatusAwaitingApproval, true},
		{StatusAwaitingApproval, StatusRepairing, true},
		{StatusRepairing, StatusCanceled, false}, // peça já aplicada: não cancela
		{StatusRepairing, StatusReady, true},
		{StatusReady, StatusDelivered, true},
		{StatusDelivered, StatusReceived, false},
		{StatusCanceled, StatusDiagnosing, false},
		{StatusReceived, StatusReceived, false},
	}
	for _, c := range cases {
		if got := c.from.CanTransitionTo(c.to); got != c.want {
			t.Errorf("%s -> %s: got %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestEveryStatusHasLabelAndFinalStatesHaveNoNext(t *testing.T) {
	for _, s := range AllStatuses {
		if !s.Valid() || s.Label() == "" {
			t.Errorf("status %q sem rótulo", s)
		}
		for _, n := range s.Next() {
			if !n.Valid() {
				t.Errorf("%s aponta para status inválido %q", s, n)
			}
		}
	}
	if !StatusDelivered.IsFinal() || !StatusCanceled.IsFinal() {
		t.Error("entregue e cancelado devem ser finais")
	}
	if Status("inexistente").Valid() {
		t.Error("status desconhecido não pode ser válido")
	}
}

// Toda ordem não-final precisa conseguir chegar a um estado final.
func TestEveryStatusReachesAFinalState(t *testing.T) {
	for _, start := range AllStatuses {
		seen := map[Status]bool{}
		var reach func(Status) bool
		reach = func(s Status) bool {
			if s.IsFinal() {
				return true
			}
			if seen[s] {
				return false
			}
			seen[s] = true
			for _, n := range s.Next() {
				if reach(n) {
					return true
				}
			}
			return false
		}
		if !reach(start) {
			t.Errorf("%s não alcança um estado final", start)
		}
	}
}

func TestNextReturnsCopy(t *testing.T) {
	n := StatusReceived.Next()
	n[0] = StatusDelivered
	if StatusReceived.Next()[0] != StatusDiagnosing {
		t.Error("Next() não pode expor o slice interno")
	}
}
