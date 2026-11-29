package contentruntime

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/db/dbtest"
)

func TestGetCatalogExposesFixtureTree(t *testing.T) {
	rt := mustLoad(t, fixtureContentDir(t))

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

	rt, err := Load(dir, dbtest.Config(t))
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
	rt := mustLoad(t, fixtureContentDir(t))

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
	rt := mustLoad(t, fixtureContentDir(t))

	lesson, err := rt.GetLesson("unknown-lesson")
	if err == nil {
		t.Fatal("GetLesson(unknown-lesson) succeeded, want distinguishable error")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetLesson(unknown-lesson) error = %v, want ErrNotFound", err)
	}
	if lesson.ID != "" || lesson.Title != "" || lesson.BodyMarkdown != "" {
		t.Errorf("GetLesson(unknown-lesson) returned lesson %+v, want empty value", lesson)
	}
}

func TestCompleteLessonSurvivesReload(t *testing.T) {
	dir := t.TempDir()
	store := dbtest.Config(t)
	writeLessonFile(t, dir, "alpha", "Alfa", "", "Corpo alfa.")
	writeCatalogListing(t, dir, "alpha")

	rt, err := Load(dir, store)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := rt.CompleteLesson(ctx, testLearner(t, rt), "alpha"); err != nil {
		t.Fatalf("CompleteLesson(alpha): %v", err)
	}
	if err := rt.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	rt2, err := Load(dir, store)
	if err != nil {
		t.Fatalf("reload Load: %v", err)
	}
	t.Cleanup(func() { _ = rt2.Close() })

	progress, err := rt2.Progress(ctx, testLearner(t, rt2))
	if err != nil {
		t.Fatalf("Progress: %v", err)
	}
	if !containsID(progress.CompletedLessonIDs, "alpha") {
		t.Errorf("CompletedLessonIDs = %v, want alpha", progress.CompletedLessonIDs)
	}
}

func TestCompleteLessonUnknownReturnsNotFound(t *testing.T) {
	rt := mustLoad(t, fixtureContentDir(t))

	err := rt.CompleteLesson(ctx, testLearner(t, rt), "unknown-lesson")
	if err == nil {
		t.Fatal("CompleteLesson(unknown-lesson) succeeded, want distinguishable error")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("CompleteLesson(unknown-lesson) error = %v, want ErrNotFound", err)
	}

	progress, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatalf("Progress: %v", err)
	}
	if containsID(progress.CompletedLessonIDs, "unknown-lesson") {
		t.Errorf("CompletedLessonIDs = %v, unknown-lesson must not be recorded", progress.CompletedLessonIDs)
	}
}

func TestCompleteLessonIsIdempotent(t *testing.T) {
	rt := mustLoad(t, fixtureContentDir(t))

	if err := rt.CompleteLesson(ctx, testLearner(t, rt), "explorar-o-catalogo"); err != nil {
		t.Fatalf("first CompleteLesson: %v", err)
	}
	if err := rt.CompleteLesson(ctx, testLearner(t, rt), "explorar-o-catalogo"); err != nil {
		t.Fatalf("second CompleteLesson: %v", err)
	}

	progress, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatalf("Progress: %v", err)
	}
	count := 0
	for _, id := range progress.CompletedLessonIDs {
		if id == "explorar-o-catalogo" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("explorar-o-catalogo completions = %d, want 1; ids = %v", count, progress.CompletedLessonIDs)
	}
}

func TestRecordActivitySurvivesReload(t *testing.T) {
	rtDir := fixtureContentDir(t)
	store := dbtest.Config(t)

	rt, err := Load(rtDir, store)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := ActivityPath{
		TrailID:  "esboco",
		CourseID: "primeiros-passos",
		ModuleID: "bem-vindo",
		LessonID: "explorar-o-catalogo",
	}
	if err := rt.RecordActivity(ctx, testLearner(t, rt), want.TrailID, want.CourseID, want.ModuleID, want.LessonID); err != nil {
		t.Fatalf("RecordActivity: %v", err)
	}
	if err := rt.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	rt2, err := Load(rtDir, store)
	if err != nil {
		t.Fatalf("reload Load: %v", err)
	}
	t.Cleanup(func() { _ = rt2.Close() })

	progress, err := rt2.Progress(ctx, testLearner(t, rt2))
	if err != nil {
		t.Fatalf("Progress: %v", err)
	}
	if progress.LastActivity == nil {
		t.Fatal("LastActivity is nil after reload")
	}
	if *progress.LastActivity != want {
		t.Errorf("LastActivity = %+v, want %+v", *progress.LastActivity, want)
	}
}

func TestRecordActivityRejectsPathThatDoesNotListLesson(t *testing.T) {
	rt := mustLoad(t, fixtureContentDir(t))
	listed := ActivityPath{
		TrailID:  "esboco",
		CourseID: "primeiros-passos",
		ModuleID: "bem-vindo",
		LessonID: "primeira-licao",
	}
	if err := rt.RecordActivity(ctx, testLearner(t, rt), listed.TrailID, listed.CourseID, listed.ModuleID, listed.LessonID); err != nil {
		t.Fatalf("RecordActivity listed: %v", err)
	}

	err := rt.RecordActivity(ctx, testLearner(t, rt), "navegacao", "catalogo", "exploracao", "primeira-licao")
	if err == nil {
		t.Fatal("RecordActivity(unlisted path) succeeded, want distinguishable error")
	}
	if !errors.Is(err, ErrInvalidActivity) {
		t.Fatalf("RecordActivity error = %v, want ErrInvalidActivity", err)
	}

	progress, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatalf("Progress: %v", err)
	}
	if progress.LastActivity == nil {
		t.Fatal("LastActivity was cleared")
	}
	if *progress.LastActivity != listed {
		t.Errorf("LastActivity = %+v, want previous %+v", *progress.LastActivity, listed)
	}
}

