package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"caminho-de-fe/backend/internal/audit"
	"caminho-de-fe/backend/internal/auth"

	"github.com/google/uuid"
)

const auditPath = "/api/v1/admin/audit"

// seedAudit grava n registros por ação, cada um na sua transação, como a ação real faria.
func seedAudit(t *testing.T, rg authRig, actor uuid.UUID, action string, n int) {
	t.Helper()
	ctx := audit.WithActor(bg, audit.Actor{Account: actor, Channel: audit.ChannelSession})
	for i := 0; i < n; i++ {
		tx, err := rg.rt.DB().BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := audit.Record(ctx, tx, audit.Entry{Action: action, TargetType: "account", TargetID: fmt.Sprint(i), Summary: "resumo"}); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
}

func getAuditPage(t *testing.T, rg authRig, tok, query string) AuditPage {
	t.Helper()
	rec := rg.do("GET", auditPath+query, "", bearer(tok))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d %s", query, rec.Code, rec.Body)
	}
	var p AuditPage
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAdminAuditListFiltersAndPaginates(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	tok := registerAs(t, rg, "chefe@example.com", true)
	a, b := uuid.New(), uuid.New()
	seedAudit(t, rg, a, "account.promote", 3)
	seedAudit(t, rg, b, "account.delete", 2)

	all := getAuditPage(t, rg, tok, "")
	if all.Total != 5 || len(all.Items) != 5 || all.Page != 1 || all.PageSize != 25 {
		t.Fatalf("all = %+v", all)
	}
	if all.Items[0].Action != "account.delete" || all.Items[0].Id < all.Items[1].Id || all.Items[0].Channel != "session" {
		t.Errorf("not newest first: %+v", all.Items[:2])
	}

	byAction := getAuditPage(t, rg, tok, "?action=account.promote")
	if byAction.Total != 3 || len(byAction.Items) != 3 {
		t.Fatalf("byAction = %+v", byAction)
	}
	for _, it := range byAction.Items {
		if it.Action != "account.promote" {
			t.Errorf("item %+v leaked through action filter", it)
		}
	}

	byAcc := getAuditPage(t, rg, tok, "?accountId="+url.QueryEscape(b.String()))
	if byAcc.Total != 2 || byAcc.Items[0].AccountId != b.String() {
		t.Fatalf("byAcc = %+v", byAcc)
	}
	both := getAuditPage(t, rg, tok, "?action=account.promote&accountId="+b.String())
	if both.Total != 0 || len(both.Items) != 0 {
		t.Fatalf("both = %+v; want empty", both)
	}

	p2 := getAuditPage(t, rg, tok, "?page=2&pageSize=2")
	if p2.Total != 5 || len(p2.Items) != 2 || p2.Page != 2 || p2.Items[0].Id != all.Items[2].Id {
		t.Fatalf("page 2 = %+v", p2)
	}
	if p3 := getAuditPage(t, rg, tok, "?page=3&pageSize=2"); len(p3.Items) != 1 {
		t.Fatalf("page 3 = %+v", p3)
	}
}

func TestAdminAuditRejectsBadQuery(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	tok := registerAs(t, rg, "chefe@example.com", true)
	for _, q := range []string{"?page=0", "?pageSize=101", "?pageSize=x", "?accountId=nao-uuid"} {
		if rec := rg.do("GET", auditPath+q, "", bearer(tok)); rec.Code != http.StatusBadRequest || rec.errCode(t) != "invalid_query" {
			t.Errorf("%s = %d %s; want 400 invalid_query", q, rec.Code, rec.Body)
		}
	}
}

func TestAdminAuditIsGuardedAndReadOnly(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	learner := rg.register(t)
	tok := registerAs(t, rg, "chefe@example.com", true)
	seedAudit(t, rg, uuid.New(), "account.promote", 1)

	if rec := rg.do("GET", auditPath, "", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("anônimo = %d; want 401", rec.Code)
	}
	if rec := rg.do("GET", auditPath, "", bearer(learner)); rec.Code != http.StatusForbidden || rec.errCode(t) != "forbidden" {
		t.Errorf("aprendiz = %d %s; want 403 forbidden", rec.Code, rec.Body)
	}
	for _, m := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		rec := rg.do(m, auditPath, `{}`, bearer(tok))
		if rec.Code != http.StatusMethodNotAllowed && rec.Code != http.StatusNotFound {
			t.Errorf("%s = %d; want 405 or 404", m, rec.Code)
		}
		if rec := rg.do(m, auditPath+"/1", `{}`, bearer(tok)); rec.Code != http.StatusMethodNotAllowed && rec.Code != http.StatusNotFound {
			t.Errorf("%s /1 = %d; want 405 or 404", m, rec.Code)
		}
	}
	if p := getAuditPage(t, rg, tok, ""); p.Total != 1 {
		t.Errorf("total after writes = %d; want 1", p.Total)
	}
}

// withActor entrega ao handler o autor (conta + canal session) do pedido.
func TestAdminGroupSetsActor(t *testing.T) {
	var got audit.Actor
	h := withActor(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got, _ = audit.ActorFrom(r.Context()) }))
	id := uuid.New()
	req, _ := http.NewRequestWithContext(auth.WithLearner(bg, id), "GET", "/", nil)
	h.ServeHTTP(httptest.NewRecorder(), req)
	if got.Account != id || got.Channel != audit.ChannelSession {
		t.Errorf("actor = %+v", got)
	}
}
