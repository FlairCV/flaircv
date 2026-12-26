-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later
--
-- Platform AI settings used by shared services in all editions
-- (AI provider resolution, banned-words filtering during CV generation).
-- Admin write queries live in platform_ai_settings.sql (enterprise).

-- name: GetPlatformAISettings :one
SELECT ai_provider, ai_api_key, ai_key_id, ai_endpoint_url, default_model, max_tokens, updated_at, updated_by
FROM platform_ai_settings
WHERE id = '00000000-0000-0000-0000-000000000001'::uuid;

-- name: GetGlobalBannedWords :one
SELECT banned_words
FROM platform_ai_settings
WHERE id = '00000000-0000-0000-0000-000000000001'::uuid;

-- name: UpdateGlobalBannedWords :exec
UPDATE platform_ai_settings
SET banned_words = $1, updated_at = now()
WHERE id = '00000000-0000-0000-0000-000000000001'::uuid;
