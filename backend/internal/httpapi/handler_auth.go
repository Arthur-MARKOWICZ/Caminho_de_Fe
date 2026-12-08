package httpapi

import (
	"database/sql"
	"errors"
	"net/http"

	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/contentruntime"
)

const (
	authRequired       = "auth_required"
	invalidCredentials = "invalid_credentials"
	emailTaken         = "email_taken"
	rateLimited        = "rate_limited"
)

// learnerOf devolve a conta autenticada, ou o LearnerID zero (visitante).
func learnerOf(r *http.Request) contentruntime.LearnerID {
	id, _ := auth.LearnerFrom(r.Context())
	return contentruntime.LearnerID(id)
}

// limitByIP responde 429 quando o IP do cliente estoura o limite (limitador nil não limita).
func limitByIP(a *auth.Auth, limiter func() auth.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !allowed(limiter(), a.ClientIP(r)) {
				writeJSON(w, http.StatusTooManyRequests, Error{Error: rateLimited})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func allowed(l auth.Limiter, key string) bool { return l == nil || l.Allow(key) }

func toAPIAccount(acc auth.Account) Account {
	return Account{Id: acc.ID.String(), Email: acc.Email, Role: AccountRole(acc.Role)}
}

// startSession emite a sessão da conta e a entrega no cookie. Sem cabeçalho Origin
// (cliente nativo) devolve também o token, para o corpo da resposta; navegador nunca o vê.
func startSession(a *auth.Auth, w http.ResponseWriter, r *http.Request, acc auth.Account) (Account, bool) {
	token, expires, err := a.Sessions.Issue(r.Context(), acc.ID, r.UserAgent())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
		return Account{}, false
	}
	a.SetSessionCookie(w, token, expires)
	out := toAPIAccount(acc)
	if r.Header.Get("Origin") == "" {
		out.Token = &token
	}
	return out, true
}

func registerLearner(a *auth.Auth) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := a.ClientIP(r)
		if !allowed(a.Limits.RegisterIP, ip) {
			writeJSON(w, http.StatusTooManyRequests, Error{Error: rateLimited})
			return
		}
		var body Credentials
		if !decodeJSON(w, r, &body, maxJSONBody, invalidCredentials) {
			return
		}
		if !allowed(a.Limits.RegisterEmail, auth.NormalizeEmail(body.Email)) {
			writeJSON(w, http.StatusTooManyRequests, Error{Error: rateLimited})
			return
		}
		acc, err := a.Service.Register(r.Context(), body.Email, body.Password)
		switch {
		case errors.Is(err, auth.ErrInvalidEmail), errors.Is(err, auth.ErrPasswordTooShort):
			writeJSON(w, http.StatusBadRequest, Error{Error: invalidCredentials})
			return
		case errors.Is(err, auth.ErrEmailTaken):
			writeJSON(w, http.StatusConflict, Error{Error: emailTaken})
			return
		case err != nil:
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		out, ok := startSession(a, w, r, acc)
		if !ok {
			return
		}
		writeJSON(w, http.StatusCreated, out)
	}
}

func loginLearner(a *auth.Auth) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !allowed(a.Limits.LoginIP, a.ClientIP(r)) {
			writeJSON(w, http.StatusTooManyRequests, Error{Error: rateLimited})
			return
		}
		var body Credentials
		if !decodeJSON(w, r, &body, maxJSONBody, "invalid_body") {
			return
		}
		if !allowed(a.Limits.LoginEmail, auth.NormalizeEmail(body.Email)) {
			writeJSON(w, http.StatusTooManyRequests, Error{Error: rateLimited})
			return
		}
		acc, err := a.Service.Login(r.Context(), body.Email, body.Password)
		if errors.Is(err, auth.ErrInvalidCredentials) {
			writeJSON(w, http.StatusUnauthorized, Error{Error: invalidCredentials})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		out, ok := startSession(a, w, r, acc)
		if !ok {
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func logoutLearner(a *auth.Auth) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := a.Sessions.Revoke(r.Context(), auth.Token(r)); err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		a.ClearSessionCookie(w)
		w.WriteHeader(http.StatusNoContent)
	}
}

func getMe(a *auth.Auth) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := auth.LearnerFrom(r.Context())
		acc, err := a.Service.Account(r.Context(), id)
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusUnauthorized, Error{Error: authRequired})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		writeJSON(w, http.StatusOK, toAPIAccount(acc))
	}
}
