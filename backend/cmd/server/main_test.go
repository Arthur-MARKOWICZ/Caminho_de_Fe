package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"syscall"
	"testing"

	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/db/dbtest"
)

func TestStoreConfigPrefersFlagOverEnvironment(t *testing.T) {
	cases := []struct {
		name, flag, env, want string
	}{
		{"only environment", "", "postgres://env/a", "postgres://env/a"},
		{"flag overrides environment", "postgres://flag/b", "postgres://env/a", "postgres://flag/b"},
		{"only flag", "postgres://flag/b", "", "postgres://flag/b"},
		{"neither", "", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := storeConfig(c.flag, c.env, 3)
			if got.URL != c.want || got.MaxConns != 3 {
				t.Errorf("storeConfig(%q, %q) = %+v; want URL %q, MaxConns 3", c.flag, c.env, got, c.want)
			}
		})
	}
}

func fixtureDir(t *testing.T) string {
	t.Helper()
	_, file, _, _ := goruntime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "internal", "contentruntime", "testdata", "fixture")
}

func runArgs(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = run(context.Background(), args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestUnknownSubcommandShowsUsage(t *testing.T) {
	for _, args := range [][]string{{"migrate"}, {"content", "import"}, {"content"}} {
		code, _, stderr := runArgs(t, args...)
		if code == 0 || !strings.Contains(stderr, "uso:") {
			t.Errorf("run(%q) = %d, stderr %q; want non-zero with usage", args, code, stderr)
		}
	}
}

func TestContentFlagIsGone(t *testing.T) {
	code, _, stderr := runArgs(t, "-content", "content")
	if code == 0 || !strings.Contains(stderr, "-content") {
		t.Fatalf("run(-content) = %d, stderr %q; want flag error", code, stderr)
	}
}

func TestContentSeedRequiresDir(t *testing.T) {
	code, _, stderr := runArgs(t, "content", "seed", "-database-url", "postgres://x/y")
	if code == 0 || !strings.Contains(stderr, "--dir") {
		t.Fatalf("seed without --dir = %d, %q", code, stderr)
	}
}

func TestSeedReplaceAndExportCommands(t *testing.T) {
	url := dbtest.Config(t).URL
	dir := fixtureDir(t)

	if code, out, stderr := runArgs(t, "content", "seed", "--dir", dir, "-database-url", url); code != 0 || !strings.Contains(out, "importado") {
		t.Fatalf("seed = %d, out %q, stderr %q", code, out, stderr)
	}
	if code, _, stderr := runArgs(t, "content", "seed", "--dir", dir, "-database-url", url); code == 0 || !strings.Contains(stderr, "--replace") {
		t.Fatalf("second seed = %d, stderr %q; want refusal pointing to --replace", code, stderr)
	}
	code, out, stderr := runArgs(t, "content", "seed", "--replace", "--dir", dir, "-database-url", url)
	if code != 0 {
		t.Fatalf("replace = %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"adicionados: 0", "alterados: 0", "despublicados: 0", "inalterados:"} {
		if !strings.Contains(out, want) {
			t.Errorf("replace output %q lacks %q", out, want)
		}
	}
	exported := filepath.Join(t.TempDir(), "out")
	if code, _, stderr := runArgs(t, "content", "export", "--dir", exported, "-database-url", url); code != 0 {
		t.Fatalf("export = %d, stderr %q", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(exported, "catalog.yaml")); err != nil {
		t.Fatalf("export did not write catalog.yaml: %v", err)
	}
}

func TestServerRefusesToStartWithoutContent(t *testing.T) {
	url := dbtest.Config(t).URL
	code, _, stderr := runArgs(t, "-addr", "127.0.0.1:0", "-database-url", url)
	if code == 0 || !strings.Contains(stderr, "content seed") {
		t.Fatalf("server on empty content = %d, stderr %q; want refusal naming content seed", code, stderr)
	}
}

func TestWatchReloadAppliesAndRejects(t *testing.T) {
	store := dbtest.Config(t)
	dir := fixtureDir(t)
	if code, _, stderr := runArgs(t, "content", "seed", "--dir", dir, "-database-url", store.URL); code != 0 {
		t.Fatalf("seed: %s", stderr)
	}
	rt, err := openRuntime(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	sqlDB, err := db.Open(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	q := db.New(sqlDB)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigs := make(chan os.Signal)
	logs := make(chan string, 4)
	go watchReload(ctx, rt, sigs, func(format string, a ...any) { logs <- fmt.Sprintf(format, a...) })

	// Unpublishing the quiz breaks the package: the lesson still references it.
	if err := q.UnpublishContentItem(ctx, "quizzes/primeira-licao.yaml"); err != nil {
		t.Fatal(err)
	}
	sigs <- syscall.SIGHUP
	if msg := <-logs; !strings.Contains(msg, "recusada") {
		t.Fatalf("log = %q, want refused reload", msg)
	}
	if _, err := rt.GetQuiz("primeira-licao"); err != nil {
		t.Fatalf("previous content lost after refused reload: %v", err)
	}

	if err := q.UnpublishContentItem(ctx, "glossary/trilha.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx, `UPDATE content_item SET published_version_id = (SELECT max(id) FROM content_version WHERE path = 'quizzes/primeira-licao.yaml') WHERE path = 'quizzes/primeira-licao.yaml'`); err != nil {
		t.Fatal(err)
	}
	sigs <- syscall.SIGHUP
	if msg := <-logs; msg != "conteúdo recarregado" {
		t.Fatalf("log = %q, want reload", msg)
	}
	for _, term := range rt.ListGlossary() {
		if term.ID == "trilha" {
			t.Fatal("unpublished term still served after reload")
		}
	}
}
