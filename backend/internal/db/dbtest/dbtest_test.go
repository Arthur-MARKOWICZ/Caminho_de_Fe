package dbtest

import (
	"database/sql"
	"net/url"
	"os"
	"strings"
	"testing"
)

func schemaOf(t *testing.T, rawURL string) string {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	return u.Query().Get("search_path")
}

func schemaExists(t *testing.T, schema string) bool {
	t.Helper()
	conn, err := sql.Open("pgx", os.Getenv(EnvVar))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var n int
	if err := conn.QueryRow(`SELECT count(*) FROM pg_namespace WHERE nspname = $1`, schema).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n == 1
}

func TestConfigGivesDistinctSchemasDroppedAfterTest(t *testing.T) {
	if os.Getenv(EnvVar) == "" {
		Config(t) // pula com -short, falha com a instrução nos outros casos
	}
	var first, second string
	t.Run("inner", func(t *testing.T) {
		first = schemaOf(t, Config(t).URL)
		second = schemaOf(t, Config(t).URL)
		if first == "" || first == second {
			t.Fatalf("schemas = %q, %q; want two distinct names", first, second)
		}
		if !schemaExists(t, first) || !schemaExists(t, second) {
			t.Fatal("schemas should exist during the test")
		}
	})
	if schemaExists(t, first) || schemaExists(t, second) {
		t.Errorf("schemas %s, %s still exist after the test", first, second)
	}
}

// recorder captura Fatal/Skip sem encerrar o teste real.
type recorder struct {
	testing.TB
	fatal, skip string
}

func (r *recorder) Helper()                   {}
func (r *recorder) Fatal(args ...any)         { r.fatal = strings.TrimSpace(sprint(args...)) }
func (r *recorder) Skip(args ...any)          { r.skip = strings.TrimSpace(sprint(args...)) }
func (r *recorder) Fatalf(f string, a ...any) { r.fatal = f }
func sprint(args ...any) string {
	var b strings.Builder
	for _, a := range args {
		if s, ok := a.(string); ok {
			b.WriteString(s)
		}
	}
	return b.String()
}

func TestMissingURLFailsWithInstructionUnlessShort(t *testing.T) {
	r := &recorder{TB: t}
	configFor(r, "", false)
	if !strings.Contains(r.fatal, "docker compose up -d postgres") {
		t.Errorf("fatal message = %q; want the docker compose instruction", r.fatal)
	}

	r = &recorder{TB: t}
	configFor(r, "", true)
	if r.skip == "" || r.fatal != "" {
		t.Errorf("with -short: skip=%q fatal=%q; want skip only", r.skip, r.fatal)
	}
}
