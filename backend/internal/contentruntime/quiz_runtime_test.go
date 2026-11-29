package contentruntime

import (
	"context"
	"errors"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/db/dbtest"
)

var ctx = context.Background()

const threeQuestionQuiz = `id: qa
pass: 2
questions:
  - {id: q1, type: true_false, prompt: P1, answer: true, explanation: E1}
  - {id: q2, type: true_false, prompt: P2, answer: true, explanation: E2}
  - {id: q3, type: true_false, prompt: P3, answer: true, explanation: E3}
`

// threeAnswers answers q1..q3 with `correct` right answers first.
func threeAnswers(correct int) []Answer {
	answers := make([]Answer, 0, 3)
	for i, id := range []string{"q1", "q2", "q3"} {
		opt := "false"
		if i < correct {
			opt = "true"
		}
		answers = append(answers, Answer{QuestionID: id, OptionID: opt})
	}
	return answers
}

func loadAt(t *testing.T, dir string, store db.Config) *Runtime {
	t.Helper()
	rt, err := Load(dir, store)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	testLearner(t, rt)
	return rt
}

func isCompleted(t *testing.T, rt *Runtime, lessonID string) bool {
	t.Helper()
	progress, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatal(err)
	}
	return containsID(progress.CompletedLessonIDs, lessonID)
}

func quizState(t *testing.T, rt *Runtime, quizID string) (QuizProgress, bool) {
	t.Helper()
	progress, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatal(err)
	}
	for _, qp := range progress.Quizzes {
		if qp.QuizID == quizID {
			return qp, true
		}
	}
	return QuizProgress{}, false
}

func TestGetQuizHidesAnswerKey(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, twoQuestionQuiz))

	view, err := rt.GetQuiz("qa")
	if err != nil {
		t.Fatalf("GetQuiz: %v", err)
	}
	if view.LessonID != "alpha" || view.Pass != 2 || len(view.Questions) != 2 {
		t.Fatalf("view = %+v", view)
	}
	mc := view.Questions[0]
	if len(mc.Options) != 2 || mc.Options[0].ID != "a" || mc.Options[1].ID != "b" {
		t.Errorf("multiple choice options = %+v", mc.Options)
	}
	tf := view.Questions[1]
	if tf.Type != QuestionTrueFalse || len(tf.Options) != 2 || tf.Options[0].ID != "true" || tf.Options[1].ID != "false" {
		t.Errorf("true_false view = %+v", tf)
	}
	// QuestionView has no answer/explanation fields; also make sure the
	// explanation text does not leak through any string field.
	for _, q := range view.Questions {
		for _, s := range []string{q.Prompt, q.Type, q.ID} {
			if strings.Contains(s, "versionados") || strings.Contains(s, "offline") {
				t.Errorf("view leaks explanation text: %q", s)
			}
		}
	}

	if _, err := rt.GetQuiz("missing"); !errors.Is(err, ErrQuizNotFound) {
		t.Errorf("GetQuiz(missing) err = %v, want ErrQuizNotFound", err)
	}
}

func TestSubmitRejectsInvalidAttemptsWithoutRecording(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, twoQuestionQuiz))
	cases := map[string][]Answer{
		"missing answer":   {{"q1", "a"}},
		"repeated answer":  {{"q1", "a"}, {"q1", "b"}, {"q2", "false"}},
		"foreign option":   {{"q1", "c"}, {"q2", "false"}},
		"unknown question": {{"q1", "a"}, {"q2", "false"}, {"q9", "a"}},
	}
	for name, answers := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", answers)
			if !errors.Is(err, ErrInvalidAttempt) {
				t.Fatalf("err = %v, want ErrInvalidAttempt", err)
			}
		})
	}
	attempts, err := rt.ListQuizAttempts(ctx, testLearner(t, rt), "qa")
	if err != nil {
		t.Fatal(err)
	}
	if len(attempts) != 0 {
		t.Errorf("attempts = %d, want 0", len(attempts))
	}
	if _, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "missing", nil); !errors.Is(err, ErrQuizNotFound) {
		t.Errorf("unknown quiz err = %v, want ErrQuizNotFound", err)
	}
}

