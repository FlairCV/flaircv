-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

DROP TABLE IF EXISTS custom_section_entries;
DROP TABLE IF EXISTS custom_sections;
DROP TABLE IF EXISTS platform_ai_settings;
DROP TABLE IF EXISTS rate_limits;
DROP TABLE IF EXISTS cv_imports;
ALTER TABLE credit_transactions DROP CONSTRAINT IF EXISTS fk_credit_transactions_generated_cv;
DROP TABLE IF EXISTS generated_cvs;
DROP TABLE IF EXISTS job_applications;
DROP TABLE IF EXISTS accomplishment_skills;
DROP TABLE IF EXISTS education;
DROP TABLE IF EXISTS skills;
DROP TABLE IF EXISTS accomplishments;
DROP TABLE IF EXISTS experience_details;
DROP TABLE IF EXISTS work_experiences;
DROP TABLE IF EXISTS credit_transactions;
DROP TABLE IF EXISTS prompt_template_versions;
DROP TABLE IF EXISTS ai_prompt_templates;
DROP TABLE IF EXISTS cv_templates;
DROP TABLE IF EXISTS operation_prices;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS superadmins;
DROP TABLE IF EXISTS email_verification_tokens;
DROP TABLE IF EXISTS password_reset_tokens;
DROP TABLE IF EXISTS users;
