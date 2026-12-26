-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: ListAccomplishmentsByUserID :many
SELECT id, user_id, experience_id, description, impact, category,
       tags, sort_order, created_at, updated_at, is_visible
FROM accomplishments
WHERE user_id = $1
ORDER BY sort_order ASC, created_at DESC;

-- name: ListAccomplishmentsByExperienceID :many
SELECT id, user_id, experience_id, description, impact, category,
       tags, sort_order, created_at, updated_at, is_visible
FROM accomplishments
WHERE user_id = $1 AND experience_id = $2
ORDER BY sort_order ASC, created_at DESC;

-- name: SearchAccomplishments :many
SELECT id, user_id, experience_id, description, impact, category,
       tags, sort_order, created_at, updated_at, is_visible
FROM accomplishments
WHERE user_id = $1
  AND (
    $2::text = '' OR description ILIKE '%' || $2::text || '%'
    OR impact ILIKE '%' || $2::text || '%'
  )
  AND ($3::text = '' OR category = $3::text)
ORDER BY sort_order ASC, created_at DESC;

-- name: GetAccomplishmentByID :one
SELECT id, user_id, experience_id, description, impact, category,
       tags, sort_order, created_at, updated_at, is_visible
FROM accomplishments
WHERE id = $1 AND user_id = $2
LIMIT 1;

-- name: CreateAccomplishment :one
INSERT INTO accomplishments (user_id, experience_id, description, impact,
                             category, tags, sort_order)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, user_id, experience_id, description, impact, category,
          tags, sort_order, created_at, updated_at, is_visible;

-- name: UpdateAccomplishment :one
UPDATE accomplishments
SET experience_id = $3,
    description = $4,
    impact = $5,
    category = $6,
    tags = $7,
    updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, experience_id, description, impact, category,
          tags, sort_order, created_at, updated_at, is_visible;

-- name: DeleteAccomplishment :execrows
DELETE FROM accomplishments
WHERE id = $1 AND user_id = $2;

-- name: BulkDeleteAccomplishments :execrows
DELETE FROM accomplishments
WHERE id = ANY(@ids::uuid[]) AND user_id = @user_id;

-- name: GetMaxAccomplishmentSortOrder :one
SELECT COALESCE(MAX(sort_order), -1)::int AS max_sort_order
FROM accomplishments
WHERE user_id = $1;

-- name: ListDistinctTagsByUserID :many
SELECT DISTINCT unnest(tags)::text AS tag
FROM accomplishments
WHERE user_id = $1 AND tags IS NOT NULL AND array_length(tags, 1) > 0
ORDER BY tag ASC;

-- name: SetAccomplishmentVisibility :one
UPDATE accomplishments
SET is_visible = $3, updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, experience_id, description, impact, category,
          tags, sort_order, created_at, updated_at, is_visible;