func TestSubmitGradesAgainstPackage(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, twoQuestionQuiz))

	result, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", []Answer{{"q1", "b"}, {"q2", "false"}})
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if result.Correct != 1 || result.Total != 2 || result.Pass != 2 || result.Passed {
		t.Errorf("score = %d/%d pass %d passed %v, want 1/2 pass 2 not passed", result.Correct, result.Total, result.Pass, result.Passed)
	}
	q1, q2 := result.Results[0], result.Results[1]
	if q1.IsCorrect || q1.ChosenOptionID != "b" || q1.CorrectOptionID != "a" || q1.Explanation == "" {
		t.Errorf("q1 result = %+v", q1)
	}
	if !q2.IsCorrect || q2.CorrectOptionID != "false" || q2.Explanation == "" {
		t.Errorf("q2 result = %+v", q2)
	}
	if result.LessonCompleted || isCompleted(t, rt, "alpha") {
		t.Error("failing attempt completed the lesson")
	}
}

func TestPassingCompletesLessonAndFailingNeverUncompletes(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, "pass: 1\n"+twoQuestionQuiz))
	want := ActivityPath{TrailID: "t1", CourseID: "c1", ModuleID: "m1", LessonID: "beta"}
	if err := rt.RecordActivity(ctx, testLearner(t, rt), want.TrailID, want.CourseID, want.ModuleID, want.LessonID); err != nil {
		t.Fatal(err)
	}

	passed, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", []Answer{{"q1", "a"}, {"q2", "true"}})
	if err != nil {
		t.Fatal(err)
	}
	if !passed.Passed || !passed.LessonCompleted || !isCompleted(t, rt, "alpha") {
		t.Fatalf("1/2 with pass 1 = %+v, want passed and lesson completed", passed)
	}

	failed, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", []Answer{{"q1", "b"}, {"q2", "true"}})
	if err != nil {
		t.Fatal(err)
	}
	if failed.Passed || !failed.LessonCompleted || !isCompleted(t, rt, "alpha") {
		t.Errorf("failing after passing = %+v, want lesson still completed", failed)
	}

	progress, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatal(err)
	}
	if progress.LastActivity == nil || *progress.LastActivity != want {
		t.Errorf("LastActivity = %+v, want %+v", progress.LastActivity, want)
	}
}

func TestQuizFixtureToPersistedAttemptAfterReload(t *testing.T) {
	dir := quizFixture(t, "pass: 1\n"+twoQuestionQuiz)
	store := dbtest.Config(t)

	rt := loadAt(t, dir, store)
	if _, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", []Answer{{"q1", "b"}, {"q2", "false"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", []Answer{{"q1", "a"}, {"q2", "false"}}); err != nil {
		t.Fatal(err)
	}
	if err := rt.Close(); err != nil {
		t.Fatal(err)
	}

	// Remove q2 from the package before reloading.
	writeQuizFile(t, dir, "qa", `id: qa
questions:
  - id: q1
    type: multiple_choice
    prompt: Onde vive o conteúdo?
    options: [{id: a, text: Em arquivos}, {id: b, text: Num CMS}]
    answer: a
    explanation: O conteúdo vive em arquivos versionados.
`)
	rt = loadAt(t, dir, store)
	t.Cleanup(func() { _ = rt.Close() })

	attempts, err := rt.ListQuizAttempts(ctx, testLearner(t, rt), "qa")
	if err != nil {
		t.Fatal(err)
	}
	if len(attempts) != 2 {
		t.Fatalf("attempts = %d, want 2", len(attempts))
	}
	newest, oldest := attempts[0], attempts[1]
	if newest.ID <= oldest.ID {
		t.Errorf("history order ids = %d, %d; want newest first", newest.ID, oldest.ID)
	}
	if oldest.Correct != 1 || oldest.Total != 2 || oldest.Passed != true {
		t.Errorf("oldest frozen score = %d/%d passed %v, want 1/2 passed", oldest.Correct, oldest.Total, oldest.Passed)
	}
	if newest.Correct != 2 || newest.Total != 2 {
		t.Errorf("newest frozen score = %d/%d, want 2/2", newest.Correct, newest.Total)
	}
	if len(oldest.Answers) != 2 {
		t.Fatalf("oldest answers = %+v", oldest.Answers)
	}
	a1, a2 := oldest.Answers[0], oldest.Answers[1]
	if a1.QuestionID != "q1" || a1.Removed || a1.ChosenOptionID != "b" || a1.ChosenText != "Num CMS" || a1.CorrectText != "Em arquivos" || a1.IsCorrect {
		t.Errorf("q1 answer = %+v", a1)
	}
	if a2.QuestionID != "q2" || !a2.Removed || a2.ChosenOptionID != "false" || !a2.IsCorrect || a2.Prompt != "" {
		t.Errorf("removed q2 answer = %+v", a2)
	}
	if !isCompleted(t, rt, "alpha") {
		t.Error("lesson not completed after reload")
	}
	if qp, ok := quizState(t, rt, "qa"); !ok || qp.State != QuizPerfect {
		t.Errorf("quiz state after reload = %+v, want perfect", qp)
	}
}

