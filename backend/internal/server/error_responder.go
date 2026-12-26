// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package server

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/labstack/echo/v4"
)

// errorResponse is the standard error envelope returned by all API endpoints.
type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// ErrorResponder is the centralized error handler for Echo.
// It maps domain sentinel errors to HTTP status codes in one place.
func ErrorResponder(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	var (
		httpStatus int
		code       string
		message    string
	)

	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpStatus = http.StatusNotFound
		code = "NOT_FOUND"
		message = "The requested resource was not found."

	case errors.Is(err, domain.ErrDuplicate):
		httpStatus = http.StatusConflict
		code = "DUPLICATE"
		message = "A resource with this identifier already exists."

	case errors.Is(err, domain.ErrForbidden):
		httpStatus = http.StatusForbidden
		code = "FORBIDDEN"
		message = "You do not have permission to perform this action."

	case errors.Is(err, domain.ErrValidation):
		httpStatus = http.StatusBadRequest
		code = "VALIDATION_ERROR"
		message = err.Error()

	case errors.Is(err, domain.ErrConflict):
		httpStatus = http.StatusConflict
		code = "CONFLICT"
		message = "The request conflicts with the current state."

	case errors.Is(err, domain.ErrUnauthorized):
		httpStatus = http.StatusUnauthorized
		code = "UNAUTHORIZED"
		message = "Authentication is required."

	case errors.Is(err, domain.ErrInsufficientCredits):
		httpStatus = http.StatusPaymentRequired
		code = "INSUFFICIENT_CREDITS"
		message = err.Error()

	case errors.Is(err, domain.ErrNotAvailable):
		httpStatus = http.StatusNotImplemented
		code = "NOT_AVAILABLE"
		message = "This feature is not available in the current edition."

	case errors.Is(err, domain.ErrRateLimited):
		httpStatus = http.StatusTooManyRequests
		code = "RATE_LIMITED"
		message = "Too many requests. Please try again later."

	case errors.Is(err, domain.ErrEmailNotVerified):
		httpStatus = http.StatusForbidden
		code = "EMAIL_NOT_VERIFIED"
		message = "Please verify your email address before using the application."

	case errors.Is(err, domain.ErrInternal):
		httpStatus = http.StatusInternalServerError
		code = "INTERNAL_ERROR"
		message = "An internal error occurred. Please try again."
		slog.Error("internal error",
			slog.String("error", err.Error()),
		)

	default:
		if status, msg, ok := aiProviderFailure(err); ok {
			httpStatus, code, message = status, "AI_PROVIDER_ERROR", msg
			slog.Warn("AI provider call failed", slog.String("error", err.Error()))
			break
		}
		// Check if it's an Echo HTTP error
		var echoErr *echo.HTTPError
		if errors.As(err, &echoErr) {
			httpStatus = echoErr.Code
			code = "HTTP_ERROR"
			if msg, ok := echoErr.Message.(string); ok {
				message = msg
			} else {
				message = http.StatusText(echoErr.Code)
			}
		} else {
			// Unknown error — log full details server-side, return generic message to client.
			httpStatus = http.StatusInternalServerError
			code = "INTERNAL_ERROR"
			message = "An unexpected error occurred. Please try again."
			slog.Error("unhandled error",
				slog.String("error", err.Error()),
			)
		}
	}

	resp := errorResponse{
		Error: errorBody{
			Code:    code,
			Message: message,
		},
	}

	if jsonErr := c.JSON(httpStatus, resp); jsonErr != nil {
		slog.Error("failed to write error response",
			slog.String("error", jsonErr.Error()),
		)
	}
}
