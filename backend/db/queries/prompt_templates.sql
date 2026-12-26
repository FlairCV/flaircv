-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: ListPlatformTemplates :many
-- Returns platform templates (name, description, pipeline_step only — no prompt_body).
SELECT id, pipeline_step, name, description, model_hint, version, is_active, created_at, updated_at
FROM ai_prompt_templates
WHERE owner_type = 'platform'
ORDER BY pipeline_step, version DESC;

-- name: ListUserTemplates :many
-- Returns all templates owned by a user (includes prompt_body).
SELECT id, pipeline_step, name, description, prompt_body, model_hint, version, is_active, created_at, updated_at
FROM ai_prompt_templates
WHERE owner_type = 'user' AND owner_id = $1
ORDER BY pipeline_step, version DESC;

-- name: GetActiveTemplateForStep :one
-- Resolves the active template for a pipeline step: user custom first, then platform.
SELECT id, owner_type, owner_id, pipeline_step, name, description, prompt_body, model_hint, version, is_active, created_at, updated_at
FROM ai_prompt_templates
WHERE pipeline_step = $1
  AND is_active = true
  AND (
    (owner_type = 'user' AND owner_id = $2)
    OR owner_type = 'platform'
  )
ORDER BY
  CASE owner_type WHEN 'user' THEN 0 ELSE 1 END
LIMIT 1;

-- name: GetUserTemplateByID :one
SELECT id, owner_type, owner_id, pipeline_step, name, description, prompt_body, model_hint, version, is_active, created_at, updated_at
FROM ai_prompt_templates
WHERE id = $1 AND owner_type = 'user' AND owner_id = $2;

-- name: CreateUserTemplate :one
INSERT INTO ai_prompt_templates (
    owner_type, owner_id, pipeline_step, name, description, prompt_body, model_hint, version, is_active
) VALUES (
    'user', $1, $2, $3, $4, $5, $6, 1, false
)
RETURNING id, owner_type, owner_id, pipeline_step, name, description, prompt_body, model_hint, version, is_active, created_at, updated_at;

-- name: UpdateUserTemplate :one
UPDATE ai_prompt_templates
SET name = $3, description = $4, prompt_body = $5, model_hint = $6, version = version + 1, updated_at = now()
WHERE id = $1 AND owner_type = 'user' AND owner_id = $2
RETURNING id, owner_type, owner_id, pipeline_step, name, description, prompt_body, model_hint, version, is_active, created_at, updated_at;

-- name: DeleteUserTemplate :execrows
DELETE FROM ai_prompt_templates
WHERE id = $1 AND owner_type = 'user' AND owner_id = $2;

-- name: DeactivateUserTemplatesForStep :exec
-- Deactivates all user templates for a given pipeline step.
UPDATE ai_prompt_templates
SET is_active = false, updated_at = now()
WHERE owner_type = 'user' AND owner_id = $1 AND pipeline_step = $2;

-- name: ActivateTemplate :exec
-- Activates a specific template (after deactivating others for the same step).
UPDATE ai_prompt_templates
SET is_active = true, updated_at = now()
WHERE id = $1;

-- name: GetActiveTemplatesForUser :many
-- Returns the active template per pipeline step for a user (user first, then platform).
-- This uses DISTINCT ON to get one per step, preferring user templates.
SELECT DISTINCT ON (pipeline_step)
    id, owner_type, owner_id, pipeline_step, name, description, model_hint, version, is_active, created_at, updated_at
FROM ai_prompt_templates
WHERE is_active = true
  AND (
    (owner_type = 'user' AND owner_id = $1)
    OR owner_type = 'platform'
  )
ORDER BY pipeline_step, CASE owner_type WHEN 'user' THEN 0 ELSE 1 END;
