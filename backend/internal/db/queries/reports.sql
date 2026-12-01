-- name: InsertContentReport :exec
INSERT INTO content_report (kind, item_id, problem, body, contact_email, learner_id, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: ListContentReports :many
SELECT id, kind, item_id, problem, body, contact_email, learner_id, created_at
FROM content_report
ORDER BY id DESC;
