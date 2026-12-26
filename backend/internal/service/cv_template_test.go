// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flaircv/flaircv/backend/internal/domain"
)

func TestMaskAPIKey(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "normal key", input: "sk-1234567890abcdef", expected: "sk-...cdef"},
		{name: "short key", input: "12345678", expected: "***"},
		{name: "very short key", input: "abc", expected: "***"},
		{name: "empty key", input: "", expected: "***"},
		{name: "exactly 9 chars", input: "123456789", expected: "123...6789"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, maskAPIKey(tt.input))
		})
	}
}

func TestCleanCategoryName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "already clean", input: "Programming Languages", expected: "Programming Languages"},
		{name: "empty", input: "", expected: ""},
		{name: "snake_case basic", input: "programming_languages", expected: "Programming Languages"},
		{name: "ci_cd known", input: "ci_cd", expected: "CI/CD"},
		{name: "ci_cd_tools known", input: "ci_cd_tools", expected: "CI/CD Tools"},
		{name: "devops no underscore", input: "devops", expected: "devops"},
		{name: "ai_ml known", input: "ai_ml", expected: "AI/ML"},
		{name: "html_css known", input: "html_css", expected: "HTML/CSS"},
		{name: "generic snake_case", input: "web_frameworks", expected: "Web Frameworks"},
		{name: "no underscores", input: "Tools", expected: "Tools"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, cleanCategoryName(tt.input))
		})
	}
}

func TestIsAcronym(t *testing.T) {
	assert.True(t, isAcronym("ci"))
	assert.True(t, isAcronym("cd"))
	assert.True(t, isAcronym("ai"))
	assert.True(t, isAcronym("sql"))
	assert.True(t, isAcronym("aws"))
	assert.False(t, isAcronym("tools"))
	assert.False(t, isAcronym("web"))
	assert.False(t, isAcronym(""))
}

func TestFormatDateForCV(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "empty", input: "", expected: ""},
		{name: "already human readable", input: "Jun 2020", expected: "Jun 2020"},
		{name: "year only", input: "2020", expected: "2020"},
		{name: "Present", input: "Present", expected: "Present"},
		{name: "iso full date with Jan 1 = year only", input: "2020-01-01", expected: "2020"},
		{name: "iso date mid-year", input: "2020-06-01", expected: "Jun 2020"},
		{name: "iso date with day", input: "2020-06-15", expected: "Jun 2020"},
		{name: "iso date december", input: "2023-12-25", expected: "Dec 2023"},
		{name: "whitespace trimmed", input: "  2020-06-01  ", expected: "Jun 2020"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, formatDateForCV(tt.input))
		})
	}
}

func TestGetString(t *testing.T) {
	m := map[string]interface{}{
		"name":  "John",
		"count": 42,
		"nil":   nil,
	}

	assert.Equal(t, "John", getString(m, "name"))
	assert.Equal(t, "", getString(m, "count"))
	assert.Equal(t, "", getString(m, "nil"))
	assert.Equal(t, "", getString(m, "missing"))
}

func TestGetStringAny(t *testing.T) {
	m := map[string]interface{}{
		"title":    "",
		"job_name": "Engineer",
	}

	assert.Equal(t, "Engineer", getStringAny(m, "title", "job_name"))
	assert.Equal(t, "", getStringAny(m, "missing1", "missing2"))
}

func TestExtractBullets(t *testing.T) {
	t.Run("from bullets array", func(t *testing.T) {
		m := map[string]interface{}{
			"bullets": []interface{}{"Built API", "Wrote tests"},
		}
		result := extractBullets(m)
		assert.Equal(t, []string{"Built API", "Wrote tests"}, result)
	})

	t.Run("from achievements array", func(t *testing.T) {
		m := map[string]interface{}{
			"achievements": []interface{}{"Led team", "Shipped product"},
		}
		result := extractBullets(m)
		assert.Equal(t, []string{"Led team", "Shipped product"}, result)
	})

	t.Run("from description with newlines", func(t *testing.T) {
		m := map[string]interface{}{
			"description": "- Built API\n- Wrote tests\n- Deployed",
		}
		result := extractBullets(m)
		assert.Equal(t, []string{"Built API", "Wrote tests", "Deployed"}, result)
	})

	t.Run("from object bullets", func(t *testing.T) {
		m := map[string]interface{}{
			"bullets": []interface{}{
				map[string]interface{}{"text": "Built API"},
				map[string]interface{}{"description": "Wrote tests"},
			},
		}
		result := extractBullets(m)
		assert.Equal(t, []string{"Built API", "Wrote tests"}, result)
	})

	t.Run("no bullets found", func(t *testing.T) {
		m := map[string]interface{}{
			"title": "Engineer",
		}
		result := extractBullets(m)
		assert.Nil(t, result)
	})
}

