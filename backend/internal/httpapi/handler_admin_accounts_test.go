package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/audit"
	"caminho-de-fe/backend/internal/auth"

	"github.com/google/uuid"
)

const accountsPath = "/api/v1/admin/accounts"

// accountID devolve o id da conta pelo e-mail.
func accountID(t *testing.T, rg authRig, email string) string {
	t.Helper()
	var id string
	if err := rg.rt.DB().QueryRow(`SELECT id FROM learner WHERE email = $1`, email).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func auditCount(t *testing.T, rg authRig, action string) int {
	t.Helper()
	var n int
	if err := rg.rt.DB().QueryRow(`SELECT count(*) FROM admin_audit WHERE action = $1`, action).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func roleOf(t *testing.T, rg authRig, id string) string {
	t.Helper()
	var role string
	if err := rg.rt.DB().QueryRow(`SELECT role FROM learner WHERE id = $1`, id).Scan(&role); err != nil {
		t.Fatal(err)
	}
	return role
}

func TestAdminAccountsListSearchAndNoLearningData(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	tok := registerAs(t, rg, "chefe@example.com", true)
	registerAs(t, rg, "ana@example.com", false)
	if _, err := rg.a.Service.Register(bg, "bia@example.com", "senha longa 1"); err != nil { // sem sessão
		t.Fatal(err)
	}
	id := accountID(t, rg, "ana@example.com")
	if _, err := rg.rt.DB().Exec(`INSERT INTO lesson_completion (learner_id, lesson_id, completed_at) VALUES ($1, 'l1', now())`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := rg.rt.DB().Exec(`INSERT INTO favorite (learner_id, kind, item_id, added_at) VALUES ($1, 'lesson', 'l1', now())`, id); err != nil {
		t.Fatal(err)
	}

	rec := rg.do("GET", accountsPath, "", bearer(tok))
	if rec.Code != http.StatusOK {
		t.Fatalf("list = %d %s", rec.Code, rec.Body)
	}
	var page AdminAccountPage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if page.Total != 3 || len(page.Items) != 3 || page.Page != 1 || page.PageSize != 25 {
		t.Fatalf("page = %+v", page)
	}
	// Sem campo de progresso, favorito ou XP: só as chaves do contrato.
	var raw struct{ Items []map[string]any }
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	allowed := map[string]bool{"id": true, "email": true, "role": true, "createdAt": true, "lastSeenAt": true}
	for _, it := range raw.Items {
		for k := range it {
			if !allowed[k] {
				t.Errorf("campo inesperado %q na listagem: %v", k, it)
			}
		}
	}
	for _, bad := range []string{"progress", "favorite", "xp", "lesson", "quiz", "passwordHash"} {
		if strings.Contains(strings.ToLower(rec.Body.String()), bad) {
			t.Errorf("a listagem contém %q: %s", bad, rec.Body)
		}
	}
	// O admin tem sessão, então tem último acesso; "bia" nunca entrou.
	for _, it := range page.Items {
		if it.Email == "chefe@example.com" && it.LastSeenAt == nil {
			t.Errorf("lastSeenAt ausente para quem tem sessão")
		}
		if it.Email == "bia@example.com" && it.LastSeenAt != nil {
			t.Errorf("lastSeenAt presente para quem nunca entrou")
		}
	}

	search := func(q string) AdminAccountPage {
		rec := rg.do("GET", accountsPath+"?q="+url.QueryEscape(q), "", bearer(tok))
		var p AdminAccountPage
		if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || rec.Code != 200 {
			t.Fatalf("search %q = %d %s", q, rec.Code, rec.Body)
		}
		return p
	}
	if p := search("ANA@"); p.Total != 1 || p.Items[0].Email != "ana@example.com" {
		t.Errorf("busca ANA@ = %+v", p)
	}
	if p := search("%"); p.Total != 0 {
		t.Errorf("busca com curinga deve ser literal: %+v", p)
	}
	if p := search("example"); p.Total != 3 {
		t.Errorf("busca example = %+v", p)
	}
	rec = rg.do("GET", accountsPath+"?pageSize=2&page=2", "", bearer(tok))
	var p2 AdminAccountPage
	_ = json.Unmarshal(rec.Body.Bytes(), &p2)
	if p2.Total != 3 || len(p2.Items) != 1 {
		t.Errorf("página 2 = %+v", p2)
	}
	if rec := rg.do("GET", accountsPath+"?page=0", "", bearer(tok)); rec.Code != http.StatusBadRequest {
		t.Errorf("page=0 = %d", rec.Code)
	}
}

func TestAdminAccountsRequireAdmin(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	learner := rg.register(t)
	id := accountID(t, rg, "ana@example.com")
	calls := [][2]string{
		{"GET", accountsPath}, {"POST", accountsPath + "/" + id + "/promote"},
		{"POST", accountsPath + "/" + id + "/demote"}, {"POST", accountsPath + "/" + id + "/revoke-sessions"},
		{"DELETE", accountsPath + "/" + id},
	}
	for _, c := range calls {
		if rec := rg.do(c[0], c[1], "", nil); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d", c[0], c[1], rec.Code)
		}
		if rec := rg.do(c[0], c[1], "", bearer(learner)); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s aprendiz = %d", c[0], c[1], rec.Code)
		}
	}
	if roleOf(t, rg, id) != "learner" {
		t.Error("o aprendiz não deveria ter virado admin")
	}
}

// Cada ação gera exatamente um registro de auditoria, com o autor e o canal certos.
func TestAdminAccountActionsAuditExactlyOnce(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	tok := registerAs(t, rg, "chefe@example.com", true)
	adminID := accountID(t, rg, "chefe@example.com")
	registerAs(t, rg, "ana@example.com", false)
	ana := accountID(t, rg, "ana@example.com")

	rec := rg.do("POST", accountsPath+"/"+ana+"/promote", "", bearer(tok))
	if rec.Code != http.StatusOK {
		t.Fatalf("promote = %d %s", rec.Code, rec.Body)
	}
	var got AdminAccount
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if got.Role != "admin" || got.Id != ana {
		t.Errorf("promote body = %+v", got)
	}
	if roleOf(t, rg, ana) != "admin" || auditCount(t, rg, "account.promote") != 1 {
		t.Fatal("promover deve mudar o papel e gravar 1 registro")
	}
	var actor, channel, target string
	if err := rg.rt.DB().QueryRow(`SELECT actor_id, channel, target_id FROM admin_audit WHERE action = 'account.promote'`).Scan(&actor, &channel, &target); err != nil {
		t.Fatal(err)
	}
	if actor != adminID || channel != "session" || target != ana {
		t.Errorf("registro = %s %s %s", actor, channel, target)
	}

	if rec := rg.do("POST", accountsPath+"/"+ana+"/demote", "", bearer(tok)); rec.Code != http.StatusOK {
		t.Fatalf("demote = %d %s", rec.Code, rec.Body)
	}
	if roleOf(t, rg, ana) != "learner" || auditCount(t, rg, "account.demote") != 1 {
		t.Fatal("rebaixar deve mudar o papel e gravar 1 registro")
	}

	// Revogar: duas sessões da Ana deixam de valer.
	t1, _, _ := rg.a.Sessions.Issue(bg, uuidOf(t, ana), "a")
	t2, _, _ := rg.a.Sessions.Issue(bg, uuidOf(t, ana), "b")
	if rec := rg.do("POST", accountsPath+"/"+ana+"/revoke-sessions", "", bearer(tok)); rec.Code != http.StatusNoContent {
		t.Fatalf("revoke = %d %s", rec.Code, rec.Body)
	}
	for _, tk := range []string{t1, t2} {
		if _, err := rg.a.Sessions.Authenticate(bg, tk); err != auth.ErrNoSession {
			t.Errorf("sessão ainda válida: %v", err)
		}
	}
	if auditCount(t, rg, "account.revoke_sessions") != 1 {
		t.Error("revogar deve gravar 1 registro")
	}

	// Excluir: conta e dados somem; auditoria sobrevive.
	if _, err := rg.rt.DB().Exec(`INSERT INTO lesson_completion (learner_id, lesson_id, completed_at) VALUES ($1, 'l1', now())`, ana); err != nil {
		t.Fatal(err)
	}
	if rec := rg.do("DELETE", accountsPath+"/"+ana, "", bearer(tok)); rec.Code != http.StatusNoContent {
		t.Fatalf("delete = %d %s", rec.Code, rec.Body)
	}
	var n int
	_ = rg.rt.DB().QueryRow(`SELECT (SELECT count(*) FROM learner WHERE id = $1) + (SELECT count(*) FROM lesson_completion WHERE learner_id = $1)`, ana).Scan(&n)
	if n != 0 || auditCount(t, rg, "account.delete") != 1 {
		t.Errorf("excluir: restos=%d, registros=%d", n, auditCount(t, rg, "account.delete"))
	}

	var total int
	_ = rg.rt.DB().QueryRow(`SELECT count(*) FROM admin_audit`).Scan(&total)
	if total != 4 {
		t.Errorf("total de registros = %d; want 4", total)
	}
}

func TestAdminAccountActionNotFoundWritesNothing(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	tok := registerAs(t, rg, "chefe@example.com", true)
	ghost := "00000000-0000-4000-8000-000000000001"
	for _, c := range [][2]string{{"POST", "promote"}, {"POST", "demote"}, {"POST", "revoke-sessions"}, {"DELETE", ""}} {
		path := accountsPath + "/" + ghost
		if c[1] != "" {
			path += "/" + c[1]
		}
		if rec := rg.do(c[0], path, "", bearer(tok)); rec.Code != http.StatusNotFound || rec.errCode(t) != "account_not_found" {
			t.Errorf("%s %s = %d %s", c[0], path, rec.Code, rec.Body)
		}
	}
	if rec := rg.do("POST", accountsPath+"/xyz/promote", "", bearer(tok)); rec.Code != http.StatusBadRequest {
		t.Errorf("id inválido = %d", rec.Code)
	}
	var n int
	_ = rg.rt.DB().QueryRow(`SELECT count(*) FROM admin_audit`).Scan(&n)
	if n != 0 {
		t.Errorf("falhas não devem gravar auditoria; got %d", n)
	}
}

func uuidOf(t *testing.T, s string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// Ninguém rebaixa nem exclui a si mesmo pela API, com um ou com dois admins.
func TestAdminAccountSelfActionRefused(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	tok := registerAs(t, rg, "chefe@example.com", true)
	self := accountID(t, rg, "chefe@example.com")

	check := func(label string) {
		t.Helper()
		for _, c := range [][2]string{{"POST", "/demote"}, {"DELETE", ""}} {
			rec := rg.do(c[0], accountsPath+"/"+self+c[1], "", bearer(tok))
			if rec.Code != http.StatusConflict || rec.errCode(t) != "self_action" {
				t.Errorf("%s: %s self = %d %s; want 409 self_action", label, c[0], rec.Code, rec.Body)
			}
		}
		if roleOf(t, rg, self) != "admin" {
			t.Errorf("%s: o papel não pode mudar", label)
		}
	}
	check("único admin")
	registerAs(t, rg, "outro@example.com", true)
	check("dois admins")
	if auditCount(t, rg, "account.demote")+auditCount(t, rg, "account.delete") != 0 {
		t.Error("ações recusadas não gravam auditoria")
	}
}

// O último admin é recusado: pela API só se chega a isso numa corrida, então
// aqui a transação do handler é exercida com o autor já fora do papel (como se
// outro pedido o tivesse rebaixado entre RequireAdmin e a ação). Nada persiste.
func TestAdminAccountLastAdminRefusedAndRolledBack(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	registerAs(t, rg, "chefe@example.com", true)
	registerAs(t, rg, "ana@example.com", false)
	chefe := uuidOf(t, accountID(t, rg, "chefe@example.com"))
	ana := uuidOf(t, accountID(t, rg, "ana@example.com"))
	if _, err := rg.rt.DB().Exec(`UPDATE learner SET role = 'admin' WHERE id = $1`, ana); err != nil {
		t.Fatal(err)
	}
	// Autor "fantasma" (não é o alvo): demote/delete do único admin restante.
	if _, err := rg.rt.DB().Exec(`UPDATE learner SET role = 'learner' WHERE id = $1`, chefe); err != nil {
		t.Fatal(err)
	}
	ctx := audit.WithActor(bg, audit.Actor{Account: chefe, Channel: audit.ChannelSession})
	for name, act := range map[string]accountAction{"demote": demoteAccount, "delete": deleteAccount} {
		tx, err := rg.rt.DB().BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		entry, err := act(ctx, tx, chefe, ana)
		if !errors.Is(err, auth.ErrLastAdmin) {
			t.Fatalf("%s: err = %v; want ErrLastAdmin", name, err)
		}
		_ = entry
		_ = tx.Rollback()
		rec := httptest.NewRecorder()
		writeAccountError(rec, err)
		if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "last_admin") {
			t.Errorf("%s: resposta = %d %s", name, rec.Code, rec.Body)
		}
	}
	if roleOf(t, rg, ana.String()) != "admin" {
		t.Error("o último admin deve continuar admin")
	}
	var n int
	_ = rg.rt.DB().QueryRow(`SELECT count(*) FROM learner WHERE id = $1`, ana).Scan(&n)
	if n != 1 {
		t.Error("o último admin não pode ser excluído")
	}
}

// Ação e registro são atômicos: se a auditoria falha, a ação é desfeita.
func TestAdminAccountActionRollsBackWhenAuditFails(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	tok := registerAs(t, rg, "chefe@example.com", true)
	registerAs(t, rg, "ana@example.com", false)
	ana := accountID(t, rg, "ana@example.com")
	// Faz a gravação da auditoria falhar (id da ação muito longa não existe; forçamos pela tabela).
	if _, err := rg.rt.DB().Exec(`ALTER TABLE admin_audit ADD CONSTRAINT falha CHECK (action <> 'account.promote')`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = rg.rt.DB().Exec(`ALTER TABLE admin_audit DROP CONSTRAINT falha`) })
	rec := rg.do("POST", accountsPath+"/"+ana+"/promote", "", bearer(tok))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("promote = %d %s; want 500", rec.Code, rec.Body)
	}
	if roleOf(t, rg, ana) != "learner" {
		t.Error("a promoção deveria ter sido desfeita junto com a auditoria")
	}
}
