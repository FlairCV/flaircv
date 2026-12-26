-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- ============================================================================
-- LOGIN CHALLENGES
-- ============================================================================
-- A pending two-step login: the password has been verified, but the session
-- is only issued once the user enters the one-time code emailed to them.
--
-- token_hash identifies the challenge (the raw opaque token is held by the
-- browser); code_hash is the hash of the emailed code bound to that token, so
-- a database read alone reveals neither. Both are consumed by the enterprise
-- edition; the table is part of the shared schema like password_reset_tokens.

CREATE TABLE login_challenges (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash   VARCHAR(128) NOT NULL,
    code_hash    VARCHAR(128) NOT NULL,
    attempts     INTEGER NOT NULL DEFAULT 0,
    send_count   INTEGER NOT NULL DEFAULT 1,
    last_sent_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ NOT NULL,
    used_at      TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_login_challenges_token_hash UNIQUE (token_hash),
    CONSTRAINT chk_login_challenges_attempts CHECK (attempts >= 0),
    CONSTRAINT chk_login_challenges_send_count CHECK (send_count >= 1)
);

CREATE INDEX idx_login_challenges_user ON login_challenges(user_id) WHERE used_at IS NULL;
CREATE INDEX idx_login_challenges_expires ON login_challenges(expires_at);
