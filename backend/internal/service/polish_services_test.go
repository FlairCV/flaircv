// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flaircv/flaircv/backend/internal/doctools"
	"github.com/flaircv/flaircv/backend/internal/repository"
)

// --- ProfileSummaryPolishService tests ---

func TestNewProfileSummaryPolishService(t *testing.T) {
	svc := NewProfileSummaryPolishService(nil, nil, nil, nil)
	assert.NotNil(t, svc)
}

func TestProfileSummaryPolishFallbackPrice(t *testing.T) {
	assert.Equal(t, "0.0100", profileSummaryPolishFallbackPrice)
}

func TestPolishedProfileSummary_StructFields(t *testing.T) {
	result := PolishedProfileSummary{
		Original: "I am a developer",
		Polished: "Software developer with experience in Go and TypeScript",
	}
	assert.Equal(t, "I am a developer", result.Original)
	assert.Equal(t, "Software developer with experience in Go and TypeScript", result.Polished)
}

func TestParseExperienceDate(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantOK  bool
		wantYr  int
		wantMon time.Month
	}{
		{name: "ISO full date", input: "2020-06-15", wantOK: true, wantYr: 2020, wantMon: time.June},
		{name: "ISO year-month", input: "2020-06", wantOK: true, wantYr: 2020, wantMon: time.June},
		{name: "MM/YYYY", input: "06/2020", wantOK: true, wantYr: 2020, wantMon: time.June},
		{name: "Mon YYYY", input: "Jun 2020", wantOK: true, wantYr: 2020, wantMon: time.June},
		{name: "January YYYY", input: "January 2020", wantOK: true, wantYr: 2020, wantMon: time.January},
		{name: "bare year", input: "2020", wantOK: true, wantYr: 2020, wantMon: time.January},
		{name: "empty", input: "", wantOK: false},
		{name: "garbage", input: "not a date", wantOK: false},
		{name: "year out of range", input: "1800", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, ok := parseExperienceDate(tt.input)
			assert.Equal(t, tt.wantOK, ok)
			if ok {
				assert.Equal(t, tt.wantYr, result.Year())
				assert.Equal(t, tt.wantMon, result.Month())
			}
		})
	}
}

func TestCalculateTotalExperienceYears(t *testing.T) {
	t.Run("single experience", func(t *testing.T) {
		experiences := []repository.WorkExperience{
			{
				StartDate: "2020-01",
				EndDate:   pgtype.Text{String: "2024-01", Valid: true},
			},
		}
		years := calculateTotalExperienceYears(experiences)
		assert.Equal(t, 4, years)
	})

	t.Run("overlapping experiences merged", func(t *testing.T) {
		experiences := []repository.WorkExperience{
			{
				StartDate: "2018-01",
				EndDate:   pgtype.Text{String: "2022-01", Valid: true},
			},
			{
				StartDate: "2020-01",
				EndDate:   pgtype.Text{String: "2024-01", Valid: true},
			},
		}
		years := calculateTotalExperienceYears(experiences)
		assert.Equal(t, 6, years) // 2018-2024 = 6 years
	})

	t.Run("non-overlapping experiences", func(t *testing.T) {
		experiences := []repository.WorkExperience{
			{
				StartDate: "2015-01",
				EndDate:   pgtype.Text{String: "2018-01", Valid: true},
			},
			{
				StartDate: "2020-01",
				EndDate:   pgtype.Text{String: "2023-01", Valid: true},
			},
		}
		years := calculateTotalExperienceYears(experiences)
		assert.Equal(t, 6, years) // 3 + 3 = 6
	})

	t.Run("no parseable dates", func(t *testing.T) {
		experiences := []repository.WorkExperience{
			{StartDate: "not a date"},
		}
		years := calculateTotalExperienceYears(experiences)
		assert.Equal(t, 0, years)
	})

	t.Run("empty input", func(t *testing.T) {
		years := calculateTotalExperienceYears(nil)
		assert.Equal(t, 0, years)
	})

	t.Run("end before start skipped", func(t *testing.T) {
		experiences := []repository.WorkExperience{
			{
				StartDate: "2024-01",
				EndDate:   pgtype.Text{String: "2020-01", Valid: true},
			},
		}
		years := calculateTotalExperienceYears(experiences)
		assert.Equal(t, 0, years)
	})
}

