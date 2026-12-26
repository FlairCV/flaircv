-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: ListEducationByUserID :many
SELECT id, user_id, institution, degree, field_of_study, start_date,
       end_date, gpa, description, is_certification, sort_order, created_at, updated_at, is_visible
FROM education
WHERE user_id = $1
ORDER BY is_certification ASC, sort_order ASC, start_date DESC NULLS LAST;

-- name: GetEducationByID :one
SELECT id, user_id, institution, degree, field_of_study, start_date,
       end_date, gpa, description, is_certification, sort_order, created_at, updated_at, is_visible
FROM education
WHERE id = $1 AND user_id = $2
LIMIT 1;

-- name: CreateEducation :one
INSERT INTO education (user_id, institution, degree, field_of_study,
                       start_date, end_date, gpa, description, is_certification, sort_order)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, user_id, institution, degree, field_of_study, start_date,
          end_date, gpa, description, is_certification, sort_order, created_at, updated_at, is_visible;

-- name: UpdateEducation :one
UPDATE education
SET institution = $3,
    degree = $4,
    field_of_study = $5,
    start_date = $6,
    end_date = $7,
    gpa = $8,
    description = $9,
    is_certification = $10,
    updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, institution, degree, field_of_study, start_date,
          end_date, gpa, description, is_certification, sort_order, created_at, updated_at, is_visible;

-- name: DeleteEducation :execrows
DELETE FROM education
WHERE id = $1 AND user_id = $2;

-- name: BulkDeleteEducation :execrows
DELETE FROM education
WHERE id = ANY(@ids::uuid[]) AND user_id = @user_id;

-- name: GetMaxEducationSortOrder :one
SELECT COALESCE(MAX(sort_order), -1)::int AS max_sort_order
FROM education
WHERE user_id = $1;

-- name: SetEducationVisibility :one
UPDATE education
SET is_visible = $3, updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, institution, degree, field_of_study, start_date,
          end_date, gpa, description, is_certification, sort_order, created_at, updated_at, is_visible;
