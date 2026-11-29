-- name: InsertLessonCompletion :exec
INSERT INTO lesson_completion (learner_id, lesson_id, completed_at)
VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING;

-- name: ListLessonCompletions :many
SELECT lesson_id, completed_at
FROM lesson_completion
WHERE learner_id = $1;

-- name: GetLessonCompletion :one
SELECT lesson_id, completed_at
FROM lesson_completion
WHERE learner_id = $1 AND lesson_id = $2;

-- name: UpsertLastActivity :exec
INSERT INTO last_activity (learner_id, trail_id, course_id, module_id, lesson_id, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (learner_id) DO UPDATE SET
    trail_id = EXCLUDED.trail_id,
    course_id = EXCLUDED.course_id,
    module_id = EXCLUDED.module_id,
    lesson_id = EXCLUDED.lesson_id,
    updated_at = EXCLUDED.updated_at;

-- name: GetLastActivity :one
SELECT trail_id, course_id, module_id, lesson_id, updated_at
FROM last_activity
WHERE learner_id = $1;
