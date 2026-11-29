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
func awardLessonXP(ctx context.Context, q *db.Queries, learner LearnerID, lessonID string, at time.Time) (int, error) {
	n, err := q.InsertLessonXP(ctx, db.InsertLessonXPParams{LearnerID: learner.uuid(), SourceID: lessonID, CreatedAt: at})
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
func awardQuizXP(ctx context.Context, q *db.Queries, learner LearnerID, quizID string, attemptID int64, pct int, at time.Time) (int, error) {
	best, err := q.SumQuizXP(ctx, db.SumQuizXPParams{LearnerID: learner.uuid(), SourceID: quizID})
	if err != nil {
		return 0, fmt.Errorf("read quiz xp %s: %w", quizID, err)
	}
	gain := pct - int(best)
	if gain <= 0 {
		return 0, nil
	}
	if err := q.InsertQuizXP(ctx, db.InsertQuizXPParams{
		LearnerID: learner.uuid(),
		SourceID:  quizID,
		AttemptID: sql.NullInt64{Int64: attemptID, Valid: true},
		Xp:        int64(gain),
		CreatedAt: at,
	}); err != nil {
		return 0, fmt.Errorf("award quiz xp %s: %w", quizID, err)
	}
	return gain, nil
}

func (r *Runtime) xp(ctx context.Context, learner LearnerID) (XP, error) {
	total, err := r.queries.SumXP(ctx, learner.uuid())
	if err != nil {
		return XP{}, fmt.Errorf("read xp: %w", err)
	}
	return xpFor(int(total)), nil
}

// RecomputeXP refaz o XP da conta pelas regras atuais a partir das conclusões
// e tentativas dela: apaga os eventos e credita de novo, na ordem das
// tentativas. Serve à importação, que não copia eventos de XP de outro banco.
func RecomputeXP(ctx context.Context, tx *sql.Tx, learner LearnerID) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM xp_event WHERE learner_id = $1`, learner.uuid()); err != nil {
		return fmt.Errorf("clear xp: %w", err)
	}
	q := db.New(tx)
	completions, err := q.ListLessonCompletions(ctx, learner.uuid())
	if err != nil {
		return fmt.Errorf("list completions: %w", err)
	}
	for _, c := range completions {
		if _, err := awardLessonXP(ctx, q, learner, c.LessonID, c.CompletedAt); err != nil {
			return err
		}
	}
	rows, err := tx.QueryContext(ctx, `SELECT id, quiz_id, correct, total, submitted_at FROM quiz_attempt WHERE learner_id = $1 ORDER BY id`, learner.uuid())
	if err != nil {
		return fmt.Errorf("list attempts: %w", err)
	}
	type attempt struct {
		id, correct, total int64
		quizID             string
		at                 time.Time
	}
	var attempts []attempt
	for rows.Next() {
		var a attempt
		if err := rows.Scan(&a.id, &a.quizID, &a.correct, &a.total, &a.at); err != nil {
			rows.Close()
			return fmt.Errorf("list attempts: %w", err)
		}
		attempts = append(attempts, a)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, a := range attempts {
		if a.total <= 0 {
			continue
		}
		if _, err := awardQuizXP(ctx, q, learner, a.quizID, a.id, scorePercent(int(a.correct), int(a.total)), a.at); err != nil {
			return err
		}
	}
	return nil
}
