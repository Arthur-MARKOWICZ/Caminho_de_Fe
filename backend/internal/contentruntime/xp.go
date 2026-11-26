package contentruntime

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"caminho-de-fe/backend/internal/db"
)

// LessonXP is awarded once per lesson, the first time it becomes completed.
const LessonXP = 30

// XP is the learner's experience total and the level derived from it.
// Reaching level n requires 50·n·(n−1) total XP.
type XP struct {
	Total       int
	Level       int
	LevelStart  int
	NextLevelAt int
}

// levelThreshold is the total XP at which level n starts.
func levelThreshold(n int) int {
	return 50 * n * (n - 1)
}

func xpFor(total int) XP {
	n := 1
	for levelThreshold(n+1) <= total {
		n++
	}
	return XP{Total: total, Level: n, LevelStart: levelThreshold(n), NextLevelAt: levelThreshold(n + 1)}
}

// scorePercent is 100·correct/total rounded to the nearest integer, halves up.
func scorePercent(correct, total int) int {
	return (200*correct + total) / (2 * total)
}

// awardLessonXP records the lesson's XP if it was never awarded and reports
// how much was awarded now (LessonXP or 0).
func awardLessonXP(ctx context.Context, q *db.Queries, lessonID string, at time.Time) (int, error) {
	n, err := q.InsertLessonXP(ctx, db.InsertLessonXPParams{SourceID: lessonID, CreatedAt: at})
	if err != nil {
		return 0, fmt.Errorf("award lesson xp %s: %w", lessonID, err)
	}
	if n == 0 {
		return 0, nil
	}
	return LessonXP, nil
}

// awardQuizXP records the improvement of this attempt's score over the best
// previous score of the quiz. The ledger keeps only gains, so the sum of a
// quiz's rows is its best score so far.
func awardQuizXP(ctx context.Context, q *db.Queries, quizID string, attemptID int64, pct int, at time.Time) (int, error) {
	best, err := q.SumQuizXP(ctx, quizID)
	if err != nil {
		return 0, fmt.Errorf("read quiz xp %s: %w", quizID, err)
	}
	gain := pct - int(best)
	if gain <= 0 {
		return 0, nil
	}
	if err := q.InsertQuizXP(ctx, db.InsertQuizXPParams{
		SourceID:  quizID,
		AttemptID: sql.NullInt64{Int64: attemptID, Valid: true},
		Xp:        int64(gain),
		CreatedAt: at,
	}); err != nil {
		return 0, fmt.Errorf("award quiz xp %s: %w", quizID, err)
	}
	return gain, nil
}

func (r *Runtime) xp(ctx context.Context) (XP, error) {
	total, err := r.queries.SumXP(ctx)
	if err != nil {
		return XP{}, fmt.Errorf("read xp: %w", err)
	}
	return xpFor(int(total)), nil
}
