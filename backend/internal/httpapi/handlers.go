package httpapi

import (
	"errors"
	"net/http"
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
	f := store.OrderFilter{Status: domain.Status(q.Get("status")), Query: q.Get("q"), Open: q.Get("open") == "true"}
	if f.Status != "" && !f.Status.Valid() {
		fail(w, r, &domain.ValidationError{Fields: map[string]string{"status": "status desconhecido"}})
		return
	}
	list, err := a.store.ListOrders(r.Context(), claimsFrom(r).OrgID, f)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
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
