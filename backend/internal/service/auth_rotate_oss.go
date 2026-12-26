// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package service

import (
	"context"
	"fmt"
	"time"

	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/jackc/pgx/v5/pgtype"
)

// rotateSession issues the replacement token pair during a refresh. It stores
// the new refresh token and returns the matching access token.
func (s *AuthService) rotateSession(ctx context.Context, qtx *repository.Queries, in rotateInput) (string, error) {
	accessToken, err := s.tokenManager.GenerateAccessToken(in.UserUUID, "user", in.EmailVerified)
	if err != nil {
		return "", fmt.Errorf("generating access token: %w", err)
	}

	_, err = qtx.CreateRefreshToken(ctx, repository.CreateRefreshTokenParams{
		UserID:    in.UserID,
		TokenHash: in.NewTokenHash,
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(s.refreshTokenTTL), Valid: true},
	})
	if err != nil {
		return "", fmt.Errorf("storing new refresh token: %w", err)
	}

	return accessToken, nil
}
