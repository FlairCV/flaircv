// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"io"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/billing"
	"github.com/flaircv/flaircv/backend/internal/middleware"
)

// BillingHandler implements the billing endpoints of api.ServerInterface.
type BillingHandler struct {
	billingProvider billing.BillingProvider
}

// NewBillingHandler creates a new billing handler.
func NewBillingHandler(billingProvider billing.BillingProvider) *BillingHandler {
	return &BillingHandler{billingProvider: billingProvider}
}

// PurchaseCredits handles POST /api/v1/credits/purchase.
func (h *BillingHandler) PurchaseCredits(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var body api.PurchaseCreditRequest
	if err := c.Bind(&body); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	successURL := ""
	if body.SuccessUrl != nil {
		successURL = *body.SuccessUrl
	}
	cancelURL := ""
	if body.CancelUrl != nil {
		cancelURL = *body.CancelUrl
	}

	result, err := h.billingProvider.CreateCheckoutSession(
		c.Request().Context(),
		userID,
		string(body.PackId),
		successURL,
		cancelURL,
	)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.PurchaseCreditResponse{
		Data: struct {
			CheckoutUrl string `json:"checkout_url"`
			SessionId   string `json:"session_id"`
		}{
			CheckoutUrl: result.CheckoutURL,
			SessionId:   result.SessionID,
		},
	})
}

// HandleStripeWebhook handles POST /webhooks/stripe.
func (h *BillingHandler) HandleStripeWebhook(c echo.Context) error {
	// Read raw body for signature verification.
	payload, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "failed to read request body")
	}

	signature := c.Request().Header.Get("Stripe-Signature")
	if signature == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "missing Stripe-Signature header")
	}

	_, err = h.billingProvider.HandleWebhook(c.Request().Context(), payload, signature)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, map[string]bool{"received": true})
}
