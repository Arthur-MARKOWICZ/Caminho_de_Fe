package contentruntime

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"caminho-de-fe/backend/internal/db"
)

var (
	ErrQuizNotFound   = errors.New("quiz not found")
	ErrInvalidAttempt = errors.New("invalid quiz attempt")
	ErrQuizRequired   = errors.New("lesson requires passing its quiz")
)

type QuizState string

const (
	QuizFailed           QuizState = "failed"
	QuizPassedWithErrors QuizState = "passed_with_errors"
	QuizPerfect          QuizState = "perfect"
)

// QuizView is a quiz as presented before submission: no answers, no explanations.
type QuizView struct {
	ID        string
	LessonID  string
	Pass      int
	Questions []QuestionView
	Editorial Editorial
}

type QuestionView struct {
	ID      string
	Type    string
	Prompt  string
	Options []QuizOption
}

type Answer struct {
	QuestionID string
	OptionID   string
}

type QuestionResult struct {
	QuestionID      string
	ChosenOptionID  string
	CorrectOptionID string
	IsCorrect       bool
	Explanation     string
}

type AttemptResult struct {
	ID              int64
	SubmittedAt     string
	Correct         int
	Total           int
	Pass            int
	Passed          bool
	LessonCompleted bool
	XPAwarded       int
	// Saved é falso quando não havia conta: a tentativa foi só corrigida.
	Saved   bool
	Results []QuestionResult
}

// AttemptAnswer is a recorded answer enriched with the current package text.
// When the question no longer exists in the package, Removed is true and the
// text fields are empty.
type AttemptAnswer struct {
	QuestionID      string
	Prompt          string
	ChosenOptionID  string
	ChosenText      string
	CorrectOptionID string
	CorrectText     string
	IsCorrect       bool
	Removed         bool
}

type Attempt struct {
	ID          int64
	SubmittedAt string
	Correct     int
	Total       int
	Pass        int
	Passed      bool
	Answers     []AttemptAnswer
}

type QuizProgress struct {
	QuizID      string
	LessonID    string
	State       QuizState
	BestCorrect int
	BestTotal   int
}

func (r *Runtime) GetQuiz(id string) (QuizView, error) {
	quiz, ok := r.content().quizzes[id]
	if !ok {
		return QuizView{}, ErrQuizNotFound
	}
	view := QuizView{ID: quiz.ID, LessonID: quiz.LessonID, Pass: quiz.Pass, Questions: make([]QuestionView, 0, len(quiz.Questions)), Editorial: quiz.Editorial}
	for _, q := range quiz.Questions {
		options := make([]QuizOption, len(q.Options))
		copy(options, q.Options)
		view.Questions = append(view.Questions, QuestionView{ID: q.ID, Type: q.Type, Prompt: q.Prompt, Options: options})
	}
	return view, nil
}