func TestNormalizeCVContent(t *testing.T) {
	t.Run("empty map", func(t *testing.T) {
		data := normalizeCVContent(map[string]interface{}{})
		assert.Equal(t, "", data.Contact.Name)
		assert.Equal(t, "", data.Summary)
		assert.Nil(t, data.Experience)
		assert.Nil(t, data.Skills)
		assert.Nil(t, data.Education)
	})

	t.Run("full content", func(t *testing.T) {
		raw := map[string]interface{}{
			"contact": map[string]interface{}{
				"name":  "John Doe",
				"email": "john@example.com",
				"phone": "555-1234",
			},
			"summary": "Experienced developer.",
			"experience": []interface{}{
				map[string]interface{}{
					"title":      "Senior Engineer",
					"company":    "Acme",
					"start_date": "2020-01-01",
					"end_date":   "2023-06-01",
					"bullets":    []interface{}{"Built API", "Led team"},
				},
			},
			"skills": []interface{}{
				map[string]interface{}{
					"category": "programming_languages",
					"items":    []interface{}{"Go", "TypeScript"},
				},
			},
			"education": []interface{}{
				map[string]interface{}{
					"degree":      "BSc Computer Science",
					"institution": "MIT",
					"year":        "2019",
				},
			},
		}

		data := normalizeCVContent(raw)
		assert.Equal(t, "John Doe", data.Contact.Name)
		assert.Equal(t, "john@example.com", data.Contact.Email)
		assert.Equal(t, "Experienced developer.", data.Summary)
		require.Len(t, data.Experience, 1)
		assert.Equal(t, "Senior Engineer", data.Experience[0].Title)
		assert.Equal(t, "Acme", data.Experience[0].Company)
		assert.Contains(t, data.Experience[0].DateRange, "2020")
		assert.Len(t, data.Experience[0].Bullets, 2)
		require.Len(t, data.Skills, 1)
		assert.Contains(t, data.Skills[0].Items, "Go")
		require.Len(t, data.Education, 1)
		assert.Equal(t, "MIT", data.Education[0].Institution)
	})

	t.Run("professional_summary variant", func(t *testing.T) {
		raw := map[string]interface{}{
			"professional_summary": "A great developer.",
		}
		data := normalizeCVContent(raw)
		assert.Equal(t, "A great developer.", data.Summary)
	})

	t.Run("certification score folded into title", func(t *testing.T) {
		raw := map[string]interface{}{
			"certifications": []interface{}{
				map[string]interface{}{
					"name":         "Certificat B2",
					"issuing_body": "British Council România",
					"date":         "2024",
					"gpa":          "164",
				},
				map[string]interface{}{
					"name": "TOEFL (110)",
					"gpa":  "110",
				},
				map[string]interface{}{
					"name": "AWS SA",
				},
			},
		}

		data := normalizeCVContent(raw)
		require.Len(t, data.Certifications, 3)
		assert.Equal(t, "Certificat B2 (164)", data.Certifications[0].Name)
		// Already present in the name: not duplicated.
		assert.Equal(t, "TOEFL (110)", data.Certifications[1].Name)
		// No score: untouched.
		assert.Equal(t, "AWS SA", data.Certifications[2].Name)
	})

	t.Run("work_experience variant", func(t *testing.T) {
		raw := map[string]interface{}{
			"work_experience": []interface{}{
				map[string]interface{}{
					"position":     "CTO",
					"organization": "Startup",
				},
			},
		}
		data := normalizeCVContent(raw)
		require.Len(t, data.Experience, 1)
		assert.Equal(t, "CTO", data.Experience[0].Title)
		assert.Equal(t, "Startup", data.Experience[0].Company)
	})

	t.Run("accomplishments section", func(t *testing.T) {
		raw := map[string]interface{}{
			"accomplishments": []interface{}{"Increased revenue by 50%", "Led team of 10"},
		}
		data := normalizeCVContent(raw)
		assert.Equal(t, []string{"Increased revenue by 50%", "Led team of 10"}, data.Accomplishments)
	})

	t.Run("custom sections", func(t *testing.T) {
		raw := map[string]interface{}{
			"custom_sections": []interface{}{
				map[string]interface{}{
					"title": "Publications",
					"entries": []interface{}{
						map[string]interface{}{
							"title":       "Paper A",
							"subtitle":    "Conference XYZ",
							"description": "Deep learning paper",
						},
					},
				},
			},
		}
		data := normalizeCVContent(raw)
		require.Len(t, data.CustomSections, 1)
		assert.Equal(t, "Publications", data.CustomSections[0].Title)
		require.Len(t, data.CustomSections[0].Entries, 1)
		assert.Equal(t, "Paper A", data.CustomSections[0].Entries[0].Title)
	})
}

