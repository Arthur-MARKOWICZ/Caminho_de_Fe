package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/audit"
	"caminho-de-fe/backend/internal/auth"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const contentBase = "/api/v1/admin/content"

// completeLesson é uma lição que cumpre os critérios editoriais de publicação.
func fullLesson(title string) string {
	return "---\nid: nova-licao\ntitle: " + title + "\nnatureza: doutrinaria\nclassificacaoTematica: fe\n" +
		"dataPublicacao: 2026-01-02\ndataUltimaRevisao: 2026-01-03\nreferencias:\n  - tipo: catecismo\n    citacao: CIC 1\n---\n\nCorpo da lição.\n"
}

const incompleteLesson = "---\nid: sem-refs\ntitle: Sem referências\nnatureza: doutrinaria\n---\n\nCorpo.\n"

const newPath = "lessons/nova-licao.md"

type contentRig struct {
	authRig
	admin string
}

func newContentRig(t *testing.T) contentRig {
	t.Helper()
	rg := newAuthRig(t, auth.Config{})
	return contentRig{authRig: rg, admin: registerAs(t, rg, "chefe@example.com", true)}
}

func (c contentRig) call(t *testing.T, method, route, path string, body any) reply {
	t.Helper()
	u := contentBase + route
	if path != "" {
		u += "?path=" + url.QueryEscape(path)
	}
	raw := ""
	if body != nil {
		b, _ := json.Marshal(body)
		raw = string(b)
	}
	return c.do(method, u, raw, bearer(c.admin))
}

func (c contentRig) expect(t *testing.T, rec reply, status int) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d %s; want %d", rec.Code, rec.Body, status)
	}
}

func (c contentRig) save(t *testing.T, path, body string, base *int64) SaveContentResult {
	t.Helper()
	rec := c.call(t, "PUT", "/item", path, SaveContentRequest{Body: body, BaseVersionId: base})
	c.expect(t, rec, http.StatusOK)
	return decode[SaveContentResult](t, rec.ResponseRecorder)
}

func (c contentRig) state(t *testing.T, path string) ContentItem {
	t.Helper()
	rec := c.call(t, "GET", "/item", path, nil)
	c.expect(t, rec, http.StatusOK)
	return decode[ContentItem](t, rec.ResponseRecorder)
}

func (c contentRig) publicStatus(route string) int {
	return c.do("GET", route, "", nil).Code
}

func (c contentRig) errBody(t *testing.T, rec reply) ContentError {
	t.Helper()
	return decode[ContentError](t, rec.ResponseRecorder)
}

func (c contentRig) auditActions(t *testing.T) []string {
	t.Helper()
	rec := c.do("GET", auditPath+"?pageSize=100", "", bearer(c.admin))
	var out []string
	for _, it := range decode[AuditPage](t, rec.ResponseRecorder).Items {
		if strings.HasPrefix(it.Action, "content.") {
			if it.Channel != "session" || it.TargetType != "content" {
				t.Errorf("audit entry %+v: want channel session, target content", it)
			}
			out = append([]string{it.Action}, out...) // do mais antigo para o mais novo
		}
	}
	return out
}

func TestContentFullCycleReachesPublicRoutesWithoutRestart(t *testing.T) {
	c := newContentRig(t)
	const lessonRoute = "/api/v1/lessons/nova-licao"

	v1 := c.save(t, newPath, fullLesson("Primeira"), nil)
	if v1.Version.State != ContentVersionStateDraft || len(v1.Issues) != 0 {
		t.Fatalf("v1 = %+v", v1)
	}
	if got := c.publicStatus(lessonRoute); got != http.StatusNotFound {
		t.Fatalf("draft is public: %d", got)
	}
	it := c.state(t, newPath)
	if it.State != ContentStateDraft || it.Type != ContentItemTypeLesson || it.LatestVersionId == nil || *it.LatestVersionId != v1.Version.Id || it.Open == nil || it.Published != nil {
		t.Fatalf("item = %+v", it)
	}

	v2 := c.save(t, newPath, fullLesson("Segunda"), &v1.Version.Id)
	rec := c.call(t, "POST", "/item/submit", newPath, nil)
	c.expect(t, rec, http.StatusOK)
	if got := decode[ContentVersion](t, rec.ResponseRecorder); got.State != ContentVersionStateInReview || got.Id != v2.Version.Id {
		t.Fatalf("submit = %+v", got)
	}
	if got := c.publicStatus(lessonRoute); got != http.StatusNotFound {
		t.Fatalf("in_review is public: %d", got)
	}

	rec = c.call(t, "POST", "/item/publish", newPath, nil)
	c.expect(t, rec, http.StatusOK)
	pub := decode[PublishResult](t, rec.ResponseRecorder)
	if pub.Version.State != ContentVersionStatePublished || len(pub.Warnings) != 0 {
		t.Fatalf("publish = %+v", pub)
	}
	pubRec := c.do("GET", lessonRoute, "", nil)
	if pubRec.Code != http.StatusOK || !strings.Contains(pubRec.Body.String(), `"title":"Segunda"`) {
		t.Fatalf("after publish: %d %s", pubRec.Code, pubRec.Body)
	}
	if got := c.state(t, newPath).State; got != ContentStatePublished {
		t.Fatalf("state = %s", got)
	}

	rec = c.call(t, "POST", "/item/unpublish", newPath, nil)
	c.expect(t, rec, http.StatusOK)
	if got := decode[UnpublishResult](t, rec.ResponseRecorder); got.State != ContentStateUnpublished || len(got.Warnings) != 0 {
		t.Fatalf("unpublish = %+v", got)
	}
	if got := c.publicStatus(lessonRoute); got != http.StatusNotFound {
		t.Fatalf("unpublished still public: %d", got)
	}

	want := []string{"content.save_draft", "content.save_draft", "content.submit", "content.publish", "content.unpublish"}
	if got := c.auditActions(t); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("audit = %v; want %v", got, want)
	}
}

