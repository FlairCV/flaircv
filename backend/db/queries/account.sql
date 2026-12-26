-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- ===================== ACCOUNT DELETION =====================

-- name: RequestAccountDeletion :exec
-- Marks a user for immediate deletion.
UPDATE users
SET deletion_requested_at = now(),
    deletion_scheduled_at = now(),
    updated_at = now()
WHERE id = @user_id AND deletion_requested_at IS NULL;

-- name: CancelAccountDeletion :exec
-- Cancels a pending account deletion within the grace period.
UPDATE users
SET deletion_requested_at = NULL,
    deletion_scheduled_at = NULL,
    updated_at = now()
WHERE id = @user_id AND deletion_requested_at IS NOT NULL;

-- name: GetAccountDeletionStatus :one
-- Returns the deletion status for a user.
SELECT id, email, credit_balance, is_active,
       deletion_requested_at, deletion_scheduled_at
FROM users
WHERE id = @user_id;

-- name: GetUsersScheduledForDeletion :many
-- Returns users whose grace period has expired and are ready for hard deletion.
SELECT id, email, credit_balance, storage_provider, storage_token
FROM users
WHERE deletion_scheduled_at IS NOT NULL
  AND deletion_scheduled_at <= now()
  AND is_active = true
LIMIT @row_limit;

-- name: DeactivateUserForDeletion :exec
-- Deactivates a user account as part of hard deletion.
UPDATE users
SET is_active = false, updated_at = now()
WHERE id = @user_id;

-- name: PurgeUserData :exec
-- Removes all PII and resets the user record after hard deletion.
-- Keeps the row for referential integrity but clears all personal data.
UPDATE users
SET email = 'deleted-' || id::text || '@deleted.local',
    password_hash = NULL,
    oauth_provider = NULL,
    oauth_id = NULL,
    encrypted_name = NULL,
    encrypted_phone = NULL,
    encrypted_address = NULL,
    encryption_key_id = NULL,
    professional_summary = NULL,
    linkedin_url = NULL,
    github_url = NULL,
    portfolio_url = NULL,
    storage_provider = 'platform',
    storage_token = NULL,
    ai_provider = 'platform',
    ai_api_key = NULL,
    ai_key_id = NULL,
    credit_balance = 0,
    skill_group_names = '{}'::jsonb,
    is_active = false,
    updated_at = now()
WHERE id = @user_id;

-- name: DeleteUserWorkExperiences :exec
DELETE FROM work_experiences WHERE user_id = @user_id;

-- name: DeleteUserAccomplishments :exec
DELETE FROM accomplishments WHERE user_id = @user_id;

-- name: DeleteUserSkills :exec
DELETE FROM skills WHERE user_id = @user_id;

-- name: DeleteUserEducation :exec
DELETE FROM education WHERE user_id = @user_id;

-- name: DeleteUserJobApplications :exec
DELETE FROM job_applications WHERE user_id = @user_id;

-- name: DeleteUserGeneratedCVs :exec
DELETE FROM generated_cvs WHERE user_id = @user_id;

-- name: DeleteUserCreditTransactions :exec
DELETE FROM credit_transactions WHERE user_id = @user_id;

-- name: DeleteUserRefreshTokens :exec
DELETE FROM refresh_tokens WHERE user_id = @user_id;

-- name: DeleteUserPasswordResetTokens :exec
DELETE FROM password_reset_tokens WHERE user_id = @user_id;

-- name: DeleteUserPromptTemplates :exec
DELETE FROM ai_prompt_templates WHERE owner_type = 'user' AND owner_id = @user_id;

-- name: DeleteUserCVImports :exec
DELETE FROM cv_imports WHERE user_id = @user_id;

-- name: DeleteUserCustomSectionEntries :exec
DELETE FROM custom_section_entries WHERE user_id = @user_id;

-- name: DeleteUserCustomSections :exec
DELETE FROM custom_sections WHERE user_id = @user_id;
