package httpapi

import (
	"errors"
	"net/http"

	"caminho-de-fe/backend/internal/contentruntime"

	"github.com/go-chi/chi/v5"
)

const sinNotFound = "sin_not_found"

func getSins(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list := rt.ListSins()
		out := SinList{Sins: make([]SinSummary, 0, len(list))}
		for _, s := range list {
			out.Sins = append(out.Sins, SinSummary{Id: s.ID, Title: s.Title, Summary: s.Summary, Nature: EditorialNature(s.Nature)})
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func getSin(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, err := rt.GetSin(chi.URLParam(r, "id"))
		if errors.Is(err, contentruntime.ErrSinNotFound) {
			writeJSON(w, http.StatusNotFound, Error{Error: sinNotFound})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		writeJSON(w, http.StatusOK, Sin{
			Id:           s.ID,
			Title:        s.Title,
			Summary:      s.Summary,
			Temptation:   s.Temptation,
			Virtue:       SinVirtue{Name: s.Virtue.Name, About: s.Virtue.About},
			DailyLife:    s.DailyLife,
			Steps:        s.Steps,
			Examination:  s.Examination,
			BodyMarkdown: s.BodyMarkdown,
			Editorial:    toAPIEditorial(s.Editorial),
			Related:      toAPIRelated(s.Related),
		})
	}
}
