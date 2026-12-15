package main

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"caminho-de-fe/backend/internal/contentstore"
	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/db/dbtest"

	_ "modernc.org/sqlite"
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

func TestAddrDefaultUsesADDR(t *testing.T) {
	t.Setenv("ADDR", "0.0.0.0:9999")
	if got := defaultPath("ADDR", "127.0.0.1:8080"); got != "0.0.0.0:9999" {
		t.Errorf("defaultPath(ADDR) = %q, want 0.0.0.0:9999", got)
	}
	t.Setenv("ADDR", "")
	if got := defaultPath("ADDR", "127.0.0.1:8080"); got != "127.0.0.1:8080" {
		t.Errorf("defaultPath empty ADDR = %q", got)
	}
}

func TestServeHTTPShutdownOnStopSignal(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}),
		ReadHeaderTimeout: time.Second,
	}
	server.Addr = ln.Addr().String()
	_ = ln.Close()

	stop := make(chan os.Signal, 1)
	done := make(chan error, 1)
	go func() { done <- serveHTTP(server, stop) }()

	deadline := time.Now().Add(2 * time.Second)
	for {
		resp, err := http.Get("http://" + server.Addr + "/")
		if err == nil {
			resp.Body.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("server never became ready: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}

	stop <- syscall.SIGTERM
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serveHTTP = %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("shutdown timed out")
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

func TestAdminAndImportUsage(t *testing.T) {
	for _, args := range [][]string{{"admin", "--help"}, {"admin"}, {"admin", "frobnicar"}, {"import-sqlite", "-h"}} {
		_, out, stderr := runArgs(t, args...)
		if !strings.Contains(out+stderr, "admin promote") {
			t.Errorf("run(%q): sem uso em %q %q", args, out, stderr)
		}
	}
	if code, _, _ := runArgs(t, "admin", "frobnicar"); code != 2 {
		t.Errorf("admin desconhecido = %d; want 2", code)
	}
	if code, _, stderr := runArgs(t, "admin", "promote", "-database-url", "postgres://x/y"); code != 2 || !strings.Contains(stderr, "--email") {
		t.Errorf("promote sem --email = %d, %q", code, stderr)
	}
	if code, _, stderr := runArgs(t, "import-sqlite", "--email", "a@example.com", "-database-url", "postgres://x/y"); code != 2 || !strings.Contains(stderr, "--file") {
		t.Errorf("import sem --file = %d, %q", code, stderr)
	}
}

func TestAdminPromoteDemoteCommands(t *testing.T) {
	cfg := dbtest.Config(t)
	sqlDB, err := db.Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	for _, e := range []string{"a@example.com", "b@example.com"} {
		if _, err := sqlDB.Exec(`INSERT INTO learner (email, password_hash) VALUES ($1, 'x')`, e); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) (int, string) {
		code, _, stderr := runArgs(t, append(args, "-database-url", cfg.URL)...)
		return code, stderr
	}
	if code, e := run("admin", "promote", "--email", "a@example.com"); code != 0 {
		t.Fatalf("promote a = %d %q", code, e)
	}
	if code, e := run("admin", "demote", "--email", "a@example.com"); code == 0 || !strings.Contains(e, "último administrador") {
		t.Fatalf("demote do último = %d %q", code, e)
	}
	if code, e := run("admin", "promote", "--email", "b@example.com"); code != 0 {
		t.Fatalf("promote b = %d %q", code, e)
	}
	if code, e := run("admin", "demote", "--email", "a@example.com"); code != 0 {
		t.Fatalf("demote a = %d %q", code, e)
	}
	if code, e := run("admin", "promote", "--email", "ninguem@example.com"); code == 0 || !strings.Contains(e, "não encontrada") {
		t.Fatalf("promote inexistente = %d %q", code, e)
	}
}

func TestImportSQLiteCommand(t *testing.T) {
	cfg := dbtest.Config(t)
	file := filepath.Join(t.TempDir(), "caminhos.db")
	lite, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lite.Exec(`
		CREATE TABLE lesson_completion (lesson_id TEXT PRIMARY KEY, completed_at TEXT NOT NULL);
		CREATE TABLE last_activity (id INTEGER PRIMARY KEY, trail_id TEXT, course_id TEXT, module_id TEXT, lesson_id TEXT, updated_at TEXT);
		CREATE TABLE quiz_attempt (id INTEGER PRIMARY KEY, quiz_id TEXT, lesson_id TEXT, correct INTEGER, total INTEGER, pass INTEGER, passed INTEGER, submitted_at TEXT);
		CREATE TABLE quiz_attempt_answer (attempt_id INTEGER, question_id TEXT, chosen_option_id TEXT, correct_option_id TEXT, is_correct INTEGER);
		CREATE TABLE favorite (kind TEXT, item_id TEXT, added_at TEXT);
		INSERT INTO lesson_completion VALUES ('l1', '2026-01-02T10:00:00Z');`); err != nil {
		t.Fatal(err)
	}
	lite.Close()

	old := readPassword
	defer func() { readPassword = old }()
	readPassword = func() (string, error) { return "senha longa 1", nil }

	code, out, stderr := runArgs(t, "import-sqlite", "--file", file, "--email", "autor@example.com", "-database-url", cfg.URL)
	if code != 0 || !strings.Contains(out, "1 conclusões") || !strings.Contains(out, "30 XP") {
		t.Fatalf("import = %d, out %q, stderr %q", code, out, stderr)
	}
	code, out, _ = runArgs(t, "import-sqlite", "--file", file, "--email", "autor@example.com", "-database-url", cfg.URL)
	if code != 0 || !strings.Contains(out, "0 conclusões") {
		t.Fatalf("segunda importação = %d, out %q", code, out)
	}
}

func TestParseBaseURL(t *testing.T) {
	for in, want := range map[string]string{
		"":                       "",
		"https://exemplo.org":    "https://exemplo.org",
		"https://exemplo.org/":   "https://exemplo.org",
		"http://localhost:8080":  "http://localhost:8080",
		"  https://exemplo.org ": "https://exemplo.org",
	} {
		got, err := parseBaseURL(in)
		if err != nil || got != want {
			t.Errorf("parseBaseURL(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"exemplo.org", "ftp://exemplo.org", "https://exemplo.org/app", "https://exemplo.org?x=1", "https://u:p@exemplo.org", "https://"} {
		if got, err := parseBaseURL(in); err == nil {
			t.Errorf("parseBaseURL(%q) = %q, want error", in, got)
		}
	}
}

func TestRunServerRejectsInvalidBaseURL(t *testing.T) {
	var stderr bytes.Buffer
	if code := run(context.Background(), []string{"-base-url", "ftp://x"}, io.Discard, &stderr); code != 2 {
		t.Fatalf("exit = %d, want 2; stderr = %s", code, stderr.String())
	}
}

func TestReportsCommandIsGone(t *testing.T) {
	var stderr bytes.Buffer
	if code := run(context.Background(), []string{"reports", "list"}, io.Discard, &stderr); code != 2 || !strings.Contains(stderr.String(), "uso:") {
		t.Fatalf("exit = %d, stderr = %q; want 2 with usage", code, stderr.String())
	}
}

func TestSeedAddMissingCommand(t *testing.T) {
	url := dbtest.Config(t).URL
	dir := fixtureDir(t)

	code, out, stderr := runArgs(t, "content", "seed", "--add-missing", "--dir", dir, "-database-url", url)
	if code != 0 || !strings.Contains(out, "adicionados: ") || strings.Contains(out, "adicionados: 0") {
		t.Fatalf("add-missing on empty = %d, out %q, stderr %q", code, out, stderr)
	}
	code, out, stderr = runArgs(t, "content", "seed", "--add-missing", "--dir", dir, "-database-url", url)
	if code != 0 || !strings.Contains(out, "adicionados: 0") {
		t.Fatalf("second add-missing = %d, out %q, stderr %q", code, out, stderr)
	}
	if code, _, stderr := runArgs(t, "content", "seed", "--dir", dir, "-database-url", url); code == 0 || !strings.Contains(stderr, "--replace") {
		t.Fatalf("plain seed on content = %d, %q; want refusal", code, stderr)
	}
}

func TestSeedAddMissingAndReplaceAreExclusive(t *testing.T) {
	url := dbtest.Config(t).URL
	code, _, stderr := runArgs(t, "content", "seed", "--add-missing", "--replace", "--dir", fixtureDir(t), "-database-url", url)
	if code == 0 || !strings.Contains(stderr, "--add-missing") {
		t.Fatalf("both flags = %d, %q; want refusal", code, stderr)
	}
	sqlDB, err := db.Open(context.Background(), dbtest.Config(t))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if n, _ := contentstore.New(sqlDB).Published(context.Background()); n != nil {
		published := 0
		_ = fs.WalkDir(n, ".", func(_ string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				published++
			}
			return nil
		})
		if published != 0 {
			t.Fatalf("both-flags run wrote %d documents", published)
		}
	}
}
