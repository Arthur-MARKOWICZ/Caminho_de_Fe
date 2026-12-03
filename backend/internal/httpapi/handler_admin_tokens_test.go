package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"caminho-de-fe/backend/internal/auth"

	"github.com/go-chi/chi/v5"
)

const tokensPath = "/api/v1/admin/tokens"

// newToken cria um token pela API com a sessão session e devolve texto puro e id.
func newToken(t *testing.T, rg authRig, session, body string) (string, AgentToken) {
	t.Helper()
	rec := rg.do("POST", tokensPath, body, bearer(session))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create token = %d %s", rec.Code, rec.Body)
	}
	got := decode[AgentTokenCreated](t, rec.ResponseRecorder)
	return got.Token, got.Item
}

func TestCreateTokenShownOnceAndHashedInDB(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	session := registerAs(t, rg, "chefe@example.com", true)

	plain, item := newToken(t, rg, session, `{"name":"Claude no notebook"}`)
	if !strings.HasPrefix(plain, "cdf_") || len(plain) < 4+43 {
		t.Fatalf("token = %q; want cdf_ + 32 bytes em base64", plain)
	}
	if item.Name != "Claude no notebook" || item.Status != Active || item.Scope != ContentDraft || item.Prefix != plain[:8] {
		t.Errorf("item = %+v", item)
	}
	// Validade padrão de 90 dias.
	if d := item.ExpiresAt.Sub(item.CreatedAt); d < 89*24*time.Hour || d > 91*24*time.Hour {
		t.Errorf("validade = %v; want 90 dias", d)
	}

	// A listagem nunca devolve o token.
	rec := rg.do("GET", tokensPath, "", bearer(session))
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), plain) || strings.Contains(rec.Body.String(), "token\"") {
		t.Fatalf("list = %d %s", rec.Code, rec.Body)
	}
	if list := decode[AgentTokenList](t, rec.ResponseRecorder); len(list.Items) != 1 || list.Items[0].Id != item.Id {
		t.Errorf("list = %+v", list)
	}

	// Nenhuma coluna do banco guarda o texto puro; o hash é o SHA-256.
	var n int
	err := rg.rt.DB().QueryRow(`SELECT count(*) FROM agent_token t WHERE t::text LIKE '%' || $1 || '%'`, plain).Scan(&n)
	if err != nil || n != 0 {
		t.Errorf("linhas com o texto puro = %d, %v", n, err)
	}
	if err := rg.rt.DB().QueryRow(`SELECT count(*) FROM agent_token WHERE token_hash = sha256($1::bytea)`, []byte(plain)).Scan(&n); err != nil || n != 1 {
		t.Errorf("hash SHA-256 gravado = %d, %v", n, err)
	}
	if auditCount(t, rg, "token.create") != 1 {
		t.Errorf("auditoria token.create != 1")
	}
}

func TestCreateTokenValidation(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	session := registerAs(t, rg, "chefe@example.com", true)
	cases := map[string]string{
		"empty name":    `{"name":"  "}`,
		"long name":     `{"name":"` + strings.Repeat("a", 81) + `"}`,
		"too long":      `{"name":"x","expiresInDays":366}`,
		"zero days":     `{"name":"x","expiresInDays":0}`,
		"negative days": `{"name":"x","expiresInDays":-1}`,
		"bad json":      `{`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if rec := rg.do("POST", tokensPath, body, bearer(session)); rec.Code != http.StatusBadRequest || rec.errCode(t) != "invalid_token" {
				t.Fatalf("= %d %s; want 400 invalid_token", rec.Code, rec.Body)
			}
		})
	}
	for _, body := range []string{`{"name":"` + strings.Repeat("é", 80) + `","expiresInDays":365}`, `{"name":"x","expiresInDays":1}`} {
		newToken(t, rg, session, body)
	}
	if n := len(decode[AgentTokenList](t, rg.do("GET", tokensPath, "", bearer(session)).ResponseRecorder).Items); n != 2 {
		t.Errorf("tokens = %d; want 2 (inválidos não criam nada)", n)
	}
	if auditCount(t, rg, "token.create") != 2 {
		t.Error("auditoria deve ter só as duas criações válidas")
	}
}

