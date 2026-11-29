package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"caminho-de-fe/backend/internal/contentruntime"

	"github.com/go-chi/chi/v5"
)

const quizNotFound = "quiz_not_found"
const invalidAttempt = "invalid_attempt"

func getQuiz(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quiz, err := rt.GetQuiz(chi.URLParam(r, "id"))
		if errors.Is(err, contentruntime.ErrQuizNotFound) {
			writeJSON(w, http.StatusNotFound, Error{Error: quizNotFound})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		writeJSON(w, http.StatusOK, toAPIQuiz(quiz))
	}
}

func submitQuizAttempt(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body QuizAttemptSubmission
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, Error{Error: "invalid_body"})
			return
		}
		answers := make([]contentruntime.Answer, 0, len(body.Answers))
		for _, a := range body.Answers {
			answers = append(answers, contentruntime.Answer{QuestionID: a.QuestionId, OptionID: a.OptionId})
		}
		result, err := rt.SubmitQuizAttempt(r.Context(), learnerOf(r), chi.URLParam(r, "id"), answers)
		if errors.Is(err, contentruntime.ErrQuizNotFound) {
			writeJSON(w, http.StatusNotFound, Error{Error: quizNotFound})
			return
		}
		if errors.Is(err, contentruntime.ErrInvalidAttempt) {
			writeJSON(w, http.StatusBadRequest, Error{Error: invalidAttempt})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		writeJSON(w, http.StatusCreated, toAPIAttemptResult(result))
	}
}

func listQuizAttempts(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		attempts, err := rt.ListQuizAttempts(r.Context(), learnerOf(r), chi.URLParam(r, "id"))
		if errors.Is(err, contentruntime.ErrQuizNotFound) {
			writeJSON(w, http.StatusNotFound, Error{Error: quizNotFound})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		out := make([]QuizAttempt, 0, len(attempts))
		for _, a := range attempts {
			out = append(out, toAPIAttempt(a))
		}
		writeJSON(w, http.StatusOK, QuizAttemptHistory{Attempts: out})
	}
}

func toAPIQuiz(quiz contentruntime.QuizView) Quiz {
	questions := make([]QuizQuestion, 0, len(quiz.Questions))
	for _, q := range quiz.Questions {
		options := make([]QuizOption, 0, len(q.Options))
		for _, o := range q.Options {
			options = append(options, QuizOption{Id: o.ID, Text: o.Text})
		}
		questions = append(questions, QuizQuestion{
			Id:      q.ID,
			Type:    QuizQuestionType(q.Type),
			Prompt:  q.Prompt,
			Options: options,
		})
	}
	return Quiz{Id: quiz.ID, LessonId: quiz.LessonID, Pass: quiz.Pass, Questions: questions, Editorial: toAPIEditorial(quiz.Editorial)}
}

func toAPIAttemptResult(result contentruntime.AttemptResult) QuizAttemptResult {
	results := make([]QuizQuestionResult, 0, len(result.Results))
	for _, res := range result.Results {
		results = append(results, QuizQuestionResult{
			QuestionId:      res.QuestionID,
			ChosenOptionId:  res.ChosenOptionID,
			CorrectOptionId: res.CorrectOptionID,
			IsCorrect:       res.IsCorrect,
			Explanation:     res.Explanation,
		})
	}
	return QuizAttemptResult{
		Id:              result.ID,
		SubmittedAt:     result.SubmittedAt,
		Correct:         result.Correct,
		Total:           result.Total,
		Pass:            result.Pass,
		Passed:          result.Passed,
		LessonCompleted: result.LessonCompleted,
		Saved:           result.Saved,
		XpAwarded:       result.XPAwarded,
		Results:         results,
	}
}

func toAPIAttempt(a contentruntime.Attempt) QuizAttempt {
	answers := make([]QuizAttemptAnswer, 0, len(a.Answers))
	for _, ans := range a.Answers {
		answers = append(answers, QuizAttemptAnswer{
			QuestionId:      ans.QuestionID,
			Prompt:          optionalString(ans.Prompt),
			ChosenOptionId:  ans.ChosenOptionID,
			ChosenText:      optionalString(ans.ChosenText),
			CorrectOptionId: ans.CorrectOptionID,
			CorrectText:     optionalString(ans.CorrectText),
			IsCorrect:       ans.IsCorrect,
			Removed:         ans.Removed,
		})
	}
	return QuizAttempt{
		Id:          a.ID,
		SubmittedAt: a.SubmittedAt,
		Correct:     a.Correct,
		Total:       a.Total,
		Pass:        a.Pass,
		Passed:      a.Passed,
		Answers:     answers,
	}
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
