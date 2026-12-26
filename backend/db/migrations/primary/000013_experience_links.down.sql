-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

DROP TABLE IF EXISTS experience_link_keys;
DROP TABLE IF EXISTS experience_snapshots;
ALTER TABLE users DROP COLUMN IF EXISTS experience_link_enabled;
