package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/db/dbtest"
)

func TestCountMasksSmallValues(t *testing.T) {
	for n, want := range map[count]string{0: "<5", 4: "<5", 5: "5", 120: "120"} {
		raw, _ := json.Marshal(n)
		var back any
		_ = json.Unmarshal(raw, &back)
		if want == "<5" && back != "<5" || want != "<5" && back != float64(n) || n.String() != want {
			t.Errorf("count(%d) = %q / %s; want %q", n, n.String(), raw, want)
		}
	}
}

func TestTrailStatsAndLessonTrails(t *testing.T) {
	trailByLesson, totals := lessonTrails(map[string]string{
		"a": "/trilhas/t1/cursos/c/modulos/m/licoes/a",
		"b": "/trilhas/t1/cursos/c/modulos/m/licoes/b",
		"x": "/outra/rota",
	})
	if len(trailByLesson) != 2 || totals["t1"] != 2 {
		t.Fatalf("lessonTrails = %v, %v", trailByLesson, totals)
	}
	// 3 aprendizes com 1 lição e 1 com as 2: 4 iniciaram, 1 concluiu.
	stats := trailStats([]db.TrailCompletionHistogramRow{{TrailID: "t1", Done: 1, Learners: 3}, {TrailID: "t1", Done: 2, Learners: 1}}, totals)
	if len(stats) != 1 || stats[0].Started != 4 || stats[0].Completed != 1 {
		t.Fatalf("trailStats = %+v", stats)
	}
	if r, _ := stats[0].rate(); r != 0.25 {
		t.Errorf("rate = %v, want 0.25", r)
	}
	// Com menos de 5 iniciantes a taxa não é exibida.
	out := buildTrails([]db.TrailCompletionHistogramRow{{TrailID: "t1", Done: 2, Learners: 4}},
		[]db.LessonCompletionCountsRow{{LessonID: "a", Learners: 4}, {LessonID: "fantasma", Learners: 9}},
		map[string]string{"a": "/trilhas/t1/x", "b": "/trilhas/t1/y"})
	if len(out) != 1 || out[0].Rate != nil || len(out[0].Lessons) != 1 {
		t.Errorf("buildTrails = %+v", out)
	}
}

func TestMetricsUsageAndEmptyDatabase(t *testing.T) {
	if code, _, stderr := runArgs(t, "metrics"); code != 2 || !strings.Contains(stderr, "uso:") {
		t.Errorf("metrics sem subcomando = %d, %q", code, stderr)
	}
	if code, _, _ := runArgs(t, "metrics", "frobnicar"); code != 2 {
		t.Errorf("metrics desconhecido = %d; want 2", code)
	}
	url := dbtest.Config(t).URL
	for _, sub := range []string{"active", "completion", "quiz"} {
		code, out, stderr := runArgs(t, "metrics", sub, "-database-url", url)
		if code != 0 || !strings.Contains(out, "sem dados") {
			t.Errorf("metrics %s vazio = %d, %q, %q", sub, code, out, stderr)
		}
	}
	if code, _, _ := runArgs(t, "metrics", "active", "--days", "0", "-database-url", url); code != 2 {
		t.Errorf("--days 0 = %d; want 2", code)
	}
}

