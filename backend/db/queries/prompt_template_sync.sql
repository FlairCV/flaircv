-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later
--
-- Prompt template sync queries used by the shared TemplateSyncService,
-- which pulls templates from the public templates repository in all
-- editions. Admin CRUD queries live in platform.sql (enterprise).

-- name: PlatformCreatePromptTemplate :one
INSERT INTO ai_prompt_templates (
    owner_type, owner_id, pipeline_step, name, description, prompt_body, model_hint, version, is_active
) VALUES (
    'platform', NULL, $1, $2, $3, $4, $5, 1, false
)
RETURNING id, owner_type, pipeline_step, name, description, prompt_body, model_hint, version, is_active, created_at, updated_at;

-- name: PlatformUpdatePromptTemplate :one
UPDATE ai_prompt_templates
SET name = @name, description = @description, prompt_body = @prompt_body,
    model_hint = @model_hint, version = version + 1, updated_at = now()
WHERE id = @id AND owner_type = 'platform'
RETURNING id, owner_type, pipeline_step, name, description, prompt_body, model_hint, version, is_active, created_at, updated_at;

-- name: PlatformDeactivateTemplatesForStep :exec
-- Deactivates all platform templates for a given pipeline step.
UPDATE ai_prompt_templates
SET is_active = false, updated_at = now()
WHERE owner_type = 'platform' AND pipeline_step = $1;

-- name: PlatformActivatePromptTemplate :exec
UPDATE ai_prompt_templates
SET is_active = true, updated_at = now()
WHERE id = $1 AND owner_type = 'platform';

-- name: PlatformGetPromptTemplateByStep :one
-- Returns the active platform template for a given pipeline step (for git sync matching).
SELECT id, owner_type, pipeline_step, name, description, prompt_body, model_hint, version, is_active, created_at, updated_at
FROM ai_prompt_templates
WHERE owner_type = 'platform' AND pipeline_step = $1 AND is_active = true
LIMIT 1;

-- ===================== PROMPT TEMPLATE VERSIONS =====================
