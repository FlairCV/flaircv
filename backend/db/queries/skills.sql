-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: ListSkillsByUserID :many
SELECT id, user_id, name, category, proficiency, years_experience, created_at
FROM skills
WHERE user_id = $1
ORDER BY category ASC, name ASC;

-- name: ListSkillsByCategory :many
SELECT id, user_id, name, category, proficiency, years_experience, created_at
FROM skills
WHERE user_id = $1 AND category = $2
ORDER BY name ASC;

-- name: GetSkillByID :one
SELECT id, user_id, name, category, proficiency, years_experience, created_at
FROM skills
WHERE id = $1 AND user_id = $2
LIMIT 1;

-- name: CreateSkill :one
INSERT INTO skills (user_id, name, category, proficiency, years_experience)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, user_id, name, category, proficiency, years_experience, created_at;

-- name: UpdateSkill :one
UPDATE skills
SET name = $3,
    category = $4,
    proficiency = $5,
    years_experience = $6
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, name, category, proficiency, years_experience, created_at;

-- name: DeleteSkill :execrows
DELETE FROM skills
WHERE id = $1 AND user_id = $2;

-- name: BulkDeleteSkills :execrows
DELETE FROM skills
WHERE id = ANY(@ids::uuid[]) AND user_id = @user_id;