// Ponta a ponta (tarefa 7.1): rascunho, envio e publicação por sessão; a rota
// pública muda sem reinício e a auditoria tem os três registros, em ordem,
// com a conta do admin e o canal de sessão.
func TestContentEndToEndAuditHasThreeRecordsWithAuthorAndChannel(t *testing.T) {
	c := newContentRig(t)
	const lessonRoute = "/api/v1/lessons/nova-licao"
	var adminID string
	if err := c.rt.DB().QueryRow(`SELECT id FROM learner WHERE email = $1`, "chefe@example.com").Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	// descarta registros anteriores ao fluxo (registro de conta etc.).
	before := len(c.auditActions(t))

	v := c.save(t, newPath, fullLesson("Fluxo completo"), nil)
	c.expect(t, c.call(t, "POST", "/item/submit", newPath, nil), http.StatusOK)
	if got := c.publicStatus(lessonRoute); got != http.StatusNotFound {
		t.Fatalf("antes de publicar: %d", got)
	}
	c.expect(t, c.call(t, "POST", "/item/publish", newPath, nil), http.StatusOK)
	if rec := c.do("GET", lessonRoute, "", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"title":"Fluxo completo"`) {
		t.Fatalf("depois de publicar: %d %s", rec.Code, rec.Body)
	}

	rec := c.do("GET", auditPath+"?pageSize=100", "", bearer(c.admin))
	var got []AuditEntry
	for _, it := range decode[AuditPage](t, rec.ResponseRecorder).Items {
		if strings.HasPrefix(it.Action, "content.") {
			got = append([]AuditEntry{it}, got...)
		}
	}
	want := []string{"content.save_draft", "content.submit", "content.publish"}
	if len(got) != len(want) || before != 0 {
		t.Fatalf("auditoria = %+v (antes=%d); want %v", got, before, want)
	}
	for i, e := range got {
		if e.Action != want[i] || e.AccountId != adminID || e.Channel != "session" || e.TargetType != "content" || e.TargetId != newPath {
			t.Errorf("registro %d = %+v; want %s por %s via session em %s", i, e, want[i], adminID, newPath)
		}
	}
	h := decode[ContentVersionList](t, c.call(t, "GET", "/item/history", newPath, nil).ResponseRecorder)
	if len(h.Items) == 0 || h.Items[0].Id != v.Version.Id || h.Items[0].AuthorId == nil || *h.Items[0].AuthorId != adminID ||
		h.Items[0].Channel == nil || *h.Items[0].Channel != "session" {
		t.Fatalf("histórico = %+v", h)
	}
}

func TestContentInvalidPublishIsRefusedAndPublicStaysAsWas(t *testing.T) {
	c := newContentRig(t)
	const route = "/api/v1/lessons/primeira-licao"
	before := c.do("GET", route, "", nil).Body.String()

	// Edita uma lição publicada: a fixture não tem referências nem datas.
	cur := c.state(t, "lessons/primeira-licao.md")
	edited := strings.Replace(*cur.Published.Body, "title: Bem-vindo ao Caminhos da Fé", "title: Outro título", 1)
	c.save(t, "lessons/primeira-licao.md", edited, cur.LatestVersionId)
	c.expect(t, c.call(t, "POST", "/item/submit", "lessons/primeira-licao.md", nil), http.StatusOK)

	rec := c.call(t, "POST", "/item/publish", "lessons/primeira-licao.md", nil)
	c.expect(t, rec, http.StatusUnprocessableEntity)
	e := c.errBody(t, rec)
	if e.Error != "validation_failed" || e.Issues == nil {
		t.Fatalf("error = %+v", e)
	}
	fields := map[string]string{}
	for _, i := range *e.Issues {
		if i.Field != nil {
			fields[*i.Field] = i.Code
		}
	}
	if fields["referencias"] != "reference_required" || fields["classificacaoTematica"] != "theme_required" || fields["dataPublicacao"] != "date_required" {
		t.Errorf("issues = %+v", *e.Issues)
	}

	if after := c.do("GET", route, "", nil).Body.String(); after != before {
		t.Errorf("public changed:\nbefore %s\nafter  %s", before, after)
	}
	if got := c.state(t, "lessons/primeira-licao.md"); got.State != ContentStateInReview || got.Published == nil {
		t.Errorf("state after refused publish = %s", got.State)
	}
	for _, a := range c.auditActions(t) {
		if a == "content.publish" {
			t.Errorf("refused publish was audited")
		}
	}
}

func TestContentPublishRefusesBrokenCrossReference(t *testing.T) {
	c := newContentRig(t)
	// Quiz completo, mas sem nenhuma lição que o cite.
	quiz := "id: orfao\nnatureza: doutrinaria\nclassificacaoTematica: fe\ndataPublicacao: 2026-01-02\ndataUltimaRevisao: 2026-01-03\n" +
		"referencias:\n  - tipo: catecismo\n    citacao: CIC 1\nquestions:\n  - id: q1\n    type: true_false\n    prompt: P?\n    answer: true\n    explanation: E.\n"
	c.save(t, "quizzes/orfao.yaml", quiz, nil)
	c.expect(t, c.call(t, "POST", "/item/submit", "quizzes/orfao.yaml", nil), http.StatusOK)
	rec := c.call(t, "POST", "/item/publish", "quizzes/orfao.yaml", nil)
	c.expect(t, rec, http.StatusUnprocessableEntity)
	e := c.errBody(t, rec)
	if e.Issues == nil || len(*e.Issues) != 1 || (*e.Issues)[0].Code != "quiz_without_lesson" || (*e.Issues)[0].Field == nil {
		t.Fatalf("error = %+v", e)
	}
	if got := c.state(t, "quizzes/orfao.yaml").State; got != ContentStateInReview {
		t.Errorf("state = %s", got)
	}
}

func TestContentUnpublishRefusedWhenCatalogStillListsLesson(t *testing.T) {
	c := newContentRig(t)
	rec := c.call(t, "POST", "/item/unpublish", "lessons/explorar-o-catalogo.md", nil)
	c.expect(t, rec, http.StatusUnprocessableEntity)
	if c.publicStatus("/api/v1/lessons/explorar-o-catalogo") != http.StatusOK {
		t.Error("lesson left the public after refused unpublish")
	}
}

func TestContentSaveReportsIssuesAndSubmitRefusesInvalidDraft(t *testing.T) {
	c := newContentRig(t)
	bad := "---\nid: x\ntitle: X\n---\ncorpo\n" // sem natureza
	saved := c.save(t, "lessons/x.md", bad, nil)
	if len(saved.Issues) == 0 || saved.Issues[0].Field == nil || *saved.Issues[0].Field != "natureza" || saved.Issues[0].Code != "invalid_editorial" {
		t.Fatalf("issues = %+v", saved.Issues)
	}
	rec := c.call(t, "POST", "/item/submit", "lessons/x.md", nil)
	c.expect(t, rec, http.StatusUnprocessableEntity)
	e := c.errBody(t, rec)
	if e.Error != "validation_failed" || e.Issues == nil || *(*e.Issues)[0].Field != "natureza" || (*e.Issues)[0].Message == "" {
		t.Fatalf("error = %+v", e)
	}
	if got := c.state(t, "lessons/x.md").State; got != ContentStateDraft {
		t.Errorf("state after refused submit = %s; want draft", got)
	}
}

func TestContentStaleEditIs409AndWritesNothing(t *testing.T) {
	c := newContentRig(t)
	v1 := c.save(t, newPath, fullLesson("A"), nil)
	c.save(t, newPath, fullLesson("B"), &v1.Version.Id)

	rec := c.call(t, "PUT", "/item", newPath, SaveContentRequest{Body: fullLesson("C"), BaseVersionId: &v1.Version.Id})
	c.expect(t, rec, http.StatusConflict)
	e := c.errBody(t, rec)
	if e.Error != "conflict" || e.BaseVersionId == nil || *e.BaseVersionId != v1.Version.Id || e.CurrentVersionId == nil || *e.CurrentVersionId <= v1.Version.Id {
		t.Fatalf("error = %+v", e)
	}
	if body := *c.state(t, newPath).Open.Body; !strings.Contains(body, "title: B") {
		t.Errorf("stale edit changed the draft: %s", body)
	}
	// Item novo sem base, mas já existente, também conflita.
	rec = c.call(t, "PUT", "/item", newPath, SaveContentRequest{Body: fullLesson("D")})
	c.expect(t, rec, http.StatusConflict)
	if n := len(c.auditActions(t)); n != 2 {
		t.Errorf("audit entries = %d; want 2 (conflicts are not audited)", n)
	}
}

func TestContentInvalidTransitions(t *testing.T) {
	c := newContentRig(t)
	c.save(t, newPath, fullLesson("A"), nil)

	rec := c.call(t, "POST", "/item/publish", newPath, nil) // draft não publica
	c.expect(t, rec, http.StatusConflict)
	e := c.errBody(t, rec)
	if e.Error != "invalid_transition" || e.State == nil || *e.State != "draft" || e.Action == nil || *e.Action != "publish" {
		t.Fatalf("error = %+v", e)
	}
	c.expect(t, c.call(t, "POST", "/item/unpublish", newPath, nil), http.StatusConflict)
	c.expect(t, c.call(t, "POST", "/item/return", newPath, ReturnContentRequest{Note: "n"}), http.StatusConflict)
	c.expect(t, c.call(t, "POST", "/item/submit", newPath, nil), http.StatusOK)
	// Em revisão não se edita.
	cur := c.state(t, newPath)
	c.expect(t, c.call(t, "PUT", "/item", newPath, SaveContentRequest{Body: fullLesson("Z"), BaseVersionId: cur.LatestVersionId}), http.StatusConflict)
	if got := c.state(t, newPath).State; got != ContentStateInReview {
		t.Errorf("state = %s", got)
	}
}

func TestContentReturnNeedsNoteAndKeepsItInHistory(t *testing.T) {
	c := newContentRig(t)
	c.save(t, newPath, fullLesson("A"), nil)
	c.expect(t, c.call(t, "POST", "/item/submit", newPath, nil), http.StatusOK)

	rec := c.call(t, "POST", "/item/return", newPath, ReturnContentRequest{Note: "  "})
	c.expect(t, rec, http.StatusBadRequest)
	if c.errBody(t, rec).Error != "note_required" {
		t.Errorf("body = %s", rec.Body)
	}
	rec = c.call(t, "POST", "/item/return", newPath, ReturnContentRequest{Note: "Faltou uma fonte"})
	c.expect(t, rec, http.StatusOK)
	if v := decode[ContentVersion](t, rec.ResponseRecorder); v.State != ContentVersionStateDraft || v.Note == nil || *v.Note != "Faltou uma fonte" {
		t.Fatalf("return = %+v", v)
	}
	h := decode[ContentVersionList](t, c.call(t, "GET", "/item/history", newPath, nil).ResponseRecorder)
	if len(h.Items) != 1 || h.Items[0].Note == nil || h.Items[0].Body != nil || h.Items[0].AuthorId == nil || h.Items[0].Channel == nil || *h.Items[0].Channel != "session" {
		t.Fatalf("history = %+v", h)
	}
}

func TestContentRestoreCreatesDraftAndDoesNotPublish(t *testing.T) {
	c := newContentRig(t)
	const route = "/api/v1/lessons/nova-licao"
	v1 := c.save(t, newPath, fullLesson("Antiga"), nil)
	c.expect(t, c.call(t, "POST", "/item/submit", newPath, nil), http.StatusOK)
	c.expect(t, c.call(t, "POST", "/item/publish", newPath, nil), http.StatusOK)
	cur := c.state(t, newPath)
	v2 := c.save(t, newPath, fullLesson("Nova"), cur.LatestVersionId)
	c.expect(t, c.call(t, "POST", "/item/submit", newPath, nil), http.StatusOK)
	c.expect(t, c.call(t, "POST", "/item/publish", newPath, nil), http.StatusOK)
	if !strings.Contains(c.do("GET", route, "", nil).Body.String(), `"title":"Nova"`) {
		t.Fatal("v2 not public")
	}

	latest := c.state(t, newPath).LatestVersionId
	rec := c.call(t, "POST", "/item/restore", newPath, RestoreContentRequest{VersionId: v1.Version.Id, BaseVersionId: *latest})
	c.expect(t, rec, http.StatusOK)
	restored := decode[SaveContentResult](t, rec.ResponseRecorder)
	if restored.Version.State != ContentVersionStateDraft || restored.Version.Body == nil || !strings.Contains(*restored.Version.Body, "title: Antiga") {
		t.Fatalf("restore = %+v", restored)
	}
	if !strings.Contains(c.do("GET", route, "", nil).Body.String(), `"title":"Nova"`) {
		t.Error("restore changed what the public sees")
	}
	if got := c.state(t, newPath); got.State != ContentStateDraft || got.Published == nil {
		t.Errorf("state = %s", got.State)
	}
	// Versão que não existe e base velha.
	c.expect(t, c.call(t, "POST", "/item/restore", newPath, RestoreContentRequest{VersionId: 999999, BaseVersionId: restored.Version.Id}), http.StatusNotFound)
	c.expect(t, c.call(t, "POST", "/item/restore", newPath, RestoreContentRequest{VersionId: v2.Version.Id, BaseVersionId: v1.Version.Id}), http.StatusConflict)
}

func TestContentCompareAndVersion(t *testing.T) {
	c := newContentRig(t)
	v1 := c.save(t, newPath, fullLesson("Um"), nil)
	v2 := c.save(t, newPath, fullLesson("Dois"), &v1.Version.Id)

	u := contentBase + "/item/compare?path=" + url.QueryEscape(newPath) + "&from=" + itoa(v1.Version.Id) + "&to=" + itoa(v2.Version.Id)
	rec := c.do("GET", u, "", bearer(c.admin))
	c.expect(t, rec, http.StatusOK)
	cmp := decode[ContentComparison](t, rec.ResponseRecorder)
	var added, removed int
	for _, l := range cmp.Lines {
		switch l.Op {
		case "added":
			added++
		case "removed":
			removed++
		}
	}
	if !cmp.Changed || added != 1 || removed != 1 || cmp.From.Id != v1.Version.Id || cmp.To.Id != v2.Version.Id {
		t.Fatalf("compare = %+v", cmp)
	}
	bad := contentBase + "/item/compare?path=" + url.QueryEscape(newPath) + "&from=" + itoa(v1.Version.Id)
	c.expect(t, c.do("GET", bad, "", bearer(c.admin)), http.StatusBadRequest)

	vu := contentBase + "/item/version?path=" + url.QueryEscape(newPath) + "&versionId=" + itoa(v1.Version.Id)
	rec = c.do("GET", vu, "", bearer(c.admin))
	c.expect(t, rec, http.StatusOK)
	if v := decode[ContentVersion](t, rec.ResponseRecorder); v.Body == nil || !strings.Contains(*v.Body, "title: Um") {
		t.Fatalf("version = %+v", v)
	}
	c.expect(t, c.do("GET", vu+"0", "", bearer(c.admin)), http.StatusNotFound)
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func TestContentListFiltersAndReviewQueueOldestFirst(t *testing.T) {
	c := newContentRig(t)
	for _, p := range []string{"glossary/b.md", "glossary/a.md"} {
		id := strings.TrimSuffix(strings.TrimPrefix(p, "glossary/"), ".md")
		c.save(t, p, "---\nid: "+id+"\ntermo: T\nnatureza: historica\n---\ncorpo\n", nil)
		c.expect(t, c.call(t, "POST", "/item/submit", p, nil), http.StatusOK)
	}
	rec := c.do("GET", contentBase+"/items?state=in_review", "", bearer(c.admin))
	c.expect(t, rec, http.StatusOK)
	q := decode[ContentItemList](t, rec.ResponseRecorder)
	if len(q.Items) != 2 || q.Items[0].Path != "glossary/b.md" || q.Items[1].Path != "glossary/a.md" || q.Items[0].AuthorId == nil || q.Items[0].Channel == nil || q.Items[0].Type != ContentItemTypeGlossary {
		t.Fatalf("queue = %+v", q.Items)
	}
	rec = c.do("GET", contentBase+"/items?state=published&type=lesson", "", bearer(c.admin))
	pub := decode[ContentItemList](t, rec.ResponseRecorder)
	if len(pub.Items) != 2 {
		t.Fatalf("published lessons = %+v", pub.Items)
	}
	c.expect(t, c.do("GET", contentBase+"/items?state=nope", "", bearer(c.admin)), http.StatusBadRequest)
}

func TestContentBadInput(t *testing.T) {
	c := newContentRig(t)
	for _, p := range []string{"", "../x.md", "lessons/../quizzes/x.yaml", "README.md", "/lessons/x.md"} {
		rec := c.call(t, "GET", "/item", p, nil)
		c.expect(t, rec, http.StatusBadRequest)
		if c.errBody(t, rec).Error != "invalid_path" {
			t.Errorf("path %q: %s", p, rec.Body)
		}
	}
	c.expect(t, c.call(t, "GET", "/item", "lessons/nao-existe.md", nil), http.StatusNotFound)
	c.expect(t, c.call(t, "POST", "/item/submit", "lessons/nao-existe.md", nil), http.StatusNotFound)
	rec := c.do("PUT", contentBase+"/item?path="+url.QueryEscape(newPath), "{nope", bearer(c.admin))
	c.expect(t, rec, http.StatusBadRequest)
	if c.errBody(t, rec).Error != "invalid_body" {
		t.Errorf("body = %s", rec.Body)
	}
}

func TestContentRoutesRequireAdmin(t *testing.T) {
	c := newContentRig(t)
	learner := c.register(t)
	routes := []struct{ method, route string }{
		{"GET", "/items"}, {"GET", "/item"}, {"PUT", "/item"}, {"POST", "/item/submit"}, {"POST", "/item/return"},
		{"POST", "/item/publish"}, {"POST", "/item/unpublish"}, {"GET", "/item/history"}, {"GET", "/item/version"},
		{"GET", "/item/compare"}, {"POST", "/item/restore"},
	}
	for _, rt := range routes {
		u := contentBase + rt.route + "?path=" + url.QueryEscape(newPath)
		if rec := c.do(rt.method, u, "{}", nil); rec.Code != http.StatusUnauthorized || rec.errCode(t) != "auth_required" {
			t.Errorf("%s %s anônimo = %d %s", rt.method, rt.route, rec.Code, rec.Body)
		}
		if rec := c.do(rt.method, u, "{}", bearer(learner)); rec.Code != http.StatusForbidden || rec.errCode(t) != "forbidden" {
			t.Errorf("%s %s aprendiz = %d %s", rt.method, rt.route, rec.Code, rec.Body)
		}
	}
	if n := len(c.auditActions(t)); n != 0 {
		t.Errorf("refused calls wrote %d audit entries", n)
	}
}

func TestRequireSessionRefusesOtherChannels(t *testing.T) {
	called := false
	h := requireSession(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	for _, ch := range []audit.Channel{"token", ""} {
		req := httptest.NewRequest("POST", "/", nil).WithContext(audit.WithActor(bg, audit.Actor{Account: uuid.New(), Channel: ch}))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"forbidden"`) || called {
			t.Errorf("channel %q = %d %s called=%v", ch, rec.Code, rec.Body, called)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/", nil).WithContext(audit.WithActor(bg, audit.Actor{Account: uuid.New(), Channel: audit.ChannelSession})))
	if !called {
		t.Errorf("session refused: %d", rec.Code)
	}
}

func TestContentReloadFailureIsAWarningNotARollback(t *testing.T) {
	c := newContentRig(t)
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(c.a.CheckOrigin, c.a.Identify)
		mountAdmin(r, c.a, func(r chi.Router) {
			adminContentRoutes(r, c.rt.DB(), func(_ context.Context) error { return errors.New("boom") })
		})
	})
	c.h = r

	c.save(t, newPath, fullLesson("A"), nil)
	c.expect(t, c.call(t, "POST", "/item/submit", newPath, nil), http.StatusOK)
	rec := c.call(t, "POST", "/item/publish", newPath, nil)
	c.expect(t, rec, http.StatusOK)
	pub := decode[PublishResult](t, rec.ResponseRecorder)
	if len(pub.Warnings) != 1 || pub.Warnings[0].Code != "reload_failed" {
		t.Fatalf("warnings = %+v", pub.Warnings)
	}
	if got := c.state(t, newPath).State; got != ContentStatePublished {
		t.Errorf("state = %s; publication was rolled back", got)
	}
}

