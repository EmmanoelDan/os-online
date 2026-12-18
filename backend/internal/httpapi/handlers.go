package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"osonline/internal/auth"
	"osonline/internal/domain"
	"osonline/internal/store"
)

type authResponse struct {
	Token     string      `json:"token"`
	ExpiresAt time.Time   `json:"expires_at"`
	User      domain.User `json:"user"`
}

func (a *API) issue(w http.ResponseWriter, status int, u domain.User) {
	token, exp, err := a.tokens.Issue(u.ID, u.OrgID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Erro ao gerar sessão.")
		return
	}
	writeJSON(w, status, authResponse{Token: token, ExpiresAt: exp, User: u})
}

func (a *API) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		OrgName  string `json:"org_name"`
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	v := &domain.ValidationError{}
	domain.Required(v, "org_name", in.OrgName, 120)
	domain.Required(v, "name", in.Name, 120)
	in.Email = strings.TrimSpace(in.Email)
	if !strings.Contains(in.Email, "@") || len(in.Email) > 200 {
		v.Add("email", "e-mail inválido")
	}
	if len(in.Password) < 8 || len(in.Password) > 128 {
		v.Add("password", "use entre 8 e 128 caracteres")
	}
	if err := v.Err(); err != nil {
		fail(w, r, err)
		return
	}
	hash, err := auth.HashPassword(in.Password, a.passwordIter)
	if err != nil {
		fail(w, r, err)
		return
	}
	u, err := a.store.CreateOrganization(r.Context(), strings.TrimSpace(in.OrgName), strings.TrimSpace(in.Name), in.Email, hash, false)
	if err != nil {
		fail(w, r, err)
		return
	}
	a.issue(w, http.StatusCreated, u)
}

// Hash calculado uma vez para equalizar o tempo de resposta quando o e-mail não existe.
var dummyHash, _ = auth.HashPassword("dummy-password", 1000)

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	u, hash, err := a.store.UserByEmail(r.Context(), strings.TrimSpace(in.Email))
	if errors.Is(err, domain.ErrNotFound) {
		auth.CheckPassword(dummyHash, in.Password)
		fail(w, r, domain.ErrUnauthorized)
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	if !auth.CheckPassword(hash, in.Password) {
		fail(w, r, domain.ErrUnauthorized)
		return
	}
	a.issue(w, http.StatusOK, u)
}

