// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewProfileService(t *testing.T) {
	svc := NewProfileService(nil, nil, nil)
	assert.NotNil(t, svc)
}

func TestProfileData_StructFields(t *testing.T) {
	id := uuid.New()
	now := time.Now()
	photoJSON := json.RawMessage(`{"size":100}`)

	data := ProfileData{
		ID:                  id,
		Email:               "user@example.com",
		Name:                "John Doe",
		Phone:               "+1234567890",
		Address:             "123 Main St",
		ProfessionalSummary: "Senior dev with 10 years",
		LinkedinURL:         "https://linkedin.com/in/johndoe",
		GithubURL:           "https://github.com/johndoe",
		PortfolioURL:        "https://johndoe.com",
		PhotoURL:            "https://example.com/photo.jpg",
		PhotoSettings:       photoJSON,
		AiProvider:          "openai",
		CreditBalance:       "10.0000",
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	assert.Equal(t, id, data.ID)
	assert.Equal(t, "user@example.com", data.Email)
	assert.Equal(t, "John Doe", data.Name)
	assert.Equal(t, "+1234567890", data.Phone)
	assert.Equal(t, "123 Main St", data.Address)
	assert.Equal(t, "Senior dev with 10 years", data.ProfessionalSummary)
	assert.Equal(t, "https://linkedin.com/in/johndoe", data.LinkedinURL)
	assert.Equal(t, "https://github.com/johndoe", data.GithubURL)
	assert.Equal(t, "https://johndoe.com", data.PortfolioURL)
	assert.Equal(t, "https://example.com/photo.jpg", data.PhotoURL)
	assert.Equal(t, photoJSON, data.PhotoSettings)
	assert.Equal(t, "openai", data.AiProvider)
	assert.Equal(t, "10.0000", data.CreditBalance)
}

func TestUpdateProfileInput_StructFields(t *testing.T) {
	t.Run("all nil", func(t *testing.T) {
		input := UpdateProfileInput{}
		assert.Nil(t, input.Name)
		assert.Nil(t, input.Phone)
		assert.Nil(t, input.Address)
		assert.Nil(t, input.ProfessionalSummary)
		assert.Nil(t, input.LinkedinURL)
		assert.Nil(t, input.GithubURL)
		assert.Nil(t, input.PortfolioURL)
		assert.Nil(t, input.PhotoURL)
		assert.Nil(t, input.PhotoSettings)
	})

	t.Run("partial update", func(t *testing.T) {
		name := "Jane"
		phone := "+9876543210"
		input := UpdateProfileInput{
			Name:  &name,
			Phone: &phone,
		}
		require.NotNil(t, input.Name)
		assert.Equal(t, "Jane", *input.Name)
		require.NotNil(t, input.Phone)
		assert.Equal(t, "+9876543210", *input.Phone)
		assert.Nil(t, input.Address)
	})
}
