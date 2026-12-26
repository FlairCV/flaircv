// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewDashboardService(t *testing.T) {
	svc := NewDashboardService(nil)
	assert.NotNil(t, svc)
}

func TestDashboardData_StructFields(t *testing.T) {
	data := DashboardData{
		ExperienceCount:     5,
		AccomplishmentCount: 12,
		SkillCount:          20,
		EducationCount:      3,
		CreditBalance:       "10.0000",
	}

	assert.Equal(t, 5, data.ExperienceCount)
	assert.Equal(t, 12, data.AccomplishmentCount)
	assert.Equal(t, 20, data.SkillCount)
	assert.Equal(t, 3, data.EducationCount)
	assert.Equal(t, "10.0000", data.CreditBalance)
}
