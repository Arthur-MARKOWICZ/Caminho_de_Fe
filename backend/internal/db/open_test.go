package db_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/db/dbtest"

	"github.com/google/uuid"
)

func openDB(t *testing.T, cfg db.Config) *sql.DB {
	t.Helper()
	sqlDB, err := db.Open(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return sqlDB
}

func open(t *testing.T, cfg db.Config) *db.Queries {
	t.Helper()
	return db.New(openDB(t, cfg))
}

func newLearner(t *testing.T, q *db.Queries, email string) uuid.UUID {
	t.Helper()
	row, err := q.CreateLearner(context.Background(), db.CreateLearnerParams{Email: email, PasswordHash: "hash"})
	if err != nil {
		t.Fatalf("CreateLearner %s: %v", email, err)
	}
	return row.ID
}

func TestOpenEmptyDatabaseHasEmptyStore(t *testing.T) {
	q := open(t, dbtest.Config(t))
	ctx := context.Background()
	id := newLearner(t, q, "a@example.com")
	total, err := q.SumXP(ctx, id)
	if err != nil || total != 0 {
		t.Fatalf("SumXP = %d, %v; want 0", total, err)
	}
	completions, err := q.ListLessonCompletions(ctx, id)
	if err != nil || len(completions) != 0 {
		t.Fatalf("ListLessonCompletions = %v, %v; want none", completions, err)
	}
}

func TestOpenTwiceKeepsData(t *testing.T) {
	cfg := dbtest.Config(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC)
	first := open(t, cfg)
	id := newLearner(t, first, "a@example.com")
	if err := first.InsertLessonCompletion(ctx, db.InsertLessonCompletionParams{LearnerID: id, LessonID: "alpha", CompletedAt: at}); err != nil {
		t.Fatal(err)
	}
	got, err := open(t, cfg).GetLessonCompletion(ctx, db.GetLessonCompletionParams{LearnerID: id, LessonID: "alpha"})
	if err != nil {
		t.Fatalf("completion lost on second Open: %v", err)
	}
	if !got.CompletedAt.Equal(at) {
		t.Errorf("CompletedAt = %v; want %v", got.CompletedAt, at)
	}
}

func TestMigrationsGoDownAndUpAgain(t *testing.T) {
	cfg := dbtest.Config(t)
	ctx := context.Background()
	sqlDB, err := db.Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	p, err := db.NewMigrationProvider(sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.DownTo(ctx, 0); err != nil {
		t.Fatalf("down: %v", err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
	q := db.New(sqlDB)
	if total, err := q.SumXP(ctx, newLearner(t, q, "a@example.com")); err != nil || total != 0 {
		t.Fatalf("SumXP after down/up = %d, %v", total, err)
	}
}

func TestLessonXPIsAwardedOnce(t *testing.T) {
	q := open(t, dbtest.Config(t))
	ctx := context.Background()
	id := newLearner(t, q, "a@example.com")
	at := time.Now().UTC().Truncate(time.Second)
	for i, want := range []int64{1, 0} {
		n, err := q.InsertLessonXP(ctx, db.InsertLessonXPParams{LearnerID: id, SourceID: "alpha", CreatedAt: at})
		if err != nil || n != want {
			t.Fatalf("InsertLessonXP #%d = %d, %v; want %d", i+1, n, err, want)
		}
	}
}

func TestOpenWithoutURL(t *testing.T) {
	_, err := db.Open(context.Background(), db.Config{})
	if !errors.Is(err, db.ErrMissingURL) || !strings.Contains(err.Error(), "DATABASE_URL não definida") {
		t.Fatalf("err = %v; want ErrMissingURL", err)
	}
}

func TestOpenUnreachableDatabaseHidesPassword(t *testing.T) {
	// Porta 1 no loopback: nada escuta ali, a conexão é recusada na hora.
	_, err := db.Open(context.Background(), db.Config{URL: "postgres://caminhos:segredo-super@127.0.0.1:1/caminhos?connect_timeout=2"})
	if err == nil {
		t.Fatal("Open succeeded against a closed port")
	}
	if strings.Contains(err.Error(), "segredo-super") {
		t.Fatalf("error leaks the password: %v", err)
	}
	if !strings.Contains(err.Error(), "127.0.0.1:1") {
		t.Errorf("error should name the server: %v", err)
	}
}

func TestOpenErrorKeepsShortPasswordWordsIntact(t *testing.T) {
	// Senha "p": a mensagem do driver ("dial tcp …") não pode virar "dial tcxxxxx".
	_, err := db.Open(context.Background(), db.Config{URL: "postgres://u:p@127.0.0.1:1/x?connect_timeout=2"})
	if err == nil {
		t.Fatal("Open succeeded against a closed port")
	}
	if strings.Contains(err.Error(), "u:p@") || !strings.Contains(err.Error(), "dial tcp") {
		t.Fatalf("error = %v; want password hidden and driver text intact", err)
	}
}

func TestOpenBoundsConnections(t *testing.T) {
	cfg := dbtest.Config(t)
	cfg.MaxConns = 3
	sqlDB, err := db.Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if got := sqlDB.Stats().MaxOpenConnections; got != 3 {
		t.Errorf("MaxOpenConnections = %d; want 3", got)
	}

	cfg.MaxConns = 0
	def, err := db.Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer def.Close()
	if got := def.Stats().MaxOpenConnections; got != db.DefaultMaxConns {
		t.Errorf("default MaxOpenConnections = %d; want %d", got, db.DefaultMaxConns)
	}
}

func TestContentTablesStartEmpty(t *testing.T) {
	q := open(t, dbtest.Config(t))
	total, err := q.CountContentItems(context.Background())
	if err != nil || total != 0 {
		t.Fatalf("CountContentItems = %d, %v; want 0", total, err)
	}
}

func TestPublishingAnotherItemsVersionIsRefused(t *testing.T) {
	q := open(t, dbtest.Config(t))
	ctx := context.Background()
	at := time.Now().UTC().Truncate(time.Second)
	for _, path := range []string{"lessons/a.md", "lessons/b.md"} {
		if err := q.InsertContentItem(ctx, db.InsertContentItemParams{Path: path, CreatedAt: at}); err != nil {
			t.Fatal(err)
		}
	}
	vb, err := q.InsertContentVersion(ctx, db.InsertContentVersionParams{Path: "lessons/b.md", Body: "b", Origin: "seed", CreatedAt: at})
	if err != nil {
		t.Fatal(err)
	}

	err = q.PublishContentVersion(ctx, db.PublishContentVersionParams{Path: "lessons/a.md", PublishedVersionID: sql.NullInt64{Int64: vb, Valid: true}})
	if err == nil {
		t.Fatal("publishing b's version on a succeeded, want a foreign key error")
	}
	if err := q.PublishContentVersion(ctx, db.PublishContentVersionParams{Path: "lessons/b.md", PublishedVersionID: sql.NullInt64{Int64: vb, Valid: true}}); err != nil {
		t.Fatalf("publishing b's own version: %v", err)
	}
}

func TestContentVersionOriginIsChecked(t *testing.T) {
	q := open(t, dbtest.Config(t))
	ctx := context.Background()
	at := time.Now().UTC().Truncate(time.Second)
	if err := q.InsertContentItem(ctx, db.InsertContentItemParams{Path: "catalog.yaml", CreatedAt: at}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.InsertContentVersion(ctx, db.InsertContentVersionParams{Path: "catalog.yaml", Body: "x", Origin: "magic", CreatedAt: at}); err == nil {
		t.Fatal("origin magic accepted, want CHECK violation")
	}
}

// Duas contas guardam a mesma lição, o mesmo favorito e o mesmo source_id de
// XP; apagar a conta apaga os dados dela e só os dela.
func TestAccountsShareKeysAndDeletionCascades(t *testing.T) {
	sqlDB := openDB(t, dbtest.Config(t))
	q := db.New(sqlDB)
	ctx := context.Background()
	at := time.Now().UTC().Truncate(time.Second)
	a := newLearner(t, q, "a@example.com")
	b := newLearner(t, q, "b@example.com")

	for _, id := range []uuid.UUID{a, b} {
		if err := q.InsertLessonCompletion(ctx, db.InsertLessonCompletionParams{LearnerID: id, LessonID: "alpha", CompletedAt: at}); err != nil {
			t.Fatal(err)
		}
		if err := q.InsertFavorite(ctx, db.InsertFavoriteParams{LearnerID: id, Kind: "lesson", ItemID: "alpha", AddedAt: at}); err != nil {
			t.Fatal(err)
		}
		if n, err := q.InsertLessonXP(ctx, db.InsertLessonXPParams{LearnerID: id, SourceID: "alpha", CreatedAt: at}); err != nil || n != 1 {
			t.Fatalf("InsertLessonXP = %d, %v; want 1 para cada conta", n, err)
		}
		attempt, err := q.InsertQuizAttempt(ctx, db.InsertQuizAttemptParams{LearnerID: id, QuizID: "qa", LessonID: "alpha", Correct: 1, Total: 1, Pass: 1, Passed: true, SubmittedAt: at})
		if err != nil {
			t.Fatal(err)
		}
		if err := q.InsertQuizAttemptAnswer(ctx, db.InsertQuizAttemptAnswerParams{AttemptID: attempt, QuestionID: "q1", ChosenOptionID: "a", CorrectOptionID: "a", IsCorrect: true}); err != nil {
			t.Fatal(err)
		}
		if err := q.UpsertLastActivity(ctx, db.UpsertLastActivityParams{LearnerID: id, TrailID: "t", CourseID: "c", ModuleID: "m", LessonID: "alpha", UpdatedAt: at}); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := q.CreateLearner(ctx, db.CreateLearnerParams{Email: "a@example.com", PasswordHash: "x"}); err == nil {
		t.Error("e-mail duplicado aceito")
	}
	if _, err := q.CreateLearner(ctx, db.CreateLearnerParams{Email: "C@Example.com", PasswordHash: "x"}); err == nil {
		t.Error("e-mail fora da forma normalizada aceito")
	}
	if row, err := q.GetLearnerByID(ctx, a); err != nil || row.Role != "learner" {
		t.Errorf("papel padrão = %q, %v; want learner", row.Role, err)
	}

	if err := q.InsertSession(ctx, db.InsertSessionParams{TokenHash: []byte("h"), LearnerID: a, CreatedAt: at, ExpiresAt: at.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	if _, err := sqlDB.ExecContext(ctx, `DELETE FROM learner WHERE id = $1`, a); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"lesson_completion", "favorite", "xp_event", "quiz_attempt", "last_activity", "session"} {
		var onlyA, total int
		_ = sqlDB.QueryRowContext(ctx, `SELECT count(*) FROM `+table+` WHERE learner_id = $1`, a).Scan(&onlyA)
		_ = sqlDB.QueryRowContext(ctx, `SELECT count(*) FROM `+table).Scan(&total)
		if onlyA != 0 {
			t.Errorf("%s: dados da conta apagada continuam (%d)", table, onlyA)
		}
		if table != "session" && total != 1 {
			t.Errorf("%s: %d linhas após apagar A; want 1 (a de B)", table, total)
		}
	}
	var answers int
	if err := sqlDB.QueryRowContext(ctx, `SELECT count(*) FROM quiz_attempt_answer`).Scan(&answers); err != nil || answers != 1 {
		t.Errorf("quiz_attempt_answer = %d, %v; want 1", answers, err)
	}
}

func TestAdminAuditMigrationDownAndUp(t *testing.T) {
	ctx := context.Background()
	sqlDB := openDB(t, dbtest.Config(t))
	exists := func() bool {
		var ok bool
		if err := sqlDB.QueryRowContext(ctx, `SELECT to_regclass('admin_audit') IS NOT NULL`).Scan(&ok); err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !exists() {
		t.Fatal("admin_audit missing after Up")
	}
	p, err := db.NewMigrationProvider(sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.DownTo(ctx, 3); err != nil {
		t.Fatalf("down 00004: %v", err)
	}
	if exists() {
		t.Fatal("admin_audit still exists after Down")
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
	if !exists() {
		t.Fatal("admin_audit missing after Up again")
	}
}

// Banco semeado na versão 00004 (sem estado nas versões): o Up converte a
// versão apontada em published e as demais em superseded; o Down devolve o
// schema anterior sem perder o texto publicado.
func TestContentAuthoringMigrationOnSeededDatabase(t *testing.T) {
	ctx := context.Background()
	sqlDB := openDB(t, dbtest.Config(t))
	p, err := db.NewMigrationProvider(sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.DownTo(ctx, 4); err != nil {
		t.Fatalf("down to 00004: %v", err)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := sqlDB.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	exec(`INSERT INTO content_item (path, created_at) VALUES ('lessons/a.md', now()), ('lessons/b.md', now())`)
	exec(`INSERT INTO content_version (path, body, origin, created_at) VALUES
		('lessons/a.md', 'a1', 'seed', now()), ('lessons/a.md', 'a2', 'replace', now()), ('lessons/b.md', 'b1', 'seed', now())`)
	exec(`UPDATE content_item i SET published_version_id = (SELECT id FROM content_version WHERE path = i.path AND body = 'a2') WHERE path = 'lessons/a.md'`)
	// b está despublicado: published_version_id nulo.

	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	states := func() map[string]string {
		t.Helper()
		rows, err := sqlDB.QueryContext(ctx, `SELECT body, state FROM content_version`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		out := map[string]string{}
		for rows.Next() {
			var b, s string
			if err := rows.Scan(&b, &s); err != nil {
				t.Fatal(err)
			}
			out[b] = s
		}
		return out
	}
	got := states()
	want := map[string]string{"a1": "superseded", "a2": "published", "b1": "superseded"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("state of %s = %q; want %q (all: %v)", k, got[k], v, got)
		}
	}
	q := db.New(sqlDB)
	published, err := q.ListPublishedContent(ctx)
	if err != nil || len(published) != 1 || published[0].Body != "a2" {
		t.Fatalf("published after up = %v, %v", published, err)
	}

	// Novas regras: um rascunho por item, origin 'api' aceita, estado checado.
	exec(`INSERT INTO content_version (path, body, origin, state, created_at) VALUES ('lessons/a.md', 'd1', 'api', 'draft', now())`)
	if _, err := sqlDB.ExecContext(ctx, `INSERT INTO content_version (path, body, origin, state, created_at) VALUES ('lessons/a.md', 'd2', 'api', 'in_review', now())`); err == nil {
		t.Error("second open version accepted, want unique violation")
	}
	if _, err := sqlDB.ExecContext(ctx, `INSERT INTO content_version (path, body, origin, state, created_at) VALUES ('lessons/b.md', 'x', 'seed', 'published', now()), ('lessons/b.md', 'y', 'seed', 'published', now())`); err == nil {
		t.Error("two published versions accepted, want unique violation")
	}
	if _, err := sqlDB.ExecContext(ctx, `INSERT INTO content_version (path, body, origin, state, created_at) VALUES ('lessons/b.md', 'x', 'seed', 'magic', now())`); err == nil {
		t.Error("state magic accepted, want CHECK violation")
	}
	// Um item só com rascunho: o Down o remove junto com o rascunho.
	exec(`INSERT INTO content_item (path, created_at) VALUES ('lessons/c.md', now())`)
	exec(`INSERT INTO content_version (path, body, origin, state, created_at) VALUES ('lessons/c.md', 'c', 'api', 'draft', now())`)

	if _, err := p.DownTo(ctx, 4); err != nil {
		t.Fatalf("down: %v", err)
	}
	var columns int
	if err := sqlDB.QueryRowContext(ctx, `SELECT count(*) FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = 'content_version' AND column_name IN ('state','author_id','channel','base_version_id','note')`).Scan(&columns); err != nil || columns != 0 {
		t.Errorf("columns left after down = %d, %v", columns, err)
	}
	var bodies int
	if err := sqlDB.QueryRowContext(ctx, `SELECT count(*) FROM content_version WHERE body IN ('d1', 'c')`).Scan(&bodies); err != nil || bodies != 0 {
		t.Errorf("drafts left after down = %d, %v", bodies, err)
	}
	var items int
	if err := sqlDB.QueryRowContext(ctx, `SELECT count(*) FROM content_item WHERE path = 'lessons/c.md'`).Scan(&items); err != nil || items != 0 {
		t.Errorf("draft-only item left after down = %d, %v", items, err)
	}
	published, err = db.New(sqlDB).ListPublishedContent(ctx)
	if err != nil || len(published) != 1 || published[0].Body != "a2" {
		t.Errorf("published after down = %v, %v", published, err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}

func TestContentReportMigrationAndQueries(t *testing.T) {
	ctx := context.Background()
	sqlDB := openDB(t, dbtest.Config(t))
	q := db.New(sqlDB)
	id := newLearner(t, q, "a@example.com")
	at := time.Now().UTC().Truncate(time.Microsecond)
	insert := func(kind, body string, email sql.NullString, learner uuid.NullUUID) error {
		return q.InsertContentReport(ctx, db.InsertContentReportParams{Kind: kind, ItemID: "x", Problem: "typo", Body: body, ContactEmail: email, LearnerID: learner, CreatedAt: at})
	}
	if err := insert("lesson", "primeiro", sql.NullString{}, uuid.NullUUID{}); err != nil {
		t.Fatal(err)
	}
	if err := insert("quiz", "segundo", sql.NullString{String: "l@example.com", Valid: true}, uuid.NullUUID{UUID: id, Valid: true}); err != nil {
		t.Fatal(err)
	}
	if err := insert("outro", "x", sql.NullString{}, uuid.NullUUID{}); err == nil {
		t.Error("kind inválido aceito")
	}
	if err := insert("lesson", "  ", sql.NullString{}, uuid.NullUUID{}); err == nil {
		t.Error("texto em branco aceito")
	}
	if err := insert("lesson", strings.Repeat("a", 2001), sql.NullString{}, uuid.NullUUID{}); err == nil {
		t.Error("texto longo aceito")
	}

	rows, err := q.ListContentReports(ctx, db.ListContentReportsParams{Limit: 100})
	if err != nil || len(rows) != 2 || rows[0].Body != "segundo" || !rows[0].LearnerID.Valid {
		t.Fatalf("ListContentReports = %+v, %v; want 2, newest first", rows, err)
	}
	if _, err := sqlDB.ExecContext(ctx, `DELETE FROM learner WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	rows, _ = q.ListContentReports(ctx, db.ListContentReportsParams{Limit: 100})
	if len(rows) != 2 || rows[0].LearnerID.Valid {
		t.Fatalf("after learner delete = %+v; want reports kept with null learner", rows)
	}

	p, err := db.NewMigrationProvider(sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.DownTo(ctx, 5); err != nil {
		t.Fatalf("down 00006: %v", err)
	}
	if _, err := q.ListContentReports(ctx, db.ListContentReportsParams{Limit: 100}); err == nil {
		t.Fatal("content_report still exists after Down")
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
	if rows, err := q.ListContentReports(ctx, db.ListContentReportsParams{Limit: 100}); err != nil || len(rows) != 0 {
		t.Fatalf("after Up again = %+v, %v; want empty", rows, err)
	}
}

// A 00007 é aditiva: reportes antigos viram `open`, o Down devolve o esquema
// anterior (tokens somem, canais `token <id>` voltam a `session`) e o Up repete.
func TestAdminReportsTokensMigrationDownAndUp(t *testing.T) {
	ctx := context.Background()
	sqlDB := openDB(t, dbtest.Config(t))
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := sqlDB.ExecContext(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	p, err := db.NewMigrationProvider(sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.DownTo(ctx, 6); err != nil {
		t.Fatalf("down 00007 (limpo): %v", err)
	}
	exec(`INSERT INTO content_report (kind, item_id, problem, body) VALUES ('lesson', 'a', 'typo', 'antigo')`)
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up 00007: %v", err)
	}
	var state, note string
	if err := sqlDB.QueryRowContext(ctx, `SELECT state, note FROM content_report`).Scan(&state, &note); err != nil || state != "open" || note != "" {
		t.Fatalf("reporte antigo = %q, %q, %v; want open", state, note, err)
	}

	id := newLearner(t, db.New(sqlDB), "a@example.com")
	tokenChannel := "token 123e4567-e89b-12d3-a456-426614174000"
	exec(`INSERT INTO admin_audit (actor_id, channel, action, target_type, target_id) VALUES ($1, $2, 'content.save', 'item', 'x')`, id, tokenChannel)
	if _, err := sqlDB.ExecContext(ctx, `INSERT INTO admin_audit (actor_id, channel, action, target_type, target_id) VALUES ($1, 'token x', 'a', 't', 'x')`, id); err == nil {
		t.Error("canal malformado aceito")
	}
	if _, err := sqlDB.ExecContext(ctx, `UPDATE content_report SET state = 'x'`); err == nil {
		t.Error("estado inválido aceito")
	}
	exec(`INSERT INTO agent_token (owner_id, name, token_hash, token_prefix, scope, expires_at) VALUES ($1, 'n', '\x01', 'cdf_abcd', 'content_draft', now())`, id)
	if _, err := sqlDB.ExecContext(ctx, `INSERT INTO agent_token (owner_id, name, token_hash, token_prefix, scope, expires_at) VALUES ($1, 'n', '\x02', 'cdf_abcd', 'outro', now())`, id); err == nil {
		t.Error("escopo inválido aceito")
	}

	if _, err := p.DownTo(ctx, 6); err != nil {
		t.Fatalf("down 00007: %v", err)
	}
	var ch string
	if err := sqlDB.QueryRowContext(ctx, `SELECT channel FROM admin_audit`).Scan(&ch); err != nil || ch != "session" {
		t.Errorf("canal depois do Down = %q, %v; want session", ch, err)
	}
	var ok bool
	if err := sqlDB.QueryRowContext(ctx, `SELECT to_regclass('agent_token') IS NULL`).Scan(&ok); err != nil || !ok {
		t.Error("agent_token ainda existe depois do Down")
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}
