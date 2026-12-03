package httpapi

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"caminho-de-fe/backend/internal/audit"
	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/db"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const invalidToken = "invalid_token"

// adminTokenRoutes: os tokens de agente do próprio admin. Ficam fora da lista
// do escopo, então um token recebe 403 aqui (token não cria nem revoga token).
func adminTokenRoutes(r chi.Router, sqlDB *sql.DB) {
	r.Get("/tokens", listAdminTokens(db.New(sqlDB)))
	r.Post("/tokens", createAdminToken(sqlDB))
	r.Patch("/tokens/{id}", renameAdminToken(sqlDB))
	r.Delete("/tokens/{id}", revokeAdminToken(sqlDB))
}

func toAgentToken(row db.AgentToken, now time.Time) AgentToken {
	t := AgentToken{
		Id: row.ID.String(), Name: row.Name, Prefix: row.TokenPrefix, Scope: AgentTokenScope(row.Scope),
		Status: Active, CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt,
	}
	if row.LastUsedAt.Valid {
		t.LastUsedAt = &row.LastUsedAt.Time
	}
	switch {
	case row.RevokedAt.Valid:
		t.RevokedAt = &row.RevokedAt.Time
		t.Status = Revoked
	case !row.ExpiresAt.After(now):
		t.Status = Expired
	}
	return t
}

func listAdminTokens(q *db.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := audit.ActorFrom(r.Context())
		if !ok {
			auth.WriteError(w, http.StatusInternalServerError, "internal_error")
			return
		}
		rows, err := q.ListAgentTokens(r.Context(), actor.Account)
		if err != nil {
			auth.WriteError(w, http.StatusInternalServerError, "internal_error")
			return
		}
		now := time.Now()
		out := AgentTokenList{Items: make([]AgentToken, 0, len(rows))}
		for _, row := range rows {
			out.Items = append(out.Items, toAgentToken(row, now))
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func createAdminToken(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body AgentTokenCreate
		if !decodeJSON(w, r, &body, maxJSONBody, invalidToken) {
			return
		}
		days := 0
		if body.ExpiresInDays != nil {
			if days = *body.ExpiresInDays; days == 0 {
				days = -1 // 0 explícito é inválido; só a ausência usa o padrão
			}
		}
		actor, ok := audit.ActorFrom(r.Context())
		if !ok {
			auth.WriteError(w, http.StatusInternalServerError, "internal_error")
			return
		}
		tx, err := sqlDB.BeginTx(r.Context(), nil)
		if err != nil {
			auth.WriteError(w, http.StatusInternalServerError, "internal_error")
			return
		}
		defer tx.Rollback()

		now := time.Now()
		plain, row, err := auth.NewToken(r.Context(), db.New(tx), actor.Account, body.Name, days, now)
		if err == nil {
			err = audit.Record(r.Context(), tx, audit.Entry{
				Action: "token.create", TargetType: "token", TargetID: row.ID.String(), Summary: "Token de agente criado: " + row.Name,
			})
		}
		if err == nil {
			err = tx.Commit()
		}
		switch {
		case errors.Is(err, auth.ErrInvalidToken):
			auth.WriteError(w, http.StatusBadRequest, invalidToken)
		case err != nil:
			auth.WriteError(w, http.StatusInternalServerError, "internal_error")
		default:
			writeJSON(w, http.StatusCreated, AgentTokenCreated{Token: plain, Item: toAgentToken(row, now)})
		}
	}
}

func renameAdminToken(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body AgentTokenRename
		if !decodeJSON(w, r, &body, maxJSONBody, invalidToken) {
			return
		}
		name := strings.TrimSpace(body.Name)
		if name == "" || utf8.RuneCountInString(name) > auth.MaxTokenName {
			auth.WriteError(w, http.StatusBadRequest, invalidToken)
			return
		}
		changeToken(sqlDB, w, r, func(q *db.Queries, id, owner uuid.UUID) (db.AgentToken, audit.Entry, error) {
			row, err := q.RenameAgentToken(r.Context(), db.RenameAgentTokenParams{ID: id, OwnerID: owner, Name: name})
			return row, audit.Entry{Action: "token.rename", TargetType: "token", TargetID: id.String(), Summary: "Token renomeado para " + name}, err
		})
	}
}

func revokeAdminToken(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		changeToken(sqlDB, w, r, func(q *db.Queries, id, owner uuid.UUID) (db.AgentToken, audit.Entry, error) {
			now := time.Now().UTC().Truncate(time.Microsecond)
			row, err := q.RevokeAgentToken(r.Context(), db.RevokeAgentTokenParams{
				ID: id, OwnerID: owner, RevokedAt: sql.NullTime{Time: now, Valid: true},
			})
			if err == nil && !row.RevokedAt.Time.Equal(now) {
				return row, audit.Entry{}, nil // já revogado: idempotente, sem nova auditoria
			}
			return row, audit.Entry{Action: "token.revoke", TargetType: "token", TargetID: id.String(), Summary: "Token revogado"}, err
		})
	}
}

// changeToken roda a mudança num token do próprio admin e a auditoria na mesma
// transação. Token de outro admin é indistinguível de token inexistente (404).
func changeToken(sqlDB *sql.DB, w http.ResponseWriter, r *http.Request, change func(q *db.Queries, id, owner uuid.UUID) (db.AgentToken, audit.Entry, error)) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		auth.WriteError(w, http.StatusBadRequest, invalidToken)
		return
	}
	actor, ok := audit.ActorFrom(r.Context())
	if !ok {
		auth.WriteError(w, http.StatusInternalServerError, "internal_error")
		return
	}
	tx, err := sqlDB.BeginTx(r.Context(), nil)
	if err != nil {
		auth.WriteError(w, http.StatusInternalServerError, "internal_error")
		return
	}
	defer tx.Rollback()

	row, entry, err := change(db.New(tx), id, actor.Account)
	if err == nil && entry.Action != "" {
		err = audit.Record(r.Context(), tx, entry)
	}
	if err == nil {
		err = tx.Commit()
	}
	switch {
	case errors.Is(err, sql.ErrNoRows):
		auth.WriteError(w, http.StatusNotFound, "token_not_found")
	case err != nil:
		auth.WriteError(w, http.StatusInternalServerError, "internal_error")
	case r.Method == http.MethodDelete:
		w.WriteHeader(http.StatusNoContent)
	default:
		writeJSON(w, http.StatusOK, toAgentToken(row, time.Now()))
	}
}
