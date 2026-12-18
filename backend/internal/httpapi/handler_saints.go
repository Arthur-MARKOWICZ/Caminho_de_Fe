package httpapi

import (
	"errors"
	"net/http"

	"caminho-de-fe/backend/internal/contentruntime"

	"github.com/go-chi/chi/v5"
)

const saintNotFound = "saint_not_found"

func getSaints(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list := rt.ListSaints()
		out := SaintList{Saints: make([]SaintSummary, 0, len(list))}
		for _, s := range list {
			out.Saints = append(out.Saints, SaintSummary{Id: s.ID, Title: s.Title, Summary: s.Summary, Nature: EditorialNature(s.Nature)})
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func getSaint(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, err := rt.GetSaint(chi.URLParam(r, "id"))
		if errors.Is(err, contentruntime.ErrSaintNotFound) {
			writeJSON(w, http.StatusNotFound, Error{Error: saintNotFound})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		works := make([]SaintWork, 0, len(s.Works))
		for _, w := range s.Works {
			works = append(works, SaintWork{Title: w.Title, About: w.About})
		}
		out := Saint{
			Id:           s.ID,
			Title:        s.Title,
			Summary:      s.Summary,
			KnownFor:     s.KnownFor,
			BodyMarkdown: s.BodyMarkdown,
			Patronage:    append([]string{}, s.Patronage...),
			Works:        works,
			Editorial:    toAPIEditorial(s.Editorial),
			Related:      toAPIRelated(s.Related),
		}
		if s.Epoch != "" {
			out.Epoch = &s.Epoch
		}
		if s.Tradition != "" {
			out.Tradition = &s.Tradition
		}
		if s.Prayer != nil {
			out.Prayer = &SaintPrayer{Name: s.Prayer.Name, About: s.Prayer.About}
		}
		writeJSON(w, http.StatusOK, out)
	}
}
