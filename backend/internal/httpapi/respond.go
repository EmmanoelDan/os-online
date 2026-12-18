package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"osonline/internal/domain"
)

type apiError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("escrevendo resposta", "erro", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]apiError{"error": {Code: code, Message: msg}})
}

// fail traduz erros de domínio em respostas HTTP; qualquer outro erro vira 500 sem vazar detalhes.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	var verr *domain.ValidationError
	switch {
	case errors.As(err, &verr):
		writeJSON(w, http.StatusUnprocessableEntity, map[string]apiError{"error": {
			Code: "validation", Message: "Verifique os campos destacados.", Fields: verr.Fields}})
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Registro não encontrado.")
	case errors.Is(err, domain.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", "Este e-mail já está cadastrado.")
	case errors.Is(err, domain.ErrInvalidTransition):
		writeError(w, http.StatusConflict, "invalid_transition", "Essa mudança de status não é permitida a partir do status atual.")
	case errors.Is(err, domain.ErrOrderFinalized):
		writeError(w, http.StatusConflict, "order_finalized", "Esta ordem já foi finalizada e não pode mais ser alterada.")
	case errors.Is(err, domain.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "unauthorized", "E-mail ou senha incorretos.")
	default:
		slog.Error("erro interno", "erro", err, "rota", r.Method+" "+r.URL.Path)
		writeError(w, http.StatusInternalServerError, "internal", "Erro interno. Tente novamente.")
	}
}

const maxBody = 1 << 20

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		msg := "JSON inválido."
		if errors.Is(err, io.EOF) {
			msg = "Corpo da requisição vazio."
		}
		writeError(w, http.StatusBadRequest, "bad_request", msg)
		return false
	}
	return true
}
