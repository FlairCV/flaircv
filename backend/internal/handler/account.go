// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/gdpr"
	"github.com/flaircv/flaircv/backend/internal/middleware"
)

// AccountHandler implements the account deletion methods of api.ServerInterface.
type AccountHandler struct {
	deletionService gdpr.AccountDeletionService
}

// NewAccountHandler creates a new account handler.
func NewAccountHandler(deletionService gdpr.AccountDeletionService) *AccountHandler {
	return &AccountHandler{deletionService: deletionService}
}

// GetAccountDeletionStatus handles GET /api/v1/account/deletion.
func (h *AccountHandler) GetAccountDeletionStatus(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	status, err := h.deletionService.GetStatus(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, statusToResponse(status))
}

// RequestAccountDeletion handles DELETE /api/v1/account/deletion.
func (h *AccountHandler) RequestAccountDeletion(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	status, err := h.deletionService.RequestDeletion(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, statusToResponse(status))
}

// CancelAccountDeletion handles POST /api/v1/account/cancel-deletion.
func (h *AccountHandler) CancelAccountDeletion(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.deletionService.CancelDeletion(c.Request().Context(), userID); err != nil {
		return err // Delegate to centralized error responder.
	}

	return c.JSON(http.StatusOK, api.MessageResponse{
		Data: struct {
			Message string `json:"message"`
		}{
			Message: "account deletion cancelled",
		},
	})
}

// statusToResponse converts a GDPR DeletionStatus to the OpenAPI response type.
func statusToResponse(s *gdpr.DeletionStatus) api.AccountDeletionStatusResponse {
	resp := api.AccountDeletionStatusResponse{}
	resp.Data.DeletionPending = s.DeletionPending
	resp.Data.HasGracePeriod = s.HasGracePeriod
	resp.Data.CanCancel = s.CanCancel
	resp.Data.EditionSupported = s.EditionSupported

	if s.RequestedAt != "" {
		resp.Data.RequestedAt = &s.RequestedAt
	}
	if s.ScheduledAt != "" {
		resp.Data.ScheduledAt = &s.ScheduledAt
	}
	if s.GracePeriodEnds != "" {
		resp.Data.GracePeriodEnds = &s.GracePeriodEnds
	}

	return resp
}
