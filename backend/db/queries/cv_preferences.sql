-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: GetCVPreferences :one
SELECT cv_max_accomplishments, cv_max_experience_details
FROM users WHERE id = $1;

-- name: UpdateCVPreferences :exec
UPDATE users
SET cv_max_accomplishments = $2, cv_max_experience_details = $3, updated_at = now()
WHERE id = $1;

-- name: GetSkillGroupNames :one
-- The user's own skill group names for CVs, per language.
SELECT skill_group_names FROM users WHERE id = @user_id;

-- name: SetSkillGroupNamesForLanguage :exec
UPDATE users
SET skill_group_names = jsonb_set(skill_group_names, ARRAY[@lang::text], @names::jsonb, true),
    updated_at = now()
WHERE id = @user_id;

-- name: ClearSkillGroupNamesForLanguage :exec
UPDATE users
SET skill_group_names = skill_group_names - @lang::text,
    updated_at = now()
WHERE id = @user_id;
