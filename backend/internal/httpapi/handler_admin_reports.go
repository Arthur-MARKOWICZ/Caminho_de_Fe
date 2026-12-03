package httpapi

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"caminho-de-fe/backend/internal/audit"
	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/db"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const (
	reportsDefaultPageSize = 25
	reportsMaxPageSize     = 100
	maxReportNote          = 1000
	invalidReportState     = "invalid_report_state"
)

var (
	reportStates = map[string]bool{"open": true, "resolved": true, "dismissed": true}
	reportKinds  = map[string]bool{"lesson": true, "library": true, "glossary": true, "timeline": true, "quiz": true}
)

func adminReportRoutes(r chi.Router, sqlDB *sql.DB) {
	r.Get("/reports", listAdminReports(db.New(sqlDB)))
	r.Post("/reports/{id}/state", setAdminReportState(sqlDB))
}

func toAdminReport(row db.ListContentReportsRow) AdminReport {
	out := AdminReport{
		Id: row.ID, CreatedAt: row.CreatedAt, Kind: ReportKind(row.Kind), ItemId: row.ItemID,
		Problem: ReportProblem(row.Problem), Body: row.Body, State: ReportState(row.State), Note: row.Note,
		Email: optionalString(row.ContactEmail.String),
	}
	if row.LearnerID.Valid {
		out.AccountId = optionalString(row.LearnerID.UUID.String())
	}
	return out
}

func listAdminReports(q *db.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		page, ok1 := intParam(query.Get("page"), 1, 1, 1<<31-1)
		size, ok2 := intParam(query.Get("pageSize"), reportsDefaultPageSize, 1, reportsMaxPageSize)
		state, kind := query.Get("state"), query.Get("kind")
		if !ok1 || !ok2 || (state != "" && !reportStates[state]) || (kind != "" && !reportKinds[kind]) {
			auth.WriteError(w, http.StatusBadRequest, "invalid_query")
			return
		}
		f := db.CountContentReportsParams{
			State: sql.NullString{String: state, Valid: state != ""},
			Kind:  sql.NullString{String: kind, Valid: kind != ""},
		}
		total, err := q.CountContentReports(r.Context(), f)
		if err != nil {
			auth.WriteError(w, http.StatusInternalServerError, "internal_error")
			return
		}
		rows, err := q.ListContentReports(r.Context(), db.ListContentReportsParams{
			State: f.State, Kind: f.Kind, Limit: int32(size), Offset: int32((page - 1) * size),
		})
		if err != nil {
			auth.WriteError(w, http.StatusInternalServerError, "internal_error")
			return
		}
		out := AdminReportPage{Items: make([]AdminReport, 0, len(rows)), Page: page, PageSize: size, Total: total}
		for _, row := range rows {
			out.Items = append(out.Items, toAdminReport(row))
		}
		writeJSON(w, http.StatusOK, out)
	}
}

// setAdminReportState muda o estado e grava a auditoria na mesma transação.
func setAdminReportState(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil || id < 1 {
			auth.WriteError(w, http.StatusBadRequest, invalidReportState)
			return
		}
		var body ReportStateChange
		if !decodeJSON(w, r, &body, maxJSONBody, invalidReportState) {
			return
		}
		var note string
		if body.Note != nil {
			note = strings.TrimSpace(*body.Note)
		}
		if !reportStates[string(body.State)] || utf8.RuneCountInString(note) > maxReportNote {
			auth.WriteError(w, http.StatusBadRequest, invalidReportState)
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

		row, err := db.New(tx).SetContentReportState(r.Context(), db.SetContentReportStateParams{
			ID: id, State: string(body.State), Note: note, StateChangedBy: uuid.NullUUID{UUID: actor.Account, Valid: true},
		})
		if errors.Is(err, sql.ErrNoRows) {
			auth.WriteError(w, http.StatusNotFound, "report_not_found")
			return
		}
		if err == nil {
			summary := "Reporte marcado como " + string(body.State)
			if note != "" {
				summary += ": " + note
			}
			err = audit.Record(r.Context(), tx, audit.Entry{
				Action: "report.state", TargetType: "report", TargetID: strconv.FormatInt(id, 10), Summary: summary,
			})
		}
		if err == nil {
			err = tx.Commit()
		}
		if err != nil {
			auth.WriteError(w, http.StatusInternalServerError, "internal_error")
			return
		}
		writeJSON(w, http.StatusOK, toAdminReport(db.ListContentReportsRow(row)))
	}
}
