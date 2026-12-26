-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later
--
-- Read-only sync status used by shared vault/status endpoints in all
-- editions. Sync lifecycle write queries live in storage_sync.sql
-- (enterprise).

-- name: GetSyncStatus :one
-- Returns the sync lifecycle state for a user.
SELECT data_dirty_at, last_synced_at, last_active_at,
       data_hydrated, storage_provider, needs_storage_reconnect,
       vault_passphrase_hash IS NOT NULL AS has_vault_passphrase,
       password_hash IS NOT NULL AND password_hash != '' AS has_password
FROM users
WHERE id = @user_id;
