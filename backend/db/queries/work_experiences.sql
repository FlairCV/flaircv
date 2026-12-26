-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: ListWorkExperiencesByUserID :many
SELECT id, user_id, job_title, company_name, location, start_date,
       end_date, description, sort_order, created_at, updated_at, is_visible
FROM work_experiences
WHERE user_id = $1
ORDER BY sort_order ASC, start_date DESC;

-- name: GetWorkExperienceByID :one
SELECT id, user_id, job_title, company_name, location, start_date,
       end_date, description, sort_order, created_at, updated_at, is_visible
FROM work_experiences
WHERE id = $1 AND user_id = $2
LIMIT 1;

-- name: CreateWorkExperience :one
INSERT INTO work_experiences (user_id, job_title, company_name, location,
                              start_date, end_date, description, sort_order)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, user_id, job_title, company_name, location, start_date,
          end_date, description, sort_order, created_at, updated_at, is_visible;

-- name: UpdateWorkExperience :one
UPDATE work_experiences
SET job_title = $3,
    company_name = $4,
    location = $5,
    start_date = $6,
    end_date = $7,
    description = $8,
    updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, job_title, company_name, location, start_date,
          end_date, description, sort_order, created_at, updated_at, is_visible;

-- name: DeleteWorkExperience :execrows
DELETE FROM work_experiences
WHERE id = $1 AND user_id = $2;

-- name: BulkDeleteWorkExperiences :execrows
DELETE FROM work_experiences
WHERE id = ANY(@ids::uuid[]) AND user_id = @user_id;

-- name: UpdateWorkExperienceSortOrder :exec
UPDATE work_experiences
SET sort_order = $3, updated_at = now()
WHERE id = $1 AND user_id = $2;

-- name: GetMaxSortOrderForUser :one
SELECT COALESCE(MAX(sort_order), -1)::int AS max_sort_order
FROM work_experiences
WHERE user_id = $1;

-- name: SetWorkExperienceVisibility :one
UPDATE work_experiences
SET is_visible = $3, updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, job_title, company_name, location, start_date,
          end_date, description, sort_order, created_at, updated_at, is_visible;
