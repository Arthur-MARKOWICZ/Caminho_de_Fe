package httpapi

import (
	"database/sql"
	"net/http"
	"strconv"

	"caminho-de-fe/backend/internal/audit"
	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/db"

	"github.com/google/uuid"

	"github.com/go-chi/chi/v5"
)

// mountAdmin monta /admin dentro do roteador atual com RequireAdmin no grupo
// inteiro: toda rota registrada em routes (ou depois, no mesmo grupo) já nasce
// protegida, sem configuração por rota.
func mountAdmin(r chi.Router, a *auth.Auth, routes func(chi.Router)) {
	r.Route("/admin", func(r chi.Router) {
		r.Use(a.RequireAdmin)
		r.Use(withScope)
		r.Use(withActor)
		routes(r)
	})
}

// adminRoutes são as rotas do grupo administrativo.
func adminRoutes(rt *contentruntime.Runtime) func(chi.Router) {
	sqlDB := rt.DB()
	return func(r chi.Router) {
		adminContentRoutes(r, sqlDB, rt.Reload)
		r.Get("/audit", listAdminAudit(db.New(sqlDB)))
		adminAccountRoutes(r, sqlDB)
		adminReportRoutes(r, sqlDB)
		adminMetricsRoutes(r, rt)
		adminTokenRoutes(r, sqlDB)
		adminPing(r)
	}
}

// withActor põe no context o autor (conta e canal) que audit.Record grava.
// Roda depois de RequireAdmin, então a conta existe. O canal é `session` ou, para
// token de agente, `token <id>`.
func withActor(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id, ok := auth.LearnerFrom(r.Context()); ok {
			channel := audit.ChannelSession
			if cred := auth.CredentialFrom(r.Context()); cred.Kind == auth.CredentialToken {
				channel = audit.ChannelToken(cred.TokenID)
			}
			r = r.WithContext(audit.WithActor(r.Context(), audit.Actor{Account: id, Channel: channel}))
		}
		next.ServeHTTP(w, r)
	})
}

func adminPing(r chi.Router) {
	r.Get("/ping", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})
}

const (
	auditDefaultPageSize = 25
	auditMaxPageSize     = 100
)

// listAdminAudit é somente leitura: só GET existe; outros métodos dão 405.
func listAdminAudit(q *db.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		page, ok1 := intParam(query.Get("page"), 1, 1, 1<<31-1)
		size, ok2 := intParam(query.Get("pageSize"), auditDefaultPageSize, 1, auditMaxPageSize)
		if !ok1 || !ok2 {
			auth.WriteError(w, http.StatusBadRequest, "invalid_query")
			return
		}
		var f db.CountAdminAuditParams
		if v := query.Get("action"); v != "" {
			f.Action = sql.NullString{String: v, Valid: true}
		}
		if v := query.Get("accountId"); v != "" {
			id, err := uuid.Parse(v)
			if err != nil {
				auth.WriteError(w, http.StatusBadRequest, "invalid_query")
				return
			}
			f.ActorID = uuid.NullUUID{UUID: id, Valid: true}
		}
		total, err := q.CountAdminAudit(r.Context(), f)
		if err != nil {
			auth.WriteError(w, http.StatusInternalServerError, "internal_error")
			return
		}
		rows, err := q.ListAdminAudit(r.Context(), db.ListAdminAuditParams{
			Action: f.Action, ActorID: f.ActorID,
			Limit: int32(size), Offset: int32((page - 1) * size),
		})
		if err != nil {
			auth.WriteError(w, http.StatusInternalServerError, "internal_error")
			return
		}
		out := AuditPage{Items: make([]AuditEntry, 0, len(rows)), Page: page, PageSize: size, Total: total}
		for _, row := range rows {
			out.Items = append(out.Items, AuditEntry{
				Id: row.ID, AccountId: row.ActorID.String(), Channel: row.Channel,
				Action: row.Action, TargetType: row.TargetType, TargetId: row.TargetID,
				Summary: row.Summary, CreatedAt: row.CreatedAt,
			})
		}
		writeJSON(w, http.StatusOK, out)
	}
}

// intParam lê um inteiro opcional em [min, max]; vazio devolve def.
func intParam(raw string, def, min, max int) (int, bool) {
	if raw == "" {
		return def, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < min || n > max {
		return 0, false
	}
	return n, true
}
