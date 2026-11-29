package contenttest

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"caminho-de-fe/backend/internal/db/dbtest"
)

func fixtureDir(t *testing.T) string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "contentruntime", "testdata", "fixture")
}

func TestLoadServesFixtureFromDatabase(t *testing.T) {
	rt := Load(t, fixtureDir(t))
	if _, err := rt.GetLesson("primeira-licao"); err != nil {
		t.Fatalf("GetLesson: %v", err)
	}
}

func TestOpenTwiceReplacesContent(t *testing.T) {
	store := dbtest.Config(t)
	rt, _, err := Open(fixtureDir(t), store)
	if err != nil {
		t.Fatal(err)
	}
	_ = rt.Close()

	rt, _, err = Open(fixtureDir(t), store)
	if err != nil {
		t.Fatalf("second Open on the same store: %v", err)
	}
	_ = rt.Close()
}

func TestOpenReportsInvalidPackage(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "lessons"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lessons", "x.md"), []byte("sem frontmatter"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Open(dir, dbtest.Config(t)); err == nil {
		t.Fatal("Open succeeded on an invalid package")
	}
}
