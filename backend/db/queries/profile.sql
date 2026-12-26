-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: GetProfileByUserID :one
SELECT id, email, encrypted_name, encrypted_phone, encrypted_address,
       encryption_key_id, professional_summary, linkedin_url, github_url,
       portfolio_url, detected_cv_language_code, detected_cv_language_label,
       output_language_mode, custom_output_language_code, custom_output_language_label,
       photo_url, photo_settings,
       ai_provider, credit_balance, created_at, updated_at
FROM users
WHERE id = $1
LIMIT 1;

-- name: SetProfessionalSummaryIfEmpty :exec
UPDATE users
SET professional_summary = $2,
    updated_at = now()
WHERE id = $1
  AND (professional_summary IS NULL OR professional_summary = '');

-- name: SetProfileLinksIfEmpty :exec
UPDATE users
SET linkedin_url  = CASE WHEN (linkedin_url  IS NULL OR linkedin_url  = '') THEN $2 ELSE linkedin_url  END,
    github_url    = CASE WHEN (github_url    IS NULL OR github_url    = '') THEN $3 ELSE github_url    END,
    portfolio_url = CASE WHEN (portfolio_url IS NULL OR portfolio_url = '') THEN $4 ELSE portfolio_url END,
    updated_at = now()
WHERE id = $1
  AND ((linkedin_url IS NULL OR linkedin_url = '') OR (github_url IS NULL OR github_url = '') OR (portfolio_url IS NULL OR portfolio_url = ''));

-- name: UpdateProfile :one
UPDATE users
SET encrypted_name = $2,
    encrypted_phone = $3,
    encrypted_address = $4,
    encryption_key_id = $5,
    professional_summary = $6,
    linkedin_url = $7,
    github_url = $8,
    portfolio_url = $9,
    detected_cv_language_code = $10,
    detected_cv_language_label = $11,
    output_language_mode = $12,
    custom_output_language_code = $13,
    custom_output_language_label = $14,
    photo_url = $15,
    photo_settings = $16,
    updated_at = now()
WHERE id = $1
RETURNING id, email, encrypted_name, encrypted_phone, encrypted_address,
          encryption_key_id, professional_summary, linkedin_url, github_url,
          portfolio_url, detected_cv_language_code, detected_cv_language_label,
          output_language_mode, custom_output_language_code, custom_output_language_label,
          photo_url, photo_settings,
          ai_provider, credit_balance, created_at, updated_at;

-- name: SetDetectedCVLanguage :exec
UPDATE users
SET detected_cv_language_code = $2,
    detected_cv_language_label = $3,
    updated_at = now()
WHERE id = $1;
