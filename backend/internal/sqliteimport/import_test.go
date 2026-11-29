package sqliteimport

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/db/dbtest"

	_ "modernc.org/sqlite"
)

var ctx = context.Background()

// legacySchema é o schema do SQLite antigo (migrações 00001 a 00003 daquela época).
const legacySchema = `
CREATE TABLE lesson_completion (lesson_id TEXT PRIMARY KEY, completed_at TEXT NOT NULL);
CREATE TABLE last_activity (id INTEGER PRIMARY KEY CHECK (id = 1), trail_id TEXT NOT NULL, course_id TEXT NOT NULL, module_id TEXT NOT NULL, lesson_id TEXT NOT NULL, updated_at TEXT NOT NULL);
CREATE TABLE quiz_attempt (id INTEGER PRIMARY KEY AUTOINCREMENT, quiz_id TEXT NOT NULL, lesson_id TEXT NOT NULL, correct INTEGER NOT NULL, total INTEGER NOT NULL, pass INTEGER NOT NULL, passed INTEGER NOT NULL, submitted_at TEXT NOT NULL);
CREATE TABLE quiz_attempt_answer (attempt_id INTEGER NOT NULL REFERENCES quiz_attempt (id), question_id TEXT NOT NULL, chosen_option_id TEXT NOT NULL, correct_option_id TEXT NOT NULL, is_correct INTEGER NOT NULL, PRIMARY KEY (attempt_id, question_id));
CREATE TABLE favorite (kind TEXT NOT NULL, item_id TEXT NOT NULL, added_at TEXT NOT NULL, PRIMARY KEY (kind, item_id));
CREATE TABLE xp_event (id INTEGER PRIMARY KEY AUTOINCREMENT, kind TEXT NOT NULL, source_id TEXT NOT NULL, attempt_id INTEGER, xp INTEGER NOT NULL, created_at TEXT NOT NULL);

INSERT INTO lesson_completion VALUES ('l1', '2026-01-02T10:00:00Z'), ('l2', '2026-01-03T10:00:00Z');
INSERT INTO last_activity VALUES (1, 't', 'c', 'm', 'l2', '2026-01-03T10:00:00Z');
-- 1/2 = 50%, depois 2/2 = 100%: ganhos de 50 e 50; XP total = 2*30 + 100.
INSERT INTO quiz_attempt VALUES (1, 'q1', 'l1', 1, 2, 1, 0, '2026-01-02T09:00:00Z'), (2, 'q1', 'l1', 2, 2, 1, 1, '2026-01-02T09:30:00Z');
INSERT INTO quiz_attempt_answer VALUES (1, 'a', 'x', 'y', 0), (1, 'b', 'y', 'y', 1), (2, 'a', 'y', 'y', 1), (2, 'b', 'y', 'y', 1);
INSERT INTO favorite VALUES ('lesson', 'l1', '2026-01-04T10:00:00.123456Z'), ('glossary', 'trilha', '2026-01-05T10:00:00Z');
-- Eventos antigos com valores que as regras atuais não dão: não podem ser copiados.
INSERT INTO xp_event VALUES (1, 'lesson', 'l1', NULL, 999, '2026-01-02T10:00:00Z');
`

func sampleFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "caminhos.db")
	lite, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer lite.Close()
	if _, err := lite.Exec(legacySchema); err != nil {
		t.Fatal(err)
	}
	return path
}

func password(p string) func() (string, error) { return func() (string, error) { return p, nil } }

func count(t *testing.T, pg *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := pg.QueryRowContext(ctx, query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestImportCreatesAdminWithProgressAndRecomputedXP(t *testing.T) {
	pg, err := db.Open(ctx, dbtest.Config(t))
	if err != nil {
		t.Fatal(err)
	}
	defer pg.Close()
	file := sampleFile(t)

	rep, err := Import(ctx, pg, Options{File: file, Email: " Autor@Example.com ", ReadPassword: password("senha longa 1")})
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Created || rep.Completions != 2 || rep.Attempts != 2 || rep.Favorites != 2 {
		t.Errorf("relatório = %+v", rep)
	}

	q := db.New(pg)
	row, err := q.GetLearnerByEmail(ctx, "autor@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if row.Role != auth.RoleAdmin || !auth.CheckPassword(row.PasswordHash, "senha longa 1") {
		t.Errorf("conta = role %q", row.Role)
	}
	if n := count(t, pg, `SELECT count(*) FROM lesson_completion WHERE learner_id = $1`, row.ID); n != 2 {
		t.Errorf("conclusões = %d", n)
	}
	if n := count(t, pg, `SELECT count(*) FROM quiz_attempt_answer a JOIN quiz_attempt t ON t.id = a.attempt_id WHERE t.learner_id = $1`, row.ID); n != 4 {
		t.Errorf("respostas = %d", n)
	}
	act, err := q.GetLastActivity(ctx, row.ID)
	if err != nil || act.LessonID != "l2" {
		t.Errorf("última atividade = %+v, %v", act, err)
	}
	// XP pelas regras atuais: 2 lições (30 cada) + quiz melhor nota (100).
	total, err := q.SumXP(ctx, row.ID)
	if err != nil || total != 2*contentruntime.LessonXP+100 {
		t.Errorf("XP = %d, %v; want %d", total, err, 2*contentruntime.LessonXP+100)
	}
}

func TestImportIsIdempotentAndKeepsExistingAccount(t *testing.T) {
	pg, err := db.Open(ctx, dbtest.Config(t))
	if err != nil {
		t.Fatal(err)
	}
	defer pg.Close()
	file := sampleFile(t)
	opts := Options{File: file, Email: "autor@example.com", ReadPassword: password("senha longa 1")}
	if _, err := Import(ctx, pg, opts); err != nil {
		t.Fatal(err)
	}
	// A segunda execução não pede senha: a conta já existe.
	opts.ReadPassword = func() (string, error) { return "", errors.New("não devia pedir a senha") }
	rep, err := Import(ctx, pg, opts)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Created || rep.Completions != 0 || rep.Attempts != 0 || rep.Favorites != 0 {
		t.Errorf("segunda execução = %+v", rep)
	}
	for table, want := range map[string]int{"learner": 1, "lesson_completion": 2, "favorite": 2, "quiz_attempt": 2, "quiz_attempt_answer": 4, "xp_event": 4} {
		if n := count(t, pg, `SELECT count(*) FROM `+table); n != want {
			t.Errorf("%s = %d; want %d", table, n, want)
		}
	}
}

func TestImportRejectsBadInput(t *testing.T) {
	pg, err := db.Open(ctx, dbtest.Config(t))
	if err != nil {
		t.Fatal(err)
	}
	defer pg.Close()
	file := sampleFile(t)
	if _, err := Import(ctx, pg, Options{File: filepath.Join(t.TempDir(), "nao-existe.db"), Email: "a@example.com", ReadPassword: password("senha longa 1")}); err == nil {
		t.Error("arquivo inexistente aceito")
	}
	if _, err := Import(ctx, pg, Options{File: file, Email: "a@example.com", ReadPassword: password("curta")}); !errors.Is(err, auth.ErrPasswordTooShort) {
		t.Errorf("senha curta: %v", err)
	}
	if _, err := Import(ctx, pg, Options{File: file, Email: "sem-arroba", ReadPassword: password("senha longa 1")}); err == nil {
		t.Error("e-mail inválido aceito")
	}
	if n := count(t, pg, `SELECT count(*) FROM learner`); n != 0 {
		t.Errorf("falhas deixaram %d contas", n)
	}
}
