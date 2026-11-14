package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %s: %v", rec.Body.String(), err)
	}
	return v
}

const wrongAttempt = `{"answers":[{"questionId":"onde-ficam-as-licoes","optionId":"cms"},{"questionId":"ensina-doutrina","optionId":"false"}]}`
const perfectAttempt = `{"answers":[{"questionId":"onde-ficam-as-licoes","optionId":"arquivos"},{"questionId":"ensina-doutrina","optionId":"false"}]}`

func TestGetLessonExposesQuizId(t *testing.T) {
	handler := newTestHandler(t)

	withQuiz := decode[Lesson](t, serve(t, handler, http.MethodGet, "/api/v1/lessons/primeira-licao", ""))
	if withQuiz.QuizId == nil || *withQuiz.QuizId != "primeira-licao" {
		t.Errorf("primeira-licao quizId = %v, want primeira-licao", withQuiz.QuizId)
	}
	rec := serve(t, handler, http.MethodGet, "/api/v1/lessons/explorar-o-catalogo", "")
	if !strings.Contains(rec.Body.String(), `"quizId":null`) {
		t.Errorf("lesson without quiz body = %s, want quizId null", rec.Body.String())
	}
}

func TestGetQuizReturns200WithoutAnswerKeyAndUnknown404(t *testing.T) {
	handler := newTestHandler(t)

	rec := serve(t, handler, http.MethodGet, "/api/v1/quizzes/primeira-licao", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, leak := range []string{"answer", "explanation", "doutrina nesta página"} {
		if strings.Contains(body, leak) {
			t.Errorf("quiz payload leaks %q: %s", leak, body)
		}
	}
	quiz := decode[Quiz](t, rec)
	if quiz.LessonId != "primeira-licao" || quiz.Pass != 2 || len(quiz.Questions) != 2 {
		t.Fatalf("quiz = %+v", quiz)
	}
	tf := quiz.Questions[1]
	if tf.Type != TrueFalse || len(tf.Options) != 2 || tf.Options[0].Id != "true" || tf.Options[1].Id != "false" {
		t.Errorf("true_false question = %+v", tf)
	}

	missing := serve(t, handler, http.MethodGet, "/api/v1/quizzes/missing", "")
	if missing.Code != http.StatusNotFound || decode[Error](t, missing).Error != quizNotFound {
		t.Errorf("unknown quiz = %d %s, want 404 quiz_not_found", missing.Code, missing.Body.String())
	}
}

func TestSubmitQuizAttemptStatuses(t *testing.T) {
	handler := newTestHandler(t)
	cases := []struct {
		name, path, body string
		status           int
		code             string
	}{
		{"missing answer", "/api/v1/quizzes/primeira-licao/attempts", `{"answers":[{"questionId":"ensina-doutrina","optionId":"false"}]}`, http.StatusBadRequest, invalidAttempt},
		{"repeated answer", "/api/v1/quizzes/primeira-licao/attempts", `{"answers":[{"questionId":"ensina-doutrina","optionId":"false"},{"questionId":"ensina-doutrina","optionId":"true"},{"questionId":"onde-ficam-as-licoes","optionId":"cms"}]}`, http.StatusBadRequest, invalidAttempt},
		{"malformed body", "/api/v1/quizzes/primeira-licao/attempts", `{`, http.StatusBadRequest, "invalid_body"},
		{"unknown quiz", "/api/v1/quizzes/missing/attempts", perfectAttempt, http.StatusNotFound, quizNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(t, handler, http.MethodPost, tc.path, tc.body)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tc.status, rec.Body.String())
			}
			if got := decode[Error](t, rec).Error; got != tc.code {
				t.Errorf("error = %q, want %q", got, tc.code)
			}
		})
	}
	history := decode[QuizAttemptHistory](t, serve(t, handler, http.MethodGet, "/api/v1/quizzes/primeira-licao/attempts", ""))
	if len(history.Attempts) != 0 {
		t.Errorf("rejected submissions were recorded: %+v", history.Attempts)
	}
}

