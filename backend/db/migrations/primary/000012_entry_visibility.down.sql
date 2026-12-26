-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

ALTER TABLE custom_section_entries DROP COLUMN IF EXISTS is_visible;
ALTER TABLE education DROP COLUMN IF EXISTS is_visible;
