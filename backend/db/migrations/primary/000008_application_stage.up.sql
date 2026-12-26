-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- User-managed lifecycle stage for a job application. Independent from the
-- CV generation pipeline status (draft/generating/completed/failed).
ALTER TABLE job_applications
    ADD COLUMN application_stage VARCHAR(50) NOT NULL DEFAULT 'none';

CREATE INDEX idx_job_applications_stage ON job_applications(user_id, application_stage);
