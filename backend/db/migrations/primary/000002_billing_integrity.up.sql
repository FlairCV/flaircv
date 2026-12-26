-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- Billing integrity: store the payment intent needed to issue refunds, and
-- prevent double-crediting when Stripe retries a webhook delivery.

-- IF NOT EXISTS keeps this migration re-runnable if it previously failed
-- partway (e.g. the index creation below hit pre-existing duplicates).

ALTER TABLE credit_transactions ADD COLUMN IF NOT EXISTS stripe_payment_intent_id VARCHAR(255);

-- Note: the index is intentionally on stripe_payment_id (the checkout-session
-- ID used for webhook idempotency), NOT the new stripe_payment_intent_id.
CREATE UNIQUE INDEX IF NOT EXISTS idx_credit_transactions_stripe_payment_id
    ON credit_transactions (stripe_payment_id)
    WHERE stripe_payment_id IS NOT NULL;
