package httpapi

import (
	"errors"
	"net/http"

	"caminho-de-fe/backend/internal/contentruntime"

	"github.com/go-chi/chi/v5"
)

const virtueNotFound = "virtue_not_found"

func getVirtues(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list := rt.ListVirtues()
		out := VirtueList{Virtues: make([]VirtueSummary, 0, len(list))}
		for _, v := range list {
			out.Virtues = append(out.Virtues, VirtueSummary{Id: v.ID, Title: v.Title, Summary: v.Summary, Group: VirtueGroup(v.Group), Nature: EditorialNature(v.Nature)})
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func getVirtue(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, err := rt.GetVirtue(chi.URLParam(r, "id"))
		if errors.Is(err, contentruntime.ErrVirtueNotFound) {
			writeJSON(w, http.StatusNotFound, Error{Error: virtueNotFound})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		practices := make([]VirtuePractice, 0, len(v.Practices))
		for _, p := range v.Practices {
			practices = append(practices, VirtuePractice{Area: p.Area, Example: p.Example})
		}
		out := Virtue{
			Id:           v.ID,
			Title:        v.Title,
			Summary:      v.Summary,
			Group:        VirtueGroup(v.Group),
			BodyMarkdown: v.BodyMarkdown,
			Practices:    practices,
			Purpose:      v.Purpose,
			Examination:  append([]string{}, v.Examination...),
			Editorial:    toAPIEditorial(v.Editorial),
			Related:      toAPIRelated(v.Related),
		}
		if o := v.Opposites; o != nil {
			out.Opposites = &VirtueOpposites{Lack: o.Lack}
			if o.Excess != "" {
				out.Opposites.Excess = &o.Excess
			}
		}
		writeJSON(w, http.StatusOK, out)
	}
}
