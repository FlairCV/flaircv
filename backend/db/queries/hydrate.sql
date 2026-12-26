-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later
--
-- Hydrate queries: INSERT with explicit ID for lossless restores.
-- Used by the shared ImportService (JSON import) in all editions, and by the
-- enterprise StorageSyncService to rebuild PostgreSQL from cv-data.json.
-- Unlike the normal Create* queries, these accept the original UUID and all fields
-- to perform a lossless restore.
--
-- Each is an UPSERT on the primary key so a failed hydration can be retried,
-- guarded by `WHERE <table>.user_id = EXCLUDED.user_id` so a cloud-restore
-- blob cannot name another user's row IDs — on that path every ID comes out
-- of the decrypted cv-data.json unvalidated. (The JSON import is not the
-- threat: ImportService mints fresh server-side UUIDs and never uses the
-- archive's IDs. The guard still costs nothing there and is kept on every
-- query as defence in depth.) See HydrateUserData in
-- internal/storage/sync_enterprise.go for why both halves are required.

-- name: HydrateWorkExperience :exec
INSERT INTO work_experiences (id, user_id, job_title, company_name, location, start_date, end_date, description, sort_order, is_visible)
VALUES (@id, @user_id, @job_title, @company_name, @location, @start_date, @end_date, @description, @sort_order, @is_visible)
ON CONFLICT (id) DO UPDATE SET
    job_title = EXCLUDED.job_title,
    company_name = EXCLUDED.company_name,
    location = EXCLUDED.location,
    start_date = EXCLUDED.start_date,
    end_date = EXCLUDED.end_date,
    description = EXCLUDED.description,
    sort_order = EXCLUDED.sort_order,
    is_visible = EXCLUDED.is_visible,
    updated_at = now()
WHERE work_experiences.user_id = EXCLUDED.user_id;

-- name: HydrateExperienceDetail :exec
INSERT INTO experience_details (id, experience_id, user_id, content, sort_order, is_visible)
VALUES (@id, @experience_id, @user_id, @content, @sort_order, @is_visible)
ON CONFLICT (id) DO UPDATE SET
    experience_id = EXCLUDED.experience_id,
    content = EXCLUDED.content,
    sort_order = EXCLUDED.sort_order,
    is_visible = EXCLUDED.is_visible,
    updated_at = now()
WHERE experience_details.user_id = EXCLUDED.user_id;

-- name: HydrateAccomplishment :exec
INSERT INTO accomplishments (id, user_id, experience_id, description, impact, category, tags, sort_order, is_visible)
VALUES (@id, @user_id, @experience_id, @description, @impact, @category, @tags, @sort_order, @is_visible)
ON CONFLICT (id) DO UPDATE SET
    experience_id = EXCLUDED.experience_id,
    description = EXCLUDED.description,
    impact = EXCLUDED.impact,
    category = EXCLUDED.category,
    tags = EXCLUDED.tags,
    sort_order = EXCLUDED.sort_order,
    is_visible = EXCLUDED.is_visible,
    updated_at = now()
WHERE accomplishments.user_id = EXCLUDED.user_id;

-- name: HydrateSkill :exec
-- Note: skills also carries UNIQUE(user_id, name), which this ON CONFLICT
-- target does not cover. That is correct for the retry case a hydration
-- produces — the IDs are the user's own, so the PK conflict always fires first.
-- An import archive naming an existing skill under a fresh UUID still fails on
-- the name constraint; that is the dedup question tracked under H5, not this.
INSERT INTO skills (id, user_id, name, category, proficiency, years_experience)
VALUES (@id, @user_id, @name, @category, @proficiency, @years_experience)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    category = EXCLUDED.category,
    proficiency = EXCLUDED.proficiency,
    years_experience = EXCLUDED.years_experience
WHERE skills.user_id = EXCLUDED.user_id;

-- name: HydrateAccomplishmentSkill :exec
-- The one link table: its primary key is the pair itself, so there is nothing
-- to update and DO NOTHING already converges on retry.
--
-- It cannot carry the user_id = EXCLUDED.user_id guard the other queries use —
-- there is no user_id column — so ownership is checked on the way in instead:
-- both ends of the link must belong to the hydrating user, or the row is not
-- written. On the cloud-restore path both IDs come out of the decrypted blob
-- unvalidated, and without this a blob naming another user's rows would link
-- records its author does not own.
INSERT INTO accomplishment_skills (accomplishment_id, skill_id)
SELECT @accomplishment_id, @skill_id
WHERE EXISTS (
    SELECT 1 FROM accomplishments a
    WHERE a.id = @accomplishment_id AND a.user_id = @user_id
)
AND EXISTS (
    SELECT 1 FROM skills s
    WHERE s.id = @skill_id AND s.user_id = @user_id
)
ON CONFLICT DO NOTHING;

-- name: HydrateEducation :exec
INSERT INTO education (id, user_id, institution, degree, field_of_study, start_date, end_date, gpa, description, is_certification, sort_order, is_visible)
VALUES (@id, @user_id, @institution, @degree, @field_of_study, @start_date, @end_date, @gpa, @description, @is_certification, @sort_order, @is_visible)
ON CONFLICT (id) DO UPDATE SET
    institution = EXCLUDED.institution,
    degree = EXCLUDED.degree,
    field_of_study = EXCLUDED.field_of_study,
    start_date = EXCLUDED.start_date,
    end_date = EXCLUDED.end_date,
    gpa = EXCLUDED.gpa,
    description = EXCLUDED.description,
    is_certification = EXCLUDED.is_certification,
    sort_order = EXCLUDED.sort_order,
    is_visible = EXCLUDED.is_visible,
    updated_at = now()
