-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

DROP TABLE IF EXISTS credit_expiry_notifications;
DROP TABLE IF EXISTS credit_batches;
ALTER TABLE credit_transactions DROP COLUMN IF EXISTS expires_at;