func TestTokenRenameRevokeIsolationAndAudit(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	session := registerAs(t, rg, "chefe@example.com", true)
	other := registerAs(t, rg, "outro@example.com", true)
	plain, item := newToken(t, rg, session, `{"name":"a"}`)
	path := tokensPath + "/" + item.Id

	if rec := rg.do("GET", "/api/v1/admin/ping", "", bearer(plain)); rec.Code != http.StatusForbidden {
		t.Fatalf("ping com token = %d", rec.Code)
	}

	// Outro admin: não vê, não renomeia, não revoga.
	if list := decode[AgentTokenList](t, rg.do("GET", tokensPath, "", bearer(other)).ResponseRecorder); len(list.Items) != 0 {
		t.Errorf("outro admin vê %+v", list)
	}
	for _, c := range []struct{ m, body string }{{"PATCH", `{"name":"x"}`}, {"DELETE", ""}} {
		if rec := rg.do(c.m, path, c.body, bearer(other)); rec.Code != http.StatusNotFound || rec.errCode(t) != "token_not_found" {
			t.Errorf("%s de outro admin = %d %s; want 404", c.m, rec.Code, rec.Body)
		}
	}
	if rec := rg.do("PATCH", tokensPath+"/nao-uuid", `{"name":"x"}`, bearer(session)); rec.Code != http.StatusBadRequest {
		t.Errorf("id inválido = %d", rec.Code)
	}
	for _, body := range []string{`{"name":""}`, `{"name":"` + strings.Repeat("a", 81) + `"}`, `{`} {
		if rec := rg.do("PATCH", path, body, bearer(session)); rec.Code != http.StatusBadRequest || rec.errCode(t) != "invalid_token" {
			t.Errorf("rename %q = %d %s; want 400", body, rec.Code, rec.Body)
		}
	}

	rec := rg.do("PATCH", path, `{"name":"Novo nome"}`, bearer(session))
	if rec.Code != http.StatusOK || decode[AgentToken](t, rec.ResponseRecorder).Name != "Novo nome" {
		t.Fatalf("rename = %d %s", rec.Code, rec.Body)
	}

	// Vale agora; revogado, a requisição seguinte já é 401.
	if rec := rg.do("GET", contentBase+"/items", "", bearer(plain)); rec.Code != http.StatusOK {
		t.Fatalf("token antes de revogar = %d %s", rec.Code, rec.Body)
	}
	if rec := rg.do("DELETE", path, "", bearer(session)); rec.Code != http.StatusNoContent {
		t.Fatalf("revoke = %d %s", rec.Code, rec.Body)
	}
	if rec := rg.do("DELETE", path, "", bearer(session)); rec.Code != http.StatusNoContent {
		t.Fatalf("revoke repetido = %d %s", rec.Code, rec.Body)
	}
	if rec := rg.do("GET", contentBase+"/items", "", bearer(plain)); rec.Code != http.StatusUnauthorized || rec.errCode(t) != "auth_required" {
		t.Fatalf("token revogado = %d %s; want 401", rec.Code, rec.Body)
	}
	list := decode[AgentTokenList](t, rg.do("GET", tokensPath, "", bearer(session)).ResponseRecorder)
	if len(list.Items) != 1 || list.Items[0].Status != Revoked || list.Items[0].RevokedAt == nil || list.Items[0].LastUsedAt == nil {
		t.Errorf("lista = %+v", list)
	}

	for action, want := range map[string]int{"token.create": 1, "token.rename": 1, "token.revoke": 1} {
		if got := auditCount(t, rg, action); got != want {
			t.Errorf("auditoria %s = %d; want %d", action, got, want)
		}
	}
	var channels int
	if err := rg.rt.DB().QueryRow(`SELECT count(*) FROM admin_audit WHERE action LIKE 'token.%' AND channel = 'session'`).Scan(&channels); err != nil || channels != 3 {
		t.Errorf("auditoria com canal session = %d, %v; want 3", channels, err)
	}
}

