-- name: InsertAdminAudit :exec
INSERT INTO admin_audit (actor_id, channel, action, target_type, target_id, summary)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: ListAdminAudit :many
SELECT id, actor_id, channel, action, target_type, target_id, summary, created_at
FROM admin_audit
WHERE (sqlc.narg('action')::text IS NULL OR action = sqlc.narg('action'))
  AND (sqlc.narg('actor_id')::uuid IS NULL OR actor_id = sqlc.narg('actor_id'))
ORDER BY id DESC
LIMIT $1 OFFSET $2;

-- name: CountAdminAudit :one
SELECT count(*)::bigint AS total
FROM admin_audit
WHERE (sqlc.narg('action')::text IS NULL OR action = sqlc.narg('action'))
  AND (sqlc.narg('actor_id')::uuid IS NULL OR actor_id = sqlc.narg('actor_id'));
