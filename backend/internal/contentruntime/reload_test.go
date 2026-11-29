package contentruntime

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"caminho-de-fe/backend/internal/db/dbtest"
)

// mapSource is an in-memory Source whose content the test swaps between reloads.
type mapSource struct {
	mu   sync.Mutex
	fsys fstest.MapFS
}

func (m *mapSource) Published(context.Context) (fs.FS, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.fsys, nil
}

func (m *mapSource) set(fsys fstest.MapFS) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fsys = fsys
}

const reloadCatalog = `trails:
  - id: t1
    title: Trilha
    courses:
      - id: c1
        title: Curso
        modules:
          - id: m1
            title: Módulo
            lessons:
              - alpha
`

func reloadPackage(title, extraYAML string) fstest.MapFS {
	lesson := "---\nid: alpha\ntitle: " + title + "\nnatureza: interpretativa\n" + extraYAML + "---\n\nCorpo.\n"
	return fstest.MapFS{
		"catalog.yaml":     {Data: []byte(reloadCatalog)},
		"lessons/alpha.md": {Data: []byte(lesson)},
	}
}

func openMap(t *testing.T, src *mapSource) *Runtime {
	t.Helper()
	rt, err := Open(context.Background(), dbtest.Config(t), src)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	return rt
}

func lessonTitle(t *testing.T, rt *Runtime) string {
	t.Helper()
	lesson, err := rt.GetLesson("alpha")
	if err != nil {
		t.Fatal(err)
	}
	return lesson.Title
}

func TestOpenWithEmptySourceFails(t *testing.T) {
	_, err := Open(context.Background(), dbtest.Config(t), &mapSource{fsys: fstest.MapFS{}})
	if !errors.Is(err, ErrNoContent) {
		t.Fatalf("err = %v, want ErrNoContent", err)
	}
}

func TestReloadServesNewContent(t *testing.T) {
	src := &mapSource{fsys: reloadPackage("A", "")}
	rt := openMap(t, src)

	src.set(reloadPackage("B", ""))
	if err := rt.Reload(context.Background()); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	if got := lessonTitle(t, rt); got != "B" {
		t.Fatalf("title = %q, want B", got)
	}
}

func TestReloadKeepsPreviousContentWhenInvalid(t *testing.T) {
	src := &mapSource{fsys: reloadPackage("A", "")}
	rt := openMap(t, src)

	src.set(reloadPackage("B", "quiz: missing\n"))
	err := rt.Reload(context.Background())
	if !errors.Is(err, ErrInvalidQuiz) || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("Reload err = %v, want ErrInvalidQuiz naming quiz missing", err)
	}
	if got := lessonTitle(t, rt); got != "A" {
		t.Fatalf("title = %q, want previous A", got)
	}
}

func TestReloadKeepsPreviousContentWhenEmpty(t *testing.T) {
	src := &mapSource{fsys: reloadPackage("A", "")}
	rt := openMap(t, src)

	src.set(fstest.MapFS{})
	if err := rt.Reload(context.Background()); !errors.Is(err, ErrNoContent) {
		t.Fatalf("Reload err = %v, want ErrNoContent", err)
	}
	if got := lessonTitle(t, rt); got != "A" {
		t.Fatalf("title = %q, want previous A", got)
	}
}

// Run with -race: readers and reloads must never race on the package.
func TestReloadDuringReads(t *testing.T) {
	src := &mapSource{fsys: reloadPackage("A", "")}
	rt := openMap(t, src)

	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 200 {
				if title := lessonTitle(t, rt); title != "A" && title != "B" {
					t.Errorf("title = %q, want A or B", title)
					return
				}
				if _, err := rt.GetCatalog(); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	for i := range 20 {
		title := "A"
		if i%2 == 0 {
			title = "B"
		}
		src.set(reloadPackage(title, ""))
		if err := rt.Reload(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	wg.Wait()
}