const newPrayerPath = "prayers/nova-oracao.md"

func fullPrayer(summary string) string {
	return "---\nid: nova-oracao\ntitle: Nova Oração\nresumo: " + summary + "\nnatureza: interpretativa\nclassificacaoTematica: oracao\n" +
		"dataPublicacao: 2026-01-02\ndataUltimaRevisao: 2026-01-03\nreferencias:\n  - tipo: catecismo\n    citacao: CIC 1\n---\n\nPrimeiro verso,\nsegundo verso.\n"
}

func TestContentPrayerIsTypedPublishedAndFilteredByType(t *testing.T) {
	c := newContentRig(t)
	c.save(t, newPrayerPath, fullPrayer("Oração de teste."), nil)
	if got := c.state(t, newPrayerPath).Type; got != ContentItemTypePrayer {
		t.Fatalf("type = %s", got)
	}
	c.expect(t, c.call(t, "POST", "/item/submit", newPrayerPath, nil), http.StatusOK)
	c.expect(t, c.call(t, "POST", "/item/publish", newPrayerPath, nil), http.StatusOK)
	if rec := c.do("GET", "/api/v1/prayers/nova-oracao", "", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"title":"Nova Oração"`) {
		t.Fatalf("after publish: %d %s", rec.Code, rec.Body)
	}

	rec := c.do("GET", contentBase+"/items?type=prayer", "", bearer(c.admin))
	c.expect(t, rec, http.StatusOK)
	list := decode[ContentItemList](t, rec.ResponseRecorder)
	if len(list.Items) == 0 {
		t.Fatal("no prayers listed")
	}
	found := false
	for _, it := range list.Items {
		if it.Type != ContentItemTypePrayer {
			t.Errorf("non-prayer in prayer list: %+v", it)
		}
		found = found || it.Path == newPrayerPath && it.State == ContentStatePublished
	}
	if !found {
		t.Errorf("%s not listed as published: %+v", newPrayerPath, list.Items)
	}
	c.expect(t, c.do("GET", contentBase+"/items?type=nope", "", bearer(c.admin)), http.StatusBadRequest)
}

func TestContentPrayerWithoutReferenceIsAPublishPendencyAndBadOneIsRefused(t *testing.T) {
	c := newContentRig(t)
	noRefs := "---\nid: nova-oracao\ntitle: Nova Oração\nresumo: R.\nnatureza: interpretativa\n---\n\nVerso.\n"
	c.save(t, newPrayerPath, noRefs, nil)
	c.expect(t, c.call(t, "POST", "/item/submit", newPrayerPath, nil), http.StatusOK)
	rec := c.call(t, "POST", "/item/publish", newPrayerPath, nil)
	c.expect(t, rec, http.StatusUnprocessableEntity)
	if e := c.errBody(t, rec); e.Issues == nil || (*e.Issues)[0].Code != "reference_required" || (*e.Issues)[0].Path == nil || *(*e.Issues)[0].Path != newPrayerPath {
		t.Fatalf("error = %+v", e)
	}

	// Empty summary: submit is refused naming the prayer.
	bad := strings.Replace(fullPrayer(`""`), "id: nova-oracao", "id: outra", 1)
	c.save(t, "prayers/outra.md", bad, nil)
	rec = c.call(t, "POST", "/item/submit", "prayers/outra.md", nil)
	c.expect(t, rec, http.StatusUnprocessableEntity)
	if e := c.errBody(t, rec); e.Issues == nil || (*e.Issues)[0].Path == nil || *(*e.Issues)[0].Path != "prayers/outra.md" {
		t.Fatalf("error = %+v", e)
	}
}

const newSaintPath = "saints/nova-santa.md"

func fullSaint(summary string) string {
	return "---\nid: nova-santa\ntitle: Nova Santa\nresumo: " + summary + "\nconhecidoPor: Algo.\nnatureza: historica\nclassificacaoTematica: santos\n" +
		"dataPublicacao: 2026-01-02\ndataUltimaRevisao: 2026-01-03\nreferencias:\n  - tipo: magisterio\n    citacao: Doc 1\n---\n\nVida.\n"
}

func TestContentSaintIsTypedPublishedAndFilteredByType(t *testing.T) {
	c := newContentRig(t)
	c.save(t, newSaintPath, fullSaint("Santa de teste."), nil)
	c.save(t, newPrayerPath, fullPrayer("Oração de teste."), nil)
	if got := c.state(t, newSaintPath).Type; got != ContentItemTypeSaint {
		t.Fatalf("type = %s", got)
	}
	c.expect(t, c.call(t, "POST", "/item/submit", newSaintPath, nil), http.StatusOK)
	c.expect(t, c.call(t, "POST", "/item/publish", newSaintPath, nil), http.StatusOK)
	if rec := c.do("GET", "/api/v1/saints/nova-santa", "", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"title":"Nova Santa"`) {
		t.Fatalf("after publish: %d %s", rec.Code, rec.Body)
	}

	rec := c.do("GET", contentBase+"/items?type=saint", "", bearer(c.admin))
	c.expect(t, rec, http.StatusOK)
	list := decode[ContentItemList](t, rec.ResponseRecorder)
	found := false
	for _, it := range list.Items {
		if it.Type != ContentItemTypeSaint {
			t.Errorf("non-saint in saint list: %+v", it)
		}
		found = found || it.Path == newSaintPath && it.State == ContentStatePublished
	}
	if !found {
		t.Errorf("%s not listed as published: %+v", newSaintPath, list.Items)
	}
	c.expect(t, c.do("GET", contentBase+"/items?type=nope", "", bearer(c.admin)), http.StatusBadRequest)
}

