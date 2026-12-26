-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: LinkAccomplishmentSkill :exec
INSERT INTO accomplishment_skills (accomplishment_id, skill_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: UnlinkAccomplishmentSkill :execrows
DELETE FROM accomplishment_skills
WHERE accomplishment_id = $1 AND skill_id = $2;

-- name: ListAccomplishmentsBySkillID :many
SELECT a.id, a.user_id, a.experience_id, a.description,
       a.impact, a.category, a.tags, a.sort_order, a.created_at, a.updated_at, a.is_visible
FROM accomplishments a
JOIN accomplishment_skills aks ON a.id = aks.accomplishment_id
WHERE aks.skill_id = $1 AND a.user_id = $2
ORDER BY a.sort_order ASC, a.created_at DESC;

-- name: ListSkillsByAccomplishmentID :many
SELECT s.id, s.user_id, s.name, s.category, s.proficiency, s.years_experience, s.created_at
FROM skills s
JOIN accomplishment_skills aks ON s.id = aks.skill_id
WHERE aks.accomplishment_id = $1 AND s.user_id = $2
ORDER BY s.category ASC, s.name ASC;