// SubmitQuizAttempt grades answers against the package. With a learner it also
// records the attempt, its answers and, when it passes, the lesson completion
// in one transaction. With the zero LearnerID it only grades (Saved is false).
func (r *Runtime) SubmitQuizAttempt(ctx context.Context, learner LearnerID, quizID string, answers []Answer) (AttemptResult, error) {
	quiz, ok := r.content().quizzes[quizID]
	if !ok {
		return AttemptResult{}, ErrQuizNotFound
	}
	chosen, err := validateAnswers(quiz, answers)
	if err != nil {
		return AttemptResult{}, err
	}

	submittedAt := nowSecond()
	result := AttemptResult{
		SubmittedAt: formatTime(submittedAt),
		Total:       len(quiz.Questions),
		Pass:        quiz.Pass,
		Results:     make([]QuestionResult, 0, len(quiz.Questions)),
	}
	for _, q := range quiz.Questions {
		choice := chosen[q.ID]
		isCorrect := choice == q.Answer
		if isCorrect {
			result.Correct++
		}
		result.Results = append(result.Results, QuestionResult{
			QuestionID:      q.ID,
			ChosenOptionID:  choice,
			CorrectOptionID: q.Answer,
			IsCorrect:       isCorrect,
			Explanation:     q.Explanation,
		})
	}
	result.Passed = result.Correct >= quiz.Pass
	if learner.IsZero() {
		return result, nil
	}
	result.Saved = true

	tx, err := r.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return AttemptResult{}, fmt.Errorf("begin attempt %s: %w", quizID, err)
	}
	defer func() { _ = tx.Rollback() }()
	q := r.queries.WithTx(tx)

	id, err := q.InsertQuizAttempt(ctx, db.InsertQuizAttemptParams{
		LearnerID:   learner.uuid(),
		QuizID:      quiz.ID,
		LessonID:    quiz.LessonID,
		Correct:     int64(result.Correct),
		Total:       int64(result.Total),
		Pass:        int64(result.Pass),
		Passed:      result.Passed,
		SubmittedAt: submittedAt,
	})
	if err != nil {
		return AttemptResult{}, fmt.Errorf("insert attempt %s: %w", quizID, err)
	}
	result.ID = id

	for _, res := range result.Results {
		if err := q.InsertQuizAttemptAnswer(ctx, db.InsertQuizAttemptAnswerParams{
			AttemptID:       id,
			QuestionID:      res.QuestionID,
			ChosenOptionID:  res.ChosenOptionID,
			CorrectOptionID: res.CorrectOptionID,
			IsCorrect:       res.IsCorrect,
		}); err != nil {
			return AttemptResult{}, fmt.Errorf("insert answer %s/%s: %w", quizID, res.QuestionID, err)
		}
	}

	gain, err := awardQuizXP(ctx, q, learner, quiz.ID, id, scorePercent(result.Correct, result.Total), submittedAt)
	if err != nil {
		return AttemptResult{}, err
	}
	result.XPAwarded = gain

	if result.Passed {
		if err := q.InsertLessonCompletion(ctx, db.InsertLessonCompletionParams{
			LearnerID:   learner.uuid(),
			LessonID:    quiz.LessonID,
			CompletedAt: submittedAt,
		}); err != nil {
			return AttemptResult{}, fmt.Errorf("complete lesson %s: %w", quiz.LessonID, err)
		}
		lessonXP, err := awardLessonXP(ctx, q, learner, quiz.LessonID, submittedAt)
		if err != nil {
			return AttemptResult{}, err
		}
		result.XPAwarded += lessonXP
		result.LessonCompleted = true
	} else {
		_, err := q.GetLessonCompletion(ctx, db.GetLessonCompletionParams{LearnerID: learner.uuid(), LessonID: quiz.LessonID})
		switch {
		case err == nil:
			result.LessonCompleted = true
		case !errors.Is(err, sql.ErrNoRows):
			return AttemptResult{}, fmt.Errorf("read completion %s: %w", quiz.LessonID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return AttemptResult{}, fmt.Errorf("commit attempt %s: %w", quizID, err)
	}
	return result, nil
}

func validateAnswers(quiz Quiz, answers []Answer) (map[string]string, error) {
	chosen := make(map[string]string, len(answers))
	for _, a := range answers {
		q, ok := quiz.question(a.QuestionID)
		if !ok {
			return nil, fmt.Errorf("%w: unknown question %q", ErrInvalidAttempt, a.QuestionID)
		}
		if _, dup := chosen[a.QuestionID]; dup {
			return nil, fmt.Errorf("%w: question %q answered twice", ErrInvalidAttempt, a.QuestionID)
		}
		if _, ok := q.option(a.OptionID); !ok {
			return nil, fmt.Errorf("%w: option %q not in question %q", ErrInvalidAttempt, a.OptionID, a.QuestionID)
		}
		chosen[a.QuestionID] = a.OptionID
	}
	for _, q := range quiz.Questions {
		if _, ok := chosen[q.ID]; !ok {
			return nil, fmt.Errorf("%w: question %q not answered", ErrInvalidAttempt, q.ID)
		}
	}
	return chosen, nil
}

// ListQuizAttempts returns every recorded attempt of a quiz, newest first.
func (r *Runtime) ListQuizAttempts(ctx context.Context, learner LearnerID, quizID string) ([]Attempt, error) {
	quiz, ok := r.content().quizzes[quizID]
	if !ok {
		return nil, ErrQuizNotFound
	}
	rows, err := r.queries.ListQuizAttempts(ctx, db.ListQuizAttemptsParams{LearnerID: learner.uuid(), QuizID: quizID})
	if err != nil {
		return nil, fmt.Errorf("list attempts %s: %w", quizID, err)
	}
	answerRows, err := r.queries.ListQuizAttemptAnswers(ctx, db.ListQuizAttemptAnswersParams{LearnerID: learner.uuid(), QuizID: quizID})
	if err != nil {
		return nil, fmt.Errorf("list answers %s: %w", quizID, err)
	}
	byAttempt := make(map[int64]map[string]db.QuizAttemptAnswer, len(rows))
	order := make(map[int64][]string, len(rows))
	for _, a := range answerRows {
		if byAttempt[a.AttemptID] == nil {
			byAttempt[a.AttemptID] = make(map[string]db.QuizAttemptAnswer)
		}
		byAttempt[a.AttemptID][a.QuestionID] = a
		order[a.AttemptID] = append(order[a.AttemptID], a.QuestionID)
	}

	attempts := make([]Attempt, 0, len(rows))
	for _, row := range rows {
		attempts = append(attempts, Attempt{
			ID:          row.ID,
			SubmittedAt: formatTime(row.SubmittedAt),
			Correct:     int(row.Correct),
			Total:       int(row.Total),
			Pass:        int(row.Pass),
			Passed:      row.Passed,
			Answers:     attemptAnswers(quiz, byAttempt[row.ID], order[row.ID]),
		})
	}
	return attempts, nil
}

// attemptAnswers lists answers in current quiz order, then answers to questions
// removed from the package (in question id order).
func attemptAnswers(quiz Quiz, recorded map[string]db.QuizAttemptAnswer, recordedOrder []string) []AttemptAnswer {
	answers := make([]AttemptAnswer, 0, len(recorded))
	for _, q := range quiz.Questions {
		a, ok := recorded[q.ID]
		if !ok {
			continue
		}
		chosen, _ := q.option(a.ChosenOptionID)
		correct, _ := q.option(a.CorrectOptionID)
		answers = append(answers, AttemptAnswer{
			QuestionID:      a.QuestionID,
			Prompt:          q.Prompt,
			ChosenOptionID:  a.ChosenOptionID,
			ChosenText:      chosen.Text,
			CorrectOptionID: a.CorrectOptionID,
			CorrectText:     correct.Text,
			IsCorrect:       a.IsCorrect,
		})
	}
	for _, questionID := range recordedOrder {
		if _, ok := quiz.question(questionID); ok {
			continue
		}
		a := recorded[questionID]
		answers = append(answers, AttemptAnswer{
			QuestionID:      a.QuestionID,
			ChosenOptionID:  a.ChosenOptionID,
			CorrectOptionID: a.CorrectOptionID,
			IsCorrect:       a.IsCorrect,
			Removed:         true,
		})
	}
	return answers
}

// quizProgress derives the review state of every loaded quiz that has attempts.
func (r *Runtime) quizProgress(ctx context.Context, learner LearnerID, p *Package) ([]QuizProgress, error) {
	rows, err := r.queries.ListQuizAttemptScores(ctx, learner.uuid())
	if err != nil {
		return nil, fmt.Errorf("list attempt scores: %w", err)
	}
	type agg struct {
		perfect, passed bool
		bestCorrect     int
		bestTotal       int
	}
	byQuiz := make(map[string]*agg)
	var order []string
	for _, row := range rows {
		if _, ok := p.quizzes[row.QuizID]; !ok {
			continue
		}
		a, ok := byQuiz[row.QuizID]
		if !ok {
			a = &agg{}
			byQuiz[row.QuizID] = a
			order = append(order, row.QuizID)
		}
		correct, total := int(row.Correct), int(row.Total)
		if correct == total {
			a.perfect = true
		}
		if row.Passed {
			a.passed = true
		}
		// Rows come oldest first, so >= keeps the most recent on ties.
		if a.bestTotal == 0 || correct*a.bestTotal >= a.bestCorrect*total {
			a.bestCorrect, a.bestTotal = correct, total
		}
	}

	out := make([]QuizProgress, 0, len(order))
	for _, quizID := range order {
		a := byQuiz[quizID]
		state := QuizFailed
		switch {
		case a.perfect:
			state = QuizPerfect
		case a.passed:
			state = QuizPassedWithErrors
		}
		out = append(out, QuizProgress{
			QuizID:      quizID,
			LessonID:    p.quizzes[quizID].LessonID,
			State:       state,
			BestCorrect: a.bestCorrect,
			BestTotal:   a.bestTotal,
		})
	}
	return out, nil
}
