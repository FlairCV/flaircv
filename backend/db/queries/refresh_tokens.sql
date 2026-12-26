-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (
    user_id,
    token_hash,
    expires_at
) VALUES (
    $1, $2, $3
)
RETURNING id, user_id, token_hash, expires_at, revoked_at, created_at;

-- name: GetRefreshTokenByHash :one
SELECT id, user_id, token_hash, expires_at, revoked_at, created_at
FROM refresh_tokens
WHERE token_hash = $1
  AND revoked_at IS NULL
LIMIT 1;

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens
SET revoked_at = now()
WHERE id = $1;

-- name: RevokeAllUserRefreshTokens :exec
UPDATE refresh_tokens
SET revoked_at = now()
WHERE user_id = $1
  AND revoked_at IS NULL;

-- name: DeleteStaleRefreshTokens :execrows
-- Purges tokens that can no longer authenticate anyone: long expired, or
-- revoked well past any plausible forensic window. Keeps the table from
-- growing unbounded (every 15-minute rotation inserts a row).
DELETE FROM refresh_tokens
WHERE expires_at < now() - sqlc.arg(retention)::interval
   OR (revoked_at IS NOT NULL AND revoked_at < now() - sqlc.arg(retention)::interval);
