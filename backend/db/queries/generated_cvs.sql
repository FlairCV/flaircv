-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: CreateGeneratedCV :one
INSERT INTO generated_cvs (
    job_application_id, user_id, template_id, cv_content,
    selected_accomplishment_ids, selected_detail_ids, ai_model_used,
    input_tokens, output_tokens, total_cost, generation_time_ms
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING id, job_application_id, user_id, template_id, cv_content, cv_html,
          selected_accomplishment_ids, selected_detail_ids, ai_model_used,
          input_tokens, output_tokens, total_cost,
          generation_time_ms, created_at;

-- name: GetGeneratedCVByID :one
SELECT id, job_application_id, user_id, template_id, cv_content, cv_html,
       selected_accomplishment_ids, selected_detail_ids, ai_model_used,
       input_tokens, output_tokens, total_cost,
       generation_time_ms, created_at
FROM generated_cvs
WHERE id = $1 AND user_id = $2;

-- name: GetGeneratedCVByJobID :one
SELECT id, job_application_id, user_id, template_id, cv_content, cv_html,
       selected_accomplishment_ids, selected_detail_ids, ai_model_used,
       input_tokens, output_tokens, total_cost,
       generation_time_ms, created_at
FROM generated_cvs
WHERE job_application_id = $1 AND user_id = $2
ORDER BY created_at DESC
LIMIT 1;

-- name: ListGeneratedCVsByJobID :many
SELECT id, job_application_id, user_id, template_id, cv_content, cv_html,
       selected_accomplishment_ids, selected_detail_ids, ai_model_used,
       input_tokens, output_tokens, total_cost,
       generation_time_ms, created_at
FROM generated_cvs
WHERE job_application_id = $1 AND user_id = $2
ORDER BY created_at DESC;

-- name: UpdateGeneratedCVHtml :exec
UPDATE generated_cvs
SET cv_html = $3, template_id = $4
WHERE id = $1 AND user_id = $2;

-- name: DeleteGeneratedCV :execrows
DELETE FROM generated_cvs
WHERE id = $1 AND user_id = $2;
