-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- Per-item "hide from generated CVs" flag for education / certification
-- entries and custom section entries (see 000011 for jobs, role highlights
-- and accomplishments). Hidden items stay in the profile and in the
-- on-demand CV preview, but are excluded from CV generation.
ALTER TABLE education
    ADD COLUMN is_visible BOOLEAN NOT NULL DEFAULT true;

ALTER TABLE custom_section_entries
    ADD COLUMN is_visible BOOLEAN NOT NULL DEFAULT true;
