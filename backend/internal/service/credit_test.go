// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestNewCreditService(t *testing.T) {
	svc := NewCreditService(nil)
	assert.NotNil(t, svc)
}

func TestCreditOverview_StructFields(t *testing.T) {
	overview := CreditOverview{
		Balance: "25.5000",
		Transactions: []CreditTransactionItem{
			{
				ID:           uuid.New(),
				Type:         "consumption",
				Amount:       "-0.2500",
				BalanceAfter: "24.7500",
				CreatedAt:    time.Now(),
			},
		},
		TotalTransactions: 42,
	}

	assert.Equal(t, "25.5000", overview.Balance)
	assert.Len(t, overview.Transactions, 1)
	assert.Equal(t, int64(42), overview.TotalTransactions)
}

func TestCreditTransactionItem_StructFields(t *testing.T) {
	t.Run("with optional fields", func(t *testing.T) {
		opType := "cv_generation"
		desc := "CV generation"
		inputTokens := int32(500)
		outputTokens := int32(1000)

		item := CreditTransactionItem{
			ID:            uuid.New(),
			Type:          "consumption",
			Amount:        "-0.2500",
			BalanceAfter:  "9.7500",
			OperationType: &opType,
			Description:   &desc,
			InputTokens:   &inputTokens,
			OutputTokens:  &outputTokens,
			CreatedAt:     time.Now(),
		}

		assert.Equal(t, "consumption", item.Type)
		assert.Equal(t, "-0.2500", item.Amount)
		assert.NotNil(t, item.OperationType)
		assert.Equal(t, "cv_generation", *item.OperationType)
		assert.NotNil(t, item.InputTokens)
		assert.Equal(t, int32(500), *item.InputTokens)
	})

	t.Run("without optional fields", func(t *testing.T) {
		item := CreditTransactionItem{
			ID:           uuid.New(),
			Type:         "signup_bonus",
			Amount:       "1.0000",
			BalanceAfter: "1.0000",
			CreatedAt:    time.Now(),
		}

		assert.Nil(t, item.OperationType)
		assert.Nil(t, item.Description)
		assert.Nil(t, item.InputTokens)
		assert.Nil(t, item.OutputTokens)
	})
}

func TestOperationPriceItem_StructFields(t *testing.T) {
	item := OperationPriceItem{
		ID:        "cv_generation",
		Name:      "CV Generation",
		Price:     "0.2500",
		ByokPrice: "0.0000",
	}

	assert.Equal(t, "cv_generation", item.ID)
	assert.Equal(t, "CV Generation", item.Name)
	assert.Equal(t, "0.2500", item.Price)
	assert.Equal(t, "0.0000", item.ByokPrice)
}
