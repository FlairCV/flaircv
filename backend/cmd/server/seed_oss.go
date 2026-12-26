// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package main

import (
	"context"
	"fmt"
	"log/slog"
	"math/big"

	"github.com/flaircv/flaircv/backend/internal/config"
	"github.com/flaircv/flaircv/backend/internal/pkg/emailutil"
	"github.com/flaircv/flaircv/backend/internal/pkg/hash"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// seedOnStartup creates the first superadmin and the first user when
// FLAIRCV_INITIAL_ADMIN_EMAIL and FLAIRCV_INITIAL_ADMIN_PASSWORD are set and the
// respective tables are empty. This is a one-time bootstrap mechanism for
// first deployment.
//
// The superadmin is used by the platform admin panel (included in
// the OSS schema for forward-compatibility).
// The user row is required for the standard login endpoint (/api/v1/auth/login)
// which queries the users table — without it, login is impossible in the OSS
// edition where self-registration is disabled.
func seedOnStartup(ctx context.Context, queries *repository.Queries, cfg *config.Config) error {
	service.SetServerAIKeys(cfg.AnthropicAPIKey, cfg.OpenAIAPIKey)

	if cfg.InitialAdminEmail == "" || cfg.InitialAdminPassword == "" {
		return nil
	}

	passwordHash, err := hash.HashPassword(cfg.InitialAdminPassword)
	if err != nil {
		return fmt.Errorf("hashing initial admin password: %w", err)
	}

	// Seed superadmin.
	count, err := queries.CountSuperadmins(ctx)
	if err != nil {
		return fmt.Errorf("counting superadmins: %w", err)
	}
	if count == 0 {
		_, err = queries.CreateSuperadmin(ctx, repository.CreateSuperadminParams{
			Email:        cfg.InitialAdminEmail,
			PasswordHash: passwordHash,
			Name:         "Admin",
		})
		if err != nil {
			return fmt.Errorf("creating initial superadmin: %w", err)
		}
		slog.Info("initial superadmin created",
			slog.String("email", cfg.InitialAdminEmail),
		)
	}

	// Seed user (standard login — required for OSS where registration is disabled).
	// Stored normalized: password login lowercases the email it looks up.
	initialUserEmail := emailutil.Normalize(cfg.InitialAdminEmail)
	_, err = queries.GetUserByEmail(ctx, initialUserEmail)
	if err == pgx.ErrNoRows {
		createdUser, createErr := queries.CreateUser(ctx, repository.CreateUserParams{
			Email:          initialUserEmail,
			EmailCanonical: emailutil.Canonical(initialUserEmail),
			PasswordHash:   pgtype.Text{String: passwordHash, Valid: true},
			CreditBalance:  pgtype.Numeric{Valid: true, Int: big.NewInt(0), Exp: 0},
		})
		if createErr != nil {
			return fmt.Errorf("creating initial user: %w", createErr)
		}
		// Mark the seeded admin as email-verified (no verification flow in OSS).
		if markErr := queries.MarkEmailVerified(ctx, createdUser.ID); markErr != nil {
			return fmt.Errorf("marking initial user as verified: %w", markErr)
		}
		slog.Info("initial user created",
			slog.String("email", cfg.InitialAdminEmail),
		)
	} else if err != nil {
		return fmt.Errorf("checking initial user: %w", err)
	}

	return nil
}
