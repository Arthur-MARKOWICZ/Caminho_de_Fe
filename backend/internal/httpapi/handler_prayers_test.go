package httpapi

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/contenttest"
	"caminho-de-fe/backend/internal/db/dbtest"
)

// prayerTestHandler loads a minimal package plus the given files (path inside
// the package → content).
func prayerTestHandler(t *testing.T, files map[string]string) http.Handler {
	t.Helper()
	dir := t.TempDir()
	files["lessons/l1.md"] = "---\nid: l1\ntitle: L\nnatureza: interpretativa\n---\n\nCorpo.\n"
	files["catalog.yaml"] = "trails:\n  - id: t\n    title: T\n    courses:\n      - id: c\n        title: C\n        modules:\n          - id: m\n            title: M\n            lessons:\n              - l1\n"
	for rel, content := range files {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rt, _, err := contenttest.Open(dir, dbtest.Config(t))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	return newRouter(t, rt, "")
}

func prayerDoc(id, title, extra, body string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\nresumo: Resumo " + id + ".\nnatureza: doutrinaria\nreferencias:\n  - tipo: biblia\n    citacao: Mt 6,9-13\n" + extra + "---\n\n" + body + "\n"
}

func TestGetPrayersListsAlphabeticallyWithoutSession(t *testing.T) {
	handler := prayerTestHandler(t, map[string]string{
		"prayers/salve-rainha.md": prayerDoc("salve-rainha", "Salve Rainha", "", "Texto."),
		"prayers/ave-maria.md":    prayerDoc("ave-maria", "Ave-Maria", "", "Texto."),
	})
	rec := serve(t, handler, http.MethodGet, "/api/v1/prayers", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "bodyMarkdown") {
		t.Fatalf("list carries bodyMarkdown: %s", rec.Body.String())
	}
	list := decode[PrayerList](t, rec)
	if len(list.Prayers) != 2 || list.Prayers[0].Id != "ave-maria" || list.Prayers[1].Id != "salve-rainha" {
		t.Fatalf("prayers = %+v", list.Prayers)
	}
	if p := list.Prayers[0]; p.Title != "Ave-Maria" || p.Summary != "Resumo ave-maria." || p.Nature != Doutrinaria {
		t.Errorf("summary = %+v", p)
	}
}

func TestGetPrayersEmptyPackageReturnsEmptyList(t *testing.T) {
	rec := serve(t, prayerTestHandler(t, map[string]string{}), http.MethodGet, "/api/v1/prayers", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"prayers":[]}` {
		t.Fatalf("prayers = %d %s", rec.Code, rec.Body.String())
	}
}

func TestGetPrayerReturnsFullPrayerWithEditorialRelatedAndOptionalFields(t *testing.T) {
	handler := prayerTestHandler(t, map[string]string{
		"prayers/pai-nosso.md": prayerDoc("pai-nosso", "Pai-Nosso",
			"origem: Origem **fictícia**.\nlatim: |\n  Pater noster\nrelacionados:\n  - prayer:ave-maria\n", "Verso um,\nverso dois."),
		"prayers/ave-maria.md": prayerDoc("ave-maria", "Ave-Maria", "", "Texto."),
	})
	rec := serve(t, handler, http.MethodGet, "/api/v1/prayers/pai-nosso", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	p := decode[Prayer](t, rec)
	if p.Title != "Pai-Nosso" || p.BodyMarkdown != "Verso um,\nverso dois." || p.Origin == nil || *p.Origin != "Origem **fictícia**." || p.Latin == nil || *p.Latin != "Pater noster" {
		t.Errorf("prayer = %+v", p)
	}
	if p.Editorial.Nature != Doutrinaria || len(p.Editorial.References) != 1 || p.Editorial.References[0].Kind != "biblia" {
		t.Errorf("editorial = %+v", p.Editorial)
	}
	if len(p.Related) != 1 || p.Related[0].Kind != RelatedKindPrayer || p.Related[0].Path != "/oracoes/ave-maria" || p.Related[0].Title != "Ave-Maria" {
		t.Errorf("related = %+v", p.Related)
	}

	// Optional fields are left out, and an empty related list is not null.
	body := serve(t, handler, http.MethodGet, "/api/v1/prayers/ave-maria", "").Body.String()
	if strings.Contains(body, `"origin"`) || strings.Contains(body, `"latin"`) || !strings.Contains(body, `"related":[]`) {
		t.Fatalf("body = %s", body)
	}
}

func TestGetPrayerUnknown404(t *testing.T) {
	rec := serve(t, prayerTestHandler(t, map[string]string{}), http.MethodGet, "/api/v1/prayers/inexistente", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if e := decode[Error](t, rec); e.Error != prayerNotFound {
		t.Errorf("error = %q", e.Error)
	}
}
