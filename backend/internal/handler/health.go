// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/flaircv/flaircv/backend/internal/buildinfo"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

// HealthHandler serves Kubernetes liveness and readiness probes.
type HealthHandler struct {
	pool *pgxpool.Pool
}

// NewHealthHandler creates a new health check handler.
func NewHealthHandler(pool *pgxpool.Pool) *HealthHandler {
	return &HealthHandler{pool: pool}
}

// healthResponse is the JSON response for health endpoints.
type healthResponse struct {
	Status    string `json:"status"`
	Version   string `json:"version"`
	Edition   string `json:"edition"`
	Commit    string `json:"commit,omitempty"`
	Timestamp string `json:"timestamp"`
}

// Healthz is the liveness probe. Returns 200 if the process is running.
func (h *HealthHandler) Healthz(c echo.Context) error {
	return c.JSON(http.StatusOK, healthResponse{
		Status:    "ok",
		Version:   buildinfo.Version,
		Edition:   buildinfo.Edition,
		Commit:    buildinfo.Commit,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

// Readyz is the readiness probe. Returns 200 if DB connections are healthy.
func (h *HealthHandler) Readyz(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 3*time.Second)
	defer cancel()

	if err := h.pool.Ping(ctx); err != nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]interface{}{
			"error": map[string]string{
				"code":    "SERVICE_UNAVAILABLE",
				"message": "Database connection is not healthy.",
			},
		})
	}

	return c.JSON(http.StatusOK, healthResponse{
		Status:    "ok",
		Version:   buildinfo.Version,
		Edition:   buildinfo.Edition,
		Commit:    buildinfo.Commit,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}
