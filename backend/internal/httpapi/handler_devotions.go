package httpapi

import (
	"errors"
	"net/http"

	"caminho-de-fe/backend/internal/contentruntime"

	"github.com/go-chi/chi/v5"
)

const devotionNotFound = "devotion_not_found"

func getDevotions(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list := rt.ListDevotions()
		out := DevotionList{Devotions: make([]DevotionSummary, 0, len(list))}
		for _, d := range list {
			out.Devotions = append(out.Devotions, DevotionSummary{Id: d.ID, Title: d.Title, Summary: d.Summary, Nature: EditorialNature(d.Nature)})
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func getDevotion(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, err := rt.GetDevotion(chi.URLParam(r, "id"))
		if errors.Is(err, contentruntime.ErrDevotionNotFound) {
			writeJSON(w, http.StatusNotFound, Error{Error: devotionNotFound})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		out := Devotion{
			Id:           d.ID,
			Title:        d.Title,
			Summary:      d.Summary,
			BodyMarkdown: d.BodyMarkdown,
			Opening:      toAPISteps(d.Opening),
			Decade:       toAPISteps(d.Decade),
			Closing:      toAPISteps(d.Closing),
			Groups:       make([]MysteryGroup, 0, len(d.Groups)),
			Editorial:    toAPIEditorial(d.Editorial),
		}
		for _, g := range d.Groups {
			mysteries := make([]Mystery, 0, len(g.Mysteries))
			for _, m := range g.Mysteries {
				mysteries = append(mysteries, Mystery{Title: m.Title, Reference: m.Reference})
			}
			out.Groups = append(out.Groups, MysteryGroup{Id: g.ID, Name: g.Name, Weekdays: g.Weekdays, Mysteries: mysteries})
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func toAPISteps(steps []contentruntime.DevotionStep) []DevotionStep {
	out := make([]DevotionStep, 0, len(steps))
	for _, s := range steps {
		step := DevotionStep{Times: s.Times}
		if s.Prayer != nil {
			step.Prayer = &DevotionPrayer{Id: s.Prayer.ID, Title: s.Prayer.Title, BodyMarkdown: s.Prayer.BodyMarkdown}
		}
		if s.Instruction != "" {
			step.Instruction = &s.Instruction
		}
		out = append(out, step)
	}
	return out
}
