-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: GetAIProviderSettings :one
SELECT ai_provider, ai_api_key, ai_key_id, ai_endpoint_url, ai_model, ai_max_tokens
FROM users
WHERE id = $1;

-- name: UpdateAIProviderSettings :exec
UPDATE users
SET ai_provider = $2, ai_api_key = $3, ai_key_id = $4, ai_endpoint_url = $5, ai_model = $6, ai_max_tokens = $7, updated_at = now()
WHERE id = $1;

-- name: CountUsersWithOwnAIKey :one
SELECT COUNT(*)
FROM users
WHERE ai_provider <> 'platform';
