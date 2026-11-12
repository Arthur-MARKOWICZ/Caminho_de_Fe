package contentruntime

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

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
	lessonsDir := filepath.Join(dir, "lessons")
	if err := os.MkdirAll(lessonsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	const markdown = "---\n" +
		"id: extra-keys\n" +
		"title: Lição com extras\n" +
		"natureza: interpretativa\n" +
		"ignored: true\n" +
		"---\n\n" +
		"Corpo visível.\n"
	if err := os.WriteFile(filepath.Join(lessonsDir, "extra-keys.md"), []byte(markdown), 0o644); err != nil {
		t.Fatal(err)
	}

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
