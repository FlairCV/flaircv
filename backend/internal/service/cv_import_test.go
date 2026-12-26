// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flaircv/flaircv/backend/internal/domain"
)

func TestNewCVImportService(t *testing.T) {
	svc := NewCVImportService(nil, nil, nil)
	assert.NotNil(t, svc)
}

func TestImportCV_Validation(t *testing.T) {
	svc := NewCVImportService(nil, nil, nil)

	t.Run("invalid content type", func(t *testing.T) {
		_, err := svc.ImportCV(context.Background(), [16]byte{}, "test.txt", 100, "text/plain", strings.NewReader("hello"))
		assert.ErrorIs(t, err, domain.ErrValidation)
		assert.Contains(t, err.Error(), "unsupported file type")
	})

	t.Run("file too large", func(t *testing.T) {
		_, err := svc.ImportCV(context.Background(), [16]byte{}, "big.pdf", MaxCVUploadSize+1, "application/pdf", strings.NewReader(""))
		assert.ErrorIs(t, err, domain.ErrValidation)
		assert.Contains(t, err.Error(), "10 MB")
	})
}

func TestAllowedCVContentTypes(t *testing.T) {
	assert.True(t, allowedCVContentTypes["application/pdf"])
	assert.True(t, allowedCVContentTypes["application/vnd.openxmlformats-officedocument.wordprocessingml.document"])
	assert.False(t, allowedCVContentTypes["text/plain"])
	assert.False(t, allowedCVContentTypes["image/png"])
}

func TestMaxCVUploadSize(t *testing.T) {
	assert.Equal(t, 10*1024*1024, MaxCVUploadSize)
}

func TestCleanExtractedText(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "collapses blank lines",
			input:    "line1\n\n\n\n\nline2",
			expected: "line1\n\nline2",
		},
		{
			name:     "trims whitespace per line",
			input:    "  Hello.  \n  World.  ",
			expected: "Hello.\nWorld.",
		},
		{
			name:     "empty input",
			input:    "",
			expected: "",
		},
		{
			name:     "only whitespace",
			input:    "   \n   \n   ",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cleanExtractedText(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestShouldJoinLines(t *testing.T) {
	tests := []struct {
		name     string
		prev     string
		cur      string
		expected bool
	}{
		{name: "continuation", prev: "the quick brown", cur: "fox jumped", expected: true},
		{name: "ends with period", prev: "End of sentence.", cur: "new sentence", expected: false},
		{name: "ends with colon", prev: "Skills:", cur: "Go, Python", expected: false},
		{name: "bullet start", prev: "some text", cur: "- bullet item", expected: false},
		{name: "bullet dot", prev: "some text", cur: "• bullet item", expected: false},
		{name: "empty prev", prev: "", cur: "text", expected: false},
		{name: "empty cur", prev: "text", cur: "", expected: false},
		{name: "uppercase start", prev: "some text", cur: "New Section", expected: false},
		{name: "hyphen word wrap", prev: "infrastruc-", cur: "ture and", expected: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, shouldJoinLines(tt.prev, tt.cur))
		})
	}
}

