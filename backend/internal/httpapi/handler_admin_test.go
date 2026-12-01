package httpapi

import (
	"net/http"
	"testing"

	"caminho-de-fe/backend/internal/auth"

	"github.com/go-chi/chi/v5"
)

func TestAdminGroupGuard(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	learner := rg.register(t)
	adminTok := registerAs(t, rg, "chefe@example.com", true)

	const path = "/api/v1/admin/ping"
	if rec := rg.do("GET", path, "", nil); rec.Code != http.StatusUnauthorized || rec.errCode(t) != "auth_required" {
		t.Errorf("sem sessão = %d %s; want 401 auth_required", rec.Code, rec.Body)
	}
	if rec := rg.do("GET", path, "", bearer(learner)); rec.Code != http.StatusForbidden || rec.errCode(t) != "forbidden" {
		t.Errorf("aprendiz = %d %s; want 403 forbidden", rec.Code, rec.Body)
	}
	if rec := rg.do("GET", path, "", bearer(adminTok)); rec.Code != http.StatusOK {
		t.Errorf("admin = %d %s; want 200", rec.Code, rec.Body)
	}
}

// Uma rota registrada depois no grupo já nasce protegida.
func TestAdminRouteAddedLaterIsGuarded(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	learner := rg.register(t)
	adminTok := registerAs(t, rg, "chefe@example.com", true)

	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(rg.a.CheckOrigin, rg.a.Identify)
		mountAdmin(r, rg.a, func(r chi.Router) {
			r.Get("/depois", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
		})
	})
	rg.h = r

	if rec := rg.do("GET", "/api/v1/admin/depois", "", nil); rec.Code != http.StatusUnauthorized || rec.errCode(t) != "auth_required" {
		t.Errorf("sem sessão = %d; want 401 auth_required", rec.Code)
	}
	if rec := rg.do("GET", "/api/v1/admin/depois", "", bearer(learner)); rec.Code != http.StatusForbidden || rec.errCode(t) != "forbidden" {
		t.Errorf("aprendiz = %d; want 403 forbidden", rec.Code)
	}
	if rec := rg.do("GET", "/api/v1/admin/depois", "", bearer(adminTok)); rec.Code != http.StatusNoContent {
		t.Errorf("admin = %d; want 204", rec.Code)
	}
}

// registerAs cria uma conta (promovendo-a se admin) e devolve o token da sessão.
func registerAs(t *testing.T, rg authRig, email string, admin bool) string {
	t.Helper()
	acc, err := rg.a.Service.Register(bg, email, "senha longa 1")
	if err != nil {
		t.Fatal(err)
	}
	if admin {
		if _, err := rg.rt.DB().Exec(`UPDATE learner SET role = 'admin' WHERE id = $1`, acc.ID); err != nil {
			t.Fatal(err)
		}
	}
	token, _, err := rg.a.Sessions.Issue(bg, acc.ID, "teste")
	if err != nil {
		t.Fatal(err)
	}
	return token
}