func TestComputePhotoCSS(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		container, img := computePhotoCSS(nil)
		assert.Contains(t, container, "width:90px")
		assert.Contains(t, container, "border-radius:50%")
		assert.Contains(t, img, "object-fit:cover")
	})

	t.Run("large circle", func(t *testing.T) {
		container, _ := computePhotoCSS([]byte(`{"shape":"circle","size":"large"}`))
		assert.Contains(t, container, "width:120px")
		assert.Contains(t, container, "border-radius:50%")
	})

	t.Run("small square", func(t *testing.T) {
		container, _ := computePhotoCSS([]byte(`{"shape":"square","size":"small"}`))
		assert.Contains(t, container, "width:60px")
		assert.Contains(t, container, "border-radius:0")
	})

	t.Run("rounded shape", func(t *testing.T) {
		container, _ := computePhotoCSS([]byte(`{"shape":"rounded"}`))
		assert.Contains(t, container, "border-radius:8px")
	})

	t.Run("zoom applied", func(t *testing.T) {
		_, img := computePhotoCSS([]byte(`{"zoom":1.5}`))
		assert.Contains(t, img, "transform:scale(1.50)")
	})

	t.Run("grayscale filter", func(t *testing.T) {
		_, img := computePhotoCSS([]byte(`{"filter":"grayscale"}`))
		assert.Contains(t, img, "filter:grayscale(100%)")
	})

	t.Run("sepia filter", func(t *testing.T) {
		_, img := computePhotoCSS([]byte(`{"filter":"sepia"}`))
		assert.Contains(t, img, "filter:sepia(80%)")
	})
}

func TestCVTemplateService_ImportTemplate_Validation(t *testing.T) {
	svc := NewCVTemplateService(nil, nil, nil)

	t.Run("empty name", func(t *testing.T) {
		_, err := svc.ImportTemplate(nil, [16]byte{}, ImportCVTemplateInput{
			Name:         "",
			HtmlTemplate: "<html>{{.Contact.Name}}</html>",
		})
		assert.ErrorIs(t, err, domain.ErrValidation)
	})

	t.Run("empty html template", func(t *testing.T) {
		_, err := svc.ImportTemplate(nil, [16]byte{}, ImportCVTemplateInput{
			Name:         "Test Template",
			HtmlTemplate: "",
		})
		assert.ErrorIs(t, err, domain.ErrValidation)
	})

	t.Run("invalid go template syntax", func(t *testing.T) {
		_, err := svc.ImportTemplate(nil, [16]byte{}, ImportCVTemplateInput{
			Name:         "Test Template",
			HtmlTemplate: "{{.Invalid.{{broken",
		})
		assert.ErrorIs(t, err, domain.ErrValidation)
	})
}
