// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/service"
)

// NotificationHandler implements the notification methods of api.ServerInterface.
type NotificationHandler struct {
	notificationService *service.NotificationService
}

// NewNotificationHandler creates a new notification handler.
func NewNotificationHandler(notificationService *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notificationService: notificationService}
}

// GetNotifications handles GET /api/v1/notifications.
func (h *NotificationHandler) GetNotifications(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	result, err := h.notificationService.GetNotifications(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	items := make([]api.NotificationItem, len(result.Items))
	for i, item := range result.Items {
		items[i] = api.NotificationItem{
			Id:          item.ID,
			Type:        api.NotificationItemType(item.Type),
			Title:       item.Title,
			Description: item.Description,
			ActionUrl:   item.ActionURL,
			Dismissable: item.Dismissable,
		}
	}

	return c.JSON(http.StatusOK, api.NotificationsResponse{
		Data: struct {
			Items       []api.NotificationItem `json:"items"`
			UnreadCount int                    `json:"unread_count"`
		}{
			Items:       items,
			UnreadCount: result.UnreadCount,
		},
	})
}

// DismissNotification handles POST /api/v1/notifications/{id}/dismiss.
func (h *NotificationHandler) DismissNotification(c echo.Context, id string) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.notificationService.DismissNotification(c.Request().Context(), userID, id); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.MessageResponse{
		Data: struct {
			Message string `json:"message"`
		}{
			Message: "Notification dismissed.",
		},
	})
}

// GetNotificationPreferences handles GET /api/v1/settings/notification-preferences.
func (h *NotificationHandler) GetNotificationPreferences(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	prefs, err := h.notificationService.GetNotificationPreferences(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.NotificationPreferencesResponse{
		Data: api.NotificationPreferences{
			CvGeneration: prefs.CVGeneration,
			LowCredit:    prefs.LowCredit,
			CreditExpiry: prefs.CreditExpiry,
		},
	})
}

// UpdateNotificationPreferences handles PUT /api/v1/settings/notification-preferences.
func (h *NotificationHandler) UpdateNotificationPreferences(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.UpdateNotificationPreferencesRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	ctx := c.Request().Context()

	// credit_expiry is optional, so an older client saving its settings must not
	// switch reminders off: keep the stored value unless the request sets it.
	current, err := h.notificationService.GetNotificationPreferences(ctx, userID)
	if err != nil {
		return err
	}

	prefs := service.NotificationPreferences{
		CVGeneration: req.CvGeneration,
		LowCredit:    req.LowCredit,
		CreditExpiry: current.CreditExpiry,
	}
	if req.CreditExpiry != nil {
		prefs.CreditExpiry = *req.CreditExpiry
	}

	if err := h.notificationService.UpdateNotificationPreferences(ctx, userID, prefs); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.NotificationPreferencesResponse{
		Data: api.NotificationPreferences{
			CvGeneration: prefs.CVGeneration,
			LowCredit:    prefs.LowCredit,
			CreditExpiry: prefs.CreditExpiry,
		},
	})
}