func TestPassedWithErrorsSurvivesReload(t *testing.T) {
	dir := quizFixture(t, threeQuestionQuiz)
	store := dbtest.Config(t)

	rt := loadAt(t, dir, store)
	if _, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", threeAnswers(2)); err != nil {
		t.Fatal(err)
	}
	_ = rt.Close()

	rt = loadAt(t, dir, store)
	t.Cleanup(func() { _ = rt.Close() })
	qp, ok := quizState(t, rt, "qa")
	if !ok || qp.State != QuizPassedWithErrors || qp.BestCorrect != 2 || qp.BestTotal != 3 || qp.LessonID != "alpha" {
		t.Errorf("state = %+v, want passed_with_errors 2/3 for alpha", qp)
	}
	if !isCompleted(t, rt, "alpha") {
		t.Error("lesson not completed")
	}
}

func TestQuizStatesFromBestAttempt(t *testing.T) {
	cases := []struct {
		name        string
		scores      []int
		state       QuizState
		bestCorrect int
	}{
		{"failed keeps best score", []int{0, 1}, QuizFailed, 1},
		{"passed with errors", []int{2}, QuizPassedWithErrors, 2},
		{"perfect wins over later worse", []int{1, 3, 2}, QuizPerfect, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rt := mustLoad(t, quizFixture(t, threeQuestionQuiz))
			for _, score := range tc.scores {
				if _, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", threeAnswers(score)); err != nil {
					t.Fatal(err)
				}
			}
			qp, ok := quizState(t, rt, "qa")
			if !ok || qp.State != tc.state || qp.BestCorrect != tc.bestCorrect || qp.BestTotal != 3 {
				t.Errorf("state = %+v, want %s best %d/3", qp, tc.state, tc.bestCorrect)
			}
		})
	}
}

func TestQuizProgressEmptyStore(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, twoQuestionQuiz))
	progress, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatal(err)
	}
	if len(progress.Quizzes) != 0 {
		t.Errorf("quizzes = %+v, want none", progress.Quizzes)
	}
}

func TestPerfectAttemptLeavesReviewSubset(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, threeQuestionQuiz))
	if _, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", threeAnswers(2)); err != nil {
		t.Fatal(err)
	}
	if qp, _ := quizState(t, rt, "qa"); qp.State != QuizPassedWithErrors {
		t.Fatalf("state = %s, want passed_with_errors", qp.State)
	}
	if _, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", threeAnswers(3)); err != nil {
		t.Fatal(err)
	}
	qp, _ := quizState(t, rt, "qa")
	if qp.State == QuizFailed || qp.State == QuizPassedWithErrors {
		t.Errorf("state = %s, want out of review subset", qp.State)
	}
}

func TestCompleteLessonWithQuizIsRejected(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, "pass: 1\n"+twoQuestionQuiz))

	if err := rt.CompleteLesson(ctx, testLearner(t, rt), "alpha"); !errors.Is(err, ErrQuizRequired) {
		t.Fatalf("CompleteLesson(alpha) err = %v, want ErrQuizRequired", err)
	}
	if isCompleted(t, rt, "alpha") {
		t.Fatal("manual complete recorded a lesson with quiz")
	}

	if _, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", []Answer{{"q1", "a"}, {"q2", "false"}}); err != nil {
		t.Fatal(err)
	}
	if err := rt.CompleteLesson(ctx, testLearner(t, rt), "alpha"); !errors.Is(err, ErrQuizRequired) {
		t.Errorf("CompleteLesson on completed quiz lesson err = %v, want ErrQuizRequired", err)
	}
	if err := rt.CompleteLesson(ctx, testLearner(t, rt), "beta"); err != nil {
		t.Errorf("CompleteLesson(beta) without quiz: %v", err)
	}
}
