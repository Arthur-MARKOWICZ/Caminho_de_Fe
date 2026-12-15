package httpapi

import (
	"errors"
	"net/http"

	"caminho-de-fe/backend/internal/contentruntime"

	"github.com/go-chi/chi/v5"
)

const prayerNotFound = "prayer_not_found"

func getPrayers(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list := rt.ListPrayers()
		out := PrayerList{Prayers: make([]PrayerSummary, 0, len(list))}
		for _, p := range list {
			out.Prayers = append(out.Prayers, PrayerSummary{Id: p.ID, Title: p.Title, Summary: p.Summary, Nature: EditorialNature(p.Nature)})
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func getPrayer(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, err := rt.GetPrayer(chi.URLParam(r, "id"))
		if errors.Is(err, contentruntime.ErrPrayerNotFound) {
			writeJSON(w, http.StatusNotFound, Error{Error: prayerNotFound})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		out := Prayer{
			Id:           p.ID,
			Title:        p.Title,
			Summary:      p.Summary,
			BodyMarkdown: p.BodyMarkdown,
			Editorial:    toAPIEditorial(p.Editorial),
			Related:      toAPIRelated(p.Related),
		}
		if p.OriginMarkdown != "" {
			out.Origin = &p.OriginMarkdown
		}
		if p.Latin != "" {
			out.Latin = &p.Latin
		}
		writeJSON(w, http.StatusOK, out)
	}
}
