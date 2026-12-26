-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: CreateUser :one
INSERT INTO users (
    email,
    email_canonical,
    password_hash,
    credit_balance
) VALUES (
    $1, $2, $3, $4
)
RETURNING id, email, password_hash, oauth_provider, oauth_id, ai_provider,
          credit_balance, is_active, storage_provider, email_verified, created_at, updated_at;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, oauth_provider, oauth_id, ai_provider,
       credit_balance, is_active, storage_provider, email_verified, created_at, updated_at
FROM users
WHERE email = $1
LIMIT 1;

-- name: GetUserByID :one
SELECT id, email, password_hash, oauth_provider, oauth_id, ai_provider,
       credit_balance, is_active, storage_provider, email_verified, created_at, updated_at
FROM users
WHERE id = $1
LIMIT 1;

-- name: UpdateUserCreditBalance :exec
UPDATE users
SET credit_balance = $2, updated_at = now()
WHERE id = $1;

-- name: GetUserStorageSettings :one
SELECT storage_provider, storage_token
FROM users
WHERE id = $1;

-- name: UpdateUserStorageProvider :exec
UPDATE users
SET storage_provider = $2, storage_token = $3, updated_at = now()
WHERE id = $1;

-- name: ClearUserStorageProvider :exec
UPDATE users
SET storage_provider = 'platform', storage_token = NULL, updated_at = now()
WHERE id = $1;

-- name: IsEmailVerified :one
SELECT email_verified
FROM users
WHERE id = $1;

-- name: UpdateLastLoginAt :exec
UPDATE users
SET last_login_at = now()
WHERE id = $1;

-- name: MarkEmailVerified :exec
UPDATE users
SET email_verified = true, updated_at = now()
WHERE id = $1;
