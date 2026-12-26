-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later
--
-- Superadmin bootstrap queries used by startup seeding in all editions
-- (the self-hosted OSS edition seeds an initial admin because
-- self-registration is disabled). Admin login/lookup queries live in
-- superadmins.sql (enterprise).

-- name: CountSuperadmins :one
SELECT COUNT(*) FROM superadmins;

-- name: CreateSuperadmin :one
INSERT INTO superadmins (email, password_hash, name)
VALUES ($1, $2, $3)
RETURNING id, email, password_hash, name, is_active, created_at;