WHERE education.user_id = EXCLUDED.user_id;

-- name: HydrateJobApplication :exec
INSERT INTO job_applications (id, user_id, job_url, job_title, company_name, location, job_description, company_research, fetch_status, fetch_error, status, generation_step, cover_letter_content, application_stage)
VALUES (@id, @user_id, @job_url, @job_title, @company_name, @location, @job_description, @company_research, @fetch_status, @fetch_error, @status, @generation_step, @cover_letter_content, @application_stage)
ON CONFLICT (id) DO UPDATE SET
    job_url = EXCLUDED.job_url,
    job_title = EXCLUDED.job_title,
    company_name = EXCLUDED.company_name,
    location = EXCLUDED.location,
    job_description = EXCLUDED.job_description,
    company_research = EXCLUDED.company_research,
    fetch_status = EXCLUDED.fetch_status,
    fetch_error = EXCLUDED.fetch_error,
    status = EXCLUDED.status,
    generation_step = EXCLUDED.generation_step,
    cover_letter_content = EXCLUDED.cover_letter_content,
    application_stage = EXCLUDED.application_stage,
    updated_at = now()
WHERE job_applications.user_id = EXCLUDED.user_id;

-- name: HydrateGeneratedCV :exec
INSERT INTO generated_cvs (id, job_application_id, user_id, template_id, cv_content, cv_html, selected_accomplishment_ids, selected_detail_ids, ai_model_used, input_tokens, output_tokens, total_cost, generation_time_ms)
VALUES (@id, @job_application_id, @user_id, @template_id, @cv_content, @cv_html, @selected_accomplishment_ids, @selected_detail_ids, @ai_model_used, @input_tokens, @output_tokens, @total_cost, @generation_time_ms)
ON CONFLICT (id) DO UPDATE SET
    job_application_id = EXCLUDED.job_application_id,
    template_id = EXCLUDED.template_id,
    cv_content = EXCLUDED.cv_content,
    cv_html = EXCLUDED.cv_html,
    selected_accomplishment_ids = EXCLUDED.selected_accomplishment_ids,
    selected_detail_ids = EXCLUDED.selected_detail_ids,
    ai_model_used = EXCLUDED.ai_model_used,
    input_tokens = EXCLUDED.input_tokens,
    output_tokens = EXCLUDED.output_tokens,
    total_cost = EXCLUDED.total_cost,
    generation_time_ms = EXCLUDED.generation_time_ms
WHERE generated_cvs.user_id = EXCLUDED.user_id;

-- name: HydrateCustomSection :exec
INSERT INTO custom_sections (id, user_id, title, sort_order, is_visible)
VALUES (@id, @user_id, @title, @sort_order, @is_visible)
ON CONFLICT (id) DO UPDATE SET
    title = EXCLUDED.title,
    sort_order = EXCLUDED.sort_order,
    is_visible = EXCLUDED.is_visible,
    updated_at = now()
WHERE custom_sections.user_id = EXCLUDED.user_id;

-- name: HydrateCustomSectionEntry :exec
INSERT INTO custom_section_entries (id, section_id, user_id, title, subtitle, description, start_date, end_date, url, sort_order, is_visible)
VALUES (@id, @section_id, @user_id, @title, @subtitle, @description, @start_date, @end_date, @url, @sort_order, @is_visible)
ON CONFLICT (id) DO UPDATE SET
    section_id = EXCLUDED.section_id,
    title = EXCLUDED.title,
    subtitle = EXCLUDED.subtitle,
    description = EXCLUDED.description,
    start_date = EXCLUDED.start_date,
    end_date = EXCLUDED.end_date,
    url = EXCLUDED.url,
    sort_order = EXCLUDED.sort_order,
    is_visible = EXCLUDED.is_visible,
    updated_at = now()
WHERE custom_section_entries.user_id = EXCLUDED.user_id;

-- ===================== BULK FETCH FOR SERIALIZATION =====================
-- These queries avoid N+1 when serializing all user data for cloud sync.

-- name: ListAllAccomplishmentSkillsByUserID :many
-- Returns all accomplishment-skill links for a user (joins through accomplishments).
SELECT acs.accomplishment_id, acs.skill_id
FROM accomplishment_skills acs
JOIN accomplishments a ON a.id = acs.accomplishment_id
WHERE a.user_id = @user_id;

-- name: ListAllGeneratedCVsByUserID :many
-- Returns all generated CVs for a user (joins through job_applications).
SELECT g.id, g.job_application_id, g.user_id, g.template_id, g.cv_content,
       g.cv_html, g.selected_accomplishment_ids, g.selected_detail_ids,
       g.ai_model_used, g.input_tokens, g.output_tokens, g.total_cost,
       g.generation_time_ms, g.created_at
FROM generated_cvs g
JOIN job_applications j ON j.id = g.job_application_id
WHERE j.user_id = @user_id
ORDER BY g.created_at DESC;

-- name: ListAllCustomSectionEntriesByUserID :many
-- Returns all custom section entries for a user (joins through custom_sections).
SELECT e.id, e.section_id, e.user_id, e.title, e.subtitle, e.description,
       e.start_date, e.end_date, e.url, e.sort_order, e.created_at, e.updated_at, e.is_visible
FROM custom_section_entries e
JOIN custom_sections s ON s.id = e.section_id
WHERE s.user_id = @user_id
ORDER BY e.sort_order ASC, e.created_at ASC;
