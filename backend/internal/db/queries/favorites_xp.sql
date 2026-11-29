-- name: InsertLessonXP :execrows
INSERT INTO xp_event (kind, source_id, attempt_id, xp, created_at)
VALUES ('lesson', $1, NULL, 30, $2)
ON CONFLICT DO NOTHING;

-- name: SumQuizXP :one
SELECT COALESCE(SUM(xp), 0)::bigint AS total
FROM xp_event
WHERE kind = 'quiz' AND source_id = $1;

-- name: InsertQuizXP :exec
INSERT INTO xp_event (kind, source_id, attempt_id, xp, created_at)
VALUES ('quiz', $1, $2, $3, $4);

-- name: SumXP :one
SELECT COALESCE(SUM(xp), 0)::bigint AS total
FROM xp_event;

-- name: InsertFavorite :exec
INSERT INTO favorite (kind, item_id, added_at)
VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING;

-- name: DeleteFavorite :exec
DELETE FROM favorite
WHERE kind = $1 AND item_id = $2;

-- name: ListFavorites :many
SELECT kind, item_id, added_at
FROM favorite
ORDER BY added_at DESC, kind, item_id;
