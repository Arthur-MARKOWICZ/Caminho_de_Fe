-- name: InsertLessonXP :execrows
INSERT OR IGNORE INTO xp_event (kind, source_id, attempt_id, xp, created_at)
VALUES ('lesson', ?, NULL, 30, ?);

-- name: SumQuizXP :one
SELECT CAST(COALESCE(SUM(xp), 0) AS INTEGER) AS total
FROM xp_event
WHERE kind = 'quiz' AND source_id = ?;

-- name: InsertQuizXP :exec
INSERT INTO xp_event (kind, source_id, attempt_id, xp, created_at)
VALUES ('quiz', ?, ?, ?, ?);

-- name: SumXP :one
SELECT CAST(COALESCE(SUM(xp), 0) AS INTEGER) AS total
FROM xp_event;

-- name: InsertFavorite :exec
INSERT OR IGNORE INTO favorite (kind, item_id, added_at)
VALUES (?, ?, ?);

-- name: DeleteFavorite :exec
DELETE FROM favorite
WHERE kind = ? AND item_id = ?;

-- name: ListFavorites :many
SELECT kind, item_id, added_at
FROM favorite
ORDER BY added_at DESC, kind, item_id;
