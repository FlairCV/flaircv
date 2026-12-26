-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: ListExperienceDetailsByExperienceID :many
SELECT id, experience_id, user_id, content, sort_order, created_at, updated_at, is_visible
FROM experience_details
WHERE experience_id = $1 AND user_id = $2
ORDER BY sort_order ASC, created_at ASC;

-- name: ListAllExperienceDetailsByUserID :many
SELECT id, experience_id, user_id, content, sort_order, created_at, updated_at, is_visible
FROM experience_details
WHERE user_id = $1
ORDER BY experience_id, sort_order ASC;

-- name: GetExperienceDetailByID :one
SELECT id, experience_id, user_id, content, sort_order, created_at, updated_at, is_visible
FROM experience_details
WHERE id = $1 AND user_id = $2
LIMIT 1;

-- name: CreateExperienceDetail :one
INSERT INTO experience_details (experience_id, user_id, content, sort_order)
VALUES ($1, $2, $3, $4)
RETURNING id, experience_id, user_id, content, sort_order, created_at, updated_at, is_visible;

-- name: UpdateExperienceDetail :one
UPDATE experience_details
SET content = $3,
    updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING id, experience_id, user_id, content, sort_order, created_at, updated_at, is_visible;

-- name: DeleteExperienceDetail :execrows
DELETE FROM experience_details
WHERE id = $1 AND user_id = $2;

-- name: DeleteExperienceDetailsByExperienceID :execrows
DELETE FROM experience_details
WHERE experience_id = $1 AND user_id = $2;

-- name: GetMaxExperienceDetailSortOrder :one
SELECT COALESCE(MAX(sort_order), -1)::int AS max_sort_order
FROM experience_details
WHERE experience_id = $1 AND user_id = $2;

-- name: UpdateExperienceDetailSortOrder :exec
UPDATE experience_details
SET sort_order = $3, updated_at = now()
WHERE id = $1 AND user_id = $2;

-- name: SetExperienceDetailVisibility :one
UPDATE experience_details
SET is_visible = $3, updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING id, experience_id, user_id, content, sort_order, created_at, updated_at, is_visible;
