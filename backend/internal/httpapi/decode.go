package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
)

const (
	// maxJSONBody limita corpos de auth, atividade e quiz (~64 KiB).
	maxJSONBody = 64 << 10
	// maxContentBody limita escritas de conteúdo CMS (1 MiB).
	maxContentBody = 1 << 20
	bodyTooLarge   = "body_too_large"
)

// decodeJSON lê o corpo com MaxBytesReader. Estouro → 413 body_too_large;
// JSON inválido → 400 com invalidCode.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64, invalidCode string) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		if isBodyTooLarge(err) {
			writeJSON(w, http.StatusRequestEntityTooLarge, Error{Error: bodyTooLarge})
			return false
		}
		writeJSON(w, http.StatusBadRequest, Error{Error: invalidCode})
		return false
	}
	return true
}

func isBodyTooLarge(err error) bool {
	var maxErr *http.MaxBytesError
	return errors.As(err, &maxErr)
}