const newVirtuePath = "virtues/nova-virtude.md"

func fullVirtue(summary string) string {
	return "---\nid: nova-virtude\ntitle: Nova Virtude\nresumo: " + summary + "\ngrupo: cardeal\nordem: 1\n" +
		"praticas:\n  - area: Família\n    exemplo: Um exemplo.\nproposito: Propósito.\nexame:\n  - Pergunta?\n" +
		"natureza: interpretativa\nclassificacaoTematica: virtudes\ndataPublicacao: 2026-01-02\ndataUltimaRevisao: 2026-01-03\n" +
		"referencias:\n  - tipo: magisterio\n    citacao: CIC 1803\n---\n\nEnsino.\n"
}

func TestContentVirtueIsTypedPublishedFilteredAndRefusedWhenBad(t *testing.T) {
	c := newContentRig(t)
	c.save(t, newVirtuePath, fullVirtue("Virtude de teste."), nil)
	if got := c.state(t, newVirtuePath).Type; got != ContentItemTypeVirtue {
		t.Fatalf("type = %s", got)
	}
	c.expect(t, c.call(t, "POST", "/item/submit", newVirtuePath, nil), http.StatusOK)
	c.expect(t, c.call(t, "POST", "/item/publish", newVirtuePath, nil), http.StatusOK)
	if rec := c.do("GET", "/api/v1/virtues/nova-virtude", "", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"title":"Nova Virtude"`) {
		t.Fatalf("after publish: %d %s", rec.Code, rec.Body)
	}

	rec := c.do("GET", contentBase+"/items?type=virtue", "", bearer(c.admin))
	c.expect(t, rec, http.StatusOK)
	list := decode[ContentItemList](t, rec.ResponseRecorder)
	found := false
	for _, it := range list.Items {
		if it.Type != ContentItemTypeVirtue {
			t.Errorf("non-virtue in virtue list: %+v", it)
		}
		found = found || it.Path == newVirtuePath && it.State == ContentStatePublished
	}
	if !found {
		t.Errorf("%s not listed as published: %+v", newVirtuePath, list.Items)
	}

	const badPath = "virtues/outra.md"
	c.save(t, badPath, strings.Replace(fullVirtue(`""`), "id: nova-virtude", "id: outra", 1), nil)
	rec = c.call(t, "POST", "/item/submit", badPath, nil)
	c.expect(t, rec, http.StatusUnprocessableEntity)
	if e := c.errBody(t, rec); e.Issues == nil || (*e.Issues)[0].Path == nil || *(*e.Issues)[0].Path != badPath {
		t.Fatalf("error = %+v", e)
	}
}

const newDevotionPath = "devotions/nova-devocao.md"

func fullDevotion(step string) string {
	return "---\nid: nova-devocao\ntitle: Nova Devoção\nresumo: Resumo.\nnatureza: interpretativa\nclassificacaoTematica: oracoes\n" +
		"dataPublicacao: 2026-01-02\ndataUltimaRevisao: 2026-01-03\nreferencias:\n  - tipo: magisterio\n    citacao: Doc 1\n" +
		"abertura:\n" + step + "---\n\nExplicação.\n"
}

func TestContentDevotionIsTypedPublishedFilteredAndChecksPrayers(t *testing.T) {
	c := newContentRig(t)
	c.save(t, newPrayerPath, fullPrayer("Oração de teste."), nil)
	c.save(t, newDevotionPath, fullDevotion("  - oracao: nova-oracao\n"), nil)
	if got := c.state(t, newDevotionPath).Type; got != ContentItemTypeDevotion {
		t.Fatalf("type = %s", got)
	}
	c.expect(t, c.call(t, "POST", "/item/submit", newDevotionPath, nil), http.StatusOK)
	// The prayer is not published yet: a publish pendency on the devotion.
	c.expect(t, c.call(t, "POST", "/item/publish", newDevotionPath, nil), http.StatusUnprocessableEntity)

	c.expect(t, c.call(t, "POST", "/item/submit", newPrayerPath, nil), http.StatusOK)
	c.expect(t, c.call(t, "POST", "/item/publish", newPrayerPath, nil), http.StatusOK)
	c.expect(t, c.call(t, "POST", "/item/publish", newDevotionPath, nil), http.StatusOK)
	if rec := c.do("GET", "/api/v1/devotions/nova-devocao", "", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"title":"Nova Devoção"`) {
		t.Fatalf("after publish: %d %s", rec.Code, rec.Body)
	}

	rec := c.do("GET", contentBase+"/items?type=devotion", "", bearer(c.admin))
	c.expect(t, rec, http.StatusOK)
	list := decode[ContentItemList](t, rec.ResponseRecorder)
	found := false
	for _, it := range list.Items {
		if it.Type != ContentItemTypeDevotion {
			t.Errorf("non-devotion in devotion list: %+v", it)
		}
		found = found || it.Path == newDevotionPath && it.State == ContentStatePublished
	}
	if !found {
		t.Errorf("%s not listed as published: %+v", newDevotionPath, list.Items)
	}
}

