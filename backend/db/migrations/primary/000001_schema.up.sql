-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- Migration 001: Complete database schema.
-- All tables, indexes, RLS policies, and constraints.

-- ============================================================================
-- USERS
-- ============================================================================

CREATE TABLE users (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email                 VARCHAR(255) UNIQUE NOT NULL,
    password_hash         VARCHAR(255),
    oauth_provider        VARCHAR(50),
    oauth_id              VARCHAR(255),

    -- PII (encrypted at application level)
    encrypted_name        BYTEA,
    encrypted_phone       BYTEA,
    encrypted_address     BYTEA,
    encryption_key_id     VARCHAR(100),

    -- Non-sensitive profile
    professional_summary  TEXT,
    linkedin_url          VARCHAR(500),
    github_url            VARCHAR(500),
    portfolio_url         VARCHAR(500),
    detected_cv_language_code  VARCHAR(16) NOT NULL DEFAULT '',
    detected_cv_language_label VARCHAR(100) NOT NULL DEFAULT '',
    output_language_mode       VARCHAR(20) NOT NULL DEFAULT 'detected',
    custom_output_language_code  VARCHAR(16),
    custom_output_language_label VARCHAR(100),
    photo_url             VARCHAR(2000),
    photo_settings        JSONB NOT NULL DEFAULT '{}'::jsonb,

    -- Storage preference
    storage_provider      VARCHAR(50) NOT NULL DEFAULT 'platform',
    storage_token         TEXT,

    -- AI provider preference (BYOK)
    ai_provider           VARCHAR(50) NOT NULL DEFAULT 'platform',
    ai_api_key            BYTEA,
    ai_key_id             VARCHAR(100),
    ai_endpoint_url       VARCHAR(500),
    ai_model              VARCHAR(100) NOT NULL DEFAULT '',
    ai_max_tokens         INTEGER NOT NULL DEFAULT 0,

    -- Credits (used only when ai_provider = 'platform')
    credit_balance        NUMERIC(19,4) NOT NULL DEFAULT 0,

    -- Storage sync (hybrid ephemeral cache)
    data_dirty_at          TIMESTAMPTZ,
    last_synced_at         TIMESTAMPTZ,
    last_active_at         TIMESTAMPTZ,
    data_hydrated          BOOLEAN NOT NULL DEFAULT true,
    vault_passphrase_hash  VARCHAR(255),
    needs_storage_reconnect BOOLEAN NOT NULL DEFAULT false,

    -- Dismissed notification hints (array of hint IDs, e.g. ["setup_name", "setup_storage"])
    dismissed_hints       JSONB NOT NULL DEFAULT '[]',

    -- Email notification preferences (keys are email types, values are booleans)
    notification_preferences JSONB NOT NULL DEFAULT '{"cv_generation": false, "low_credit": false}'::jsonb,

    -- CV generation preferences (0 = use system default: 5 accomplishments, 4 details per job)
    cv_max_accomplishments      INTEGER NOT NULL DEFAULT 5,
    cv_max_experience_details   INTEGER NOT NULL DEFAULT 14,

    -- Email verification
    email_verified        BOOLEAN NOT NULL DEFAULT false,

    -- Login tracking
    last_login_at         TIMESTAMPTZ,

    CONSTRAINT chk_users_output_language_mode
        CHECK (output_language_mode IN ('detected', 'english', 'custom')),

    -- Metadata
    is_active             BOOLEAN NOT NULL DEFAULT true,
    deletion_requested_at TIMESTAMPTZ,
    deletion_scheduled_at TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_oauth ON users(oauth_provider, oauth_id) WHERE oauth_provider IS NOT NULL;

-- Sync worker: find dirty users efficiently.
CREATE INDEX idx_users_data_dirty ON users (data_dirty_at)
    WHERE data_dirty_at IS NOT NULL AND storage_provider != 'platform';

-- Purge worker: find purgeable users efficiently.
CREATE INDEX idx_users_purgeable ON users (last_active_at)
    WHERE data_dirty_at IS NULL
      AND last_synced_at IS NOT NULL
      AND data_hydrated = true
      AND storage_provider != 'platform';

-- ============================================================================
-- PASSWORD RESET TOKENS
-- ============================================================================

CREATE TABLE password_reset_tokens (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_password_reset_tokens_user ON password_reset_tokens(user_id);
CREATE INDEX idx_password_reset_tokens_hash ON password_reset_tokens(token_hash);

-- ============================================================================
-- EMAIL VERIFICATION TOKENS
-- ============================================================================

CREATE TABLE email_verification_tokens (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(128) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_email_verification_tokens_hash ON email_verification_tokens(token_hash)
    WHERE used_at IS NULL;
CREATE INDEX idx_email_verification_tokens_user ON email_verification_tokens(user_id)
    WHERE used_at IS NULL;

-- ============================================================================
-- SUPERADMINS
-- ============================================================================

CREATE TABLE IF NOT EXISTS superadmins (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    name          VARCHAR(255) NOT NULL,
    is_active     BOOLEAN NOT NULL DEFAULT true,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ============================================================================
-- REFRESH TOKENS
-- ============================================================================

CREATE TABLE refresh_tokens (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_refresh_tokens_user ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_hash ON refresh_tokens(token_hash) WHERE revoked_at IS NULL;

-- ============================================================================
-- OPERATION PRICES
-- ============================================================================

CREATE TABLE operation_prices (
    id         VARCHAR(100) PRIMARY KEY,
    name       VARCHAR(255) NOT NULL,
    price      NUMERIC(19,4) NOT NULL,
    byok_price NUMERIC(19,4) NOT NULL DEFAULT 0,
    is_active  BOOLEAN NOT NULL DEFAULT true,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID REFERENCES superadmins(id)
);

INSERT INTO operation_prices (id, name, price, byok_price) VALUES
    ('cv_generation',                'CV Generation',                  0.2500, 0.1000),
    ('cover_letter',                 'Cover Letter',                   0.1500, 0.0500),
    ('suggestions',                  'Accomplishment Suggestions',     0.0500, 0.0200),
    ('skill_suggestions',            'Skill Suggestions',              0.0500, 0.0200),
    ('tag_suggestions',              'Tag Suggestions',                0.0100, 0.0000),
    ('experience_polish',            'Experience Polish',              0.0100, 0.0000),
    ('detail_suggestions',           'Experience Detail Suggestions',  0.0500, 0.0200),
    ('detail_polish',                'Experience Detail Polish',       0.0100, 0.0000),
    ('accomplishment_polish',        'Accomplishment Polish',          0.0100, 0.0000),
    ('profile_summary_polish',       'Profile Summary Polish',         0.0100, 0.0000),
    ('grammar_check_custom_section', 'Custom Section Grammar Check',   0.0050, 0.0000);

-- ============================================================================
-- CV TEMPLATES
-- ============================================================================

CREATE TABLE cv_templates (
    id            VARCHAR(100) PRIMARY KEY,
    name          VARCHAR(255) NOT NULL,
    description   TEXT,
    thumbnail_url TEXT,
    html_template TEXT NOT NULL,
    is_active     BOOLEAN NOT NULL DEFAULT true,
    sort_order    INT NOT NULL DEFAULT 0,
    owner_type    VARCHAR(20) NOT NULL DEFAULT 'default',
    user_id       UUID REFERENCES users(id) ON DELETE CASCADE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ
);

CREATE INDEX idx_cv_templates_user_id ON cv_templates(user_id) WHERE user_id IS NOT NULL;
CREATE INDEX idx_cv_templates_owner_type ON cv_templates(owner_type);

ALTER TABLE cv_templates
    ADD CONSTRAINT chk_cv_template_ownership CHECK (
        (owner_type = 'user' AND user_id IS NOT NULL) OR
        (owner_type IN ('default', 'platform') AND user_id IS NULL)
    );

-- ============================================================================
-- AI PROMPT TEMPLATES
-- ============================================================================

CREATE TABLE ai_prompt_templates (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_type    VARCHAR(20) NOT NULL,
    owner_id      UUID,
    pipeline_step VARCHAR(100) NOT NULL,
    name          VARCHAR(255) NOT NULL,
    description   TEXT,
    prompt_body   TEXT NOT NULL,
    model_hint    VARCHAR(100),
    version       INT NOT NULL DEFAULT 1,
    is_active     BOOLEAN NOT NULL DEFAULT false,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_prompt_templates_owner ON ai_prompt_templates(owner_type, owner_id);
CREATE INDEX idx_prompt_templates_step ON ai_prompt_templates(pipeline_step, is_active);

ALTER TABLE ai_prompt_templates ENABLE ROW LEVEL SECURITY;

CREATE POLICY user_prompt_isolation ON ai_prompt_templates
    USING (
        owner_type = 'platform'
        OR owner_id = current_setting('app.current_user_id', true)::uuid
    );

-- ============================================================================
-- PROMPT TEMPLATE VERSIONS (history)
-- ============================================================================

CREATE TABLE prompt_template_versions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id     UUID NOT NULL REFERENCES ai_prompt_templates(id) ON DELETE CASCADE,
    version         INT NOT NULL,
    name            VARCHAR(255) NOT NULL,
    description     TEXT,
    prompt_body     TEXT NOT NULL,
    model_hint      VARCHAR(100),
    created_by      UUID REFERENCES superadmins(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_prompt_template_versions_template ON prompt_template_versions(template_id, version DESC);

-- ============================================================================
-- CREDIT TRANSACTIONS
-- ============================================================================

CREATE TABLE credit_transactions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type                VARCHAR(50) NOT NULL,
    amount              NUMERIC(19,4) NOT NULL,
    balance_after       NUMERIC(19,4) NOT NULL,
    stripe_payment_id   VARCHAR(255),
    stripe_fee          NUMERIC(19,4),
    operation_type      VARCHAR(100),
    generated_cv_id     UUID,       -- FK added after generated_cvs table
    ai_cost_actual      NUMERIC(19,6),
    input_tokens_total  INT,
    output_tokens_total INT,
    refund_stripe_fee   NUMERIC(19,4),
    admin_id            UUID REFERENCES superadmins(id),
    admin_reason        TEXT,
    description         TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_credit_transactions_user ON credit_transactions(user_id);
CREATE INDEX idx_credit_transactions_type ON credit_transactions(type);

ALTER TABLE credit_transactions ENABLE ROW LEVEL SECURITY;
CREATE POLICY user_isolation ON credit_transactions
    USING (user_id = current_setting('app.current_user_id')::uuid);

-- ============================================================================
-- WORK EXPERIENCES
-- ============================================================================

CREATE TABLE work_experiences (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id               UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    job_title             VARCHAR(255) NOT NULL,
    company_name          VARCHAR(255) NOT NULL,
    location              VARCHAR(255),
    start_date            TEXT NOT NULL,
    end_date              TEXT,
    description           TEXT,
    sort_order            INT NOT NULL DEFAULT 0,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_work_experiences_user ON work_experiences(user_id);

ALTER TABLE work_experiences ENABLE ROW LEVEL SECURITY;
CREATE POLICY work_experiences_user_isolation ON work_experiences
    USING (user_id = current_setting('app.current_user_id', true)::uuid);

-- ============================================================================
-- EXPERIENCE DETAILS
-- ============================================================================

CREATE TABLE experience_details (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experience_id   UUID NOT NULL REFERENCES work_experiences(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content         TEXT NOT NULL,
    sort_order      INT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_experience_details_experience ON experience_details(experience_id);
CREATE INDEX idx_experience_details_user ON experience_details(user_id);

ALTER TABLE experience_details ENABLE ROW LEVEL SECURITY;
CREATE POLICY experience_details_user_isolation ON experience_details
    USING (user_id = current_setting('app.current_user_id', true)::uuid);

-- ============================================================================
-- ACCOMPLISHMENTS
-- ============================================================================

CREATE TABLE accomplishments (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id               UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    experience_id         UUID REFERENCES work_experiences(id) ON DELETE SET NULL,
    description           TEXT NOT NULL,
    impact                TEXT,
    category              VARCHAR(100),
    tags                  TEXT[],
    sort_order            INT NOT NULL DEFAULT 0,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_accomplishments_user ON accomplishments(user_id);
CREATE INDEX idx_accomplishments_experience ON accomplishments(experience_id);
CREATE INDEX idx_accomplishments_tags ON accomplishments USING GIN(tags);

ALTER TABLE accomplishments ENABLE ROW LEVEL SECURITY;
CREATE POLICY accomplishments_user_isolation ON accomplishments
    USING (user_id = current_setting('app.current_user_id', true)::uuid);

-- ============================================================================
-- SKILLS
-- ============================================================================

CREATE TABLE skills (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name             VARCHAR(255) NOT NULL,
    category         VARCHAR(100) NOT NULL,
    proficiency      VARCHAR(50),
    years_experience INT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_skills_user_name UNIQUE(user_id, name)
);

CREATE INDEX idx_skills_user ON skills(user_id);
CREATE INDEX idx_skills_category ON skills(user_id, category);

ALTER TABLE skills ENABLE ROW LEVEL SECURITY;
CREATE POLICY skills_user_isolation ON skills
    USING (user_id = current_setting('app.current_user_id', true)::uuid);

-- ============================================================================
-- ACCOMPLISHMENT SKILLS (join table)
-- ============================================================================

CREATE TABLE accomplishment_skills (
    accomplishment_id UUID NOT NULL REFERENCES accomplishments(id) ON DELETE CASCADE,
    skill_id          UUID NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    PRIMARY KEY (accomplishment_id, skill_id)
);

CREATE INDEX idx_accomplishment_skills_skill ON accomplishment_skills(skill_id);

-- ============================================================================
-- EDUCATION
-- ============================================================================

CREATE TABLE education (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    institution      VARCHAR(255) NOT NULL,
    degree           VARCHAR(255),
    field_of_study   VARCHAR(255),
    start_date       TEXT,
    end_date         TEXT,
    gpa              VARCHAR(20),
    description      TEXT,
    is_certification BOOLEAN NOT NULL DEFAULT false,
    sort_order       INT NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_education_user ON education(user_id);
CREATE INDEX idx_education_user_certification ON education(user_id, is_certification);

ALTER TABLE education ENABLE ROW LEVEL SECURITY;
CREATE POLICY education_user_isolation ON education
    USING (user_id = current_setting('app.current_user_id', true)::uuid);

-- ============================================================================
-- JOB APPLICATIONS
-- ============================================================================

CREATE TABLE job_applications (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    job_url          TEXT,
    job_title        VARCHAR(500),
    company_name     VARCHAR(255),
    location         VARCHAR(255),
    job_description  TEXT,
    company_research JSONB,
    fetch_status     VARCHAR(50) NOT NULL DEFAULT 'none',
    fetch_error      TEXT,
    status           VARCHAR(50) NOT NULL DEFAULT 'draft',
    generation_step  VARCHAR(50) NOT NULL DEFAULT '',
    cover_letter_content TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_job_applications_user ON job_applications(user_id);
CREATE INDEX idx_job_applications_status ON job_applications(user_id, status);

ALTER TABLE job_applications ENABLE ROW LEVEL SECURITY;
CREATE POLICY user_job_application_isolation ON job_applications
    USING (user_id = current_setting('app.current_user_id', true)::uuid);

-- ============================================================================
-- GENERATED CVs
-- ============================================================================

CREATE TABLE generated_cvs (
    id                          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_application_id          UUID NOT NULL REFERENCES job_applications(id) ON DELETE CASCADE,
    user_id                     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    template_id                 VARCHAR(100) NOT NULL DEFAULT 'default',
    cv_content                  JSONB NOT NULL,
    cv_html                     TEXT,
    selected_accomplishment_ids UUID[],
    selected_detail_ids         UUID[] DEFAULT '{}',
    ai_model_used               VARCHAR(100),
    input_tokens                INT NOT NULL DEFAULT 0,
    output_tokens               INT NOT NULL DEFAULT 0,
    total_cost                  NUMERIC(10,6) NOT NULL DEFAULT 0,
    generation_time_ms          INT,
    created_at                  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_generated_cvs_user ON generated_cvs(user_id);
CREATE INDEX idx_generated_cvs_job ON generated_cvs(job_application_id);

ALTER TABLE generated_cvs ENABLE ROW LEVEL SECURITY;
CREATE POLICY user_isolation ON generated_cvs
    USING (user_id = current_setting('app.current_user_id')::uuid);

-- Add deferred FK from credit_transactions to generated_cvs.
ALTER TABLE credit_transactions
    ADD CONSTRAINT fk_credit_transactions_generated_cv
    FOREIGN KEY (generated_cv_id) REFERENCES generated_cvs(id) ON DELETE SET NULL;

-- ============================================================================
-- CV IMPORTS
-- ============================================================================

CREATE TABLE cv_imports (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    filename        VARCHAR(255) NOT NULL,
    file_size       INT NOT NULL,
    content_type    VARCHAR(100) NOT NULL,
    status          VARCHAR(50) NOT NULL DEFAULT 'pending',
    error_message   TEXT,
    extracted_text  TEXT,
    parsed_data     JSONB,
    detected_language_code  VARCHAR(16),
    detected_language_label VARCHAR(100),
    ai_model_used   VARCHAR(100),
    input_tokens    INT NOT NULL DEFAULT 0,
    output_tokens   INT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_cv_imports_user ON cv_imports(user_id);
CREATE INDEX idx_cv_imports_status ON cv_imports(user_id, status);

ALTER TABLE cv_imports ENABLE ROW LEVEL SECURITY;
CREATE POLICY user_cv_import_isolation ON cv_imports
    USING (user_id = current_setting('app.current_user_id', true)::uuid);

-- ============================================================================
-- RATE LIMITS
-- ============================================================================

CREATE TABLE rate_limits (
    key             VARCHAR(255) NOT NULL,
    window_start    TIMESTAMPTZ NOT NULL,
    request_count   INT NOT NULL DEFAULT 1,
    PRIMARY KEY (key, window_start)
);

CREATE INDEX idx_rate_limits_expiry ON rate_limits(window_start);

-- ============================================================================
-- PLATFORM AI SETTINGS (singleton row — platform-wide AI provider config)
-- ============================================================================

CREATE TABLE platform_ai_settings (
    id              UUID PRIMARY KEY DEFAULT '00000000-0000-0000-0000-000000000001'::uuid,
    ai_provider     VARCHAR(50) NOT NULL DEFAULT 'openai_compatible',
    ai_api_key      BYTEA,
    ai_key_id       VARCHAR(100),
    ai_endpoint_url VARCHAR(500),
    default_model   VARCHAR(100) NOT NULL DEFAULT '',
    max_tokens      INTEGER NOT NULL DEFAULT 0,
    banned_words    TEXT NOT NULL DEFAULT '',
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by      UUID REFERENCES superadmins(id)
);

-- Insert the default singleton row. Banned words are synced from the
-- templates git repository on startup (templates/banned_words.txt).
INSERT INTO platform_ai_settings (id) VALUES (
    '00000000-0000-0000-0000-000000000001'::uuid
);

-- ============================================================================
-- CUSTOM SECTIONS
-- ============================================================================

CREATE TABLE custom_sections (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title       VARCHAR(255) NOT NULL,
    sort_order  INT NOT NULL DEFAULT 0,
    is_visible  BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_custom_sections_user ON custom_sections(user_id);

ALTER TABLE custom_sections ENABLE ROW LEVEL SECURITY;
CREATE POLICY custom_sections_user_isolation ON custom_sections
    USING (user_id = current_setting('app.current_user_id', true)::uuid);

CREATE TABLE custom_section_entries (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    section_id  UUID NOT NULL REFERENCES custom_sections(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title       VARCHAR(255),
    subtitle    VARCHAR(255),
    description TEXT,
    start_date  TEXT,
    end_date    TEXT,
    url         TEXT,
    sort_order  INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_custom_section_entries_section ON custom_section_entries(section_id);
CREATE INDEX idx_custom_section_entries_user ON custom_section_entries(user_id);

ALTER TABLE custom_section_entries ENABLE ROW LEVEL SECURITY;
CREATE POLICY custom_section_entries_user_isolation ON custom_section_entries
    USING (user_id = current_setting('app.current_user_id', true)::uuid);