// --- ExperiencePolishService tests ---

func TestNewExperiencePolishService(t *testing.T) {
	svc := NewExperiencePolishService(nil, nil, nil, nil)
	assert.NotNil(t, svc)
}

func TestExperiencePolishFallbackPrice(t *testing.T) {
	assert.Equal(t, "0.0100", experiencePolishFallbackPrice)
}

func TestPolishedExperience_StructFields(t *testing.T) {
	result := PolishedExperience{
		Original: "Did stuff",
		Polished: "Developed and maintained backend services",
	}
	assert.Equal(t, "Did stuff", result.Original)
	assert.Equal(t, "Developed and maintained backend services", result.Polished)
}

func TestPolishExperienceInput_StructFields(t *testing.T) {
	input := PolishExperienceInput{Description: "Some description"}
	assert.Equal(t, "Some description", input.Description)
}

// --- ExperienceDetailSuggestionsService tests ---

func TestNewExperienceDetailSuggestionsService(t *testing.T) {
	svc := NewExperienceDetailSuggestionsService(nil, nil, nil, nil)
	assert.NotNil(t, svc)
}

func TestExperienceDetailSuggestionsFallbackPrices(t *testing.T) {
	assert.Equal(t, "0.0500", experienceDetailSuggestionsFallbackPrice)
	assert.Equal(t, "0.0100", experienceDetailPolishFallbackPrice)
}

func TestSuggestedDetail_StructFields(t *testing.T) {
	d := SuggestedDetail{Content: "Implemented X"}
	assert.Equal(t, "Implemented X", d.Content)
}

func TestPolishedDetail_StructFields(t *testing.T) {
	d := PolishedDetail{
		Original: "did thing",
		Polished: "Developed and deployed microservices",
	}
	assert.Equal(t, "did thing", d.Original)
	assert.Equal(t, "Developed and deployed microservices", d.Polished)
}

func TestParseDetailSuggestionsResponse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantLen int
		wantErr bool
	}{
		{
			name:    "valid JSON",
			input:   `[{"content":"Implemented CI/CD pipeline"},{"content":"Designed microservices"}]`,
			wantLen: 2,
		},
		{
			name:    "markdown wrapped",
			input:   "```json\n[{\"content\":\"Built X\"}]\n```",
			wantLen: 1,
		},
		{
			name:    "invalid JSON",
			input:   "not json",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseDetailSuggestionsResponse(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Len(t, result, tt.wantLen)
		})
	}
}

// --- AccomplishmentPolishService tests ---

func TestNewAccomplishmentPolishService(t *testing.T) {
	svc := NewAccomplishmentPolishService(nil, nil, nil, nil)
	assert.NotNil(t, svc)
}

func TestAccomplishmentPolishFallbackPrice(t *testing.T) {
	assert.Equal(t, "0.0100", accomplishmentPolishFallbackPrice)
}

func TestPolishedAccomplishment_StructFields(t *testing.T) {
	result := PolishedAccomplishment{
		Original: "saved money",
		Polished: "Reduced infrastructure costs by 40%",
	}
	assert.Equal(t, "saved money", result.Original)
	assert.Equal(t, "Reduced infrastructure costs by 40%", result.Polished)
}

func TestPolishAccomplishmentInput_StructFields(t *testing.T) {
	input := PolishAccomplishmentInput{
		Description: "Built X",
		Impact:      "Saved $1M",
		Category:    "engineering",
	}
	assert.Equal(t, "Built X", input.Description)
	assert.Equal(t, "Saved $1M", input.Impact)
	assert.Equal(t, "engineering", input.Category)
}

// --- CustomSectionGrammarCheckService tests ---

func TestNewCustomSectionGrammarCheckService(t *testing.T) {
	svc := NewCustomSectionGrammarCheckService(nil, nil, nil, nil)
	assert.NotNil(t, svc)
}

func TestCustomSectionGrammarCheckFallbackPrice(t *testing.T) {
	assert.Equal(t, "0.0050", customSectionGrammarCheckFallbackPrice)
}

func TestGrammarCheckResult_StructFields(t *testing.T) {
	result := GrammarCheckResult{
		Original:  "I builded the thing",
		Corrected: "I built the thing",
	}
	assert.Equal(t, "I builded the thing", result.Original)
	assert.Equal(t, "I built the thing", result.Corrected)
}

