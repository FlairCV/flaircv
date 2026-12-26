-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- name: CreateCreditTransaction :one
INSERT INTO credit_transactions (
    user_id,
    type,
    amount,
    balance_after,
    description,
    expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING id, user_id, type, amount, balance_after, description, expires_at, created_at;

-- name: CreateConsumptionTransaction :one
INSERT INTO credit_transactions (
    user_id,
    type,
    amount,
    balance_after,
    operation_type,
    generated_cv_id,
    ai_cost_actual,
    input_tokens_total,
    output_tokens_total,
    description
) VALUES (
    $1, 'consumption', $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING id, user_id, type, amount, balance_after, operation_type,
          generated_cv_id, ai_cost_actual, input_tokens_total, output_tokens_total,
          description, created_at;


-- name: ListCreditTransactions :many
SELECT
    id,
    user_id,
    type,
    amount,
    balance_after,
    operation_type,
    generated_cv_id,
    ai_cost_actual,
    input_tokens_total,
    output_tokens_total,
    description,
    expires_at,
    created_at
FROM credit_transactions
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountCreditTransactions :one
SELECT COUNT(*) FROM credit_transactions WHERE user_id = $1;

-- name: GetUserCreditBalance :one
SELECT credit_balance FROM users WHERE id = $1;

-- name: CreatePurchaseTransaction :one
INSERT INTO credit_transactions (
    user_id,
    type,
    amount,
    balance_after,
    stripe_payment_id,
    stripe_payment_intent_id,
    stripe_fee,
    description,
    expires_at
) VALUES (
    $1, 'purchase', $2, $3, $4, $5, $6, $7, $8
)
RETURNING id, user_id, type, amount, balance_after, stripe_payment_id,
          stripe_payment_intent_id, stripe_fee, description, expires_at, created_at;


-- name: GetPurchaseTransactionByStripeID :one
SELECT
    id,
    user_id,
    amount,
    balance_after,
    stripe_payment_id,
    stripe_payment_intent_id,
    stripe_fee,
    description,
    created_at
FROM credit_transactions
WHERE stripe_payment_id = $1
LIMIT 1;

-- name: AddUserCreditBalance :one
UPDATE users
SET credit_balance = credit_balance + $2, updated_at = now()
WHERE id = $1
RETURNING credit_balance;

-- name: DeductUserCreditBalance :one
UPDATE users
SET credit_balance = credit_balance - $2, updated_at = now()
WHERE id = $1
RETURNING credit_balance;