func TestTokenDraftFlowAndAuditChannel(t *testing.T) {
	c := newContentRig(t)
	plain, item := newToken(t, c.authRig, c.admin, `{"name":"agente"}`)
	agent := c
	agent.admin = plain

	// Cria, edita e envia para revisão; fica in_review.
	first := agent.save(t, newPath, fullLesson("Primeira"), nil)
	agent.save(t, newPath, fullLesson("Segunda"), &first.Version.Id)
	agent.expect(t, agent.call(t, "POST", "/item/submit", newPath, nil), http.StatusOK)
	if st := agent.state(t, newPath); st.State != ContentStateInReview {
		t.Errorf("estado = %+v", st)
	}

	// Leituras do conteúdo.
	for _, route := range []string{"/items", "/item/history", "/item/version?x=1", "/item/compare"} {
		rec := agent.do("GET", contentBase+route, "", bearer(plain))
		if rec.Code == http.StatusForbidden || rec.Code == http.StatusUnauthorized {
			t.Errorf("GET %s com token = %d", route, rec.Code)
		}
	}

	// Publicar, despublicar, devolver e restaurar: 403 e nada muda.
	for _, route := range []string{"/item/publish", "/item/unpublish", "/item/return", "/item/restore"} {
		rec := agent.call(t, "POST", route, newPath, map[string]any{"note": "x"})
		if rec.Code != http.StatusForbidden {
			t.Errorf("POST %s com token = %d %s; want 403", route, rec.Code, rec.Body)
		}
	}
	if st := agent.state(t, newPath); st.State != ContentStateInReview {
		t.Errorf("estado depois dos 403 = %s", st.State)
	}

	// Autor é o dono, canal é `token <id>`; as 3 escritas foram auditadas assim.
	want := "token " + item.Id
	var n int
	err := c.rt.DB().QueryRow(`SELECT count(*) FROM admin_audit WHERE channel = $1 AND actor_id = (SELECT id FROM learner WHERE email = 'chefe@example.com')`, want).Scan(&n)
	if err != nil || n != 3 {
		t.Errorf("auditoria no canal %q = %d, %v; want 3", want, n, err)
	}
	var ch string
	if err := c.rt.DB().QueryRow(`SELECT channel FROM content_version WHERE path = $1 ORDER BY id DESC LIMIT 1`, newPath).Scan(&ch); err != nil || ch != want {
		t.Errorf("canal da versão = %q, %v; want %q", ch, err, want)
	}
}

// Token só vale em /admin/content: o resto do /admin e a criação de tokens dão 403.
func TestTokenCannotReachOtherAdminRoutes(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	session := registerAs(t, rg, "chefe@example.com", true)
	plain, _ := newToken(t, rg, session, `{"name":"a"}`)
	for _, r := range []struct{ m, p string }{
		{"GET", "/api/v1/admin/accounts"}, {"GET", "/api/v1/admin/audit"}, {"GET", "/api/v1/admin/reports"},
		{"GET", "/api/v1/admin/metrics/active"}, {"GET", tokensPath}, {"POST", tokensPath}, {"DELETE", tokensPath + "/x"},
	} {
		if rec := rg.do(r.m, r.p, `{"name":"x"}`, bearer(plain)); rec.Code != http.StatusForbidden || rec.errCode(t) != "forbidden" {
			t.Errorf("%s %s com token = %d %s; want 403 forbidden", r.m, r.p, rec.Code, rec.Body)
		}
	}
}

// Toda rota admin fora da lista do escopo nega o token. Falha se uma rota nova
// passar sem entrar em tokenAllowed, e se a lista apontar para rota que não existe.
func TestTokenScopeDeniesEveryRouteOutsideTheAllowList(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	session := registerAs(t, rg, "chefe@example.com", true)
	plain, _ := newToken(t, rg, session, `{"name":"a"}`)

	seen := map[string]bool{}
	err := chi.Walk(rg.h.(chi.Routes), func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if !strings.HasPrefix(route, "/api/v1/admin/") {
			return nil
		}
		key := method + " " + strings.TrimSuffix(route, "/")
		seen[key] = true
		if tokenAllowed[key] {
			return nil
		}
		path := strings.ReplaceAll(route, "{id}", "1")
		rec := rg.do(method, path, `{}`, bearer(plain))
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s com token = %d %s; want 403 (rota fora da lista do escopo)", key, rec.Code, rec.Body)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for key := range tokenAllowed {
		if !seen[key] {
			t.Errorf("tokenAllowed tem %q, que não existe no roteador", key)
		}
	}
	if len(seen) < 15 {
		t.Errorf("Walk viu só %d rotas admin: %v", len(seen), seen)
	}
}

