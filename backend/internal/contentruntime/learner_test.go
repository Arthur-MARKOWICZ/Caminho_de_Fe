package contentruntime

import (
	"testing"
)

// Sem conta, o quiz é corrigido mas nada é gravado (saved: false).
func TestSubmitQuizAttemptWithoutLearnerGradesButDoesNotSave(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, "pass: 1\n"+twoQuestionQuiz))

	res, err := rt.SubmitQuizAttempt(ctx, LearnerID{}, "qa", []Answer{{"q1", "a"}, {"q2", "false"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Saved {
		t.Error("Saved = true sem conta")
	}
	if res.Total != 2 || res.Correct != 2 || !res.Passed || len(res.Results) != 2 {
		t.Errorf("correção = %+v; want 2/2 aprovada com 2 resultados", res)
	}
	if res.ID != 0 || res.XPAwarded != 0 || res.LessonCompleted {
		t.Errorf("sem conta não há id, XP nem conclusão: %+v", res)
	}

	l := testLearner(t, rt)
	attempts, err := rt.ListQuizAttempts(ctx, l, "qa")
	if err != nil || len(attempts) != 0 {
		t.Fatalf("tentativas = %v, %v; want nenhuma", attempts, err)
	}
	p, err := rt.Progress(ctx, l)
	if err != nil {
		t.Fatal(err)
	}
	if p.XP.Total != 0 || len(p.CompletedLessonIDs) != 0 {
		t.Errorf("progresso após quiz sem conta = %+v; want vazio", p)
	}
	var rows int
	if err := rt.sqlDB.QueryRowContext(ctx, `SELECT count(*) FROM quiz_attempt`).Scan(&rows); err != nil || rows != 0 {
		t.Errorf("quiz_attempt tem %d linhas (%v); want 0", rows, err)
	}
}

func TestSubmitQuizAttemptWithLearnerIsSaved(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, "pass: 1\n"+twoQuestionQuiz))
	res, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", []Answer{{"q1", "a"}, {"q2", "false"}})
	if err != nil || !res.Saved {
		t.Fatalf("res = %+v, %v; want Saved", res, err)
	}
}

// Duas contas concluem a mesma lição e cada uma vê só o próprio progresso.
func TestLearnersAreIsolated(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, "pass: 1\n"+twoQuestionQuiz))
	a := newTestLearner(t, rt, "a@example.com")
	b := newTestLearner(t, rt, "b@example.com")

	for _, l := range []LearnerID{a, b} {
		if err := rt.CompleteLesson(ctx, l, "beta"); err != nil {
			t.Fatal(err)
		}
	}
	if err := rt.AddFavorite(ctx, a, FavoriteLesson, "alpha"); err != nil {
		t.Fatal(err)
	}
	if _, err := rt.SubmitQuizAttempt(ctx, a, "qa", []Answer{{"q1", "a"}, {"q2", "false"}}); err != nil {
		t.Fatal(err)
	}
	if err := rt.RecordActivity(ctx, a, "t1", "c1", "m1", "beta"); err != nil {
		t.Fatal(err)
	}

	pa, err := rt.Progress(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	pb, err := rt.Progress(ctx, b)
	if err != nil {
		t.Fatal(err)
	}
	if !containsID(pb.CompletedLessonIDs, "beta") || containsID(pb.CompletedLessonIDs, "alpha") {
		t.Errorf("B concluídas = %v; want só beta", pb.CompletedLessonIDs)
	}
	if pb.XP.Total != LessonXP {
		t.Errorf("XP de B = %d; want %d (só a lição beta)", pb.XP.Total, LessonXP)
	}
	if pa.XP.Total <= pb.XP.Total || !containsID(pa.CompletedLessonIDs, "alpha") {
		t.Errorf("A = %+v; want mais XP e alpha concluída", pa)
	}
	if pb.LastActivity != nil || pa.LastActivity == nil {
		t.Errorf("última atividade A=%v B=%v; want só A", pa.LastActivity, pb.LastActivity)
	}
	if favs, _ := rt.ListFavorites(ctx, b); len(favs) != 0 {
		t.Errorf("favoritos de B = %v; want nenhum", favs)
	}
	if favs, _ := rt.ListFavorites(ctx, a); len(favs) != 1 {
		t.Errorf("favoritos de A = %v; want um", favs)
	}
	if attempts, _ := rt.ListQuizAttempts(ctx, b, "qa"); len(attempts) != 0 {
		t.Errorf("tentativas de B = %v; want nenhuma", attempts)
	}
	if attempts, _ := rt.ListQuizAttempts(ctx, a, "qa"); len(attempts) != 1 {
		t.Errorf("tentativas de A = %v; want uma", attempts)
	}
}

func TestNewLearnerStartsAtZeroXP(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, twoQuestionQuiz))
	if got := totalXP(t, rt).Total; got != 0 {
		t.Errorf("XP inicial = %d; want 0", got)
	}
}
