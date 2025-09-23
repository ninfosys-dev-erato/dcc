-- name: GetNotices :many
SELECT * FROM notices 
WHERE (NULLIF($1, '') IS NULL OR category = $1) 
  AND (NULLIF($2, '') IS NULL OR priority = $2)
  AND (NULLIF($3, '') IS NULL OR is_active = $3::boolean)
  AND (NULLIF($4, '') IS NULL OR published_by = $4)
ORDER BY published_at DESC
LIMIT $5 OFFSET $6;

-- name: GetNotice :one
SELECT * FROM notices WHERE id = $1;

-- name: GetActiveNotices :many
SELECT * FROM notices WHERE is_active = true ORDER BY priority DESC, published_at DESC;

-- name: GetNoticesByCategory :many
SELECT * FROM notices WHERE category = $1 ORDER BY published_at DESC;

-- name: GetUrgentNotices :many
SELECT * FROM notices WHERE is_active = true AND priority IN ('HIGH', 'CRITICAL') ORDER BY priority DESC, published_at DESC;

-- name: CreateNotice :one
INSERT INTO notices (title, content, category, priority, published_by, attachments)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateNotice :one
UPDATE notices 
SET title = COALESCE(NULLIF($2, ''), title),
    content = COALESCE(NULLIF($3, ''), content), 
    category = COALESCE(NULLIF($4, ''), category),
    priority = COALESCE(NULLIF($5, ''), priority),
    is_active = CASE WHEN $6::text = '' THEN is_active ELSE $6::boolean END,
    attachments = CASE WHEN array_length($7::text[], 1) IS NULL THEN attachments ELSE $7::text[] END,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteNotice :exec
DELETE FROM notices WHERE id = $1;

-- name: ToggleNoticeStatus :one
UPDATE notices 
SET is_active = NOT is_active,
    updated_at = NOW()
WHERE id = $1
RETURNING *;