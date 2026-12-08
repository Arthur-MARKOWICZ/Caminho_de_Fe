package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/contenttest"
	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/db/dbtest"
)

// authRig é o roteador real, sem a sessão padrão injetada pelos outros testes.
type authRig struct {
	h  http.Handler
	a  *auth.Auth
	rt *contentruntime.Runtime
}

func newAuthRig(t *testing.T, cfg auth.Config) authRig {
	t.Helper()
	rt, _, err := contenttest.Open(fixtureContentDir(t), dbtest.Config(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	q := db.New(rt.DB())
	a := auth.New(auth.NewService(q), auth.NewDBSessions(q), cfg)
	return authRig{h: NewRouterWith(rt, a, "", RouterOptions{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}), a: a, rt: rt}
}

type reply struct {
	*httptest.ResponseRecorder
}

func (rg authRig) do(method, path, body string, hdr map[string]string) reply {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	rg.h.ServeHTTP(rec, req)
	return reply{rec}
}

func (r reply) cookie() *http.Cookie {
	for _, c := range r.Result().Cookies() {
		if c.Name == auth.CookieName {
			return c
		}
	}
	return nil
}

func (r reply) errCode(t *testing.T) string {
	t.Helper()
	return decode[Error](t, r.ResponseRecorder).Error
}

const creds = `{"email":"Ana@Example.com","password":"senha longa 1"}`

// register cadastra a conta padrão e devolve o token da sessão aberta.
func (rg authRig) register(t *testing.T) string {
	t.Helper()
	rec := rg.do("POST", "/api/v1/auth/register", creds, nil)
	if rec.Code != http.StatusCreated || rec.cookie() == nil {
		t.Fatalf("register = %d %s", rec.Code, rec.Body)
	}
	return rec.cookie().Value
}

func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

func TestRegisterCreatesAccountAndSession(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	rec := rg.do("POST", "/api/v1/auth/register", creds, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d %s", rec.Code, rec.Body)
	}
	acc := decode[Account](t, rec.ResponseRecorder)
	if acc.Email != "ana@example.com" || acc.Role != Learner || acc.Id == "" {
		t.Errorf("conta = %+v", acc)
	}
	c := rec.cookie()
	if c == nil || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie = %+v; want HttpOnly, Secure, SameSite=Lax", c)
	}
	me := rg.do("GET", "/api/v1/auth/me", "", map[string]string{"Cookie": c.String()})
	acc.Token = nil // só o corpo de register carrega o token (sem Origin)
	if me.Code != http.StatusOK || decode[Account](t, me.ResponseRecorder) != acc {
		t.Errorf("me = %d %s", me.Code, me.Body)
	}
}

func TestRegisterIgnoresRoleInBody(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	rec := rg.do("POST", "/api/v1/auth/register", `{"email":"a@example.com","password":"senha longa 1","role":"admin"}`, nil)
	if acc := decode[Account](t, rec.ResponseRecorder); rec.Code != 201 || acc.Role != Learner {
		t.Errorf("= %d %+v; want learner", rec.Code, acc)
	}
}

func TestRegisterValidation(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	for name, body := range map[string]string{
		"senha curta": `{"email":"a@example.com","password":"123456789"}`,
		"e-mail ruim": `{"email":"sem-arroba","password":"senha longa 1"}`,
		"corpo ruim":  `{`,
		"campo vazio": `{}`,
	} {
		if rec := rg.do("POST", "/api/v1/auth/register", body, nil); rec.Code != 400 || rec.errCode(t) != "invalid_credentials" {
			t.Errorf("%s: %d %s; want 400 invalid_credentials", name, rec.Code, rec.Body)
		}
	}
	rg.register(t)
	dup := rg.do("POST", "/api/v1/auth/register", `{"email":"ANA@example.com","password":"outra senha 22"}`, nil)
	if dup.Code != http.StatusConflict || dup.errCode(t) != "email_taken" {
		t.Errorf("duplicado: %d %s", dup.Code, dup.Body)
	}
}

func TestLoginIssuesNewTokenEachTimeAndHidesUnknownEmail(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	rg.register(t)
	a := rg.do("POST", "/api/v1/auth/login", creds, nil)
	b := rg.do("POST", "/api/v1/auth/login", creds, nil)
	if a.Code != 200 || b.Code != 200 || a.cookie().Value == b.cookie().Value {
		t.Fatalf("logins: %d %d, tokens iguais? %v", a.Code, b.Code, a.cookie() != nil && a.cookie().Value == b.cookie().Value)
	}
	wrong := rg.do("POST", "/api/v1/auth/login", `{"email":"ana@example.com","password":"senha errada 12"}`, nil)
	unknown := rg.do("POST", "/api/v1/auth/login", `{"email":"ninguem@example.com","password":"senha errada 12"}`, nil)
	if wrong.Code != 401 || wrong.Code != unknown.Code || wrong.Body.String() != unknown.Body.String() || wrong.errCode(t) != "invalid_credentials" {
		t.Errorf("respostas diferentes: %d %s / %d %s", wrong.Code, wrong.Body, unknown.Code, unknown.Body)
	}
	if wrong.cookie() != nil {
		t.Error("login falho emitiu cookie")
	}
	if bad := rg.do("POST", "/api/v1/auth/login", `{`, nil); bad.Code != 400 || bad.errCode(t) != "invalid_body" {
		t.Errorf("corpo ruim: %d %s", bad.Code, bad.Body)
	}
}

func TestLogoutEndsTheSession(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	tok := rg.register(t)
	out := rg.do("POST", "/api/v1/auth/logout", "", bearer(tok))
	if out.Code != http.StatusNoContent {
		t.Fatalf("logout = %d", out.Code)
	}
	if c := out.cookie(); c == nil || c.MaxAge >= 0 {
		t.Errorf("cookie não foi apagado: %+v", c)
	}
	for _, path := range []string{"/api/v1/auth/me", "/api/v1/progress"} {
		if rec := rg.do("GET", path, "", bearer(tok)); rec.Code != 401 || rec.errCode(t) != "auth_required" {
			t.Errorf("%s após logout: %d %s", path, rec.Code, rec.Body)
		}
	}
	if rec := rg.do("POST", "/api/v1/auth/logout", "", nil); rec.Code != 401 {
		t.Errorf("logout sem sessão = %d; want 401", rec.Code)
	}
}

func TestMeReadsRoleFromDatabase(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	tok := rg.register(t)
	if _, err := rg.rt.DB().Exec(`UPDATE learner SET role = 'admin'`); err != nil {
		t.Fatal(err)
	}
	if acc := decode[Account](t, rg.do("GET", "/api/v1/auth/me", "", bearer(tok)).ResponseRecorder); acc.Role != Admin {
		t.Errorf("role = %q; want admin", acc.Role)
	}
}

type route struct{ method, path, body string }

var learnerRoutes = []route{
	{"GET", "/api/v1/progress", ""},
	{"POST", "/api/v1/lessons/explorar-o-catalogo/complete", ""},
	{"PUT", "/api/v1/activity", `{"trailId":"navegacao","courseId":"catalogo","moduleId":"exploracao","lessonId":"explorar-o-catalogo"}`},
	{"GET", "/api/v1/quizzes/primeira-licao/attempts", ""},
	{"GET", "/api/v1/favorites", ""},
	{"PUT", "/api/v1/favorites/lesson/primeira-licao", ""},
	{"DELETE", "/api/v1/favorites/lesson/primeira-licao", ""},
}

func TestLearnerRoutesRequireASession(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	tok := rg.register(t)
	for _, rt := range learnerRoutes {
		rec := rg.do(rt.method, rt.path, rt.body, nil)
		if rec.Code != 401 || rec.errCode(t) != "auth_required" {
			t.Errorf("%s %s sem sessão: %d %s", rt.method, rt.path, rec.Code, rec.Body)
		}
		if rec := rg.do(rt.method, rt.path, rt.body, bearer("token-inventado")); rec.Code != 401 {
			t.Errorf("%s %s token inválido: %d", rt.method, rt.path, rec.Code)
		}
		if rec := rg.do(rt.method, rt.path, rt.body, bearer(tok)); rec.Code == 401 {
			t.Errorf("%s %s com sessão: 401", rt.method, rt.path)
		}
	}
}

func TestExpiredAndRevokedSessionsAreRefused(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	expired := rg.register(t)
	if _, err := rg.rt.DB().Exec(`UPDATE session SET expires_at = now() - interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	if rec := rg.do("GET", "/api/v1/progress", "", bearer(expired)); rec.Code != 401 {
		t.Errorf("expirada: %d", rec.Code)
	}

	login := rg.do("POST", "/api/v1/auth/login", creds, nil)
	revoked := login.cookie().Value
	acc := decode[Account](t, login.ResponseRecorder)
	_ = acc
	row, err := rg.a.Service.Login(bg, "ana@example.com", "senha longa 1")
	if err != nil {
		t.Fatal(err)
	}
	if err := rg.a.Sessions.RevokeAll(bg, row.ID); err != nil {
		t.Fatal(err)
	}
	if rec := rg.do("GET", "/api/v1/progress", "", bearer(revoked)); rec.Code != 401 {
		t.Errorf("revogada: %d", rec.Code)
	}
}

func TestPublicContentStaysPublic(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	for _, p := range []string{"/api/v1/catalog", "/api/v1/lessons/primeira-licao", "/api/v1/quizzes/primeira-licao", "/api/v1/library", "/api/v1/glossary", "/api/v1/timeline"} {
		if rec := rg.do("GET", p, "", nil); rec.Code != 200 {
			t.Errorf("GET %s sem sessão: %d", p, rec.Code)
		}
	}
}

func TestQuizWithoutSessionIsGradedButNotSaved(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	rec := rg.do("POST", "/api/v1/quizzes/primeira-licao/attempts", perfectAttempt, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d %s", rec.Code, rec.Body)
	}
	got := decode[QuizAttemptResult](t, rec.ResponseRecorder)
	if got.Saved || got.Id != 0 || got.XpAwarded != 0 || got.LessonCompleted || len(got.Results) != 2 || got.Correct != 2 {
		t.Errorf("resultado = %+v", got)
	}
	var n int
	if err := rg.rt.DB().QueryRow(`SELECT (SELECT count(*) FROM quiz_attempt) + (SELECT count(*) FROM xp_event) + (SELECT count(*) FROM lesson_completion)`).Scan(&n); err != nil || n != 0 {
		t.Errorf("gravou algo sem sessão: %d, %v", n, err)
	}

	tok := rg.register(t)
	saved := decode[QuizAttemptResult](t, rg.do("POST", "/api/v1/quizzes/primeira-licao/attempts", perfectAttempt, bearer(tok)).ResponseRecorder)
	if !saved.Saved || saved.Id == 0 {
		t.Errorf("com sessão = %+v; want saved", saved)
	}
}

func TestForeignOriginIsRefusedAndNothingRecorded(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	tok := rg.register(t)
	rec := rg.do("POST", "/api/v1/lessons/explorar-o-catalogo/complete", "", map[string]string{"Authorization": "Bearer " + tok, "Origin": "https://evil.example"})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d; want 403", rec.Code)
	}
	progress := decode[Progress](t, rg.do("GET", "/api/v1/progress", "", bearer(tok)).ResponseRecorder)
	if len(progress.CompletedLessonIds) != 0 {
		t.Errorf("gravou com Origin estranha: %v", progress.CompletedLessonIds)
	}
	ok := rg.do("POST", "/api/v1/lessons/explorar-o-catalogo/complete", "", map[string]string{"Authorization": "Bearer " + tok, "Origin": "http://example.com"})
	if ok.Code != http.StatusNoContent {
		t.Errorf("Origin própria: %d", ok.Code)
	}
}

func TestAccountsSeeOnlyTheirOwnProgress(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	a := rg.register(t)
	b := decode[Account](t, rg.do("POST", "/api/v1/auth/register", `{"email":"b@example.com","password":"senha longa 2"}`, nil).ResponseRecorder)
	_ = b
	login := rg.do("POST", "/api/v1/auth/login", `{"email":"b@example.com","password":"senha longa 2"}`, nil).cookie().Value
	rg.do("POST", "/api/v1/lessons/explorar-o-catalogo/complete", "", bearer(a))
	if p := decode[Progress](t, rg.do("GET", "/api/v1/progress", "", bearer(login)).ResponseRecorder); len(p.CompletedLessonIds) != 0 || p.Xp.Total != 0 {
		t.Errorf("B viu dados de A: %+v", p)
	}
}

func TestRateLimits(t *testing.T) {
	t.Run("login por e-mail, mesmo com a senha certa", func(t *testing.T) {
		rg := newAuthRig(t, auth.Config{})
		rg.register(t)
		rg.a.Limits.LoginEmail = auth.NewMemoryLimiter(2, time.Hour)
		for i := 0; i < 2; i++ {
			rg.do("POST", "/api/v1/auth/login", `{"email":"ana@example.com","password":"senha errada 12"}`, nil)
		}
		rec := rg.do("POST", "/api/v1/auth/login", creds, nil)
		if rec.Code != http.StatusTooManyRequests || rec.errCode(t) != "rate_limited" || rec.cookie() != nil {
			t.Errorf("= %d %s; want 429 rate_limited sem sessão", rec.Code, rec.Body)
		}
	})
	t.Run("login por IP", func(t *testing.T) {
		rg := newAuthRig(t, auth.Config{})
		rg.a.Limits.LoginIP = auth.NewMemoryLimiter(1, time.Hour)
		rg.do("POST", "/api/v1/auth/login", creds, nil)
		if rec := rg.do("POST", "/api/v1/auth/login", `{"email":"outro@example.com","password":"senha errada 12"}`, nil); rec.Code != 429 {
			t.Errorf("= %d; want 429", rec.Code)
		}
	})
	t.Run("cadastro", func(t *testing.T) {
		rg := newAuthRig(t, auth.Config{})
		rg.a.Limits.RegisterIP = auth.NewMemoryLimiter(1, time.Hour)
		rg.do("POST", "/api/v1/auth/register", creds, nil)
		if rec := rg.do("POST", "/api/v1/auth/register", `{"email":"b@example.com","password":"senha longa 2"}`, nil); rec.Code != 429 {
			t.Errorf("= %d; want 429", rec.Code)
		}
	})
	t.Run("envio de quiz", func(t *testing.T) {
		rg := newAuthRig(t, auth.Config{})
		rg.a.Limits.QuizIP = auth.NewMemoryLimiter(1, time.Hour)
		if rec := rg.do("POST", "/api/v1/quizzes/primeira-licao/attempts", perfectAttempt, nil); rec.Code != 201 {
			t.Fatalf("primeiro envio = %d", rec.Code)
		}
		if rec := rg.do("POST", "/api/v1/quizzes/primeira-licao/attempts", perfectAttempt, nil); rec.Code != 429 || rec.errCode(t) != "rate_limited" {
			t.Errorf("segundo envio = %d %s; want 429", rec.Code, rec.Body)
		}
	})
	t.Run("X-Forwarded-For só de proxy confiável", func(t *testing.T) {
		rg := newAuthRig(t, auth.Config{})
		rg.a.Limits.LoginIP = auth.NewMemoryLimiter(1, time.Hour)
		hdr := func(ip string) map[string]string { return map[string]string{"X-Forwarded-For": ip} }
		// RemoteAddr do httptest (192.0.2.1) não é proxy confiável: o header é ignorado.
		rg.do("POST", "/api/v1/auth/login", creds, hdr("203.0.113.1"))
		if rec := rg.do("POST", "/api/v1/auth/login", creds, hdr("203.0.113.2")); rec.Code != 429 {
			t.Errorf("header forjado contornou o limite: %d", rec.Code)
		}
	})
}

func TestNativeClientGetsTokenInBodyOnlyWithoutOrigin(t *testing.T) {
	rg := newAuthRig(t, auth.Config{InsecureCookie: true})
	reg := rg.do("POST", "/api/v1/auth/register", creds, nil)
	if reg.Code != http.StatusCreated {
		t.Fatalf("register = %d %s", reg.Code, reg.Body)
	}
	tok := decode[Account](t, reg.ResponseRecorder).Token
	if tok == nil || *tok != reg.cookie().Value {
		t.Fatalf("register sem Origin deveria devolver o token do cookie: %v", tok)
	}

	login := rg.do("POST", "/api/v1/auth/login", creds, nil)
	tok = decode[Account](t, login.ResponseRecorder).Token
	if tok == nil {
		t.Fatalf("login sem Origin sem token: %s", login.Body)
	}
	if me := rg.do("GET", "/api/v1/auth/me", "", bearer(*tok)); me.Code != http.StatusOK {
		t.Fatalf("me com bearer = %d", me.Code)
	}

	// Navegador (com Origin) nunca vê o token; o cookie segue sendo emitido.
	br := rg.do("POST", "/api/v1/auth/login", creds, map[string]string{"Origin": "http://example.com"})
	if br.Code != http.StatusOK || br.cookie() == nil || decode[Account](t, br.ResponseRecorder).Token != nil {
		t.Fatalf("login com Origin: %d, cookie=%v, corpo=%s", br.Code, br.cookie(), br.Body)
	}
	if rg.do("POST", "/api/v1/auth/logout", "", bearer(*tok)).Code != http.StatusNoContent {
		t.Fatal("logout com bearer deveria dar 204")
	}
	if me := rg.do("GET", "/api/v1/auth/me", "", bearer(*tok)); me.Code != http.StatusUnauthorized {
		t.Fatalf("token revogado = %d", me.Code)
	}
}
