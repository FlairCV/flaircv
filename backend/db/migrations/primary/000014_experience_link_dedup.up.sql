-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- ============================================================================
-- FULL EXPERIENCE LINKS: per-application setting, reuse, visit statistics
-- ============================================================================

-- A snapshot is now shared by every CV of the application whose work history
-- is unchanged since it was published, so it no longer belongs to one CV.
-- generated_cv_id stays as the CV it was first published for.
DROP INDEX IF EXISTS uq_experience_snapshots_live_cv;

-- Successful public page loads. No IP or user agent is stored.
ALTER TABLE experience_snapshots
    ADD COLUMN visit_count     INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN last_visited_at TIMESTAMPTZ;

-- Per-application on/off, overriding users.experience_link_enabled. A row
-- exists only once the user has chosen for that application.
--
-- Persistent like experience_snapshots: outside the purge / sync / export
-- cycle, and with NO foreign key to job_applications, whose rows the purge
-- worker deletes after 24h of inactivity. Rows are deleted explicitly with
-- the application and with the account.
CREATE TABLE experience_link_applications (
    user_id            UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    job_application_id UUID NOT NULL,
    enabled            BOOLEAN NOT NULL,
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, job_application_id)
);
