// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package platform

import (
	"context"
	"time"

	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/flaircv/flaircv/backend/internal/email"
	"github.com/flaircv/flaircv/backend/internal/jobs"
	"github.com/flaircv/flaircv/backend/internal/ratelimit"
	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
)

// DB is the subset of *pgxpool.Pool the platform API needs to run a credit
// adjustment and its ledger and lot writes in a single database transaction.
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// ThumbnailGen is the interface for generating template thumbnails.
// This avoids an import cycle between platform and service packages.
type ThumbnailGen interface {
	GenerateAndStore(ctx context.Context, templateID string, htmlTemplate string) (string, error)
	GenerateAllMissing(ctx context.Context) error
}

// Config holds configuration for the platform admin API.
type Config struct {
	// IPWhitelist is a comma-separated list of allowed IP addresses/CIDRs.
	// Empty means all IPs are allowed (no whitelist enforcement).
	IPWhitelist string

	// RefreshTokenTTL is how long superadmin refresh tokens stay valid.
	RefreshTokenTTL time.Duration

	// RateLimiter throttles superadmin login attempts. May be nil, in which
	// case login falls back to the global IP limiter only.
	RateLimiter ratelimit.RateLimiter

	// PlatformCORSOrigin is the allowed CORS origin for the platform app.
	PlatformCORSOrigin string

	// AuditDatabaseURL is the connection string for the audit database.
	// Used for reading audit events in the platform admin UI.
	AuditDatabaseURL string

	// FrontendURL is the main web application URL, used as the redirect target
	// for admin-initiated token handoff.
	FrontendURL string

	// Encryptor is used for encrypting/decrypting platform AI API keys.
	// Shared with the service layer so platform keys use the same master key.
	Encryptor *crypto.Encryptor

	// TemplatesRepoURL is the git remote URL for the CV templates repository.
	// If empty, git-backed template management is disabled.
	TemplatesRepoURL string

	// TemplatesRepoPath is the local filesystem path where the templates repo is cloned.
	TemplatesRepoPath string

	// TemplatesRepoBranch is the git branch to track (default: "main").
	TemplatesRepoBranch string

	// Git credentials (username, password, SSH key) are loaded via
	// config.LoadExt() in build-tagged code.

	// ThumbnailGenerator generates template thumbnails via headless Chrome.
	// May be nil if Chrome is not available.
	ThumbnailGenerator ThumbnailGen

	// AuditLogger is used for recording admin actions to the audit log.
	// May be nil in non-enterprise builds.
	AuditLogger audit.Logger

	// EmailSender delivers the one-time code that confirms a superadmin
	// login. May be nil in non-enterprise builds.
	EmailSender email.Sender

	// DB runs credit adjustments in a transaction. May be nil in non-enterprise
	// builds.
	DB DB

	// CreditExpiryMonths returns how many months admin-granted credits live for.
	// It is a function so a hot-reloaded config applies to the next grant. May be
	// nil in non-enterprise builds.
	CreditExpiryMonths func() int

	// CronJobs are the background jobs listed on the System page.
	CronJobs []jobs.Reporter
}

// Router registers platform admin API routes on the provided Echo group.
// Implementation is provided by build-tagged code.
type Router interface {
	// Register adds platform admin routes to the given route group.
	// The group should be mounted at /platform/api/v1.
	Register(g *echo.Group)
}
