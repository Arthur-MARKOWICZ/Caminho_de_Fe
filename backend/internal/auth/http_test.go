package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func testAuth(t *testing.T, cfg Config) (*Auth, uuid.UUID) {
	q, _, id := testStore(t)
	s := NewDBSessions(q)
	return New(NewService(q), s, cfg), id
}

func whoAmI() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := LearnerFrom(r.Context())
		if !ok {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_, _ = w.Write([]byte(id.String()))
	})
}

func TestIdentifyAcceptsBearerAndCookie(t *testing.T) {
	a, id := testAuth(t, Config{})
	tok, _, err := a.Sessions.Issue(ctx, id, "")
	if err != nil {
		t.Fatal(err)
	}
	h := a.Identify(whoAmI())

	bearer := httptest.NewRequest("GET", "/", nil)
	bearer.Header.Set("Authorization", "Bearer "+tok)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, bearer)
	if rec.Body.String() != id.String() {
		t.Errorf("Bearer: corpo %q; want %s", rec.Body.String(), id)
	}

	cookie := httptest.NewRequest("GET", "/", nil)
	cookie.AddCookie(&http.Cookie{Name: CookieName, Value: tok})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, cookie)
	if rec.Body.String() != id.String() {
		t.Errorf("cookie: corpo %q; want %s", rec.Body.String(), id)
	}

	bad := httptest.NewRequest("GET", "/", nil)
	bad.Header.Set("Authorization", "Bearer errado")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, bad)
	if rec.Code != http.StatusNoContent {
		t.Errorf("token inválido não deve identificar: %d", rec.Code)
	}
}

func TestRequireAnswers401WithoutSession(t *testing.T) {
	a, _ := testAuth(t, Config{})
	rec := httptest.NewRecorder()
	a.Identify(a.Require(whoAmI())).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), `"auth_required"`) {
		t.Errorf("= %d %s; want 401 auth_required", rec.Code, rec.Body)
	}
}

func TestSessionCookieAttributes(t *testing.T) {
	a, _ := testAuth(t, Config{})
	rec := httptest.NewRecorder()
	a.SetSessionCookie(rec, "tok", time.Now().Add(time.Hour))
	c := rec.Result().Cookies()[0]
	if c.Name != CookieName || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie = %+v; want HttpOnly, Secure, SameSite=Lax", c)
	}

	dev, _ := testAuth(t, Config{InsecureCookie: true})
	rec = httptest.NewRecorder()
	dev.SetSessionCookie(rec, "tok", time.Now().Add(time.Hour))
	if c := rec.Result().Cookies()[0]; c.Secure || !c.HttpOnly {
		t.Errorf("modo dev: %+v; want sem Secure e com HttpOnly", c)
	}

	rec = httptest.NewRecorder()
	a.ClearSessionCookie(rec)
	if c := rec.Result().Cookies()[0]; c.MaxAge >= 0 {
		t.Errorf("cookie de logout não expira: %+v", c)
	}
}

func TestCheckOrigin(t *testing.T) {
	a, _ := testAuth(t, Config{})
	h := a.CheckOrigin(whoAmI())
	do := func(method, origin string) int {
		r := httptest.NewRequest(method, "http://app.example/x", nil)
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec.Code
	}
	if got := do("POST", "https://evil.example"); got != http.StatusForbidden {
		t.Errorf("Origin estranha: %d; want 403", got)
	}
	if got := do("POST", "https://app.example"); got != http.StatusNoContent {
		t.Errorf("Origin própria: %d; want passar", got)
	}
	if got := do("POST", ""); got != http.StatusNoContent {
		t.Errorf("sem Origin: %d; want passar", got)
	}
	if got := do("GET", "https://evil.example"); got != http.StatusNoContent {
		t.Errorf("GET não altera estado: %d", got)
	}

	cfg, _ := testAuth(t, Config{AllowedOrigins: []string{"https://caminhos.example/"}})
	r := httptest.NewRequest("DELETE", "http://internal/x", nil)
	r.Header.Set("Origin", "https://caminhos.example")
	rec := httptest.NewRecorder()
	cfg.CheckOrigin(whoAmI()).ServeHTTP(rec, r)
	if rec.Code != http.StatusNoContent {
		t.Errorf("origem configurada: %d", rec.Code)
	}
}
