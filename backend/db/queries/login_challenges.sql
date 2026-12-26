-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: CreateLoginChallenge :one
INSERT INTO login_challenges (
    user_id,
    token_hash,
    code_hash,
    expires_at
) VALUES (
    $1, $2, $3, $4
)
RETURNING id, user_id, token_hash, code_hash, attempts, send_count, last_sent_at, expires_at, used_at, created_at;

-- name: GetLoginChallengeByTokenHash :one
SELECT id, user_id, token_hash, code_hash, attempts, send_count, last_sent_at, expires_at, used_at, created_at
FROM login_challenges
WHERE token_hash = $1
LIMIT 1;

-- name: IncrementLoginChallengeAttempts :one
-- Atomic: concurrent guesses each see a distinct, monotonically increasing
-- count, so the attempt cap holds even when requests race.
UPDATE login_challenges
SET attempts = attempts + 1
WHERE id = $1
RETURNING attempts;

-- name: ConsumeLoginChallenge :execrows
-- Single-use: returns 0 rows if another request already consumed it.
UPDATE login_challenges
SET used_at = now()
WHERE id = $1 AND used_at IS NULL;

-- name: InvalidateLoginChallengesForUser :exec
UPDATE login_challenges
SET used_at = now()
WHERE user_id = $1 AND used_at IS NULL;

-- name: ReissueLoginChallengeCode :exec
-- A resend replaces the code and restarts the expiry; the attempt count is
-- deliberately kept, so resending is not a way around the guess cap.
UPDATE login_challenges
SET code_hash = $2,
    send_count = send_count + 1,
    last_sent_at = now(),
    expires_at = $3
WHERE id = $1;

-- name: DeleteStaleLoginChallenges :execrows
-- Challenges live for minutes; anything past the retention window is noise.
DELETE FROM login_challenges
WHERE expires_at < now() - sqlc.arg(retention)::interval;
