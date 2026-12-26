// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"net/http"
	"time"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/labstack/echo/v4"
)

// CreditHandler implements the credit methods of api.ServerInterface.
type CreditHandler struct {
	creditService *service.CreditService
}

// NewCreditHandler creates a new credit handler.
func NewCreditHandler(creditService *service.CreditService) *CreditHandler {
	return &CreditHandler{creditService: creditService}
}

// GetCredits handles GET /api/v1/credits.
func (h *CreditHandler) GetCredits(c echo.Context, params api.GetCreditsParams) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	limit := int32(20)
	if params.Limit != nil && *params.Limit > 0 {
		limit = int32(*params.Limit)
		if limit > 100 {
			limit = 100
		}
	}

	offset := int32(0)
	if params.Offset != nil && *params.Offset >= 0 {
		offset = int32(*params.Offset)
	}

	overview, err := h.creditService.GetCredits(c.Request().Context(), userID, limit, offset)
	if err != nil {
		return err
	}

	transactions := make([]api.CreditTransaction, 0, len(overview.Transactions))
	for _, t := range overview.Transactions {
		txn := api.CreditTransaction{
			Id:           t.ID,
			Type:         api.CreditTransactionType(t.Type),
			Amount:       t.Amount,
			BalanceAfter: t.BalanceAfter,
			CreatedAt:    t.CreatedAt,
		}

		if t.OperationType != nil {
			txn.OperationType = t.OperationType
		}

		if t.Description != nil {
			txn.Description = t.Description
		}

		if t.InputTokens != nil {
			v := int(*t.InputTokens)
			txn.InputTokens = &v
		}

		if t.OutputTokens != nil {
			v := int(*t.OutputTokens)
			txn.OutputTokens = &v
		}

		txn.ExpiresAt = t.ExpiresAt

		transactions = append(transactions, txn)
	}

	var nextExpiry *struct {
		Amount    string    `json:"amount"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if overview.NextExpiry != nil {
		nextExpiry = &struct {
			Amount    string    `json:"amount"`
			ExpiresAt time.Time `json:"expires_at"`
		}{
			Amount:    overview.NextExpiry.Amount,
			ExpiresAt: overview.NextExpiry.ExpiresAt,
		}
	}

	return c.JSON(http.StatusOK, api.CreditsResponse{
		Data: struct {
			Balance    string `json:"balance"`
			NextExpiry *struct {
				Amount    string    `json:"amount"`
				ExpiresAt time.Time `json:"expires_at"`
			} `json:"next_expiry"`
			TotalExpiring30d  string                  `json:"total_expiring_30d"`
			TotalTransactions int                     `json:"total_transactions"`
			Transactions      []api.CreditTransaction `json:"transactions"`
		}{
			Balance:           overview.Balance,
			NextExpiry:        nextExpiry,
			TotalExpiring30d:  overview.TotalExpiring30d,
			Transactions:      transactions,
			TotalTransactions: int(overview.TotalTransactions),
		},
	})
}

// GetOperationPrices handles GET /api/v1/credits/prices.
func (h *CreditHandler) GetOperationPrices(c echo.Context) error {
	prices, err := h.creditService.GetOperationPrices(c.Request().Context())
	if err != nil {
		return err
	}

	apiPrices := make([]api.OperationPrice, 0, len(prices))
	for _, p := range prices {
		apiPrices = append(apiPrices, api.OperationPrice{
			Id:        p.ID,
			Name:      p.Name,
			Price:     p.Price,
			ByokPrice: p.ByokPrice,
		})
	}

	return c.JSON(http.StatusOK, api.OperationPriceListResponse{
		Data: apiPrices,
	})
}
