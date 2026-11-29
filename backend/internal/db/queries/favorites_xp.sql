-- name: InsertLessonXP :execrows
INSERT INTO xp_event (learner_id, kind, source_id, attempt_id, xp, created_at)
VALUES ($1, 'lesson', $2, NULL, 30, $3)
ON CONFLICT DO NOTHING;

-- name: SumQuizXP :one
SELECT COALESCE(SUM(xp), 0)::bigint AS total
FROM xp_event
WHERE learner_id = $1 AND kind = 'quiz' AND source_id = $2;

-- name: InsertQuizXP :exec
INSERT INTO xp_event (learner_id, kind, source_id, attempt_id, xp, created_at)
VALUES ($1, 'quiz', $2, $3, $4, $5);

-- name: SumXP :one
SELECT COALESCE(SUM(xp), 0)::bigint AS total
FROM xp_event
WHERE learner_id = $1;

-- name: InsertFavorite :exec
INSERT INTO favorite (learner_id, kind, item_id, added_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT DO NOTHING;

-- name: DeleteFavorite :exec
DELETE FROM favorite
WHERE learner_id = $1 AND kind = $2 AND item_id = $3;

-- name: ListFavorites :many
SELECT kind, item_id, added_at
FROM favorite
WHERE learner_id = $1
ORDER BY added_at DESC, kind, item_id;
