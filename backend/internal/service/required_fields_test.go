// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flaircv/flaircv/backend/internal/domain"
)

func TestRequireNotEmptied(t *testing.T) {
	assert.NoError(t, requireNotEmptied("job title", nil), "nil means no change")
	assert.NoError(t, requireNotEmptied("job title", strPtr("Lead")))

	for _, empty := range []string{"", "   ", "\t\n"} {
		err := requireNotEmptied("job title", strPtr(empty))
		require.ErrorIs(t, err, domain.ErrValidation)
		assert.Contains(t, err.Error(), "job title cannot be empty")
	}
}

// Required fields are rejected before any database access, so these run
// against services with no queries.
func TestUpdates_RejectEmptiedRequiredFields(t *testing.T) {
	ctx := context.Background()
	user, id := uuid.New(), uuid.New()

	_, err := (&ExperienceService{}).UpdateExperience(ctx, user, id, UpdateExperienceInput{JobTitle: strPtr("")})
	assert.ErrorIs(t, err, domain.ErrValidation)
	_, err = (&ExperienceService{}).UpdateExperience(ctx, user, id, UpdateExperienceInput{CompanyName: strPtr(" ")})
	assert.ErrorIs(t, err, domain.ErrValidation)
	_, err = (&ExperienceService{}).UpdateExperience(ctx, user, id, UpdateExperienceInput{StartDate: strPtr("")})
	assert.ErrorIs(t, err, domain.ErrValidation)

	_, err = (&EducationService{}).UpdateEducation(ctx, user, id, UpdateEducationInput{Institution: strPtr("")})
	assert.ErrorIs(t, err, domain.ErrValidation)

	_, err = (&AccomplishmentService{}).UpdateAccomplishment(ctx, user, id, UpdateAccomplishmentInput{Description: strPtr("")})
	assert.ErrorIs(t, err, domain.ErrValidation)
}
