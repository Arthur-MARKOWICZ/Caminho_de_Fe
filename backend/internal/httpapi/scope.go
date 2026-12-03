package httpapi

import (
	"net/http"

	"caminho-de-fe/backend/internal/auth"

	"github.com/go-chi/chi/v5"
)

// tokenAllowed é a lista de permissão do escopo `content_draft`: o que um token
// de agente pode chamar sob /api/v1/admin, como "MÉTODO padrão-de-rota". O que
// não está aqui responde 403 para token, então uma rota admin nova nasce negada.
// Ler todo o conteúdo e escrever só rascunho: criar/editar item e enviar para
// revisão. Publicar, despublicar, devolver e restaurar ficam de fora de propósito.
var tokenAllowed = map[string]bool{
	"GET /api/v1/admin/content/items":        true,
	"GET /api/v1/admin/content/item":         true,
	"GET /api/v1/admin/content/item/history": true,
	"GET /api/v1/admin/content/item/version": true,
	"GET /api/v1/admin/content/item/compare": true,
	"PUT /api/v1/admin/content/item":         true,
	"POST /api/v1/admin/content/item/submit": true,
}

// withScope aplica tokenAllowed às credenciais de token; a sessão passa direto.
// O padrão da rota é resolvido contra o roteador (não o caminho cru), então um
// segmento como {id} não contorna a lista. Roda depois de RequireAdmin.
func withScope(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cred := auth.CredentialFrom(r.Context()); cred.Kind == auth.CredentialToken {
			if cred.Scope != auth.ScopeContentDraft || !tokenMayCall(r) {
				auth.WriteError(w, http.StatusForbidden, "forbidden")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func tokenMayCall(r *http.Request) bool {
	rctx := chi.RouteContext(r.Context())
	if rctx == nil || rctx.Routes == nil {
		return false
	}
	probe := chi.NewRouteContext()
	if !rctx.Routes.Match(probe, r.Method, r.URL.Path) {
		return false
	}
	return tokenAllowed[r.Method+" "+probe.RoutePattern()]
}