func TestTokenInvalidatedByOwnerChanges(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	registerAs(t, rg, "primeiro@example.com", true) // garante que há outro admin
	session := registerAs(t, rg, "chefe@example.com", true)
	plain, item := newToken(t, rg, session, `{"name":"a"}`)
	use := func() int { return rg.do("GET", contentBase+"/items", "", bearer(plain)).Code }
	if use() != http.StatusOK {
		t.Fatal("token válido não autenticou")
	}

	// Dono rebaixado: 401 na hora (e volta a valer se for promovido de novo).
	if _, err := rg.rt.DB().Exec(`UPDATE learner SET role = 'learner' WHERE email = 'chefe@example.com'`); err != nil {
		t.Fatal(err)
	}
	if got := use(); got != http.StatusUnauthorized {
		t.Fatalf("dono rebaixado = %d; want 401", got)
	}

	// Vencido.
	if _, err := rg.rt.DB().Exec(`UPDATE learner SET role = 'admin' WHERE email = 'chefe@example.com'`); err != nil {
		t.Fatal(err)
	}
	if _, err := rg.rt.DB().Exec(`UPDATE agent_token SET expires_at = now() - interval '1 second' WHERE id = $1`, item.Id); err != nil {
		t.Fatal(err)
	}
	if got := use(); got != http.StatusUnauthorized {
		t.Fatalf("token vencido = %d; want 401", got)
	}
	list := decode[AgentTokenList](t, rg.do("GET", tokensPath, "", bearer(session)).ResponseRecorder)
	if list.Items[0].Status != Expired {
		t.Errorf("status = %s; want expired", list.Items[0].Status)
	}

	// Dono excluído: os tokens somem (cascata) e o uso dá 401.
	if _, err := rg.rt.DB().Exec(`UPDATE agent_token SET expires_at = now() + interval '1 day' WHERE id = $1`, item.Id); err != nil {
		t.Fatal(err)
	}
	if use() != http.StatusOK {
		t.Fatal("token restaurado não autenticou")
	}
	if _, err := rg.rt.DB().Exec(`DELETE FROM learner WHERE email = 'chefe@example.com'`); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := rg.rt.DB().QueryRow(`SELECT count(*) FROM agent_token`).Scan(&n); err != nil || n != 0 {
		t.Errorf("tokens depois de excluir o dono = %d, %v", n, err)
	}
	if got := use(); got != http.StatusUnauthorized {
		t.Fatalf("dono excluído = %d; want 401", got)
	}
}

func TestTokenInCookieOrWrongPrefixDoesNotAuthenticate(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	session := registerAs(t, rg, "chefe@example.com", true)
	plain, _ := newToken(t, rg, session, `{"name":"a"}`)

	if rec := rg.do("GET", contentBase+"/items", "", map[string]string{"Cookie": auth.CookieName + "=" + plain}); rec.Code != http.StatusUnauthorized {
		t.Errorf("cdf_ no cookie = %d; want 401", rec.Code)
	}
	// Sessão por cookie e por Bearer continuam funcionando.
	if rec := rg.do("GET", contentBase+"/items", "", map[string]string{"Cookie": auth.CookieName + "=" + session}); rec.Code != http.StatusOK {
		t.Errorf("sessão por cookie = %d", rec.Code)
	}
	if rec := rg.do("GET", contentBase+"/items", "", bearer(session)); rec.Code != http.StatusOK {
		t.Errorf("sessão por Bearer = %d", rec.Code)
	}
	// Desconhecido e sem o prefixo de sessão.
	if rec := rg.do("GET", contentBase+"/items", "", bearer("cdf_"+strings.Repeat("A", 43))); rec.Code != http.StatusUnauthorized {
		t.Errorf("token desconhecido = %d", rec.Code)
	}
	// O token não é um corpo JSON qualquer: a listagem de tokens do admin nunca o repete.
	var raw map[string]any
	_ = json.Unmarshal(rg.do("GET", tokensPath, "", bearer(session)).Body.Bytes(), &raw)
	if strings.Contains(rg.do("GET", tokensPath, "", bearer(session)).Body.String(), plain) {
		t.Error("listagem devolveu o token")
	}
}
