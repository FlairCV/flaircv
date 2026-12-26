-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: GetDashboardStats :one
SELECT
    (SELECT COUNT(*) FROM work_experiences we WHERE we.user_id = u.id)::bigint AS experience_count,
    (SELECT COUNT(*) FROM accomplishments a WHERE a.user_id = u.id)::bigint AS accomplishment_count,
    (SELECT COUNT(*) FROM skills s WHERE s.user_id = u.id)::bigint AS skill_count,
    (SELECT COUNT(*) FROM education e WHERE e.user_id = u.id)::bigint AS education_count,
    u.credit_balance
FROM users u
WHERE u.id = $1;
