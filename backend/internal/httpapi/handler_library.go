package httpapi

import (
	"errors"
	"net/http"

	"caminho-de-fe/backend/internal/contentruntime"

	"github.com/go-chi/chi/v5"
)

const libraryEntryNotFound = "library_entry_not_found"

func getLibrary(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, toAPILibrary(rt.ListLibrary()))
	}
}

func getLibraryEntry(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		entry, err := rt.GetLibraryEntry(chi.URLParam(r, "id"))
		if errors.Is(err, contentruntime.ErrLibraryEntryNotFound) {
			writeJSON(w, http.StatusNotFound, Error{Error: libraryEntryNotFound})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		writeJSON(w, http.StatusOK, LibraryEntry{
			Id:           entry.ID,
			Title:        entry.Title,
			CategoryId:   entry.CategoryID,
			Summary:      entry.Summary,
			BodyMarkdown: entry.BodyMarkdown,
			Editorial:    toAPIEditorial(entry.Editorial),
			Related:      toAPIRelated(entry.Related),
		})
	}
}

func getGlossary(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		terms := rt.ListGlossary()
		out := Glossary{Terms: make([]GlossaryTerm, 0, len(terms))}
		for _, t := range terms {
			out.Terms = append(out.Terms, GlossaryTerm{
				Id:                 t.ID,
				Term:               t.Term,
				DefinitionMarkdown: t.DefinitionMarkdown,
				Editorial:          toAPIEditorial(t.Editorial),
			})
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func toAPILibrary(lib contentruntime.Library) Library {
	out := Library{
		Categories: make([]LibraryCategory, 0, len(lib.Categories)),
		Entries:    make([]LibraryEntrySummary, 0, len(lib.Entries)),
	}
	for _, c := range lib.Categories {
		out.Categories = append(out.Categories, LibraryCategory{Id: c.ID, Title: c.Title})
	}
	for _, e := range lib.Entries {
		out.Entries = append(out.Entries, LibraryEntrySummary{
			Id:         e.ID,
			Title:      e.Title,
			CategoryId: e.CategoryID,
			Summary:    e.Summary,
			Nature:     EditorialNature(e.Nature),
		})
	}
	return out
}
