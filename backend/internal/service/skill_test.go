// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestNewSkillService(t *testing.T) {
	svc := NewSkillService(nil)
	assert.NotNil(t, svc)
}

func TestSkillData_StructFields(t *testing.T) {
	years := 5
	data := SkillData{
		ID:              uuid.New(),
		Name:            "Go",
		Category:        "Languages",
		Proficiency:     "advanced",
		YearsExperience: &years,
	}

	assert.Equal(t, "Go", data.Name)
	assert.Equal(t, "Languages", data.Category)
	assert.Equal(t, "advanced", data.Proficiency)
	assert.Equal(t, &years, data.YearsExperience)
}

func TestSkillData_NilOptionalFields(t *testing.T) {
	data := SkillData{
		Name:     "Rust",
		Category: "Languages",
	}

	assert.Empty(t, data.Proficiency)
	assert.Nil(t, data.YearsExperience)
}

func TestCreateSkillInput_StructFields(t *testing.T) {
	proficiency := "intermediate"
	years := 3
	input := CreateSkillInput{
		Name:            "TypeScript",
		Category:        "Languages",
		Proficiency:     &proficiency,
		YearsExperience: &years,
	}

	assert.Equal(t, "TypeScript", input.Name)
	assert.Equal(t, "Languages", input.Category)
	assert.Equal(t, &proficiency, input.Proficiency)
	assert.Equal(t, &years, input.YearsExperience)
}

func TestUpdateSkillInput_StructFields(t *testing.T) {
	name := "Python"
	category := "Scripting"

	input := UpdateSkillInput{
		Name:     &name,
		Category: &category,
	}

	assert.Equal(t, &name, input.Name)
	assert.Equal(t, &category, input.Category)
	assert.Nil(t, input.Proficiency)     // no change
	assert.Nil(t, input.YearsExperience) // no change
}

func TestUpdateSkillInput_ClearProficiency(t *testing.T) {
	// Double-pointer: **string — nil=no change, *nil=clear, *val=set
	var nilStr *string
	input := UpdateSkillInput{
		Proficiency: &nilStr, // *nil = clear
	}
	assert.NotNil(t, input.Proficiency)
	assert.Nil(t, *input.Proficiency)
}

func TestUpdateSkillInput_SetProficiency(t *testing.T) {
	val := "expert"
	ptr := &val
	input := UpdateSkillInput{
		Proficiency: &ptr,
	}
	assert.NotNil(t, input.Proficiency)
	assert.NotNil(t, *input.Proficiency)
	assert.Equal(t, "expert", **input.Proficiency)
}

func TestUpdateSkillInput_ClearYearsExperience(t *testing.T) {
	var nilInt *int
	input := UpdateSkillInput{
		YearsExperience: &nilInt,
	}
	assert.NotNil(t, input.YearsExperience)
	assert.Nil(t, *input.YearsExperience)
}

func TestUpdateSkillInput_SetYearsExperience(t *testing.T) {
	val := 10
	ptr := &val
	input := UpdateSkillInput{
		YearsExperience: &ptr,
	}
	assert.NotNil(t, input.YearsExperience)
	assert.NotNil(t, *input.YearsExperience)
	assert.Equal(t, 10, **input.YearsExperience)
}
