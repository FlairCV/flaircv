-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- Mailbox identity: lowercased, '+tag' stripped, Gmail dots removed (see
-- internal/pkg/emailutil.Canonical). Unique so one inbox holds one account.
-- Existing rows fall back to the stored email; there is no production data.

ALTER TABLE users ADD COLUMN email_canonical VARCHAR(255);
UPDATE users SET email_canonical = lower(email);
ALTER TABLE users ALTER COLUMN email_canonical SET NOT NULL;
ALTER TABLE users ADD CONSTRAINT users_email_canonical_key UNIQUE (email_canonical);
