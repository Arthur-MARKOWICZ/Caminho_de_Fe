package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/auth"
)

const reportsPath = "/api/v1/admin/reports"

func seedReports(t *testing.T, rg authRig) {
	t.Helper()
	_, err := rg.rt.DB().Exec(`INSERT INTO content_report (kind, item_id, problem, body, contact_email, created_at) VALUES
		('lesson', 'a', 'typo', 'um', 'l@example.com', '2026-01-01T10:00:00Z'),
		('glossary', 'b', 'doctrinal', 'dois', NULL, '2026-01-02T10:00:00Z'),
		('lesson', 'c', 'other', 'tres', NULL, '2026-01-03T10:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAdminReportsListFiltersAndPagination(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	admin := registerAs(t, rg, "chefe@example.com", true)
	seedReports(t, rg)
	list := func(q string) AdminReportPage {
		t.Helper()
		rec := rg.do("GET", reportsPath+q, "", bearer(admin))
		if rec.Code != http.StatusOK {
			t.Fatalf("list %q = %d %s", q, rec.Code, rec.Body)
		}
		return decode[AdminReportPage](t, rec.ResponseRecorder)
	}
	all := list("")
	if all.Total != 3 || len(all.Items) != 3 || all.Items[0].ItemId != "c" || all.Items[0].State != "open" {
		t.Fatalf("all = %+v", all)
	}
	if last := all.Items[2]; last.Email == nil || *last.Email != "l@example.com" || last.AccountId != nil {
		t.Errorf("último = %+v", last)
	}

	// Resolve o do meio e filtra por estado e por tipo.
	id := all.Items[1].Id
	rec := rg.do("POST", reportsPath+"/"+formatInt(id)+"/state", `{"state":"resolved","note":"corrigido"}`, bearer(admin))
	if rec.Code != http.StatusOK {
		t.Fatalf("set state = %d %s", rec.Code, rec.Body)
	}
	if got := decode[AdminReport](t, rec.ResponseRecorder); got.State != "resolved" || got.Note != "corrigido" || got.Id != id {
		t.Errorf("reporte = %+v", got)
	}
	if p := list("?state=open&kind=lesson"); p.Total != 2 {
		t.Errorf("open+lesson = %+v", p)
	}
	if p := list("?state=resolved"); p.Total != 1 || p.Items[0].Id != id {
		t.Errorf("resolved = %+v", p)
	}
	if p := list("?kind=glossary&state=open"); p.Total != 0 || p.Items == nil {
		t.Errorf("glossary open = %+v", p)
	}
	if p := list("?pageSize=2&page=2"); len(p.Items) != 1 || p.Total != 3 {
		t.Errorf("página 2 = %+v", p)
	}
	for _, q := range []string{"?state=x", "?kind=x", "?page=0", "?pageSize=101"} {
		if rec := rg.do("GET", reportsPath+q, "", bearer(admin)); rec.Code != http.StatusBadRequest || rec.errCode(t) != "invalid_query" {
			t.Errorf("%s = %d %s", q, rec.Code, rec.Body)
		}
	}
}

func formatInt(n int64) string { return strconv.FormatInt(n, 10) }

func TestAdminReportsSetStateAuditAndErrors(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	admin := registerAs(t, rg, "chefe@example.com", true)
	seedReports(t, rg)
	var id int64
	if err := rg.rt.DB().QueryRow(`SELECT id FROM content_report ORDER BY id LIMIT 1`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	path := reportsPath + "/" + formatInt(id) + "/state"
	stateOf := func() (string, string) {
		var s, n string
		if err := rg.rt.DB().QueryRow(`SELECT state, note FROM content_report WHERE id = $1`, id).Scan(&s, &n); err != nil {
			t.Fatal(err)
		}
		return s, n
	}

	if rec := rg.do("POST", path, `{"state":"dismissed"}`, bearer(admin)); rec.Code != http.StatusOK {
		t.Fatalf("dismiss = %d %s", rec.Code, rec.Body)
	}
	if rec := rg.do("POST", path, `{"state":"open","note":"reaberto"}`, bearer(admin)); rec.Code != http.StatusOK {
		t.Fatalf("reopen = %d %s", rec.Code, rec.Body)
	}
	if s, n := stateOf(); s != "open" || n != "reaberto" {
		t.Errorf("estado = %s, nota = %q", s, n)
	}
	if got := auditCount(t, rg, "report.state"); got != 2 {
		t.Errorf("auditoria = %d; want uma por mudança (2)", got)
	}

	bad := map[string]string{
		"unknown state": `{"state":"fechado"}`,
		"missing state": `{}`,
		"note too long": `{"state":"resolved","note":"` + strings.Repeat("é", 1001) + `"}`,
		"bad json":      `{`,
	}
	for name, body := range bad {
		if rec := rg.do("POST", path, body, bearer(admin)); rec.Code != http.StatusBadRequest || rec.errCode(t) != "invalid_report_state" {
			t.Errorf("%s = %d %s; want 400", name, rec.Code, rec.Body)
		}
	}
	if rec := rg.do("POST", path, `{"state":"resolved","note":"`+strings.Repeat("é", 1000)+`"}`, bearer(admin)); rec.Code != http.StatusOK {
		t.Errorf("nota de 1000 caracteres = %d; want 200", rec.Code)
	}
	if rec := rg.do("POST", reportsPath+"/999999/state", `{"state":"resolved"}`, bearer(admin)); rec.Code != http.StatusNotFound || rec.errCode(t) != "report_not_found" {
		t.Errorf("inexistente = %d %s", rec.Code, rec.Body)
	}
	if rec := rg.do("POST", reportsPath+"/abc/state", `{"state":"resolved"}`, bearer(admin)); rec.Code != http.StatusBadRequest {
		t.Errorf("id inválido = %d", rec.Code)
	}
	if got := auditCount(t, rg, "report.state"); got != 3 {
		t.Errorf("auditoria depois dos erros = %d; want 3 (só a última mudança válida)", got)
	}
}

func TestAdminReportsAccessControl(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	admin := registerAs(t, rg, "chefe@example.com", true)
	learner := registerAs(t, rg, "ana@example.com", false)
	seedReports(t, rg)
	token, _ := newToken(t, rg, admin, `{"name":"a"}`)
	for _, c := range []struct {
		who  string
		hdr  map[string]string
		want int
	}{{"visitante", nil, 401}, {"aprendiz", bearer(learner), 403}, {"token", bearer(token), 403}} {
		for _, r := range []struct{ m, p, b string }{{"GET", reportsPath, ""}, {"POST", reportsPath + "/1/state", `{"state":"resolved"}`}} {
			if rec := rg.do(r.m, r.p, r.b, c.hdr); rec.Code != c.want {
				t.Errorf("%s %s %s = %d; want %d", c.who, r.m, r.p, rec.Code, c.want)
			}
		}
	}
	if s := stateOfFirst(t, rg); s != "open" {
		t.Errorf("estado mudou: %s", s)
	}
}

func stateOfFirst(t *testing.T, rg authRig) string {
	t.Helper()
	var s string
	if err := rg.rt.DB().QueryRow(`SELECT state FROM content_report ORDER BY id LIMIT 1`).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}