func TestMetricsAggregates(t *testing.T) {
	cfg := dbtest.Config(t)
	ctx := context.Background()
	if code, _, stderr := runArgs(t, "content", "seed", "--dir", fixtureDir(t), "-database-url", cfg.URL); code != 0 {
		t.Fatalf("seed: %s", stderr)
	}
	rt, err := openRuntime(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	sqlDB := rt.DB()
	paths := rt.LessonPaths()
	trailByLesson, totals := lessonTrails(paths)
	var trail string
	for _, tr := range trailByLesson {
		if trail == "" || tr < trail {
			trail = tr
		}
	}
	var lessons []string
	for l, tr := range trailByLesson {
		if tr == trail {
			lessons = append(lessons, l)
		}
	}
	sort.Strings(lessons)
	if len(lessons) != totals[trail] {
		t.Fatalf("lições da trilha %s: %d != %d", trail, len(lessons), totals[trail])
	}

	var ids []string
	for i := 0; i < 7; i++ { // 5 concluem a trilha, 1 só começa, 1 só cai fora da janela
		var id string
		email := fmt.Sprintf("l%d@example.com", i)
		if err := sqlDB.QueryRowContext(ctx, `INSERT INTO learner (email, password_hash) VALUES ($1, 'x') RETURNING id::text`, email).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	now := time.Now().UTC()
	old := now.AddDate(0, 0, -40)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := sqlDB.ExecContext(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range ids[:5] {
		for _, l := range lessons {
			exec(`INSERT INTO lesson_completion (learner_id, lesson_id, completed_at) VALUES ($1, $2, $3)`, id, l, now)
		}
		// Conclusão e quiz no mesmo dia contam o aprendiz uma vez.
		exec(`INSERT INTO quiz_attempt (learner_id, quiz_id, lesson_id, correct, total, pass, passed, submitted_at) VALUES ($1, 'qz', $2, 1, 2, 1, true, $3)`, id, lessons[0], now)
	}
	exec(`INSERT INTO lesson_completion (learner_id, lesson_id, completed_at) VALUES ($1, $2, $3)`, ids[5], lessons[0], now)
	exec(`INSERT INTO lesson_completion (learner_id, lesson_id, completed_at) VALUES ($1, 'removida', $2)`, ids[5], now) // lição órfã
	exec(`INSERT INTO lesson_completion (learner_id, lesson_id, completed_at) VALUES ($1, 'antiga', $2)`, ids[6], old)

	metrics := func(args ...string) string {
		t.Helper()
		code, out, stderr := runArgs(t, append(append([]string{"metrics"}, args...), "-database-url", cfg.URL)...)
		if code != 0 {
			t.Fatalf("metrics %v = %d, %s", args, code, stderr)
		}
		for _, banned := range append(ids, "@example.com", "learner") {
			if strings.Contains(out, banned) {
				t.Errorf("saída de metrics %v contém %q:\n%s", args, banned, out)
			}
		}
		return out
	}

	today := now.Format("2006-01-02")
	var active []map[string]any
	if err := json.Unmarshal([]byte(metrics("active", "--json")), &active); err != nil {
		t.Fatal(err)
	}
	// 5 aprendizes hoje (uma vez cada) + o de lições órfã/start = 6; o de 40 dias fica fora.
	if len(active) != 1 || active[0]["day"] != today || active[0]["active"] != float64(6) {
		t.Errorf("active = %v", active)
	}
	if out := metrics("active", "--days", "60"); !strings.Contains(out, old.Format("2006-01-02")+"  <5") {
		t.Errorf("active --days 60 sem o dia antigo mascarado:\n%s", out)
	}

	var comp []struct {
		Trail     string
		Started   any
		Completed any
		Rate      *float64
		Lessons   []map[string]any
	}
	if err := json.Unmarshal([]byte(metrics("completion", "--json")), &comp); err != nil {
		t.Fatal(err)
	}
	if len(comp) != 1 || comp[0].Trail != trail || comp[0].Started != float64(6) || comp[0].Completed != float64(5) ||
		comp[0].Rate == nil || *comp[0].Rate < 0.83 || *comp[0].Rate > 0.84 || len(comp[0].Lessons) != len(lessons) {
		t.Errorf("completion = %+v", comp)
	}
	if out := metrics("completion"); !strings.Contains(out, "taxa 83%") || strings.Contains(out, "removida") {
		t.Errorf("completion texto:\n%s", out)
	}

	// q1: 5 de 6 erradas; q2: 1 de 6; q3: 3 de 3 (poucas respostas, mascarada).
	// Uma questão por (attempt, question): usa tentativas distintas por resposta.
	answer := func(q string, wrong bool) {
		var a int64
		if err := sqlDB.QueryRowContext(ctx, `INSERT INTO quiz_attempt (learner_id, quiz_id, lesson_id, correct, total, pass, passed, submitted_at) VALUES ($1, 'qz', $2, 0, 1, 1, false, $3) RETURNING id`, ids[0], lessons[0], now).Scan(&a); err != nil {
			t.Fatal(err)
		}
		exec(`INSERT INTO quiz_attempt_answer (attempt_id, question_id, chosen_option_id, correct_option_id, is_correct) VALUES ($1, $2, 'a', 'b', $3)`, a, q, !wrong)
	}
	for i := 0; i < 6; i++ {
		answer("q1", i < 5)
		answer("q2", i < 1)
	}
	for i := 0; i < 3; i++ {
		answer("q3", true)
	}
	var qs []struct {
		Question  string
		Answers   any
		WrongRate *float64
	}
	if err := json.Unmarshal([]byte(metrics("quiz", "--json")), &qs); err != nil {
		t.Fatal(err)
	}
	if len(qs) != 3 || qs[0].Question != "q3" || qs[0].Answers != "<5" || qs[0].WrongRate != nil ||
		qs[1].Question != "q1" || qs[2].Question != "q2" || qs[1].WrongRate == nil || *qs[1].WrongRate < 0.83 {
		t.Errorf("quiz = %+v", qs)
	}
	if n := strings.Count(strings.TrimSpace(metrics("quiz", "--limit", "1")), "\n") + 1; n != 1 {
		t.Errorf("--limit 1 imprimiu %d linhas", n)
	}
}

// Trilha pequena (4 iniciaram, 1 concluiu): o que é impresso mascara tudo e não traz taxa.
func TestPrintedSmallTrailIsMasked(t *testing.T) {
	trails := buildTrails(
		[]db.TrailCompletionHistogramRow{{TrailID: "t1", Done: 1, Learners: 3}, {TrailID: "t1", Done: 2, Learners: 1}},
		[]db.LessonCompletionCountsRow{{LessonID: "a", Learners: 4}},
		map[string]string{"a": "/trilhas/t1/x", "b": "/trilhas/t1/y"})

	var text strings.Builder
	if err := writeMetricsText(&text, trails); err != nil {
		t.Fatal(err)
	}
	if want := "t1  iniciaram <5  concluíram <5  taxa -\n    a  <5 conclusões\n"; text.String() != want {
		t.Errorf("texto = %q; want %q", text.String(), want)
	}

	raw, err := json.Marshal(trails)
	if err != nil {
		t.Fatal(err)
	}
	var back []map[string]any
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if _, hasRate := back[0]["rate"]; hasRate || back[0]["started"] != "<5" || back[0]["completed"] != "<5" {
		t.Errorf("json = %s", raw)
	}
}
