-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_email_canonical_key;
ALTER TABLE users DROP COLUMN IF EXISTS email_canonical;
