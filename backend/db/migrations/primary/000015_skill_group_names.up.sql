-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- The user's own names for their skill groups on CVs, per CV language:
-- {"ro": {"technical": "Competențe tehnice", "contabilitate": "Contabilitate"}}.
-- Keys inside a language are skill group keys (the built-in category, or the
-- lower-cased name of a group the user created). A name here wins over the
-- automatic translation. A setting like the CV preferences, so it lives on the
-- users row and survives purges.
ALTER TABLE users
    ADD COLUMN skill_group_names JSONB NOT NULL DEFAULT '{}'::jsonb;
