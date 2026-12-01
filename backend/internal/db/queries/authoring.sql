-- Autoria de conteúdo (02f). Cada operação roda numa transação que antes
-- trava o item com LockContentItem.

-- name: InsertContentItemIfAbsent :execrows
INSERT INTO content_item (path, published_version_id, created_at)
VALUES ($1, NULL, $2)
ON CONFLICT (path) DO NOTHING;

-- name: LockContentItem :one
SELECT path, published_version_id, created_at
FROM content_item
WHERE path = $1
FOR UPDATE;

-- name: InsertAuthoredVersion :one
INSERT INTO content_version (path, body, origin, state, author_id, channel, base_version_id, note, created_at)
VALUES ($1, $2, 'api', 'draft', $3, $4, $5, $6, $7)
RETURNING id;

-- name: SetContentVersionState :exec
UPDATE content_version SET state = $2 WHERE id = $1;

-- name: ReturnContentVersion :exec
UPDATE content_version SET state = 'draft', note = $2 WHERE id = $1;

-- name: SupersedePublishedVersion :exec
UPDATE content_version SET state = 'superseded'
WHERE path = $1 AND state = 'published';

-- name: SupersedeOpenVersion :exec
UPDATE content_version SET state = 'superseded'
WHERE path = $1 AND state IN ('draft', 'in_review');

-- name: GetLatestContentVersion :one
SELECT id, path, body, origin, state, author_id, channel, base_version_id, note, created_at
FROM content_version
WHERE path = $1
ORDER BY id DESC
LIMIT 1;

-- name: GetOpenContentVersion :one
SELECT id, path, body, origin, state, author_id, channel, base_version_id, note, created_at
FROM content_version
WHERE path = $1 AND state IN ('draft', 'in_review');

-- name: GetContentVersion :one
SELECT id, path, body, origin, state, author_id, channel, base_version_id, note, created_at
FROM content_version
WHERE path = $1 AND id = $2;

-- name: ListContentVersionHistory :many
SELECT id, path, body, origin, state, author_id, channel, base_version_id, note, created_at
FROM content_version
WHERE path = $1
ORDER BY id DESC;

-- name: GetContentItem :one
SELECT path, published_version_id, created_at FROM content_item WHERE path = $1;

-- name: ListContentItemSummaries :many
-- Um item por linha, com a versão em andamento (rascunho ou em revisão), se houver.
SELECT i.path,
       i.published_version_id,
       i.created_at,
       o.id AS open_version_id,
       o.state AS open_state,
       o.author_id AS open_author_id,
       o.channel AS open_channel,
       o.created_at AS open_created_at
FROM content_item i
LEFT JOIN content_version o ON o.path = i.path AND o.state IN ('draft', 'in_review')
ORDER BY i.path;
