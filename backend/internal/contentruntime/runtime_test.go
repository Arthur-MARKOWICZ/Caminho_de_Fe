package contentruntime

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestGetCatalogExposesFixtureTree(t *testing.T) {
	rt := mustLoad(t, repoContentDir(t))

	catalog, err := rt.GetCatalog()
	if err != nil {
		t.Fatalf("GetCatalog: %v", err)
	}

	if len(catalog.Trails) != 2 {
		t.Fatalf("trails = %d, want 2", len(catalog.Trails))
	}

	esboco := catalog.Trails[0]
	if esboco.ID != "esboco" {
		t.Errorf("trail[0].ID = %q, want esboco", esboco.ID)
	}
	if esboco.Title == "" {
		t.Error("trail[0].Title is empty")
	}
	if len(esboco.Courses) != 1 {
		t.Fatalf("esboco courses = %d, want 1", len(esboco.Courses))
	}
	if esboco.Courses[0].ID != "primeiros-passos" {
		t.Errorf("course.ID = %q, want primeiros-passos", esboco.Courses[0].ID)
	}
	if esboco.Courses[0].Title == "" {
		t.Error("course.Title is empty")
	}
	if len(esboco.Courses[0].Modules) != 1 {
		t.Fatalf("modules = %d, want 1", len(esboco.Courses[0].Modules))
	}

	mod := esboco.Courses[0].Modules[0]
	if mod.ID != "bem-vindo" {
		t.Errorf("module.ID = %q, want bem-vindo", mod.ID)
	}
	if mod.Title == "" {
		t.Error("module.Title is empty")
	}
	if len(mod.Lessons) != 2 {
		t.Fatalf("esboco lessons = %d, want 2", len(mod.Lessons))
	}
	if mod.Lessons[0].ID != "primeira-licao" {
		t.Errorf("lesson[0].ID = %q, want primeira-licao", mod.Lessons[0].ID)
	}
	if mod.Lessons[0].Title == "" {
		t.Error("lesson[0].Title is empty")
	}
	if mod.Lessons[1].ID != "explorar-o-catalogo" {
		t.Errorf("lesson[1].ID = %q, want explorar-o-catalogo", mod.Lessons[1].ID)
	}
	if mod.Lessons[1].Title == "" {
		t.Error("lesson[1].Title is empty")
	}

	navegacao := catalog.Trails[1]
	if navegacao.ID != "navegacao" {
		t.Errorf("trail[1].ID = %q, want navegacao", navegacao.ID)
	}
	if navegacao.Title == "" {
		t.Error("trail[1].Title is empty")
	}
	if len(navegacao.Courses) != 1 || len(navegacao.Courses[0].Modules) != 1 {
		t.Fatalf("navegacao tree = %+v, want one course and one module", navegacao)
	}
	navLessons := navegacao.Courses[0].Modules[0].Lessons
	if len(navLessons) != 1 || navLessons[0].ID != "explorar-o-catalogo" {
		t.Errorf("navegacao lessons = %+v, want [explorar-o-catalogo]", navLessons)
	}
	if navLessons[0].Title == "" {
		t.Error("navegacao lesson Title is empty")
	}
}

func TestGetCatalogPreservesLessonOrder(t *testing.T) {
	dir := t.TempDir()
	writeLessonFile(t, dir, "alpha", "Alfa", "", "Corpo alfa.")
	writeLessonFile(t, dir, "zebra", "Zebra", "", "Corpo zebra.")
	writeCatalogListing(t, dir, "zebra", "alpha")

	rt := mustLoad(t, dir)

	catalog, err := rt.GetCatalog()
	if err != nil {
		t.Fatalf("GetCatalog: %v", err)
	}
	if len(catalog.Trails) != 1 {
		t.Fatalf("trails = %d, want 1", len(catalog.Trails))
	}
	got := catalog.Trails[0].Courses[0].Modules[0].Lessons
	if len(got) != 2 {
		t.Fatalf("lessons = %d, want 2", len(got))
	}
	if got[0].ID != "zebra" || got[1].ID != "alpha" {
		t.Errorf("order = [%s, %s], want [zebra, alpha]", got[0].ID, got[1].ID)
	}
}

