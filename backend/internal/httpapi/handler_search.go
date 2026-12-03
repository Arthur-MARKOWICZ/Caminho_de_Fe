package httpapi

import (
	"errors"
	"net/http"

	"caminho-de-fe/backend/internal/contentruntime"
)

const invalidQuery = "invalid_query"

func searchContent(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		found, err := rt.Search(r.URL.Query().Get("q"))
		if errors.Is(err, contentruntime.ErrQueryTooShort) {
			writeJSON(w, http.StatusBadRequest, Error{Error: invalidQuery})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		results := make([]SearchResult, 0, len(found.Results))
		for _, h := range found.Results {
			results = append(results, SearchResult{
				Kind: SearchResultKind(h.Kind), Id: h.ID, Title: h.Title, Snippet: h.Snippet, Path: h.Path,
			})
		}
		writeJSON(w, http.StatusOK, SearchResults{Results: results, Total: found.Total})
	}
}
