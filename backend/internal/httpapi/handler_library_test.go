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

func TestGetLibraryReturnsOrderedCategoriesAndSummariesWithoutBody(t *testing.T) {
	handler := newTestHandler(t)
	rec := serve(t, handler, http.MethodGet, "/api/v1/library", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "bodyMarkdown") {
		t.Fatalf("list carries bodyMarkdown: %s", rec.Body.String())
	}
	lib := decode[Library](t, rec)
	if len(lib.Categories) != 2 || lib.Categories[0].Id != "uso-do-app" || lib.Categories[1].Id != "sobre-o-conteudo" {
		t.Fatalf("categories = %+v", lib.Categories)
	}
	if len(lib.Entries) != 2 || lib.Entries[0].Id != "como-usar-a-biblioteca" || lib.Entries[1].Id != "de-onde-vem-o-conteudo" {
		t.Fatalf("entries = %+v", lib.Entries)
	}
	if lib.Entries[0].CategoryId != "uso-do-app" || lib.Entries[0].Summary == "" {
		t.Errorf("entry = %+v", lib.Entries[0])
	}
	for _, e := range lib.Entries {
		if e.Nature != Interpretativa {
			t.Errorf("entry %s nature = %q, want %q", e.Id, e.Nature, Interpretativa)
		}
	}
}

func TestGetLibraryEntryReturns200AndUnknown404(t *testing.T) {
	handler := newTestHandler(t)

	rec := serve(t, handler, http.MethodGet, "/api/v1/library/de-onde-vem-o-conteudo", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	entry := decode[LibraryEntry](t, rec)
	if entry.Title != "De onde vem o conteúdo" || entry.CategoryId != "sobre-o-conteudo" || entry.BodyMarkdown == "" {
		t.Errorf("entry = %+v", entry)
	}

	rec = serve(t, handler, http.MethodGet, "/api/v1/library/inexistente", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if e := decode[Error](t, rec); e.Error != libraryEntryNotFound {
		t.Errorf("error = %q", e.Error)
	}
}

func TestGetGlossaryReturnsTermsInOrder(t *testing.T) {
	handler := newTestHandler(t)
	rec := serve(t, handler, http.MethodGet, "/api/v1/glossary", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	g := decode[Glossary](t, rec)
	var got []string
	for _, term := range g.Terms {
		got = append(got, term.Term)
		if term.DefinitionMarkdown == "" {
			t.Errorf("term %s has empty definition", term.Id)
		}
	}
	if strings.Join(got, ",") != "Lição,Módulo,Trilha" {
		t.Fatalf("terms = %v", got)
	}
}

func TestLibraryAndGlossaryEmptyPackageReturnEmptyLists(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "lessons"), 0o755); err != nil {
		t.Fatal(err)
	}
	lesson := "---\nid: l1\ntitle: L\nnatureza: interpretativa\n---\n\nCorpo.\n"
	if err := os.WriteFile(filepath.Join(dir, "lessons", "l1.md"), []byte(lesson), 0o644); err != nil {
		t.Fatal(err)
	}
	catalog := "trails:\n  - id: t\n    title: T\n    courses:\n      - id: c\n        title: C\n        modules:\n          - id: m\n            title: M\n            lessons:\n              - l1\n"
	if err := os.WriteFile(filepath.Join(dir, "catalog.yaml"), []byte(catalog), 0o644); err != nil {
		t.Fatal(err)
	}
	rt, _, err := contenttest.Open(dir, dbtest.Config(t))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	handler := newRouter(t, rt, "")

	rec := serve(t, handler, http.MethodGet, "/api/v1/library", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"categories":[],"entries":[]}` {
		t.Fatalf("library = %d %s", rec.Code, rec.Body.String())
	}
	rec = serve(t, handler, http.MethodGet, "/api/v1/glossary", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"terms":[]}` {
		t.Fatalf("glossary = %d %s", rec.Code, rec.Body.String())
	}
}
