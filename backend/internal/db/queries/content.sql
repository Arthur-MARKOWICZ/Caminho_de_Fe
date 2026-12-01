-- name: CountContentItems :one
SELECT count(*)::bigint AS total FROM content_item;

-- name: LockContentItems :exec
LOCK TABLE content_item IN EXCLUSIVE MODE;

-- name: InsertContentItem :exec
INSERT INTO content_item (path, published_version_id, created_at)
VALUES ($1, NULL, $2);

-- name: InsertContentVersion :one
-- O estado nasce 'superseded' (padrão da coluna); quem publica marca 'published'.
INSERT INTO content_version (path, body, origin, created_at)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: PublishContentVersion :exec
UPDATE content_item SET published_version_id = $2 WHERE path = $1;

-- name: UnpublishContentItem :exec
UPDATE content_item SET published_version_id = NULL WHERE path = $1;

-- name: ListPublishedContent :many
SELECT i.path, v.body
FROM content_item i
JOIN content_version v ON v.id = i.published_version_id
ORDER BY i.path;

-- name: ListContentItemsWithLatest :many
-- Estado de cada item para o replace: a versão publicada (se houver) e a
-- versão mais recente já decidida (publicada ou substituída; rascunhos e
-- itens em revisão não contam), com os respectivos textos.
SELECT i.path,
       i.published_version_id,
       pv.body AS published_body,
       COALESCE(lv.id, 0)::bigint AS latest_version_id,
       COALESCE(lv.body, '')::text AS latest_body,
       (lv.id IS NOT NULL)::boolean AS has_latest
FROM content_item i
LEFT JOIN content_version pv ON pv.id = i.published_version_id
LEFT JOIN LATERAL (
    SELECT v.id, v.body
    FROM content_version v
    WHERE v.path = i.path AND v.state IN ('published', 'superseded')
    ORDER BY v.id DESC
    LIMIT 1
) lv ON true
ORDER BY i.path;

-- name: ListContentVersions :many
SELECT id, body, origin, created_at
FROM content_version
WHERE path = $1
ORDER BY id;
