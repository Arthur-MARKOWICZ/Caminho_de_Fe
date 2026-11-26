package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/db/dbtest"
)

const completeEditorial = `natureza: historica
referencias:
  - tipo: catecismo
    citacao: "§1213"
    url: https://www.vatican.va/archive/cathechism_po/index_new/prima-pagina-cic_po.html
  - tipo: biblia
    citacao: Mt 28,19
responsavelEditorial: Equipe editorial
classificacaoTematica: Sacramentos
dataPublicacao: 2026-05-01
dataUltimaRevisao: 2026-06-10
`

// editorialTestHandler serves a package with one complete lesson (with quiz),
// one library entry, one glossary term, and one timeline event.
func editorialTestHandler(t *testing.T) http.Handler {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"lessons/completa.md":     "---\nid: completa\ntitle: Completa\nquiz: qz\n" + completeEditorial + "---\n\nCorpo.\n",
		"catalog.yaml":            "trails:\n  - id: t\n    title: T\n    courses:\n      - id: c\n        title: C\n        modules:\n          - id: m\n            title: M\n            lessons:\n              - completa\n",
		"quizzes/qz.yaml":         "id: qz\nnatureza: interpretativa\nquestions:\n  - {id: q1, type: true_false, prompt: P, answer: true, explanation: Segredo da explicação}\n",
		"library/categorias.yaml": "- id: simbolos\n  title: Símbolos\n",
		"library/cruz.md":         "---\nid: cruz\ntitle: Cruz\ncategoria: simbolos\nresumo: Sinal.\nnatureza: doutrinaria\n---\n\nTexto.\n",
		"glossary/batismo.md":     "---\nid: batismo\ntermo: Batismo\nnatureza: doutrinaria\nreferencias:\n  - tipo: catecismo\n    citacao: \"§1213\"\n---\n\nSacramento.\n",
		"timeline/niceia.md":      "---\nid: niceia\ntitle: Niceia\nresumo: Concílio.\nano: 325\nnatureza: historica\n---\n\nExplicação.\n",
	}
	for rel, content := range files {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rt, err := contentruntime.Load(dir, dbtest.Config(t))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	return NewRouter(rt, "")
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d; body = %s", path, rec.Code, rec.Body.String())
	}
	return rec
}

func TestLessonReturnsCompleteEditorial(t *testing.T) {
	ed := decode[Lesson](t, get(t, editorialTestHandler(t), "/api/v1/lessons/completa")).Editorial

	if ed.Nature != Historica || ed.Status != Published {
		t.Errorf("nature/status = %q/%q", ed.Nature, ed.Status)
	}
	if ed.Editor == nil || *ed.Editor != "Equipe editorial" || ed.Theme == nil || *ed.Theme != "Sacramentos" {
		t.Errorf("editor/theme = %v/%v", ed.Editor, ed.Theme)
	}
	if ed.PublishedOn == nil || *ed.PublishedOn != "2026-05-01" || ed.LastReviewedOn == nil || *ed.LastReviewedOn != "2026-06-10" {
		t.Errorf("dates = %v/%v", ed.PublishedOn, ed.LastReviewedOn)
	}
	if len(ed.References) != 2 || ed.References[0].Kind != Catecismo || ed.References[0].Url == nil ||
		ed.References[1].Kind != Biblia || ed.References[1].Url != nil {
		t.Errorf("references = %+v", ed.References)
	}
}

func TestDraftEditorialOmitsAbsentRevisionFields(t *testing.T) {
	h := editorialTestHandler(t)
	cases := map[string]string{
		"/api/v1/library/cruz":    `"editorial":{"nature":"doutrinaria","references":[],"status":"draft"}`,
		"/api/v1/timeline/niceia": `"editorial":{"nature":"historica","references":[],"status":"draft"}`,
	}
	for path, want := range cases {
		if body := get(t, h, path).Body.String(); !strings.Contains(body, want) {
			t.Errorf("GET %s body = %s, want %s", path, body, want)
		}
	}
}

func TestLibrarySummaryCarriesNatureWithoutEditorial(t *testing.T) {
	body := get(t, editorialTestHandler(t), "/api/v1/library").Body.String()
	want := `{"categoryId":"simbolos","id":"cruz","nature":"doutrinaria","summary":"Sinal.","title":"Cruz"}`
	if !strings.Contains(body, want) {
		t.Errorf("GET /api/v1/library body = %s, want entry %s", body, want)
	}
	if strings.Contains(body, `"editorial"`) || strings.Contains(body, "bodyMarkdown") {
		t.Errorf("library list carries editorial or body: %s", body)
	}
}

func TestGlossaryTermsReturnEditorial(t *testing.T) {
	g := decode[Glossary](t, get(t, editorialTestHandler(t), "/api/v1/glossary"))
	if len(g.Terms) != 1 {
		t.Fatalf("terms = %+v", g.Terms)
	}
	ed := g.Terms[0].Editorial
	if ed.Nature != Doutrinaria || ed.Status != Draft || len(ed.References) != 1 || ed.References[0].Citation != "§1213" {
		t.Errorf("editorial = %+v", ed)
	}
}

func TestQuizReturnsEditorialWithoutAnswers(t *testing.T) {
	rec := get(t, editorialTestHandler(t), "/api/v1/quizzes/qz")
	body := rec.Body.String()
	if strings.Contains(body, "Segredo da explicação") || strings.Contains(body, `"answer"`) {
		t.Fatalf("quiz leaks answers: %s", body)
	}
	q := decode[Quiz](t, rec)
	if q.Editorial.Nature != Interpretativa || q.Editorial.Status != Draft {
		t.Errorf("editorial = %+v", q.Editorial)
	}
}
