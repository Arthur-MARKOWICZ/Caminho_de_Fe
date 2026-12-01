package httpapi

import (
	"errors"
	"net/http"

	"caminho-de-fe/backend/internal/contentruntime"
)

const (
	// maxReportBodyBytes limita o corpo do reporte (8 KiB).
	maxReportBodyBytes   = 8 << 10
	invalidReport        = "invalid_report"
	reportTargetNotFound = "report_target_not_found"
)

func submitReport(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body ReportSubmission
		if !decodeJSON(w, r, &body, maxReportBodyBytes, invalidReport) {
			return
		}
		in := contentruntime.ReportInput{Kind: string(body.Kind), ID: body.Id, Problem: string(body.Problem), Body: body.Body}
		if body.Email != nil {
			in.Email = *body.Email
		}
		err := rt.CreateReport(r.Context(), learnerOf(r), in)
		switch {
		case err == nil:
			w.WriteHeader(http.StatusCreated)
		case errors.Is(err, contentruntime.ErrInvalidReport):
			writeJSON(w, http.StatusBadRequest, Error{Error: invalidReport})
		case errors.Is(err, contentruntime.ErrReportTargetNotFound):
			writeJSON(w, http.StatusNotFound, Error{Error: reportTargetNotFound})
		default:
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
		}
	}
}
