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
