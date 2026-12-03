-- name: InsertContentReport :exec
INSERT INTO content_report (kind, item_id, problem, body, contact_email, learner_id, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: ListContentReports :many
SELECT id, kind, item_id, problem, body, contact_email, learner_id, created_at, state, note
FROM content_report
WHERE (sqlc.narg('state')::text IS NULL OR state = sqlc.narg('state'))
  AND (sqlc.narg('kind')::text IS NULL OR kind = sqlc.narg('kind'))
ORDER BY id DESC
LIMIT $1 OFFSET $2;

-- name: CountContentReports :one
SELECT count(*)::bigint AS total
FROM content_report
WHERE (sqlc.narg('state')::text IS NULL OR state = sqlc.narg('state'))
  AND (sqlc.narg('kind')::text IS NULL OR kind = sqlc.narg('kind'));

-- name: SetContentReportState :one
UPDATE content_report
SET state = $2, note = $3, state_changed_at = now(), state_changed_by = $4
WHERE id = $1
RETURNING id, kind, item_id, problem, body, contact_email, learner_id, created_at, state, note;
