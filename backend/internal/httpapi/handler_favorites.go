package httpapi

import (
	"errors"
	"net/http"

	"caminho-de-fe/backend/internal/contentruntime"

	"github.com/go-chi/chi/v5"
)

const invalidFavoriteKind = "invalid_favorite_kind"
const favoriteTargetNotFound = "favorite_target_not_found"

func listFavorites(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		favorites, err := rt.ListFavorites(r.Context(), learnerOf(r))
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		out := make([]Favorite, 0, len(favorites))
		for _, fav := range favorites {
			out = append(out, toAPIFavorite(fav))
		}
		writeJSON(w, http.StatusOK, FavoriteList{Favorites: out})
	}
}

func addFavorite(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		kind := contentruntime.FavoriteKind(chi.URLParam(r, "kind"))
		err := rt.AddFavorite(r.Context(), learnerOf(r), kind, chi.URLParam(r, "id"))
		writeFavoriteWrite(w, err)
	}
}

func removeFavorite(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		kind := contentruntime.FavoriteKind(chi.URLParam(r, "kind"))
		err := rt.RemoveFavorite(r.Context(), learnerOf(r), kind, chi.URLParam(r, "id"))
		writeFavoriteWrite(w, err)
	}
}

func writeFavoriteWrite(w http.ResponseWriter, err error) {
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, contentruntime.ErrInvalidFavoriteKind):
		writeJSON(w, http.StatusBadRequest, Error{Error: invalidFavoriteKind})
	case errors.Is(err, contentruntime.ErrFavoriteTargetNotFound):
		writeJSON(w, http.StatusNotFound, Error{Error: favoriteTargetNotFound})
	default:
		writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
	}
}

func toAPIFavorite(fav contentruntime.Favorite) Favorite {
	var title *string
	if fav.Available {
		t := fav.Title
		title = &t
	}
	return Favorite{
		Kind:       FavoriteKind(fav.Kind),
		Id:         fav.ID,
		Title:      title,
		Available:  fav.Available,
		AddedAt:    fav.AddedAt,
		LessonPath: toAPIActivityPath(fav.LessonPath),
	}
}
