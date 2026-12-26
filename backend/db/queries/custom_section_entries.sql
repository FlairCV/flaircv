-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: ListCustomSectionEntriesBySectionID :many
SELECT id, section_id, user_id, title, subtitle, description,
       start_date, end_date, url, sort_order, created_at, updated_at, is_visible
FROM custom_section_entries
WHERE section_id = $1 AND user_id = $2
ORDER BY sort_order ASC, created_at ASC;

-- name: GetCustomSectionEntryByID :one
SELECT id, section_id, user_id, title, subtitle, description,
       start_date, end_date, url, sort_order, created_at, updated_at, is_visible
FROM custom_section_entries
WHERE id = $1 AND user_id = $2
LIMIT 1;

-- name: CreateCustomSectionEntry :one
INSERT INTO custom_section_entries (section_id, user_id, title, subtitle, description,
                                    start_date, end_date, url, sort_order)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, section_id, user_id, title, subtitle, description,
          start_date, end_date, url, sort_order, created_at, updated_at, is_visible;

-- name: UpdateCustomSectionEntry :one
UPDATE custom_section_entries
SET title = $3,
    subtitle = $4,
    description = $5,
    start_date = $6,
    end_date = $7,
    url = $8,
    updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING id, section_id, user_id, title, subtitle, description,
          start_date, end_date, url, sort_order, created_at, updated_at, is_visible;

-- name: DeleteCustomSectionEntry :execrows
DELETE FROM custom_section_entries
WHERE id = $1 AND user_id = $2;

-- name: BulkDeleteCustomSectionEntries :execrows
DELETE FROM custom_section_entries
WHERE id = ANY(@ids::uuid[]) AND user_id = @user_id;

-- name: GetMaxCustomSectionEntrySortOrder :one
SELECT COALESCE(MAX(sort_order), -1)::int AS max_sort_order
FROM custom_section_entries
WHERE section_id = $1 AND user_id = $2;

-- name: ListEntriesForVisibleSections :many
-- Entries that may appear in a generated CV: both the section and the entry
-- must be visible.
SELECT e.id, e.section_id, e.user_id, e.title, e.subtitle, e.description,
       e.start_date, e.end_date, e.url, e.sort_order, e.created_at, e.updated_at, e.is_visible
FROM custom_section_entries e
JOIN custom_sections s ON s.id = e.section_id
WHERE s.user_id = $1 AND s.is_visible = true AND e.is_visible = true
ORDER BY s.sort_order ASC, e.sort_order ASC, e.created_at ASC;

-- name: SetCustomSectionEntryVisibility :one
UPDATE custom_section_entries
SET is_visible = $3, updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING id, section_id, user_id, title, subtitle, description,
          start_date, end_date, url, sort_order, created_at, updated_at, is_visible;
