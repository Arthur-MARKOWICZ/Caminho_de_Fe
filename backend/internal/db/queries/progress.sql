-- name: InsertLessonCompletion :exec
INSERT OR IGNORE INTO lesson_completion (lesson_id, completed_at)
VALUES (?, ?);

-- name: ListLessonCompletions :many
SELECT lesson_id, completed_at
FROM lesson_completion;

-- name: GetLessonCompletion :one
SELECT lesson_id, completed_at
FROM lesson_completion
WHERE lesson_id = ?;

-- name: UpsertLastActivity :exec
INSERT INTO last_activity (id, trail_id, course_id, module_id, lesson_id, updated_at)
VALUES (1, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
    trail_id = excluded.trail_id,
    course_id = excluded.course_id,
    module_id = excluded.module_id,
    lesson_id = excluded.lesson_id,
    updated_at = excluded.updated_at;

-- name: GetLastActivity :one
SELECT trail_id, course_id, module_id, lesson_id, updated_at
FROM last_activity
WHERE id = 1;