// demo cria uma assistência descartável para quem pediu e já devolve a sessão (R01).
func (a *API) demo(w http.ResponseWriter, r *http.Request) {
	if a.createDemo == nil {
		writeError(w, http.StatusNotFound, "not_found", "Demonstração desativada.")
		return
	}
	u, err := a.createDemo(r.Context())
	if err != nil {
		fail(w, r, err)
		return
	}
	a.issue(w, http.StatusCreated, u)
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	u, err := a.store.UserByID(r.Context(), c.OrgID, c.UserID)
	if errors.Is(err, domain.ErrNotFound) {
		// Token válido de usuário que não existe mais (ex.: conta demo recriada).
		writeError(w, http.StatusUnauthorized, "unauthorized", "Sessão expirada. Faça login de novo.")
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// deleteAccount exclui a empresa e todos os dados dela (LGPD, RNF08). Pede o nome da
// empresa digitado e, fora da demo, a senha, para não acontecer por engano ou com um token roubado.
func (a *API) deleteAccount(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password       string `json:"password"`
		ConfirmOrgName string `json:"confirm_org_name"`
	}
	if !decode(w, r, &in) {
		return
	}
	c := claimsFrom(r)
	u, err := a.store.UserByID(r.Context(), c.OrgID, c.UserID)
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Sessão expirada. Faça login de novo.")
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	if !u.IsDemo {
		hash, err := a.store.PasswordHash(r.Context(), c.OrgID, c.UserID)
		if err != nil {
			fail(w, r, err)
			return
		}
		if !auth.CheckPassword(hash, in.Password) {
			writeError(w, http.StatusUnauthorized, "wrong_password", "Senha incorreta.")
			return
		}
	}
	if strings.TrimSpace(in.ConfirmOrgName) != u.OrgName {
		fail(w, r, &domain.ValidationError{Fields: map[string]string{"confirm_org_name": "digite o nome da assistência exatamente como aparece"}})
		return
	}
	if err := a.store.DeleteOrganization(r.Context(), c.OrgID); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) listCustomers(w http.ResponseWriter, r *http.Request) {
	list, err := a.store.ListCustomers(r.Context(), claimsFrom(r).OrgID, r.URL.Query().Get("q"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (a *API) createCustomer(w http.ResponseWriter, r *http.Request) {
	var in store.CustomerInput
	if !decode(w, r, &in) {
		return
	}
	v := &domain.ValidationError{}
	in.Validate(v, "")
	if err := v.Err(); err != nil {
		fail(w, r, err)
		return
	}
	c, err := a.store.CreateCustomer(r.Context(), claimsFrom(r).OrgID, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (a *API) listOrders(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.OrderFilter{
		Status: domain.Status(q.Get("status")), Query: q.Get("q"), Open: q.Get("open") == "true",
		Limit: store.DefaultPageSize, Cursor: q.Get("cursor"),
	}
	if f.Status != "" && !f.Status.Valid() {
		fail(w, r, &domain.ValidationError{Fields: map[string]string{"status": "status desconhecido"}})
		return
	}
	if l := q.Get("limit"); l != "" {
		n, err := strconv.Atoi(l)
		if err != nil || n < 1 || n > store.MaxPageSize {
			fail(w, r, &domain.ValidationError{Fields: map[string]string{"limit": "use de 1 a 100"}})
			return
		}
		f.Limit = n
	}
	items, next, err := a.store.ListOrders(r.Context(), claimsFrom(r).OrgID, f)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Items      []domain.Order `json:"items"`
		NextCursor string         `json:"next_cursor"`
	}{items, next})
}

func (a *API) createOrder(w http.ResponseWriter, r *http.Request) {
	var in store.CreateOrderInput
	if !decode(w, r, &in) {
		return
	}
	if err := in.Validate(); err != nil {
		fail(w, r, err)
		return
	}
	c := claimsFrom(r)
	o, err := a.store.CreateOrder(r.Context(), c.OrgID, c.UserID, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, o)
}

func (a *API) getOrder(w http.ResponseWriter, r *http.Request) {
	o, err := a.store.GetOrder(r.Context(), claimsFrom(r).OrgID, r.PathValue("id"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (a *API) updateOrder(w http.ResponseWriter, r *http.Request) {
	var in store.UpdateOrderInput
	if !decode(w, r, &in) {
		return
	}
	if err := in.Validate(); err != nil {
		fail(w, r, err)
		return
	}
	c := claimsFrom(r)
	o, err := a.store.UpdateOrder(r.Context(), c.OrgID, r.PathValue("id"), c.UserID, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (a *API) changeStatus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status domain.Status `json:"status"`
		Note   string        `json:"note"`
	}
	if !decode(w, r, &in) {
		return
	}
	if !in.Status.Valid() {
		fail(w, r, &domain.ValidationError{Fields: map[string]string{"status": "status desconhecido"}})
		return
	}
	if len([]rune(in.Note)) > 1000 {
		fail(w, r, &domain.ValidationError{Fields: map[string]string{"note": "muito longo"}})
		return
	}
	c := claimsFrom(r)
	o, err := a.store.ChangeStatus(r.Context(), c.OrgID, r.PathValue("id"), c.UserID, in.Status, in.Note)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (a *API) stats(w http.ResponseWriter, r *http.Request) {
	st, err := a.store.Stats(r.Context(), claimsFrom(r).OrgID)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (a *API) track(w http.ResponseWriter, r *http.Request) {
	p, err := a.store.TrackByCode(r.Context(), r.PathValue("code"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}