func TestContentSinBadFileIsRefusedNamingItsPath(t *testing.T) {
	c := newContentRig(t)
	const path = "sins/novo-pecado.md"
	bad := strings.Replace(sinDoc("novo-pecado", "Novo Pecado", "1", ""), "exame:\n  - Pergunta?", "exame: []", 1)
	c.save(t, path, bad, nil)
	rec := c.call(t, "POST", "/item/submit", path, nil)
	c.expect(t, rec, http.StatusUnprocessableEntity)
	if e := c.errBody(t, rec); e.Issues == nil || (*e.Issues)[0].Path == nil || *(*e.Issues)[0].Path != path {
		t.Fatalf("error = %+v", e)
	}
}

func TestContentSinIsTypedPublishedAndFilteredByType(t *testing.T) {
	c := newContentRig(t)
	const path = "sins/novo-pecado.md"
	c.save(t, path, sinDoc("novo-pecado", "Novo Pecado", "8", "classificacaoTematica: pecados\ndataPublicacao: 2026-01-02\ndataUltimaRevisao: 2026-01-03\n"), nil)
	if got := c.state(t, path).Type; got != ContentItemTypeSin {
		t.Fatalf("type = %s", got)
	}
	c.expect(t, c.call(t, "POST", "/item/submit", path, nil), http.StatusOK)
	c.expect(t, c.call(t, "POST", "/item/publish", path, nil), http.StatusOK)
	if got := c.do("GET", "/api/v1/sins/novo-pecado", "", nil); got.Code != http.StatusOK {
		t.Fatalf("after publish: %d %s", got.Code, got.Body)
	}
	rec := c.do("GET", contentBase+"/items?type=sin", "", bearer(c.admin))
	c.expect(t, rec, http.StatusOK)
	list := decode[ContentItemList](t, rec.ResponseRecorder)
	if len(list.Items) == 0 {
		t.Fatal("sin list is empty")
	}
	for _, it := range list.Items {
		if it.Type != ContentItemTypeSin {
			t.Errorf("non-sin in sin list: %+v", it)
		}
	}
}
