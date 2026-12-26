-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

DROP TABLE IF EXISTS experience_link_applications;

ALTER TABLE experience_snapshots
    DROP COLUMN IF EXISTS last_visited_at,
    DROP COLUMN IF EXISTS visit_count;

CREATE UNIQUE INDEX IF NOT EXISTS uq_experience_snapshots_live_cv
    ON experience_snapshots(generated_cv_id) WHERE deleted_at IS NULL;
