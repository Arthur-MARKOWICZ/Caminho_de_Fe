package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"caminho-de-fe/backend/internal/audit"
	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/db"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const (
	accountsDefaultPageSize = 25
	accountsMaxPageSize     = 100
)

// adminAccountRoutes monta as rotas de contas do grupo admin.
func adminAccountRoutes(r chi.Router, sqlDB *sql.DB) {
	r.Get("/accounts", listAdminAccounts(db.New(sqlDB)))
	r.Post("/accounts/{id}/promote", adminAccountAction(sqlDB, http.StatusOK, promoteAccount))
	r.Post("/accounts/{id}/demote", adminAccountAction(sqlDB, http.StatusOK, demoteAccount))
	r.Post("/accounts/{id}/revoke-sessions", adminAccountAction(sqlDB, http.StatusNoContent, revokeAccountSessions))
	r.Delete("/accounts/{id}", adminAccountAction(sqlDB, http.StatusNoContent, deleteAccount))
}

// listAdminAccounts devolve só identidade, papel e datas: a consulta não toca
// nas tabelas de progresso, favoritos nem XP.
func listAdminAccounts(q *db.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		page, ok1 := intParam(query.Get("page"), 1, 1, 1<<31-1)
		size, ok2 := intParam(query.Get("pageSize"), accountsDefaultPageSize, 1, accountsMaxPageSize)
		if !ok1 || !ok2 {
			auth.WriteError(w, http.StatusBadRequest, "invalid_query")
			return
		}
		var search sql.NullString
		if v := query.Get("q"); v != "" {
			search = sql.NullString{String: v, Valid: true}
		}
		total, err := q.CountAccounts(r.Context(), search)
		if err != nil {
			auth.WriteError(w, http.StatusInternalServerError, "internal_error")
			return
		}
		rows, err := q.ListAccounts(r.Context(), db.ListAccountsParams{
			Q: search, Limit: int32(size), Offset: int32((page - 1) * size),
		})
		if err != nil {
			auth.WriteError(w, http.StatusInternalServerError, "internal_error")
			return
		}
		out := AdminAccountPage{Items: make([]AdminAccount, 0, len(rows)), Page: page, PageSize: size, Total: total}
		for _, row := range rows {
			a := AdminAccount{Id: row.ID.String(), Email: row.Email, Role: row.Role, CreatedAt: row.CreatedAt}
			if t, ok := row.LastSeenAt.(time.Time); ok {
				a.LastSeenAt = &t
			}
			out.Items = append(out.Items, a)
		}
		writeJSON(w, http.StatusOK, out)
	}
}

// accountAction é uma mudança numa conta, feita dentro da transação tx. Devolve
// a entrada de auditoria da ação; o wrapper grava e confirma tudo junto.
type accountAction func(ctx context.Context, tx *sql.Tx, actor, target uuid.UUID) (audit.Entry, error)

// adminAccountAction executa a ação numa transação, grava exatamente um registro
// de auditoria nela e só então confirma. Qualquer erro desfaz ação e registro.
func adminAccountAction(sqlDB *sql.DB, okStatus int, act accountAction) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			auth.WriteError(w, http.StatusBadRequest, "invalid_account_id")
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

		entry, err := act(r.Context(), tx, actor.Account, target)
		if err == nil {
			err = audit.Record(r.Context(), tx, entry)
		}
		var result *AdminAccount
		if err == nil && okStatus == http.StatusOK {
			result, err = readAdminAccount(r.Context(), tx, target)
		}
		if err == nil {
			err = tx.Commit()
		}
		if err != nil {
			writeAccountError(w, err)
			return
		}
		if result != nil {
			writeJSON(w, okStatus, result)
			return
		}
		w.WriteHeader(okStatus)
	}
}

func writeAccountError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrAccountNotFound):
		auth.WriteError(w, http.StatusNotFound, "account_not_found")
	case errors.Is(err, auth.ErrLastAdmin):
		auth.WriteError(w, http.StatusConflict, "last_admin")
	case errors.Is(err, errSelfAction):
		auth.WriteError(w, http.StatusConflict, "self_action")
	case errors.Is(err, auth.ErrNotAdmin):
		auth.WriteError(w, http.StatusConflict, "not_admin")
	default:
		auth.WriteError(w, http.StatusInternalServerError, "internal_error")
	}
}

// errSelfAction: pela API ninguém rebaixa nem exclui a si mesmo (a CLI pode).
var errSelfAction = errors.New("ação sobre a própria conta")

func accountEntry(action, summary string, target uuid.UUID) audit.Entry {
	return audit.Entry{Action: action, TargetType: "account", TargetID: target.String(), Summary: summary}
}

func promoteAccount(ctx context.Context, tx *sql.Tx, _, target uuid.UUID) (audit.Entry, error) {
	return accountEntry("account.promote", "Conta promovida a administradora", target), auth.PromoteTx(ctx, tx, target)
}

func demoteAccount(ctx context.Context, tx *sql.Tx, actor, target uuid.UUID) (audit.Entry, error) {
	if actor == target {
		return audit.Entry{}, errSelfAction
	}
	return accountEntry("account.demote", "Administrador rebaixado a aprendiz", target), auth.DemoteTx(ctx, tx, target)
}

func deleteAccount(ctx context.Context, tx *sql.Tx, actor, target uuid.UUID) (audit.Entry, error) {
	if actor == target {
		return audit.Entry{}, errSelfAction
	}
	return accountEntry("account.delete", "Conta excluída com todos os dados", target), auth.DeleteAccountTx(ctx, tx, target)
}

func revokeAccountSessions(ctx context.Context, tx *sql.Tx, _, target uuid.UUID) (audit.Entry, error) {
	q := db.New(tx)
	if _, err := q.GetLearnerByID(ctx, target); errors.Is(err, sql.ErrNoRows) {
		return audit.Entry{}, auth.ErrAccountNotFound
	} else if err != nil {
		return audit.Entry{}, err
	}
	return accountEntry("account.revoke_sessions", "Todas as sessões da conta revogadas", target), auth.RevokeAllTx(ctx, q, target)
}

func readAdminAccount(ctx context.Context, tx *sql.Tx, id uuid.UUID) (*AdminAccount, error) {
	row, err := db.New(tx).GetLearnerByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &AdminAccount{Id: row.ID.String(), Email: row.Email, Role: row.Role, CreatedAt: row.CreatedAt}, nil
}
