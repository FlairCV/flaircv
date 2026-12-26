-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- Credit expiry: lots, reminder sentinels and the ledger display column.
-- NO BACKFILL: existing balances stay unbatched and never expire.

CREATE TABLE credit_batches (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    source_type      TEXT NOT NULL CHECK (source_type IN ('purchase', 'signup_bonus', 'admin_adjustment')),
    source_txn_id    UUID REFERENCES credit_transactions(id) ON DELETE SET NULL,
    amount_initial   NUMERIC(19,4) NOT NULL CHECK (amount_initial > 0),
    amount_remaining NUMERIC(19,4) NOT NULL CHECK (amount_remaining >= 0 AND amount_remaining <= amount_initial),
    expires_at       TIMESTAMPTZ NOT NULL,
    expired          BOOLEAN NOT NULL DEFAULT FALSE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- Hard rule: a lot can only ever expire at 00:00:00 UTC on the 1st of a month.
    CONSTRAINT chk_credit_batches_expires_on_month_start CHECK (
        date_trunc('month', expires_at AT TIME ZONE 'UTC') = expires_at AT TIME ZONE 'UTC'
    )
);

-- FEFO consumption: a user's live lots, soonest expiry first.
CREATE INDEX idx_credit_batches_user_fefo
    ON credit_batches (user_id, expires_at ASC)
    WHERE NOT expired AND amount_remaining > 0;

-- Expiry sweep and reminder scans across all users.
CREATE INDEX idx_credit_batches_pending_expiry
    ON credit_batches (expires_at ASC)
    WHERE NOT expired AND amount_remaining > 0;

CREATE TABLE credit_expiry_notifications (
    id       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id  UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    batch_id UUID NOT NULL REFERENCES credit_batches(id) ON DELETE CASCADE,
    stage    TEXT NOT NULL CHECK (stage IN ('30d', '7d')),
    sent_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_credit_expiry_notifications_batch_stage UNIQUE (batch_id, stage)
);

CREATE INDEX idx_credit_expiry_notifications_user ON credit_expiry_notifications(user_id);

ALTER TABLE credit_batches ENABLE ROW LEVEL SECURITY;
CREATE POLICY user_isolation ON credit_batches
    USING (user_id = current_setting('app.current_user_id', true)::uuid);

ALTER TABLE credit_expiry_notifications ENABLE ROW LEVEL SECURITY;
CREATE POLICY user_isolation ON credit_expiry_notifications
    USING (user_id = current_setting('app.current_user_id', true)::uuid);

ALTER TABLE credit_transactions ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ;
