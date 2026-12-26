// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"net/http"

	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/labstack/echo/v4"
)

// TemplateSyncHandler exposes the sync status for the frontend.
type TemplateSyncHandler struct {
	syncService *service.TemplateSyncService
}

// NewTemplateSyncHandler creates a new handler. syncService may be nil.
func NewTemplateSyncHandler(syncService *service.TemplateSyncService) *TemplateSyncHandler {
	return &TemplateSyncHandler{syncService: syncService}
}

// GetStatus returns the current template sync status.
func (h *TemplateSyncHandler) GetStatus(c echo.Context) error {
	if h.syncService == nil || !h.syncService.IsConfigured() {
		return c.JSON(http.StatusOK, map[string]any{"configured": false})
	}

	resp := map[string]any{
		"configured": true,
		"last_sync":  h.syncService.LastSync(),
	}
	if err := h.syncService.LastError(); err != nil {
		resp["error"] = err.Error()
	}
	return c.JSON(http.StatusOK, resp)
}
