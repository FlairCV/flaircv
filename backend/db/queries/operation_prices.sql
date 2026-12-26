-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: ListOperationPrices :many
SELECT
    id,
    name,
    price,
    byok_price,
    is_active,
    updated_at
FROM operation_prices
WHERE is_active = true
ORDER BY name;

-- name: GetOperationPriceByID :one
SELECT
    id,
    name,
    price,
    byok_price,
    is_active,
    updated_at
FROM operation_prices
WHERE id = $1;

-- name: UpdateOperationPrice :exec
UPDATE operation_prices
SET price = $2,
    byok_price = $3,
    updated_at = now(),
    updated_by = $4
WHERE id = $1;