func TestGrammarCheckInlineInput_StructFields(t *testing.T) {
	input := GrammarCheckInlineInput{Description: "Some text to check"}
	assert.Equal(t, "Some text to check", input.Description)
}

// --- CustomSectionPolishService tests ---

func TestNewCustomSectionPolishService(t *testing.T) {
	svc := NewCustomSectionPolishService(nil, nil, nil, nil)
	assert.NotNil(t, svc)
}

func TestCustomSectionPolishFallbackPrice(t *testing.T) {
	assert.Equal(t, "0.0100", customSectionPolishFallbackPrice)
}

func TestPolishedCustomSectionEntry_StructFields(t *testing.T) {
	result := PolishedCustomSectionEntry{
		Original: "did some volunteering",
		Polished: "Volunteered weekly at a local food bank, coordinating donations.",
	}
	assert.Equal(t, "did some volunteering", result.Original)
	assert.Equal(t, "Volunteered weekly at a local food bank, coordinating donations.", result.Polished)
}

// --- EducationPolishService tests ---

func TestNewEducationPolishService(t *testing.T) {
	svc := NewEducationPolishService(nil, nil, nil, nil)
	assert.NotNil(t, svc)
}

func TestEducationPolishFallbackPrice(t *testing.T) {
	assert.Equal(t, "0.0100", educationPolishFallbackPrice)
}

func TestPolishedEducation_StructFields(t *testing.T) {
	result := PolishedEducation{
		Original: "thesis on distributed systems",
		Polished: "Thesis on distributed systems consensus protocols.",
	}
	assert.Equal(t, "thesis on distributed systems", result.Original)
	assert.Equal(t, "Thesis on distributed systems consensus protocols.", result.Polished)
}

// --- resolve_platform_ai.go tests ---

func TestPlatformAISalt(t *testing.T) {
	expected := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	assert.Equal(t, expected, platformAISalt)
}

func TestPlatformAIResult_StructFields(t *testing.T) {
	result := platformAIResult{
		Client:       nil,
		DefaultModel: "claude-3-haiku",
	}
	assert.Nil(t, result.Client)
	assert.Equal(t, "claude-3-haiku", result.DefaultModel)
}

// --- thumbnail.go tests ---

func TestNewThumbnailGenerator(t *testing.T) {
	gen := NewThumbnailGenerator(nil, nil, nil)
	assert.NotNil(t, gen)
}

func TestThumbnailConstants(t *testing.T) {
	assert.Equal(t, 800, thumbnailViewportWidth)
	assert.Equal(t, 1131, thumbnailViewportHeight)
	assert.Equal(t, 280, thumbnailOutputWidth)
	assert.Equal(t, 396, thumbnailOutputHeight)
}

func TestDummyCVData(t *testing.T) {
	data := dummyCVData()

	// Verify contact info
	assert.NotEmpty(t, data.Contact.Name)
	assert.NotEmpty(t, data.Contact.Email)
	assert.NotEmpty(t, data.Contact.Phone)

	// Verify has experience
	require.NotEmpty(t, data.Experience)
	assert.NotEmpty(t, data.Experience[0].Title)
	assert.NotEmpty(t, data.Experience[0].Company)
	assert.NotEmpty(t, data.Experience[0].Bullets)

	// Verify has education
	require.NotEmpty(t, data.Education)
	assert.NotEmpty(t, data.Education[0].Institution)

	// Verify has skills
	require.NotEmpty(t, data.Skills)
	assert.NotEmpty(t, data.Skills[0].Category)
	assert.NotEmpty(t, data.Skills[0].Items)

	// Verify has accomplishments
	require.NotEmpty(t, data.Accomplishments)

	// Verify has certifications
	require.NotEmpty(t, data.Certifications)
	assert.NotEmpty(t, data.Certifications[0].Name)
}

// --- pdf_renderer.go tests ---

func TestPDFRenderer_IsAvailable(t *testing.T) {
	t.Run("unavailable renderer", func(t *testing.T) {
		// A client with empty base URL is always unavailable.
		r := NewPDFRenderer(doctools.NewClient(""))
		assert.False(t, r.IsAvailable())
	})
}
