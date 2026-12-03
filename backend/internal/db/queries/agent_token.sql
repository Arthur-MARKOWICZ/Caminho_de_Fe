-- name: InsertAgentToken :one
INSERT INTO agent_token (owner_id, name, token_hash, token_prefix, scope, created_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, owner_id, name, token_hash, token_prefix, scope, created_at, expires_at, last_used_at, revoked_at;

-- name: ListAgentTokens :many
SELECT id, owner_id, name, token_hash, token_prefix, scope, created_at, expires_at, last_used_at, revoked_at
FROM agent_token
WHERE owner_id = $1
ORDER BY created_at DESC, id;

-- name: RenameAgentToken :one
UPDATE agent_token SET name = $3
WHERE id = $1 AND owner_id = $2
RETURNING id, owner_id, name, token_hash, token_prefix, scope, created_at, expires_at, last_used_at, revoked_at;

-- name: RevokeAgentToken :one
UPDATE agent_token SET revoked_at = COALESCE(revoked_at, $3)
WHERE id = $1 AND owner_id = $2
RETURNING id, owner_id, name, token_hash, token_prefix, scope, created_at, expires_at, last_used_at, revoked_at;

-- name: AuthenticateAgentToken :one
-- Uma ida ao banco: valida (não revogado, não vencido), devolve dono e escopo e
-- atualiza last_used_at no máximo uma vez por minuto.
UPDATE agent_token
SET last_used_at = CASE WHEN last_used_at IS NULL OR last_used_at < sqlc.arg('now')::timestamptz - interval '1 minute' THEN sqlc.arg('now')::timestamptz ELSE last_used_at END
WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > sqlc.arg('now')::timestamptz
RETURNING id, owner_id, name, token_hash, token_prefix, scope, created_at, expires_at, last_used_at, revoked_at;