func TestProgressEmptyStoreHasNoActivityOrCompletions(t *testing.T) {
	rt := mustLoad(t, fixtureContentDir(t))

	progress, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatalf("Progress: %v", err)
	}
	if progress.LastActivity != nil {
		t.Errorf("LastActivity = %+v, want nil", progress.LastActivity)
	}
	if len(progress.CompletedLessonIDs) != 0 {
		t.Errorf("CompletedLessonIDs = %v, want empty", progress.CompletedLessonIDs)
	}
	esboco := progressTrail(t, progress, "esboco")
	if esboco.Completed != 0 || esboco.Total != 2 {
		t.Errorf("esboco = %d/%d, want 0/2", esboco.Completed, esboco.Total)
	}
	navegacao := progressTrail(t, progress, "navegacao")
	if navegacao.Completed != 0 || navegacao.Total != 1 {
		t.Errorf("navegacao = %d/%d, want 0/1", navegacao.Completed, navegacao.Total)
	}
}

func TestProgressFractionsCountSharedLessonOncePerTrail(t *testing.T) {
	contentDir := fixtureContentDir(t)
	before := readContentFiles(t, contentDir)

	rt := mustLoad(t, contentDir)
	if err := rt.CompleteLesson(ctx, testLearner(t, rt), "explorar-o-catalogo"); err != nil {
		t.Fatalf("CompleteLesson: %v", err)
	}

	progress, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatalf("Progress: %v", err)
	}
	esboco := progressTrail(t, progress, "esboco")
	if esboco.Completed != 1 || esboco.Total != 2 {
		t.Errorf("esboco = %d/%d, want 1/2", esboco.Completed, esboco.Total)
	}
	navegacao := progressTrail(t, progress, "navegacao")
	if navegacao.Completed != 1 || navegacao.Total != 1 {
		t.Errorf("navegacao = %d/%d, want 1/1", navegacao.Completed, navegacao.Total)
	}

	after := readContentFiles(t, contentDir)
	if len(after) != len(before) {
		t.Fatalf("content file count changed: before %d after %d", len(before), len(after))
	}
	for path, body := range before {
		if string(after[path]) != string(body) {
			t.Errorf("content file changed: %s", path)
		}
	}
}

func progressTrail(t *testing.T, progress Progress, id string) ProgressTrail {
	t.Helper()
	for _, trail := range progress.Trails {
		if trail.ID == id {
			return trail
		}
	}
	t.Fatalf("trail %q not in progress", id)
	return ProgressTrail{}
}

func readContentFiles(t *testing.T, contentDir string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.Walk(contentDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[path] = body
		return nil
	})
	if err != nil {
		t.Fatalf("walk content: %v", err)
	}
	return files
}

func TestCompleteLessonDoesNotReplaceLastActivity(t *testing.T) {
	rt := mustLoad(t, fixtureContentDir(t))
	want := ActivityPath{
		TrailID:  "esboco",
		CourseID: "primeiros-passos",
		ModuleID: "bem-vindo",
		LessonID: "primeira-licao",
	}
	if err := rt.RecordActivity(ctx, testLearner(t, rt), want.TrailID, want.CourseID, want.ModuleID, want.LessonID); err != nil {
		t.Fatalf("RecordActivity: %v", err)
	}
	if err := rt.CompleteLesson(ctx, testLearner(t, rt), "explorar-o-catalogo"); err != nil {
		t.Fatalf("CompleteLesson: %v", err)
	}

	progress, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatalf("Progress: %v", err)
	}
	if progress.LastActivity == nil || *progress.LastActivity != want {
		t.Errorf("LastActivity = %+v, want %+v", progress.LastActivity, want)
	}
}

func containsID(ids []string, want string) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}

func writeLessonFile(t *testing.T, dir, id, title, extraYAML, body string) {
	t.Helper()
	lessonsDir := filepath.Join(dir, "lessons")
	if err := os.MkdirAll(lessonsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(extraYAML, "natureza:") {
		extraYAML = "natureza: interpretativa\n" + extraYAML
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
	rt, err := Load(contentDir, dbtest.Config(t))
	if err != nil {
		t.Fatalf("Load(%s): %v", contentDir, err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	testLearner(t, rt)
	return rt
}

func fixtureContentDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "testdata", "fixture"))
}

const testLearnerEmail = "teste@example.com"

// testLearner devolve a conta de teste padrão do store de rt, criando-a se
// ainda não existir. Testes que usam um só aprendiz passam esse id.
func testLearner(t testing.TB, rt *Runtime) LearnerID {
	t.Helper()
	return newTestLearner(t, rt, testLearnerEmail)
}

// newTestLearner devolve a conta com esse e-mail no store de rt, criando-a se necessário.
func newTestLearner(t testing.TB, rt *Runtime, email string) LearnerID {
	t.Helper()
	row, err := rt.queries.GetLearnerByEmail(ctx, email)
	if errors.Is(err, sql.ErrNoRows) {
		row, err = rt.queries.CreateLearner(ctx, db.CreateLearnerParams{Email: email, PasswordHash: "hash-de-teste"})
	}
	if err != nil {
		t.Fatalf("conta de teste %s: %v", email, err)
	}
	return LearnerID(row.ID)
}
