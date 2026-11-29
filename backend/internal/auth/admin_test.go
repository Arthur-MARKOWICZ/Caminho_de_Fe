package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"caminho-de-fe/backend/internal/db"
)

func newAccount(t *testing.T, q *db.Queries, email string) Account {
	t.Helper()
	acc, err := NewService(q).Register(ctx, email, "senha longa 1")
	if err != nil {
		t.Fatal(err)
	}
	return acc
}

func roleOf(t *testing.T, q *db.Queries, email string) string {
	t.Helper()
	row, err := q.GetLearnerByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	return row.Role
}

func TestRequireAdminGuards(t *testing.T) {
	q, sqlDB, _ := testStore(t)
	a := New(NewService(q), NewDBSessions(q), Config{})
	admin := newAccount(t, q, "admin@example.com")
	learner := newAccount(t, q, "aprendiz@example.com")
	if err := Promote(ctx, sqlDB, admin.Email); err != nil {
		t.Fatal(err)
	}
	adminTok, _, _ := a.Sessions.Issue(ctx, admin.ID, "")
	learnerTok, _, _ := a.Sessions.Issue(ctx, learner.ID, "")

	// Rota de teste atrás de Identify e RequireAdmin.
	h := a.Identify(a.RequireAdmin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})))
	status := func(tok string) (int, string) {
		req := httptest.NewRequest("GET", "/", nil)
		if tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}

	if code, body := status(""); code != 401 || body != "{\"error\":\"auth_required\"}\n" {
		t.Errorf("sem sessão = %d %q", code, body)
	}
	if code, body := status(learnerTok); code != 403 || body != "{\"error\":\"forbidden\"}\n" {
		t.Errorf("learner = %d %q", code, body)
	}
	if code, _ := status(adminTok); code != 204 {
		t.Errorf("admin = %d; want 204", code)
	}
	// Admin rebaixado entre duas requisições: a mesma sessão passa a ser 403.
	newAccount(t, q, "outro@example.com")
	if err := Promote(ctx, sqlDB, "outro@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := Demote(ctx, sqlDB, admin.Email); err != nil {
		t.Fatal(err)
	}
	if code, _ := status(adminTok); code != 403 {
		t.Errorf("admin rebaixado = %d; want 403", code)
	}
}

func TestPromoteAndDemote(t *testing.T) {
	q, sqlDB, _ := testStore(t)
	newAccount(t, q, "a@example.com")
	newAccount(t, q, "b@example.com")
	if err := Promote(ctx, sqlDB, " A@Example.com "); err != nil {
		t.Fatal(err)
	}
	if err := Promote(ctx, sqlDB, "a@example.com"); err != nil {
		t.Errorf("promover de novo: %v", err)
	}
	if err := Promote(ctx, sqlDB, "ninguem@example.com"); !errors.Is(err, ErrAccountNotFound) {
		t.Errorf("conta inexistente: %v", err)
	}
	if err := Demote(ctx, sqlDB, "a@example.com"); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("último admin: %v", err)
	}
	if got := roleOf(t, q, "a@example.com"); got != RoleAdmin {
		t.Errorf("último admin virou %q", got)
	}
	if err := Demote(ctx, sqlDB, "b@example.com"); !errors.Is(err, ErrNotAdmin) {
		t.Errorf("rebaixar learner: %v", err)
	}
	if err := Promote(ctx, sqlDB, "b@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := Demote(ctx, sqlDB, "a@example.com"); err != nil {
		t.Fatal(err)
	}
	if roleOf(t, q, "a@example.com") != RoleLearner || roleOf(t, q, "b@example.com") != RoleAdmin {
		t.Error("papéis depois do demote errados")
	}
}

func TestConcurrentDemotesKeepOneAdmin(t *testing.T) {
	q, sqlDB, _ := testStore(t)
	newAccount(t, q, "a@example.com")
	newAccount(t, q, "b@example.com")
	for _, e := range []string{"a@example.com", "b@example.com"} {
		if err := Promote(ctx, sqlDB, e); err != nil {
			t.Fatal(err)
		}
	}
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i, e := range []string{"a@example.com", "b@example.com"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = Demote(ctx, sqlDB, e)
		}()
	}
	wg.Wait()
	var admins int
	if err := sqlDB.QueryRowContext(ctx, `SELECT count(*) FROM learner WHERE role = 'admin'`).Scan(&admins); err != nil {
		t.Fatal(err)
	}
	if admins != 1 {
		t.Fatalf("admins = %d (erros %v); want 1", admins, errs)
	}
	if (errs[0] == nil) == (errs[1] == nil) || (errs[0] != nil && !errors.Is(errs[0], ErrLastAdmin)) || (errs[1] != nil && !errors.Is(errs[1], ErrLastAdmin)) {
		t.Errorf("erros = %v; want um sucesso e um ErrLastAdmin", errs)
	}
}
