// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/flaircv/flaircv/backend/internal/config"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/flaircv/flaircv/backend/internal/service"
)

// syncTemplatesOnStartup clones/pulls the public templates git repo and syncs
// prompts, CV templates, and banned words into the database.
// Returns the service instance for status queries (nil if not configured).
func syncTemplatesOnStartup(queries *repository.Queries, cfg *config.Config) *service.TemplateSyncService {
	if cfg.TemplatesRepoURL == "" {
		return nil
	}

	svc := service.NewTemplateSyncService(queries, cfg.TemplatesRepoURL, cfg.TemplatesRepoPath, cfg.TemplatesRepoBranch)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := svc.SyncOnStartup(ctx); err != nil {
		slog.Warn("template sync failed on startup — app will use existing database templates",
			slog.String("error", err.Error()),
		)
	}

	return svc
}
