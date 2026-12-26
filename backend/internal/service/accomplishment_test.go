// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestNewAccomplishmentService(t *testing.T) {
	svc := NewAccomplishmentService(nil, nil)
	assert.NotNil(t, svc)
}

func TestAccomplishmentData_StructFields(t *testing.T) {
	expID := uuid.New()
	data := AccomplishmentData{
		ID:           uuid.New(),
		ExperienceID: &expID,
		Description:  "Built a distributed cache",
		Impact:       "Reduced latency by 50%",
		Category:     "engineering",
		Tags:         []string{"go", "redis"},
		SortOrder:    1,
	}

	assert.Equal(t, &expID, data.ExperienceID)
	assert.Equal(t, "Built a distributed cache", data.Description)
	assert.Equal(t, "Reduced latency by 50%", data.Impact)
	assert.Equal(t, "engineering", data.Category)
	assert.Equal(t, []string{"go", "redis"}, data.Tags)
	assert.Equal(t, 1, data.SortOrder)
}

func TestAccomplishmentData_NilExperienceID(t *testing.T) {
	data := AccomplishmentData{
		Description: "Open source contribution",
	}
	assert.Nil(t, data.ExperienceID)
}

func TestCreateAccomplishmentInput_StructFields(t *testing.T) {
	expID := uuid.New()
	impact := "Saved $500k"
	category := "cost-savings"
	input := CreateAccomplishmentInput{
		ExperienceID: &expID,
		Description:  "Optimized infra",
		Impact:       &impact,
		Category:     &category,
		Tags:         []string{"infra", "cost"},
	}

	assert.Equal(t, &expID, input.ExperienceID)
	assert.Equal(t, "Optimized infra", input.Description)
	assert.Equal(t, &impact, input.Impact)
	assert.Equal(t, &category, input.Category)
	assert.Equal(t, []string{"infra", "cost"}, input.Tags)
}

func TestUpdateAccomplishmentInput_StructFields(t *testing.T) {
	desc := "Updated desc"
	impact := "New impact"
	category := "leadership"
	tags := []string{"management"}

	input := UpdateAccomplishmentInput{
		Description: &desc,
		Impact:      &impact,
		Category:    &category,
		Tags:        &tags,
	}

	assert.Equal(t, &desc, input.Description)
	assert.Equal(t, &impact, input.Impact)
	assert.Equal(t, &category, input.Category)
	assert.Equal(t, &tags, input.Tags)
}

func TestUpdateAccomplishmentInput_ClearExperienceID(t *testing.T) {
	// Test the double-pointer pattern: **uuid.UUID
	// nil = no change; *nil = clear; *val = set
	var nilPtr *uuid.UUID
	input := UpdateAccomplishmentInput{
		ExperienceID: &nilPtr, // *nil = clear
	}
	assert.NotNil(t, input.ExperienceID) // outer pointer set
	assert.Nil(t, *input.ExperienceID)   // inner pointer nil → clear
}

func TestUpdateAccomplishmentInput_SetExperienceID(t *testing.T) {
	expID := uuid.New()
	ptr := &expID
	input := UpdateAccomplishmentInput{
		ExperienceID: &ptr, // *val = set
	}
	assert.NotNil(t, input.ExperienceID)
	assert.NotNil(t, *input.ExperienceID)
	assert.Equal(t, expID, **input.ExperienceID)
}

func TestListAccomplishmentsFilter_StructFields(t *testing.T) {
	expID := uuid.New()
	filter := ListAccomplishmentsFilter{
		Search:       "golang",
		Category:     "engineering",
		ExperienceID: &expID,
	}

	assert.Equal(t, "golang", filter.Search)
	assert.Equal(t, "engineering", filter.Category)
	assert.Equal(t, &expID, filter.ExperienceID)
}