func TestRedactPIIValues(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		values   []string
		expected string
	}{
		{
			name:     "strips name and email",
			text:     "John Smith\njohn@example.com\nSenior Engineer",
			values:   []string{"John Smith", "john@example.com", "", ""},
			expected: "\n\nSenior Engineer",
		},
		{
			name:     "strips phone and address",
			text:     "Contact: +1-555-1234, 123 Main St, Springfield",
			values:   []string{"", "", "+1-555-1234", "123 Main St, Springfield"},
			expected: "Contact: , ",
		},
		{
			name:     "skips empty values",
			text:     "No changes expected here",
			values:   []string{"", "  ", "", ""},
			expected: "No changes expected here",
		},
		{
			name:     "strips all occurrences",
			text:     "John Smith is great. Regards, John Smith",
			values:   []string{"John Smith"},
			expected: " is great. Regards, ",
		},
		{
			name:     "no values provided",
			text:     "Some text",
			values:   nil,
			expected: "Some text",
		},
		{
			name:     "trims whitespace around values",
			text:     "Hello John Doe end",
			values:   []string{"  John Doe  "},
			expected: "Hello  end",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := redactPIIValues(tt.text, tt.values...)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSplitIntoChunks(t *testing.T) {
	t.Run("short text no split", func(t *testing.T) {
		chunks := splitIntoChunks("short text")
		assert.Len(t, chunks, 1)
		assert.Equal(t, "short text", chunks[0])
	})

	t.Run("long text splits", func(t *testing.T) {
		// Create text longer than maxSinglePassLen with newlines
		var sb strings.Builder
		for i := 0; i < 2000; i++ {
			sb.WriteString("This is a line of CV content for testing purposes.\n")
		}
		longText := sb.String()
		chunks := splitIntoChunks(longText)
		assert.Greater(t, len(chunks), 1)
		// Each chunk should be non-empty
		for _, chunk := range chunks {
			assert.NotEmpty(t, chunk)
		}
	})

	t.Run("empty text", func(t *testing.T) {
		chunks := splitIntoChunks("")
		assert.Len(t, chunks, 1)
	})
}

func TestNormalizeForMatch(t *testing.T) {
	assert.Equal(t, "hello world", normalizeForMatch("  Hello World  "))
	assert.Equal(t, "", normalizeForMatch(""))
	assert.Equal(t, "test", normalizeForMatch("TEST"))
}

func TestTruncateStr(t *testing.T) {
	assert.Equal(t, "hello", truncateStr("hello world", 5))
	assert.Equal(t, "hi", truncateStr("hi", 10))
	assert.Equal(t, "", truncateStr("", 5))
}

func TestMergeStringSlices(t *testing.T) {
	t.Run("merges without duplicates", func(t *testing.T) {
		result := mergeStringSlices([]string{"a", "b"}, []string{"c", "d"})
		assert.Equal(t, []string{"a", "b", "c", "d"}, result)
	})

	t.Run("deduplicates", func(t *testing.T) {
		result := mergeStringSlices([]string{"a", "b"}, []string{"b", "c"})
		assert.Equal(t, []string{"a", "b", "c"}, result)
	})

	t.Run("case insensitive dedup", func(t *testing.T) {
		result := mergeStringSlices([]string{"Hello"}, []string{"hello"})
		assert.Len(t, result, 1)
	})

	t.Run("empty slices", func(t *testing.T) {
		result := mergeStringSlices(nil, nil)
		assert.Nil(t, result)
	})
}

func TestFindMatchingExperience(t *testing.T) {
	startDate := "2020-01"
	existing := []CVImportWorkExperience{
		{Company: "Acme Corp", Title: "Engineer", StartDate: &startDate},
	}

	t.Run("match by company+title", func(t *testing.T) {
		candidate := CVImportWorkExperience{Company: "acme corp", Title: "engineer"}
		assert.Equal(t, 0, findMatchingExperience(existing, candidate))
	})

	t.Run("match by company+start_date", func(t *testing.T) {
		sd := "2020-01"
		candidate := CVImportWorkExperience{Company: "Acme Corp", Title: "Different Title", StartDate: &sd}
		assert.Equal(t, 0, findMatchingExperience(existing, candidate))
	})

	t.Run("no match", func(t *testing.T) {
		candidate := CVImportWorkExperience{Company: "Other Co", Title: "Manager"}
		assert.Equal(t, -1, findMatchingExperience(existing, candidate))
	})
}

func TestHasMatchingEducation(t *testing.T) {
	degree := "BS"
	existing := []CVImportEducation{
		{Institution: "MIT", Degree: &degree},
	}

	t.Run("match", func(t *testing.T) {
		d := "BS"
		assert.True(t, hasMatchingEducation(existing, CVImportEducation{Institution: "mit", Degree: &d}))
	})

	t.Run("no match", func(t *testing.T) {
		d := "MS"
		assert.False(t, hasMatchingEducation(existing, CVImportEducation{Institution: "MIT", Degree: &d}))
	})

	t.Run("nil degrees match", func(t *testing.T) {
		existing2 := []CVImportEducation{{Institution: "MIT"}}
		assert.True(t, hasMatchingEducation(existing2, CVImportEducation{Institution: "mit"}))
	})
}

func TestHasMatchingSkill(t *testing.T) {
	existing := []CVImportSkill{{Name: "Go"}}
	assert.True(t, hasMatchingSkill(existing, CVImportSkill{Name: "go"}))
	assert.False(t, hasMatchingSkill(existing, CVImportSkill{Name: "Python"}))
}

func TestHasMatchingCertification(t *testing.T) {
	existing := []CVImportCertification{{Name: "PMP"}}
	assert.True(t, hasMatchingCertification(existing, CVImportCertification{Name: "pmp"}))
	assert.False(t, hasMatchingCertification(existing, CVImportCertification{Name: "AWS"}))
}

func TestHasMatchingAccomplishment(t *testing.T) {
	existing := []CVImportAccomplishment{{Description: "Implemented CI/CD pipeline reducing deploy time by 80% across all teams"}}
	// Same first 60 chars
	assert.True(t, hasMatchingAccomplishment(existing, CVImportAccomplishment{Description: "Implemented CI/CD pipeline reducing deploy time by 80% across all services"}))
	// Different first 60 chars
	assert.False(t, hasMatchingAccomplishment(existing, CVImportAccomplishment{Description: "Completely different accomplishment that does not match"}))
}

func TestFindMatchingCustomSection(t *testing.T) {
	existing := []CVImportCustomSection{{Title: "Projects"}}
	assert.Equal(t, 0, findMatchingCustomSection(existing, CVImportCustomSection{Title: "projects"}))
	assert.Equal(t, -1, findMatchingCustomSection(existing, CVImportCustomSection{Title: "Awards"}))
}

func TestMergeCVImportData(t *testing.T) {
	t.Run("merges profile fields", func(t *testing.T) {
		dst := &CVImportParsedData{Name: "John"}
		src := &CVImportParsedData{Name: "Jane", Email: "jane@example.com"}
		mergeCVImportData(dst, src)
		assert.Equal(t, "John", dst.Name) // first value kept
		assert.Equal(t, "jane@example.com", dst.Email)
	})

	t.Run("merges skills", func(t *testing.T) {
		dst := &CVImportParsedData{Skills: []CVImportSkill{{Name: "Go"}}}
		src := &CVImportParsedData{Skills: []CVImportSkill{{Name: "Python"}, {Name: "go"}}}
		mergeCVImportData(dst, src)
		assert.Len(t, dst.Skills, 2) // Go + Python, "go" deduped
	})
}

func TestUnmarshalCVImportJSON(t *testing.T) {
	t.Run("direct parse", func(t *testing.T) {
		var data CVImportParsedData
		err := unmarshalCVImportJSON(`{"name":"John","email":"john@test.com"}`, &data)
		assert.NoError(t, err)
		assert.Equal(t, "John", data.Name)
		assert.Equal(t, "john@test.com", data.Email)
	})

	t.Run("markdown wrapped", func(t *testing.T) {
		var data CVImportParsedData
		err := unmarshalCVImportJSON("```json\n{\"name\":\"Jane\"}\n```", &data)
		assert.NoError(t, err)
		assert.Equal(t, "Jane", data.Name)
	})

	t.Run("array wrapped", func(t *testing.T) {
		var data CVImportParsedData
		err := unmarshalCVImportJSON(`[{"name":"Bob"}]`, &data)
		assert.NoError(t, err)
		assert.Equal(t, "Bob", data.Name)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		var data CVImportParsedData
		err := unmarshalCVImportJSON("not json at all", &data)
		assert.Error(t, err)
	})
}

func TestCVImportConstants(t *testing.T) {
	assert.Equal(t, 32000, maxSinglePassLen)
	assert.Equal(t, 40, chunkOverlapLines)
}

func TestCVImportData_StructFields(t *testing.T) {
	data := CVImportData{
		Filename:    "resume.pdf",
		FileSize:    12345,
		ContentType: "application/pdf",
		Status:      "parsed",
	}

	assert.Equal(t, "resume.pdf", data.Filename)
	assert.Equal(t, 12345, data.FileSize)
	assert.Equal(t, "application/pdf", data.ContentType)
	assert.Equal(t, "parsed", data.Status)
}

func TestCVImportParsedData_StructFields(t *testing.T) {
	title := "Senior Engineer"
	data := CVImportParsedData{
		Name:  "John Doe",
		Email: "john@example.com",
		WorkExperiences: []CVImportWorkExperience{
			{Company: "Acme", Title: title},
		},
		Skills: []CVImportSkill{
			{Name: "Go"},
		},
	}

	assert.Equal(t, "John Doe", data.Name)
	require.Len(t, data.WorkExperiences, 1)
	assert.Equal(t, "Acme", data.WorkExperiences[0].Company)
	require.Len(t, data.Skills, 1)
	assert.Equal(t, "Go", data.Skills[0].Name)
}

func TestConfirmCVImportResult_StructFields(t *testing.T) {
	result := ConfirmCVImportResult{
		Experiences:          5,
		DetailLines:          20,
		Skills:               15,
		Education:            2,
		Certifications:       3,
		Accomplishments:      8,
		CustomSections:       2,
		CustomSectionEntries: 6,
	}

	assert.Equal(t, 5, result.Experiences)
	assert.Equal(t, 20, result.DetailLines)
	assert.Equal(t, 15, result.Skills)
	assert.Equal(t, 2, result.Education)
	assert.Equal(t, 3, result.Certifications)
	assert.Equal(t, 8, result.Accomplishments)
	assert.Equal(t, 2, result.CustomSections)
	assert.Equal(t, 6, result.CustomSectionEntries)
}
