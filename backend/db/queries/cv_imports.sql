-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: CreateCVImport :one
INSERT INTO cv_imports (
    user_id, filename, file_size, content_type, status
) VALUES (
    $1, $2, $3, $4, 'pending'
)
RETURNING *;

-- name: GetCVImportByID :one
SELECT * FROM cv_imports
WHERE id = $1 AND user_id = $2;

-- name: ListCVImportsByUserID :many
SELECT * FROM cv_imports
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: UpdateCVImportParsing :exec
UPDATE cv_imports
SET status = 'parsing', updated_at = now()
WHERE id = $1 AND user_id = $2;

-- name: UpdateCVImportParsed :exec
UPDATE cv_imports
SET status = 'parsed',
    extracted_text = NULL,
    parsed_data = $3,
    detected_language_code = $4,
    detected_language_label = $5,
    ai_model_used = $6,
    input_tokens = $7,
    output_tokens = $8,
    updated_at = now()
WHERE id = $1 AND user_id = $2;

-- name: DeleteCVImportByID :exec
DELETE FROM cv_imports
WHERE id = $1 AND user_id = $2;

-- name: UpdateCVImportFailed :exec
UPDATE cv_imports
SET status = 'failed', error_message = $3, updated_at = now()
WHERE id = $1 AND user_id = $2;
