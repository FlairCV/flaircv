// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"context"

	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/flaircv/flaircv/backend/internal/config"
	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/flaircv/flaircv/backend/internal/handler"
	"github.com/flaircv/flaircv/backend/internal/jobs"
	"github.com/flaircv/flaircv/backend/internal/ratelimit"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

// experienceLinkDeps is what the full experience link feature needs.
// Enterprise only; the OSS wiring ignores it.
type experienceLinkDeps struct {
	WorkerCtx       context.Context
	Pool            *pgxpool.Pool
	Queries         *repository.Queries
	Encryptor       *crypto.Encryptor
	Config          *config.Holder
	RateLimiter     ratelimit.RateLimiter
	AuditLogger     audit.Logger
	CVTemplates     *service.CVTemplateService
	CVGeneration    *service.CVGenerationService
	JobApplications *service.JobApplicationService
}

// experienceLinkWiring is what the feature contributes to the server.
type experienceLinkWiring struct {
	API handler.ExperienceLinkAPI
	// RegisterRoutes adds the routes that live outside the OpenAPI spec.
	RegisterRoutes func(e *echo.Echo)
	Jobs           []jobs.Reporter
}
