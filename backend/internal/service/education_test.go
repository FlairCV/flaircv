// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestNewEducationService(t *testing.T) {
	svc := NewEducationService(nil)
	assert.NotNil(t, svc)
}

func TestEducationData_StructFields(t *testing.T) {
	data := EducationData{
		ID:              uuid.New(),
		Institution:     "MIT",
		Degree:          "MSc",
		FieldOfStudy:    "Computer Science",
		StartDate:       "2018-09",
		EndDate:         "2020-06",
		GPA:             "3.95",
		Description:     "Focus on distributed systems",
		IsCertification: false,
		SortOrder:       1,
	}

	assert.Equal(t, "MIT", data.Institution)
	assert.Equal(t, "MSc", data.Degree)
	assert.Equal(t, "Computer Science", data.FieldOfStudy)
	assert.Equal(t, "2018-09", data.StartDate)
	assert.Equal(t, "2020-06", data.EndDate)
	assert.Equal(t, "3.95", data.GPA)
	assert.Equal(t, "Focus on distributed systems", data.Description)
	assert.False(t, data.IsCertification)
	assert.Equal(t, 1, data.SortOrder)
}

func TestEducationData_Certification(t *testing.T) {
	data := EducationData{
		Institution:     "AWS",
		Degree:          "Solutions Architect Professional",
		IsCertification: true,
	}

	assert.True(t, data.IsCertification)
	assert.Equal(t, "AWS", data.Institution)
}

func TestCreateEducationInput_AllFields(t *testing.T) {
	degree := "BSc"
	field := "Mathematics"
	start := "2015-09"
	end := "2019-06"
	gpa := "3.8"
	desc := "Cum laude"

	input := CreateEducationInput{
		Institution:     "Stanford",
		Degree:          &degree,
		FieldOfStudy:    &field,
		StartDate:       &start,
		EndDate:         &end,
		GPA:             &gpa,
		Description:     &desc,
		IsCertification: false,
	}

	assert.Equal(t, "Stanford", input.Institution)
	assert.Equal(t, &degree, input.Degree)
	assert.Equal(t, &field, input.FieldOfStudy)
	assert.Equal(t, &start, input.StartDate)
	assert.Equal(t, &end, input.EndDate)
	assert.Equal(t, &gpa, input.GPA)
	assert.Equal(t, &desc, input.Description)
	assert.False(t, input.IsCertification)
}

func TestCreateEducationInput_MinimalFields(t *testing.T) {
	input := CreateEducationInput{
		Institution: "Coursera",
	}

	assert.Equal(t, "Coursera", input.Institution)
	assert.Nil(t, input.Degree)
	assert.Nil(t, input.FieldOfStudy)
	assert.Nil(t, input.StartDate)
	assert.Nil(t, input.EndDate)
	assert.Nil(t, input.GPA)
	assert.Nil(t, input.Description)
}

func TestUpdateEducationInput_StructFields(t *testing.T) {
	institution := "Oxford"
	isCert := true

	input := UpdateEducationInput{
		Institution:     &institution,
		IsCertification: &isCert,
	}

	assert.Equal(t, &institution, input.Institution)
	assert.Equal(t, &isCert, input.IsCertification)
	assert.Nil(t, input.Degree)
	assert.Nil(t, input.FieldOfStudy)
	assert.Nil(t, input.StartDate)
	assert.Nil(t, input.EndDate)
	assert.Nil(t, input.GPA)
	assert.Nil(t, input.Description)
}

func TestUpdateEducationInput_ClearDegree(t *testing.T) {
	// Double-pointer: **string — nil=no change, *nil=clear, *val=set
	var nilStr *string
	input := UpdateEducationInput{
		Degree: &nilStr, // *nil = clear
	}
	assert.NotNil(t, input.Degree)
	assert.Nil(t, *input.Degree)
}

func TestUpdateEducationInput_SetDegree(t *testing.T) {
	val := "PhD"
	ptr := &val
	input := UpdateEducationInput{
		Degree: &ptr,
	}
	assert.NotNil(t, input.Degree)
	assert.NotNil(t, *input.Degree)
	assert.Equal(t, "PhD", **input.Degree)
}

func TestUpdateEducationInput_ClearAllOptional(t *testing.T) {
	var nilStr *string
	input := UpdateEducationInput{
		Degree:       &nilStr,
		FieldOfStudy: &nilStr,
		StartDate:    &nilStr,
		EndDate:      &nilStr,
		GPA:          &nilStr,
		Description:  &nilStr,
	}

	assert.Nil(t, *input.Degree)
	assert.Nil(t, *input.FieldOfStudy)
	assert.Nil(t, *input.StartDate)
	assert.Nil(t, *input.EndDate)
	assert.Nil(t, *input.GPA)
	assert.Nil(t, *input.Description)
}
