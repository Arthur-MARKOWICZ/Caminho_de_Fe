package contentstore

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/db/dbtest"
)

func fixtureDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Join(filepath.Dir(file), "..", "contentruntime", "testdata", "fixture")
}

// copyFixture copies the fixture package to a temp dir the test may change.
func copyFixture(t *testing.T) string {
	t.Helper()
	src := fixtureDir(t)
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func newStore(t *testing.T) (*Store, *db.Queries) {
	t.Helper()
	sqlDB, err := db.Open(context.Background(), dbtest.Config(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return New(sqlDB), db.New(sqlDB)
}

func publishedPaths(t *testing.T, s *Store) map[string]string {
	t.Helper()
	fsys, err := s.Published(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	err = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := fs.ReadFile(fsys, p)
		out[p] = string(raw)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func versions(t *testing.T, q *db.Queries, path string) []db.ListContentVersionsRow {
	t.Helper()
	rows, err := q.ListContentVersions(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func writeAt(t *testing.T, dir, rel, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(rel)), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSeedImportsEveryDocumentPublished(t *testing.T) {
	s, q := newStore(t)
	dir := fixtureDir(t)
	if err := s.Seed(context.Background(), dir); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	got := publishedPaths(t, s)
	want := 0
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			want++
			rel, _ := filepath.Rel(dir, p)
			raw, _ := os.ReadFile(p)
			if got[filepath.ToSlash(rel)] != string(raw) {
				t.Errorf("%s not published with the file text", rel)
			}
			if n := len(versions(t, q, filepath.ToSlash(rel))); n != 1 {
				t.Errorf("%s has %d versions, want 1", rel, n)
			}
		}
		return nil
	})
	if len(got) != want {
		t.Fatalf("published %d documents, want %d", len(got), want)
	}
}

func TestSeedRefusesDatabaseWithContent(t *testing.T) {
	s, q := newStore(t)
	ctx := context.Background()
	if err := s.Seed(ctx, fixtureDir(t)); err != nil {
		t.Fatal(err)
	}
	before, _ := q.CountContentItems(ctx)

	if err := s.Seed(ctx, fixtureDir(t)); !errors.Is(err, ErrNotEmpty) {
		t.Fatalf("second Seed err = %v, want ErrNotEmpty", err)
	}
	if after, _ := q.CountContentItems(ctx); after != before {
		t.Fatalf("items %d -> %d, want unchanged", before, after)
	}
}

func TestSeedWritesNothingForInvalidPackage(t *testing.T) {
	s, q := newStore(t)
	dir := copyFixture(t)
	if err := os.Remove(filepath.Join(dir, "quizzes", "primeira-licao.yaml")); err != nil {
		t.Fatal(err)
	}

	err := s.Seed(context.Background(), dir)
	if !errors.Is(err, contentruntime.ErrInvalidQuiz) {
		t.Fatalf("Seed err = %v, want ErrInvalidQuiz", err)
	}
	if n, _ := q.CountContentItems(context.Background()); n != 0 {
		t.Fatalf("%d items written, want 0", n)
	}
}

func TestSeedRefusesUnknownFile(t *testing.T) {
	s, q := newStore(t)
	dir := copyFixture(t)
	writeAt(t, dir, "lessons/notas.txt", "rascunho")

	err := s.Seed(context.Background(), dir)
	if !errors.Is(err, ErrUnknownFile) || !strings.Contains(err.Error(), "lessons/notas.txt") {
		t.Fatalf("Seed err = %v, want ErrUnknownFile naming lessons/notas.txt", err)
	}
	if n, _ := q.CountContentItems(context.Background()); n != 0 {
		t.Fatalf("%d items written, want 0", n)
	}
}

func TestPublishedSkipsUnpublishedItems(t *testing.T) {
	s, q := newStore(t)
	ctx := context.Background()
	if err := s.Seed(ctx, fixtureDir(t)); err != nil {
		t.Fatal(err)
	}
	if err := q.UnpublishContentItem(ctx, "glossary/trilha.md"); err != nil {
		t.Fatal(err)
	}
	if _, ok := publishedPaths(t, s)["glossary/trilha.md"]; ok {
		t.Fatal("unpublished item is in the snapshot")
	}
}

func TestReplaceAddsVersionsOnlyForChanges(t *testing.T) {
	s, q := newStore(t)
	ctx := context.Background()
	dir := copyFixture(t)
	if err := s.Seed(ctx, dir); err != nil {
		t.Fatal(err)
	}
	firstBody := versions(t, q, "lessons/explorar-o-catalogo.md")[0].Body

	lesson := filepath.Join(dir, "lessons", "explorar-o-catalogo.md")
	raw, _ := os.ReadFile(lesson)
	writeAt(t, dir, "lessons/explorar-o-catalogo.md", string(raw)+"\nParágrafo novo.\n")
	if err := os.Remove(filepath.Join(dir, "glossary", "trilha.md")); err != nil {
		t.Fatal(err)
	}
	writeAt(t, dir, "glossary/novo.md", strings.ReplaceAll(mustRead(t, filepath.Join(dir, "glossary", "modulo.md")), "id: modulo", "id: novo"))

	report, err := s.Replace(ctx, dir)
	if err != nil {
		t.Fatalf("Replace: %v", err)
	}
	if report.Added != 1 || report.Changed != 1 || report.Unpublished != 1 {
		t.Fatalf("report = %+v, want 1 added, 1 changed, 1 unpublished", report)
	}

	vs := versions(t, q, "lessons/explorar-o-catalogo.md")
	if len(vs) != 2 || vs[0].Body != firstBody || vs[1].Origin != originReplace {
		t.Fatalf("lesson versions = %d (first kept: %v), want 2 with the first unchanged", len(vs), len(vs) > 0 && vs[0].Body == firstBody)
	}
	published := publishedPaths(t, s)
	if !strings.Contains(published["lessons/explorar-o-catalogo.md"], "Parágrafo novo.") {
		t.Error("changed lesson is not the published version")
	}
	if _, ok := published["glossary/trilha.md"]; ok {
		t.Error("removed term is still published")
	}
	if n := len(versions(t, q, "glossary/trilha.md")); n != 1 {
		t.Errorf("removed term has %d versions, want 1 kept", n)
	}
	if n := len(versions(t, q, "lessons/primeira-licao.md")); n != 1 {
		t.Errorf("unchanged lesson has %d versions, want 1", n)
	}
}

func TestReplaceTwiceChangesNothing(t *testing.T) {
	s, q := newStore(t)
	ctx := context.Background()
	dir := copyFixture(t)
	if err := s.Seed(ctx, dir); err != nil {
		t.Fatal(err)
	}
	writeAt(t, dir, "glossary/licao.md", mustRead(t, filepath.Join(dir, "glossary", "licao.md"))+"\nMais.\n")
	if _, err := s.Replace(ctx, dir); err != nil {
		t.Fatal(err)
	}

	report, err := s.Replace(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.Added+report.Changed+report.Unpublished != 0 || report.Unchanged == 0 {
		t.Fatalf("second replace report = %+v, want everything unchanged", report)
	}
	if n := len(versions(t, q, "glossary/licao.md")); n != 2 {
		t.Fatalf("term has %d versions, want 2", n)
	}
}

func TestReplaceRepublishesReturningItemWithoutNewVersion(t *testing.T) {
	s, q := newStore(t)
	ctx := context.Background()
	dir := copyFixture(t)
	if err := s.Seed(ctx, dir); err != nil {
		t.Fatal(err)
	}
	body := mustRead(t, filepath.Join(dir, "glossary", "trilha.md"))
	_ = os.Remove(filepath.Join(dir, "glossary", "trilha.md"))
	if _, err := s.Replace(ctx, dir); err != nil {
		t.Fatal(err)
	}

	writeAt(t, dir, "glossary/trilha.md", body)
	report, err := s.Replace(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.Changed != 1 {
		t.Fatalf("report = %+v, want 1 changed (republished)", report)
	}
	if n := len(versions(t, q, "glossary/trilha.md")); n != 1 {
		t.Fatalf("term has %d versions, want the original 1", n)
	}
	if publishedPaths(t, s)["glossary/trilha.md"] != body {
		t.Fatal("returning term is not published")
	}
}

func TestReplaceRefusesInvalidPackage(t *testing.T) {
	s, _ := newStore(t)
	ctx := context.Background()
	dir := copyFixture(t)
	if err := s.Seed(ctx, dir); err != nil {
		t.Fatal(err)
	}
	before := publishedPaths(t, s)
	_ = os.Remove(filepath.Join(dir, "quizzes", "primeira-licao.yaml"))

	if _, err := s.Replace(ctx, dir); !errors.Is(err, contentruntime.ErrInvalidQuiz) {
		t.Fatalf("Replace err = %v, want ErrInvalidQuiz", err)
	}
	if len(publishedPaths(t, s)) != len(before) {
		t.Fatal("published content changed after a refused replace")
	}
}

func TestExportRoundTripsFixture(t *testing.T) {
	s, q := newStore(t)
	ctx := context.Background()
	dir := fixtureDir(t)
	if err := s.Seed(ctx, dir); err != nil {
		t.Fatal(err)
	}
	before, _ := q.CountContentItems(ctx)
	out := filepath.Join(t.TempDir(), "export")

	if err := s.Export(ctx, out); err != nil {
		t.Fatalf("Export: %v", err)
	}
	assertSameTree(t, dir, out)
	if after, _ := q.CountContentItems(ctx); after != before {
		t.Fatal("export changed the database")
	}
}

func TestExportSkipsUnpublishedAndRefusesNonEmptyDir(t *testing.T) {
	s, q := newStore(t)
	ctx := context.Background()
	if err := s.Seed(ctx, fixtureDir(t)); err != nil {
		t.Fatal(err)
	}
	_ = q.UnpublishContentItem(ctx, "glossary/trilha.md")
	out := t.TempDir()

	if err := s.Export(ctx, out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "glossary", "trilha.md")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("unpublished term exported (stat err = %v)", err)
	}
	if err := s.Export(ctx, out); !errors.Is(err, ErrExportTargetNotEmpty) {
		t.Fatalf("export to non-empty dir err = %v, want ErrExportTargetNotEmpty", err)
	}
}

func TestIsPackagePath(t *testing.T) {
	for p, want := range map[string]bool{
		"catalog.yaml":                true,
		"lessons/a.md":                true,
		"quizzes/a.yaml":              true,
		"glossary/a.md":               true,
		"timeline/a.md":               true,
		"prayers/a.md":                true,
		"prayers/a.yaml":              false,
		"prayers/sub/a.md":            false,
		"library/categorias.yaml":     true,
		"library/a.md":                true,
		"library/simbolos/cruz.md":    true,
		"lessons/a.yaml":              false,
		"lessons/sub/a.md":            false,
		"README.md":                   false,
		"library/simbolos/imagem.png": false,
		"quizzes/a.md":                false,
		"glossary/notas/a.md":         false,
		"timeline/categorias.yaml":    false,
		"library/simbolos/outra.yaml": false,
	} {
		if got := IsPackagePath(p); got != want {
			t.Errorf("IsPackagePath(%q) = %v, want %v", p, got, want)
		}
	}
}

func mustRead(t *testing.T, p string) string {
	t.Helper()
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// assertSameTree checks that both directories hold the same files, byte for byte.
func assertSameTree(t *testing.T, want, got string) {
	t.Helper()
	files := func(root string) map[string][]byte {
		out := map[string][]byte{}
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				rel, _ := filepath.Rel(root, p)
				out[rel], _ = os.ReadFile(p)
			}
			return nil
		})
		return out
	}
	w, g := files(want), files(got)
	if len(w) != len(g) {
		t.Fatalf("exported %d files, want %d", len(g), len(w))
	}
	for rel, raw := range w {
		if !bytes.Equal(raw, g[rel]) {
			t.Errorf("%s differs after export", rel)
		}
	}
}

func repositoryContentDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(fixtureDir(t), "..", "..", "..", "..", "..", "content")
}

// The package built from the files and the one built from the database after
// a seed must be the same, for the fixture and for the repository package.
func TestBuildFromStoreEqualsBuildFromFiles(t *testing.T) {
	for name, dir := range map[string]string{"fixture": fixtureDir(t), "repository": repositoryContentDir(t)} {
		t.Run(name, func(t *testing.T) {
			fromFiles, err := contentruntime.Build(os.DirFS(dir))
			if err != nil {
				t.Fatal(err)
			}
			s, _ := newStore(t)
			if err := s.Seed(context.Background(), dir); err != nil {
				t.Fatal(err)
			}
			fsys, err := s.Published(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			fromStore, err := contentruntime.Build(fsys)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(fromFiles, fromStore) {
				t.Fatal("package built from the store differs from the one built from files")
			}
		})
	}
}

func TestExportRoundTripsRepositoryPackage(t *testing.T) {
	s, _ := newStore(t)
	ctx := context.Background()
	dir := repositoryContentDir(t)
	if err := s.Seed(ctx, dir); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "export")
	if err := s.Export(ctx, out); err != nil {
		t.Fatal(err)
	}
	assertSameTree(t, dir, out)
}
