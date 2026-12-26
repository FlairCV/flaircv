-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: ListJobApplicationsByUserID :many
SELECT id, user_id, job_url, job_title, company_name, location, job_description,
       company_research, fetch_status, fetch_error, status, generation_step,
       cover_letter_content, created_at, updated_at, application_stage
FROM job_applications
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: ListJobApplicationsByUserIDAndStatus :many
SELECT id, user_id, job_url, job_title, company_name, location, job_description,
       company_research, fetch_status, fetch_error, status, generation_step,
       cover_letter_content, created_at, updated_at, application_stage
FROM job_applications
WHERE user_id = $1 AND status = $2
ORDER BY created_at DESC;

-- name: GetJobApplicationByID :one
SELECT id, user_id, job_url, job_title, company_name, location, job_description,
       company_research, fetch_status, fetch_error, status, generation_step,
       cover_letter_content, created_at, updated_at, application_stage
FROM job_applications
WHERE id = $1 AND user_id = $2;

-- name: CreateJobApplication :one
INSERT INTO job_applications (
    user_id, job_url, job_title, company_name, location, job_description,
    fetch_status, status
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, 'draft'
)
RETURNING id, user_id, job_url, job_title, company_name, location, job_description,
          company_research, fetch_status, fetch_error, status, generation_step,
          cover_letter_content, created_at, updated_at, application_stage;

-- name: UpdateJobApplication :one
UPDATE job_applications
SET job_title = COALESCE(sqlc.narg(job_title), job_title),
    company_name = COALESCE(sqlc.narg(company_name), company_name),
    location = COALESCE(sqlc.narg(location), location),
    job_description = COALESCE(sqlc.narg(job_description), job_description),
    application_stage = COALESCE(sqlc.narg(application_stage)::varchar, application_stage),
    updated_at = now()
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
RETURNING id, user_id, job_url, job_title, company_name, location, job_description,
          company_research, fetch_status, fetch_error, status, generation_step,
          cover_letter_content, created_at, updated_at, application_stage;

-- name: UpdateJobApplicationFetchStatus :exec
UPDATE job_applications
SET fetch_status = $3, fetch_error = $4, job_description = $5, updated_at = now()
WHERE id = $1 AND user_id = $2;

-- name: UpdateJobApplicationStatus :exec
UPDATE job_applications
SET status = $3, updated_at = now()
WHERE id = $1 AND user_id = $2;

-- name: UpdateJobApplicationGenerationStep :exec
UPDATE job_applications
SET generation_step = $3, updated_at = now()
WHERE id = $1 AND user_id = $2;

-- name: UpdateJobApplicationCoverLetter :exec
UPDATE job_applications
SET cover_letter_content = $3, updated_at = now()
WHERE id = $1 AND user_id = $2;

-- name: GetJobApplicationCoverLetter :one
SELECT id, cover_letter_content
FROM job_applications
WHERE id = $1 AND user_id = $2;

-- name: BackfillJobApplicationMetadata :exec
UPDATE job_applications
SET job_title = COALESCE(NULLIF(job_title, ''), $3),
    company_name = COALESCE(NULLIF(company_name, ''), $4),
    location = COALESCE(NULLIF(location, ''), $5),
    updated_at = now()
WHERE id = $1 AND user_id = $2;

-- name: DeleteJobApplication :execrows
DELETE FROM job_applications
WHERE id = $1 AND user_id = $2;
