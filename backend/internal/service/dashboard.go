// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
)

// DashboardData holds the dashboard summary stats returned to the caller.
type DashboardData struct {
	ExperienceCount     int
	AccomplishmentCount int
	SkillCount          int
	EducationCount      int
	CreditBalance       string
}

// DashboardService handles dashboard business logic.
type DashboardService struct {
	queries *repository.Queries
}

// NewDashboardService creates a new dashboard service.
func NewDashboardService(queries *repository.Queries) *DashboardService {
	return &DashboardService{queries: queries}
}

// GetDashboard returns summary statistics for the given user.
func (s *DashboardService) GetDashboard(ctx context.Context, userID uuid.UUID) (*DashboardData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	row, err := s.queries.GetDashboardStats(ctx, pgUserID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: user not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting dashboard stats: %w", err)
	}

	return &DashboardData{
		ExperienceCount:     int(row.ExperienceCount),
		AccomplishmentCount: int(row.AccomplishmentCount),
		SkillCount:          int(row.SkillCount),
		EducationCount:      int(row.EducationCount),
		CreditBalance:       numericToString(row.CreditBalance),
	}, nil
}
