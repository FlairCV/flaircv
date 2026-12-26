-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: ListCustomSectionsByUserID :many
SELECT id, user_id, title, sort_order, is_visible, created_at, updated_at
FROM custom_sections
WHERE user_id = $1
ORDER BY sort_order ASC, created_at ASC;

-- name: ListVisibleCustomSectionsByUserID :many
SELECT id, user_id, title, sort_order, is_visible, created_at, updated_at
FROM custom_sections
WHERE user_id = $1 AND is_visible = true
ORDER BY sort_order ASC, created_at ASC;

-- name: GetCustomSectionByID :one
SELECT id, user_id, title, sort_order, is_visible, created_at, updated_at
FROM custom_sections
WHERE id = $1 AND user_id = $2
LIMIT 1;

-- name: CreateCustomSection :one
INSERT INTO custom_sections (user_id, title, sort_order, is_visible)
VALUES ($1, $2, $3, $4)
RETURNING id, user_id, title, sort_order, is_visible, created_at, updated_at;

-- name: UpdateCustomSection :one
UPDATE custom_sections
SET title = $3,
    is_visible = $4,
    updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, title, sort_order, is_visible, created_at, updated_at;

-- name: DeleteCustomSection :execrows
DELETE FROM custom_sections
WHERE id = $1 AND user_id = $2;

-- name: BulkDeleteCustomSections :execrows
DELETE FROM custom_sections
WHERE id = ANY(@ids::uuid[]) AND user_id = @user_id;

-- name: GetCustomSectionByTitle :one
SELECT id, user_id, title, sort_order, is_visible, created_at, updated_at
FROM custom_sections
WHERE user_id = $1 AND LOWER(title) = LOWER($2)
LIMIT 1;

-- name: GetMaxCustomSectionSortOrder :one
SELECT COALESCE(MAX(sort_order), -1)::int AS max_sort_order
FROM custom_sections
WHERE user_id = $1;
