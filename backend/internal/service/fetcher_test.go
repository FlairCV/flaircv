// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtractTextFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains []string
		excludes []string
	}{
		{
			name:     "strips script tags",
			input:    `<html><script>var x = 1;</script><p>Hello World</p></html>`,
			contains: []string{"Hello World"},
			excludes: []string{"var x", "script"},
		},
		{
			name:     "strips style tags",
			input:    `<html><style>.foo { color: red; }</style><p>Content</p></html>`,
			contains: []string{"Content"},
			excludes: []string{".foo", "color"},
		},
		{
			name:     "strips HTML comments",
			input:    `<html><!-- This is a comment --><p>Visible</p></html>`,
			contains: []string{"Visible"},
			excludes: []string{"comment"},
		},
		{
			name:     "preserves text from block elements",
			input:    `<div>First</div><div>Second</div>`,
			contains: []string{"First", "Second"},
		},
		{
			name:     "handles br tags",
			input:    `Line 1<br/>Line 2<br>Line 3`,
			contains: []string{"Line 1", "Line 2", "Line 3"},
		},
		{
			name:     "decodes HTML entities",
			input:    `<p>A &amp; B &lt; C &gt; D &quot;E&quot; &#39;F&#39; &apos;G&apos;</p>`,
			contains: []string{`A & B`, `< C`, `> D`, `"E"`, "'F'", "'G'"},
		},
		{
			name:     "decodes nbsp",
			input:    `<p>Hello&nbsp;World</p>`,
			contains: []string{"Hello World"},
		},
		{
			name:     "collapses whitespace",
			input:    `<p>  lots    of    spaces  </p>`,
			contains: []string{"lots of spaces"},
		},
		{
			name:     "strips all remaining HTML tags",
			input:    `<div class="job"><span>Software Engineer</span> at <a href="#">Acme</a></div>`,
			contains: []string{"Software Engineer", "at", "Acme"},
		},
		{
			name:     "handles empty input",
			input:    "",
			contains: nil,
		},
		{
			name:  "complex job posting",
			input: `<html><head><title>Job</title></head><body><h1>Senior Go Developer</h1><p>We are looking for a <strong>Go developer</strong> with 5+ years of experience.</p><ul><li>Build microservices</li><li>Write tests</li></ul></body></html>`,
			contains: []string{
				"Senior Go Developer",
				"Go developer",
				"5+ years",
				"Build microservices",
				"Write tests",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractTextFromHTML(tt.input)

			for _, expected := range tt.contains {
				assert.Contains(t, result, expected, "expected result to contain %q", expected)
			}

			for _, excluded := range tt.excludes {
				assert.NotContains(t, result, excluded, "expected result NOT to contain %q", excluded)
			}
		})
	}
}

func TestFetchJobURL_Validation(t *testing.T) {
	tests := []struct {
		name      string
		url       string
		wantError string
	}{
		{
			name:      "empty URL",
			url:       "",
			wantError: "no URL provided",
		},
		{
			name:      "missing protocol",
			url:       "www.example.com",
			wantError: "URL must start with http:// or https://",
		},
		{
			name:      "ftp protocol",
			url:       "ftp://example.com",
			wantError: "URL must start with http:// or https://",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FetchJobURL(context.Background(), tt.url)
			assert.False(t, result.Success)
			assert.Contains(t, result.Error, tt.wantError)
		})
	}
}

func TestFetchJobURL_HTTPServer(t *testing.T) {
	t.Run("successful fetch with enough content", func(t *testing.T) {
		// Create a test server returning a valid HTML page.
		longContent := strings.Repeat("This is a job posting with enough content. ", 5)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`<html><body><h1>Software Engineer</h1><p>` + longContent + `</p></body></html>`))
		}))
		defer server.Close()

		result := FetchJobURL(context.Background(), server.URL)
		assert.True(t, result.Success)
		assert.Contains(t, result.Content, "Software Engineer")
		assert.Contains(t, result.Content, "job posting")
		assert.Empty(t, result.Error)
	})

	t.Run("server returns non-200 status", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		result := FetchJobURL(context.Background(), server.URL)
		assert.False(t, result.Success)
		assert.Contains(t, result.Error, "HTTP 404")
	})

	t.Run("page content too short", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`<html><body>Hi</body></html>`))
		}))
		defer server.Close()

		result := FetchJobURL(context.Background(), server.URL)
		assert.False(t, result.Success)
		assert.Contains(t, result.Error, "too short or empty")
	})

	t.Run("context cancelled", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Never respond — let context cancel.
			select {}
		}))
		defer server.Close()

		ctx, cancel := context.WithCancel(context.Background())
		cancel() // Cancel immediately.

		result := FetchJobURL(ctx, server.URL)
		assert.False(t, result.Success)
		assert.NotEmpty(t, result.Error)
	})

	t.Run("content truncated to 50KB", func(t *testing.T) {
		// Create content larger than 50KB.
		hugeContent := strings.Repeat("word ", 20000)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`<html><body><p>` + hugeContent + `</p></body></html>`))
		}))
		defer server.Close()

		result := FetchJobURL(context.Background(), server.URL)
		require.True(t, result.Success)
		assert.LessOrEqual(t, len(result.Content), 50*1024)
	})
}

func TestFetchResult_StructFields(t *testing.T) {
	r := FetchResult{
		Success: true,
		Content: "test content",
		Error:   "",
	}
	assert.True(t, r.Success)
	assert.Equal(t, "test content", r.Content)
	assert.Empty(t, r.Error)
}
