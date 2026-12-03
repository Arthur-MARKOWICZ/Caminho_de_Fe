package httpapi

import (
	"context"
	"net/http"

	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/metrics"

	"github.com/go-chi/chi/v5"
)

// adminMetricsRoutes serve os mesmos agregados de `server metrics`, pelo mesmo
// pacote (internal/metrics), só leitura e com a mesma máscara "<5".
func adminMetricsRoutes(r chi.Router, rt *contentruntime.Runtime) {
	sqlDB := rt.DB()
	r.Get("/metrics/active", func(w http.ResponseWriter, r *http.Request) {
		days, ok := intParam(r.URL.Query().Get("days"), 30, 1, metrics.MaxDays)
		if !ok {
			auth.WriteError(w, http.StatusBadRequest, "invalid_query")
			return
		}
		writeMetrics(w, func() (any, error) { return metrics.Active(r.Context(), sqlDB, days) })
	})
	r.Get("/metrics/completion", func(w http.ResponseWriter, r *http.Request) {
		writeMetrics(w, func() (any, error) {
			return metrics.Completion(r.Context(), sqlDB, func(context.Context) (map[string]string, error) {
				return rt.LessonPaths(), nil
			})
		})
	})
	r.Get("/metrics/quiz", func(w http.ResponseWriter, r *http.Request) {
		limit, ok := intParam(r.URL.Query().Get("limit"), 20, 1, 1<<31-1)
		if !ok {
			auth.WriteError(w, http.StatusBadRequest, "invalid_query")
			return
		}
		writeMetrics(w, func() (any, error) { return metrics.Quiz(r.Context(), sqlDB, limit) })
	})
}

func writeMetrics(w http.ResponseWriter, get func() (any, error)) {
	data, err := get()
	if err != nil {
		auth.WriteError(w, http.StatusInternalServerError, "internal_error")
		return
	}
	writeJSON(w, http.StatusOK, data)
}
