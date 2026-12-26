-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: GetCVTemplateByID :one
SELECT id, name, description, thumbnail_url, html_template, is_active, sort_order, owner_type, user_id, created_at, updated_at
FROM cv_templates
WHERE id = $1;

-- name: ListCVTemplatesForUser :many
-- Returns all templates visible to a user (metadata only, no thumbnail or html body).
--   - All 'default' templates (always visible)
--   - All 'platform' templates (always visible)
--   - 'user' templates owned by this user
SELECT id, name, description,
       is_active, sort_order, owner_type, user_id, created_at, updated_at
FROM cv_templates
WHERE is_active = true
  AND (
    owner_type IN ('default', 'platform')
    OR (owner_type = 'user' AND user_id = $1)
  )
ORDER BY
  CASE owner_type WHEN 'default' THEN 0 WHEN 'platform' THEN 1 WHEN 'user' THEN 2 END,
  sort_order, name;

-- name: CreateUserCVTemplate :one
-- Creates a user-owned CV template (imported via JSON).
INSERT INTO cv_templates (id, name, description, html_template, is_active, sort_order, owner_type, user_id, created_at, updated_at)
VALUES ($1, $2, $3, $4, true, 0, 'user', $5, NOW(), NOW())
RETURNING id, name, description, thumbnail_url, html_template, is_active, sort_order, owner_type, user_id, created_at, updated_at;

-- name: DeleteUserCVTemplate :execrows
-- Deletes a user-owned CV template. Only the owning user can delete.
DELETE FROM cv_templates
WHERE id = $1 AND owner_type = 'user' AND user_id = $2;

-- name: GetUserCVTemplateByID :one
-- Gets a user-owned CV template with full html_template body (for export).
SELECT id, name, description, thumbnail_url, html_template, is_active, sort_order, owner_type, user_id, created_at, updated_at
FROM cv_templates
WHERE id = $1 AND owner_type = 'user' AND user_id = $2;

-- name: CreatePlatformCVTemplate :one
-- Creates a platform-managed CV template (admin only).
INSERT INTO cv_templates (id, name, description, html_template, is_active, sort_order, owner_type, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, 'platform', NOW(), NOW())
RETURNING id, name, description, thumbnail_url, html_template, is_active, sort_order, owner_type, user_id, created_at, updated_at;

-- name: UpdatePlatformCVTemplate :one
-- Updates a default or platform CV template (admin only).
UPDATE cv_templates
SET name = $2, description = $3, html_template = $4, is_active = $5, sort_order = $6, updated_at = NOW()
WHERE id = $1 AND owner_type IN ('default', 'platform')
RETURNING id, name, description, thumbnail_url, html_template, is_active, sort_order, owner_type, user_id, created_at, updated_at;

-- name: DeletePlatformCVTemplate :execrows
-- Deletes a default or platform CV template (admin only).
DELETE FROM cv_templates
WHERE id = $1 AND owner_type IN ('default', 'platform');

-- name: ListPlatformCVTemplates :many
-- Returns all default and platform CV templates (admin view, includes html_template).
SELECT id, name, description, thumbnail_url, html_template, is_active, sort_order, owner_type, user_id, created_at, updated_at
FROM cv_templates
WHERE owner_type IN ('default', 'platform')
ORDER BY
  CASE owner_type WHEN 'default' THEN 0 WHEN 'platform' THEN 1 END,
  sort_order, name;

-- name: ListAllCVTemplates :many
-- Returns all CV templates (admin view for listing everything).
SELECT id, name, description, thumbnail_url, html_template, is_active, sort_order, owner_type, user_id, created_at, updated_at
FROM cv_templates
ORDER BY
  CASE owner_type WHEN 'default' THEN 0 WHEN 'platform' THEN 1 WHEN 'user' THEN 2 END,
  sort_order, name;

-- name: GetCVTemplateThumbnailForUser :one
-- Returns just the thumbnail_url for a template visible to the user.
-- Used by GET /api/v1/templates/{id}/thumbnail (lazy-loaded per card).
SELECT thumbnail_url
FROM cv_templates
WHERE id = $1
  AND is_active = true
  AND (
    owner_type IN ('default', 'platform')
    OR (owner_type = 'user' AND user_id = $2)
  );

-- name: GetCVTemplatePreviewForUser :one
-- Returns name, description, and html_template for a template visible to the user.
-- Used by GET /api/v1/templates/{id}/preview (backend renders with dummy data).
SELECT name, description, html_template
FROM cv_templates
WHERE id = $1
  AND is_active = true
  AND (
    owner_type IN ('default', 'platform')
    OR (owner_type = 'user' AND user_id = $2)
  );

-- name: UpdateCVTemplateThumbnail :exec
-- Updates the thumbnail_url for a CV template (used by thumbnail generator).
UPDATE cv_templates
SET thumbnail_url = $2, updated_at = NOW()
WHERE id = $1;

-- name: DeleteUserCVTemplates :exec
-- Deletes all CV templates owned by a user (for account deletion).
DELETE FROM cv_templates
WHERE owner_type = 'user' AND user_id = $1;