func TestLoadRejectsCatalogWithUnknownLesson(t *testing.T) {
	dir := t.TempDir()
	writeLessonFile(t, dir, "existente", "Existe", "", "Corpo.")
	writeCatalogListing(t, dir, "unknown-lesson")

	rt, err := Load(dir)
	if err == nil {
		t.Fatal("Load succeeded, want distinguishable catalog error")
	}
	if !errors.Is(err, ErrInvalidCatalog) {
		t.Fatalf("Load error = %v, want ErrInvalidCatalog", err)
	}
	if rt != nil {
		t.Errorf("Load returned runtime %+v, want nil", rt)
	}
}

func TestGetLessonExposesFixtureFields(t *testing.T) {
	rt := mustLoad(t, repoContentDir(t))

	lesson, err := rt.GetLesson("primeira-licao")
	if err != nil {
		t.Fatalf("GetLesson(primeira-licao): %v", err)
	}

	if lesson.ID != "primeira-licao" {
		t.Errorf("ID = %q, want primeira-licao", lesson.ID)
	}
	if lesson.Title == "" {
		t.Error("Title is empty")
	}
	if lesson.BodyMarkdown == "" {
		t.Error("BodyMarkdown is empty")
	}
}

func TestGetLessonIgnoresUnknownFrontmatterKeys(t *testing.T) {
	dir := t.TempDir()
	writeLessonFile(t, dir, "extra-keys", "Lição com extras", "natureza: interpretativa\nignored: true\n", "Corpo visível.")
	writeCatalogListing(t, dir, "extra-keys")

	rt := mustLoad(t, dir)

	lesson, err := rt.GetLesson("extra-keys")
	if err != nil {
		t.Fatalf("GetLesson(extra-keys): %v", err)
	}
	if lesson.ID != "extra-keys" {
		t.Errorf("ID = %q, want extra-keys", lesson.ID)
	}
	if lesson.Title != "Lição com extras" {
		t.Errorf("Title = %q, want Lição com extras", lesson.Title)
	}
	if lesson.BodyMarkdown != "Corpo visível." {
		t.Errorf("BodyMarkdown = %q, want Corpo visível.", lesson.BodyMarkdown)
	}
}

func TestGetLessonUnknownIdentifierReturnsNotFound(t *testing.T) {
	rt := mustLoad(t, repoContentDir(t))

	lesson, err := rt.GetLesson("unknown-lesson")
	if err == nil {
		t.Fatal("GetLesson(unknown-lesson) succeeded, want distinguishable error")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetLesson(unknown-lesson) error = %v, want ErrNotFound", err)
	}
	if lesson != (Lesson{}) {
		t.Errorf("GetLesson(unknown-lesson) returned lesson %+v, want empty value", lesson)
	}
}

func writeLessonFile(t *testing.T, dir, id, title, extraYAML, body string) {
	t.Helper()
	lessonsDir := filepath.Join(dir, "lessons")
	if err := os.MkdirAll(lessonsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nid: " + id + "\ntitle: " + title + "\n" + extraYAML + "---\n\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(lessonsDir, id+".md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeCatalogListing(t *testing.T, dir string, lessonIDs ...string) {
	t.Helper()
	lessonsYAML := ""
	for _, id := range lessonIDs {
		lessonsYAML += "              - " + id + "\n"
	}
	catalog := "trails:\n" +
		"  - id: t1\n" +
		"    title: Trilha teste\n" +
		"    courses:\n" +
		"      - id: c1\n" +
		"        title: Curso teste\n" +
		"        modules:\n" +
		"          - id: m1\n" +
		"            title: Módulo teste\n" +
		"            lessons:\n" +
		lessonsYAML
	if err := os.WriteFile(filepath.Join(dir, "catalog.yaml"), []byte(catalog), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mustLoad(t *testing.T, contentDir string) *Runtime {
	t.Helper()
	rt, err := Load(contentDir)
	if err != nil {
		t.Fatalf("Load(%s): %v", contentDir, err)
	}
	return rt
}

func repoContentDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", "content"))
}
