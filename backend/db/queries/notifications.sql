-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: GetNotificationState :one
-- Returns the fields needed to compute setup hints for a user.
SELECT encrypted_name, encrypted_phone, encrypted_address,
       linkedin_url, github_url, portfolio_url,
       storage_provider, dismissed_hints
FROM users
WHERE id = $1;

-- name: DismissHint :exec
-- Adds a hint ID to the user's dismissed_hints array (idempotent).
UPDATE users
SET dismissed_hints = dismissed_hints || to_jsonb($2::text),
    updated_at = now()
WHERE id = $1
  AND NOT dismissed_hints @> to_jsonb($2::text);

-- name: GetNotificationPreferences :one
-- Returns the user's email notification preferences.
SELECT notification_preferences
FROM users
WHERE id = $1;

-- name: UpdateNotificationPreferences :exec
-- Replaces the user's email notification preferences.
UPDATE users
SET notification_preferences = $2,
    updated_at = now()
WHERE id = $1;