func TestQuizFlowOverHTTP(t *testing.T) {
	handler := newTestHandler(t)

	empty := serve(t, handler, http.MethodGet, "/api/v1/quizzes/primeira-licao/attempts", "")
	if empty.Code != http.StatusOK || !strings.Contains(empty.Body.String(), `"attempts":[]`) {
		t.Fatalf("empty history = %d %s, want 200 with []", empty.Code, empty.Body.String())
	}
	if !strings.Contains(serve(t, handler, http.MethodGet, "/api/v1/progress", "").Body.String(), `"quizzes":[]`) {
		t.Error("empty progress quizzes is not []")
	}

	first := serve(t, handler, http.MethodPost, "/api/v1/quizzes/primeira-licao/attempts", wrongAttempt)
	if first.Code != http.StatusCreated {
		t.Fatalf("submit status = %d, want 201; body = %s", first.Code, first.Body.String())
	}
	result := decode[QuizAttemptResult](t, first)
	if result.Correct != 1 || result.Total != 2 || result.Passed || result.LessonCompleted {
		t.Errorf("wrong attempt result = %+v", result)
	}
	if r0 := result.Results[0]; r0.IsCorrect || r0.CorrectOptionId != "arquivos" || r0.Explanation == "" {
		t.Errorf("first question result = %+v", r0)
	}

	progress := decode[Progress](t, serve(t, handler, http.MethodGet, "/api/v1/progress", ""))
	if len(progress.Quizzes) != 1 || progress.Quizzes[0].State != Failed || progress.Quizzes[0].BestCorrect != 1 {
		t.Errorf("progress quizzes after failure = %+v", progress.Quizzes)
	}

	second := decode[QuizAttemptResult](t, serve(t, handler, http.MethodPost, "/api/v1/quizzes/primeira-licao/attempts", perfectAttempt))
	if !second.Passed || !second.LessonCompleted {
		t.Errorf("perfect attempt = %+v, want passed and completed", second)
	}

	history := decode[QuizAttemptHistory](t, serve(t, handler, http.MethodGet, "/api/v1/quizzes/primeira-licao/attempts", ""))
	if len(history.Attempts) != 2 || history.Attempts[0].Id != second.Id || history.Attempts[1].Id != result.Id {
		t.Fatalf("history = %+v, want newest first", history.Attempts)
	}
	if a := history.Attempts[1].Answers[0]; a.Prompt == nil || a.ChosenText == nil || *a.ChosenText == "" || a.Removed {
		t.Errorf("history answer = %+v, want enriched with package text", a)
	}

	progress = decode[Progress](t, serve(t, handler, http.MethodGet, "/api/v1/progress", ""))
	if len(progress.Quizzes) != 1 || progress.Quizzes[0].State != Perfect {
		t.Errorf("progress quizzes after perfect = %+v", progress.Quizzes)
	}
	completed := false
	for _, id := range progress.CompletedLessonIds {
		completed = completed || id == "primeira-licao"
	}
	if !completed {
		t.Error("primeira-licao not completed after passing")
	}
}

func TestCompleteLessonWithQuizReturns409(t *testing.T) {
	handler := newTestHandler(t)

	rec := serve(t, handler, http.MethodPost, "/api/v1/lessons/primeira-licao/complete", "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409; body = %s", rec.Code, rec.Body.String())
	}
	if got := decode[Error](t, rec).Error; got != quizRequired {
		t.Errorf("error = %q, want %s", got, quizRequired)
	}
	progress := decode[Progress](t, serve(t, handler, http.MethodGet, "/api/v1/progress", ""))
	if len(progress.CompletedLessonIds) != 0 {
		t.Errorf("409 recorded a completion: %v", progress.CompletedLessonIds)
	}
}
