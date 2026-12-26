-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- ============================================================================
-- FULL EXPERIENCE LINKS
-- ============================================================================
-- A generated CV can end with a link to a public page listing the user's full
-- work history and skills, with nothing personal on it. Consumed by the
-- enterprise edition; the tables are part of the shared schema like
-- login_challenges.

-- Opt-in, off by default. Kept on the users row, which the purge worker does
-- not clear, so the choice survives purges.
ALTER TABLE users
    ADD COLUMN experience_link_enabled BOOLEAN NOT NULL DEFAULT false;

-- The published snapshots. Persistent: outside the purge / sync / export cycle.
--
-- job_application_id and generated_cv_id deliberately have NO foreign keys: the
-- purge worker deletes those rows from PostgreSQL after 24h of inactivity, and a
-- cascade would take every published link down with them. Snapshots are deleted
-- explicitly when an application is deleted, and by the expiry job.
--
-- lookup_id is derived from the URL secret with HKDF, and the content is
-- encrypted with a key derived from the same secret, so the table alone yields
-- neither working URLs nor readable content.
CREATE TABLE experience_snapshots (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    job_application_id UUID NOT NULL,
    generated_cv_id    UUID NOT NULL,
    lookup_id          VARCHAR(64) NOT NULL,
    ciphertext         BYTEA,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at         TIMESTAMPTZ NOT NULL,
    deleted_at         TIMESTAMPTZ,
    deleted_reason     VARCHAR(20),
    CONSTRAINT uq_experience_snapshots_lookup UNIQUE (lookup_id),
    CONSTRAINT chk_experience_snapshots_deleted CHECK (
        (deleted_at IS NULL AND deleted_reason IS NULL AND ciphertext IS NOT NULL)
        OR (deleted_at IS NOT NULL AND deleted_reason IN ('revoked', 'expired') AND ciphertext IS NULL)
    )
);

CREATE INDEX idx_experience_snapshots_user ON experience_snapshots(user_id);
CREATE INDEX idx_experience_snapshots_job ON experience_snapshots(user_id, job_application_id);
CREATE INDEX idx_experience_snapshots_expires ON experience_snapshots(expires_at) WHERE deleted_at IS NULL;
-- At most one live link per generated CV.
CREATE UNIQUE INDEX uq_experience_snapshots_live_cv ON experience_snapshots(generated_cv_id) WHERE deleted_at IS NULL;

-- The URL secret of each CV's link. User content data: it lives in the
-- ephemeral cache, is synced inside the encrypted cv-data.json blob, and is
-- purged and hydrated together with generated_cvs.
CREATE TABLE experience_link_keys (
    generated_cv_id UUID PRIMARY KEY REFERENCES generated_cvs(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    snapshot_id     UUID NOT NULL,
    secret          VARCHAR(64) NOT NULL,
    section_heading TEXT NOT NULL,
    section_note    TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_experience_link_keys_user ON experience_link_keys(user_id);

ALTER TABLE experience_link_keys ENABLE ROW LEVEL SECURITY;
CREATE POLICY experience_link_keys_user_isolation ON experience_link_keys
    USING (user_id = current_setting('app.current_user_id', true)::uuid);
