package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/metrics"
)

const metricsPath = "/api/v1/admin/metrics/"

// seedMetrics grava `learners` aprendizes que concluíram uma lição do catálogo e
// responderam as questões q1 (todas erradas) e q2 (todas certas).
func seedMetrics(t *testing.T, rg authRig, learners int) (lesson string) {
	t.Helper()
	paths := rg.rt.LessonPaths()
	var lessons []string
	for l := range paths {
		lessons = append(lessons, l)
	}
	sort.Strings(lessons)
	lesson = lessons[0]
	db := rg.rt.DB()
	now := time.Now().UTC()
	for i := 0; i < learners; i++ {
		var id string
		if err := db.QueryRow(`INSERT INTO learner (email, password_hash) VALUES ($1, 'x') RETURNING id::text`, fmt.Sprintf("m%d@example.com", i)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO lesson_completion (learner_id, lesson_id, completed_at) VALUES ($1, $2, $3)`, id, lesson, now); err != nil {
			t.Fatal(err)
		}
		var a int64
		if err := db.QueryRow(`INSERT INTO quiz_attempt (learner_id, quiz_id, lesson_id, correct, total, pass, passed, submitted_at) VALUES ($1, 'qz', $2, 0, 2, 1, false, $3) RETURNING id`, id, lesson, now).Scan(&a); err != nil {
			t.Fatal(err)
		}
		for q, ok := range map[string]bool{"q1": false, "q2": true} {
			if _, err := db.Exec(`INSERT INTO quiz_attempt_answer (attempt_id, question_id, chosen_option_id, correct_option_id, is_correct) VALUES ($1, $2, 'a', 'b', $3)`, a, q, ok); err != nil {
				t.Fatal(err)
			}
		}
	}
	return lesson
}

func TestAdminMetricsMatchSharedQueryAndMaskSmallGroups(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	admin := registerAs(t, rg, "chefe@example.com", true)

	// Banco sem atividade: listas vazias (nunca null) e 200.
	for _, sub := range []string{"active", "completion", "quiz"} {
		rec := rg.do("GET", metricsPath+sub, "", bearer(admin))
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
			t.Errorf("%s vazio = %d %q; want 200 []", sub, rec.Code, rec.Body)
		}
	}

	lesson := seedMetrics(t, rg, 3)
	body := func(sub string) string {
		rec := rg.do("GET", metricsPath+sub, "", bearer(admin))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s = %d %s", sub, rec.Code, rec.Body)
		}
		for _, banned := range []string{"@example.com", "learner", "email", "accountId", "id\""} {
			if strings.Contains(rec.Body.String(), banned) {
				t.Errorf("%s traz %q: %s", sub, banned, rec.Body)
			}
		}
		return strings.ReplaceAll(rec.Body.String(), `\u003c`, "<") // o encoder escapa "<"; o JSON é o mesmo
	}
	// Mesma consulta e mesma máscara da CLI (que usa o mesmo pacote).
	same := func(sub string, want any) {
		t.Helper()
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		if err := enc.Encode(want); err != nil {
			t.Fatal(err)
		}
		if got := body(sub); got != strings.ReplaceAll(buf.String(), `\u003c`, "<") {
			t.Errorf("%s:\n api = %s\n pkg = %s", sub, got, buf.String())
		}
	}
	db := rg.rt.DB()
	active, _ := metrics.Active(bg, db, 30)
	same("active", active)
	quiz, _ := metrics.Quiz(bg, db, 20)
	same("quiz", quiz)

	// 3 aprendizes: tudo mascarado, sem fração.
	if got := body("active"); !strings.Contains(got, `"active":"<5"`) {
		t.Errorf("active = %s", got)
	}
	if got := body("quiz"); !strings.Contains(got, `"answers":"<5"`) || strings.Contains(got, "wrongRate") {
		t.Errorf("quiz pequeno = %s", got)
	}
	if got := body("completion"); !strings.Contains(got, `"started":"<5"`) || strings.Contains(got, `"rate"`) || !strings.Contains(got, `"lesson":"`+lesson+`"`) {
		t.Errorf("completion pequeno = %s", got)
	}

	// Com 6 aprendizes os números aparecem; q1 é a mais errada.
	seedMoreMetrics(t, rg, lesson)
	if got := body("active"); !strings.Contains(got, `"active":6`) {
		t.Errorf("active = %s", got)
	}
	var qs []struct {
		Question  string
		Answers   int
		WrongRate *float64
	}
	if err := json.Unmarshal([]byte(body("quiz")), &qs); err != nil || len(qs) != 2 || qs[0].Question != "q1" || qs[0].Answers != 6 || qs[0].WrongRate == nil || *qs[0].WrongRate != 1 {
		t.Errorf("quiz = %+v, %v", qs, err)
	}
	if err := json.Unmarshal([]byte(body("quiz")), &qs); err != nil || len(qs) != 2 {
		t.Fatal(err)
	}
	var one []map[string]any
	if err := json.Unmarshal([]byte(body("quiz?limit=1")), &one); err != nil || len(one) != 1 {
		t.Errorf("limit=1 = %v, %v", one, err)
	}
	completion, _ := metrics.Completion(bg, db, nil2paths(rg))
	same("completion", completion)
}

func nil2paths(rg authRig) func(context.Context) (map[string]string, error) {
	return func(context.Context) (map[string]string, error) { return rg.rt.LessonPaths(), nil }
}

func seedMoreMetrics(t *testing.T, rg authRig, lesson string) {
	t.Helper()
	db := rg.rt.DB()
	// Três aprendizes a mais com a mesma atividade (m3..m5).
	now := time.Now().UTC()
	for i := 3; i < 6; i++ {
		var id string
		if err := db.QueryRow(`INSERT INTO learner (email, password_hash) VALUES ($1, 'x') RETURNING id::text`, fmt.Sprintf("m%d@example.com", i)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO lesson_completion (learner_id, lesson_id, completed_at) VALUES ($1, $2, $3)`, id, lesson, now); err != nil {
			t.Fatal(err)
		}
		var a int64
		if err := db.QueryRow(`INSERT INTO quiz_attempt (learner_id, quiz_id, lesson_id, correct, total, pass, passed, submitted_at) VALUES ($1, 'qz', $2, 0, 2, 1, false, $3) RETURNING id`, id, lesson, now).Scan(&a); err != nil {
			t.Fatal(err)
		}
		for q, ok := range map[string]bool{"q1": false, "q2": true} {
			if _, err := db.Exec(`INSERT INTO quiz_attempt_answer (attempt_id, question_id, chosen_option_id, correct_option_id, is_correct) VALUES ($1, $2, 'a', 'b', $3)`, a, q, ok); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestAdminMetricsParamsAndAccessControl(t *testing.T) {
	rg := newAuthRig(t, auth.Config{})
	admin := registerAs(t, rg, "chefe@example.com", true)
	learner := registerAs(t, rg, "ana@example.com", false)
	token, _ := newToken(t, rg, admin, `{"name":"a"}`)

	for _, q := range []string{"active?days=0", "active?days=-1", "active?days=x", "active?days=36501", "quiz?limit=0", "quiz?limit=abc"} {
		if rec := rg.do("GET", metricsPath+q, "", bearer(admin)); rec.Code != http.StatusBadRequest || rec.errCode(t) != "invalid_query" {
			t.Errorf("%s = %d %s; want 400", q, rec.Code, rec.Body)
		}
	}
	for _, sub := range []string{"active", "completion", "quiz"} {
		for _, c := range []struct {
			who  string
			hdr  map[string]string
			want int
		}{{"visitante", nil, 401}, {"aprendiz", bearer(learner), 403}, {"token", bearer(token), 403}, {"admin", bearer(admin), 200}} {
			if rec := rg.do("GET", metricsPath+sub, "", c.hdr); rec.Code != c.want {
				t.Errorf("%s %s = %d; want %d", c.who, sub, rec.Code, c.want)
			}
		}
		// Só leitura: nenhum método além do GET existe.
		if rec := rg.do("POST", metricsPath+sub, "{}", bearer(admin)); rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST %s = %d; want 405", sub, rec.Code)
		}
	}
}
