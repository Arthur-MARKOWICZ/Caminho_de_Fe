-- name: CreateLearner :one
INSERT INTO learner (email, password_hash)
VALUES ($1, $2)
RETURNING id, email, password_hash, role, created_at, email_verified_at;

-- name: GetLearnerByID :one
SELECT id, email, password_hash, role, created_at, email_verified_at
FROM learner
WHERE id = $1;

-- name: GetLearnerByEmail :one
SELECT id, email, password_hash, role, created_at, email_verified_at
FROM learner
WHERE email = $1;

-- name: InsertSession :exec
INSERT INTO session (token_hash, learner_id, created_at, last_seen_at, expires_at, user_agent)
VALUES ($1, $2, $3, $3, $4, $5);

-- name: GetSession :one
SELECT token_hash, learner_id, created_at, last_seen_at, expires_at, user_agent
FROM session
WHERE token_hash = $1;

-- name: RenewSession :exec
UPDATE session
SET last_seen_at = $2, expires_at = $3
WHERE token_hash = $1;

-- name: DeleteSession :exec
DELETE FROM session
WHERE token_hash = $1;

-- name: DeleteLearnerSessions :exec
DELETE FROM session
WHERE learner_id = $1;

-- name: DeleteExpiredSessions :execrows
DELETE FROM session
WHERE expires_at <= $1;

-- name: ListAccounts :many
-- Listagem administrativa: só identidade, papel e datas; nada de progresso.
SELECT l.id, l.email, l.role, l.created_at,
       CASE WHEN s.last_seen_at IS NULL THEN NULL ELSE s.last_seen_at END AS last_seen_at
FROM learner l
LEFT JOIN LATERAL (
    SELECT last_seen_at FROM session
    WHERE learner_id = l.id
    ORDER BY last_seen_at DESC
    LIMIT 1
) s ON true
WHERE (sqlc.narg('q')::text IS NULL OR position(lower(sqlc.narg('q')::text) in l.email) > 0)
ORDER BY l.created_at DESC, l.id
LIMIT $1 OFFSET $2;

-- name: CountAccounts :one
SELECT count(*)::bigint AS total
FROM learner l
WHERE (sqlc.narg('q')::text IS NULL OR position(lower(sqlc.narg('q')::text) in l.email) > 0);

-- name: DeleteLearner :execrows
DELETE FROM learner
WHERE id = $1;
