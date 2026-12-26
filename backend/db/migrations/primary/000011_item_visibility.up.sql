-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- Per-item "hide from generated CVs" flag. Hidden items stay in the profile
-- and in the on-demand CV preview, but are excluded from CV generation.
ALTER TABLE work_experiences
    ADD COLUMN is_visible BOOLEAN NOT NULL DEFAULT true;

ALTER TABLE experience_details
    ADD COLUMN is_visible BOOLEAN NOT NULL DEFAULT true;

ALTER TABLE accomplishments
    ADD COLUMN is_visible BOOLEAN NOT NULL DEFAULT true;
