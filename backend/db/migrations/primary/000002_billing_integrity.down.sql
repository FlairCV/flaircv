-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

DROP INDEX IF EXISTS idx_credit_transactions_stripe_payment_id;

ALTER TABLE credit_transactions DROP COLUMN IF EXISTS stripe_payment_intent_id;
