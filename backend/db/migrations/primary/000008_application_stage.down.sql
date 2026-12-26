-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

DROP INDEX IF EXISTS idx_job_applications_stage;

ALTER TABLE job_applications
    DROP COLUMN IF EXISTS application_stage;
