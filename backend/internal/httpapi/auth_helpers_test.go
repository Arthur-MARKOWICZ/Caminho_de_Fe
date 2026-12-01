package httpapi

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/db"
)

// anonymousHeader faz o roteador de teste não injetar a sessão padrão.
const anonymousHeader = "X-Test-Anonymous"

// testAuth monta o Auth de rt com o cookie sem Secure (httptest é http).
func testAuth(rt *contentruntime.Runtime) *auth.Auth {
	q := db.New(rt.DB())
	return auth.New(auth.NewService(q), auth.NewDBSessions(q), auth.Config{InsecureCookie: true})
}

// newRouter devolve NewRouter(rt, a, webDir) como os testes de conteúdo usam:
// toda requisição sem Authorization entra com a sessão de uma conta de teste,
// a menos que leve o cabeçalho anonymousHeader. Testes de auth usam NewRouter direto.
func newRouter(t *testing.T, rt *contentruntime.Runtime, webDir string) http.Handler {
	t.Helper()
	a := testAuth(rt)
	acc, err := a.Service.Register(bg, "padrao@example.com", "senha padrao 123")
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := a.Sessions.Issue(bg, acc.ID, "teste")
	if err != nil {
		t.Fatal(err)
	}
	inner := NewRouterWith(rt, a, webDir, RouterOptions{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" && r.Header.Get(anonymousHeader) == "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		inner.ServeHTTP(w, r)
	})
}

var bg = context.Background()
