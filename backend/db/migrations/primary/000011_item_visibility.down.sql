-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

ALTER TABLE accomplishments DROP COLUMN IF EXISTS is_visible;
ALTER TABLE experience_details DROP COLUMN IF EXISTS is_visible;
ALTER TABLE work_experiences DROP COLUMN IF EXISTS is_visible;
