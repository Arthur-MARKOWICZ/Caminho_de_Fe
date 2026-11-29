-- name: InsertQuizAttempt :one
INSERT INTO quiz_attempt (learner_id, quiz_id, lesson_id, correct, total, pass, passed, submitted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id;

-- name: InsertQuizAttemptAnswer :exec
INSERT INTO quiz_attempt_answer (attempt_id, question_id, chosen_option_id, correct_option_id, is_correct)
VALUES ($1, $2, $3, $4, $5);

-- name: ListQuizAttempts :many
SELECT id, quiz_id, lesson_id, correct, total, pass, passed, submitted_at
FROM quiz_attempt
WHERE learner_id = $1 AND quiz_id = $2
ORDER BY id DESC;

-- name: ListQuizAttemptAnswers :many
SELECT a.attempt_id, a.question_id, a.chosen_option_id, a.correct_option_id, a.is_correct
FROM quiz_attempt_answer a
JOIN quiz_attempt t ON t.id = a.attempt_id
WHERE t.learner_id = $1 AND t.quiz_id = $2
ORDER BY a.attempt_id DESC, a.question_id;

-- name: ListQuizAttemptScores :many
SELECT id, quiz_id, correct, total, passed
FROM quiz_attempt
WHERE learner_id = $1
ORDER BY id;
